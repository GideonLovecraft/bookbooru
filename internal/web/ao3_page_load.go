package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/ao3"
)

// ao3PageLoadJob is one server-side AO3 listing load. Keeping it on the
// server lets a browser refresh reattach to the same request instead of
// abandoning it, and lets the normal AO3 pacing, retry and hourly limits run
// it to a result or a manual cancel.
type ao3PageLoadJob struct {
	ID            int64
	Mode          string // "page" or "all"
	URL           string
	IncludeSeries bool
	Running       bool
	Phase         string // loading, waiting, cancelling, done, cancelled, failed
	CurrentPage   int
	TotalPages    int
	Message       string
	Error         string
	Started       time.Time
	Finished      time.Time
	Pages         []*ao3.SearchPage
	cancel        context.CancelFunc
}

type ao3PageLoadView struct {
	ID            int64  `json:"id"`
	Mode          string `json:"mode"`
	URL           string `json:"url"`
	IncludeSeries bool   `json:"include_series,omitempty"`
	Running       bool   `json:"running"`
	Phase         string `json:"phase"`
	CurrentPage   int    `json:"current_page"`
	TotalPages    int    `json:"total_pages"`
	PagesLoaded   int    `json:"pages_loaded"`
	Message       string `json:"message,omitempty"`
	Error         string `json:"error,omitempty"`
	StartedAt     string `json:"started_at"`
	FinishedAt    string `json:"finished_at,omitempty"`
}

func (job *ao3PageLoadJob) viewLocked() ao3PageLoadView {
	out := ao3PageLoadView{
		ID: job.ID, Mode: job.Mode, URL: job.URL, IncludeSeries: job.IncludeSeries,
		Running: job.Running, Phase: job.Phase, CurrentPage: job.CurrentPage,
		TotalPages: job.TotalPages, PagesLoaded: len(job.Pages),
		Message: job.Message, Error: job.Error,
		StartedAt: job.Started.UTC().Format(time.RFC3339Nano),
	}
	if !job.Finished.IsZero() {
		out.FinishedAt = job.Finished.UTC().Format(time.RFC3339Nano)
	}
	return out
}

func (s *Server) updateAO3PageJob(job *ao3PageLoadJob, fn func(*ao3PageLoadJob)) {
	if job == nil {
		return
	}
	s.ao3PagesMu.Lock()
	if s.ao3PageJob == job {
		cancelling := job.Phase == "cancelling"
		fn(job)
		if cancelling && job.Running {
			job.Phase = "cancelling"
		}
	}
	s.ao3PagesMu.Unlock()
}

func (s *Server) finishAO3PageJob(job *ao3PageLoadJob, ctx context.Context, err error) {
	if job == nil {
		return
	}
	s.ao3PagesMu.Lock()
	if s.ao3PageJob == job {
		job.Finished = time.Now()
		job.Running = false
		cancel := job.cancel
		job.cancel = nil
		if ctx != nil && ctx.Err() != nil {
			job.Phase = "cancelled"
			job.Error = ""
		} else if err != nil {
			job.Phase = "failed"
			job.Error = err.Error()
		} else {
			job.Phase = "done"
			job.Error = ""
		}
		job.Message = ""
		s.ao3PagesMu.Unlock()
		if cancel != nil {
			cancel()
		}
		return
	}
	s.ao3PagesMu.Unlock()
	if job.cancel != nil {
		job.cancel()
	}
}

func ao3URLPage(raw string) int {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(u.Query().Get("page"))
	if n < 1 {
		return 0
	}
	return n
}

func (s *Server) downloadsAO3PagesStart(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	rawURL := strings.TrimSpace(r.FormValue("url"))
	if rawURL == "" {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "paste an AO3 URL"})
		return
	}
	mode := strings.ToLower(strings.TrimSpace(r.FormValue("mode")))
	if mode == "" {
		mode = "page"
	}
	if mode != "page" && mode != "all" {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unsupported AO3 page load mode"})
		return
	}
	pageHint, _ := strconv.Atoi(strings.TrimSpace(r.FormValue("page")))
	totalHint, _ := strconv.Atoi(strings.TrimSpace(r.FormValue("total_pages")))
	if pageHint < 0 {
		pageHint = 0
	}
	if totalHint < 0 {
		totalHint = 0
	}
	if pageHint == 0 {
		pageHint = ao3URLPage(rawURL)
	}
	if mode == "all" && pageHint < 1 {
		pageHint = 1
	}
	s.ao3PagesMu.Lock()
	if job := s.ao3PageJob; job != nil && job.Running {
		view := job.viewLocked()
		s.ao3PagesMu.Unlock()
		writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true, "existing": true, "job": view})
		return
	}
	s.ao3PageSeq++
	ctx, cancel := context.WithCancel(context.Background())
	job := &ao3PageLoadJob{
		ID: s.ao3PageSeq, Mode: mode, URL: rawURL,
		IncludeSeries: strings.TrimSpace(r.FormValue("include_series")) == "1",
		Running:       true, Phase: "loading", CurrentPage: pageHint, TotalPages: totalHint,
		Started: time.Now(), cancel: cancel,
	}
	s.ao3PageJob = job
	view := job.viewLocked()
	s.ao3PagesMu.Unlock()
	go s.runAO3PageLoad(ctx, job)
	writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true, "job": view})
}

func (s *Server) downloadsAO3PagesStatus(w http.ResponseWriter, r *http.Request) {
	s.ao3PagesMu.Lock()
	job := s.ao3PageJob
	if job == nil {
		s.ao3PagesMu.Unlock()
		writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "job": nil})
		return
	}
	view := job.viewLocked()
	s.ao3PagesMu.Unlock()
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "job": view})
}

func (s *Server) downloadsAO3PagesResult(w http.ResponseWriter, r *http.Request) {
	s.ao3PagesMu.Lock()
	job := s.ao3PageJob
	if job == nil {
		s.ao3PagesMu.Unlock()
		writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "job": nil, "pages": []*ao3.SearchPage{}})
		return
	}
	view := job.viewLocked()
	pages := make([]*ao3.SearchPage, len(job.Pages))
	copy(pages, job.Pages)
	s.ao3PagesMu.Unlock()
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "job": view, "pages": pages})
}

func (s *Server) downloadsAO3PagesCancel(w http.ResponseWriter, r *http.Request) {
	s.ao3PagesMu.Lock()
	job := s.ao3PageJob
	if job == nil || !job.Running {
		s.ao3PagesMu.Unlock()
		writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "cancelled": false})
		return
	}
	job.Phase = "cancelling"
	cancel := job.cancel
	view := job.viewLocked()
	s.ao3PagesMu.Unlock()
	if cancel != nil {
		cancel()
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "cancelled": true, "job": view})
}

func (s *Server) runAO3PageLoad(ctx context.Context, job *ao3PageLoadJob) {
	defer func() {
		if recovered := recover(); recovered != nil {
			s.finishAO3PageJob(job, ctx, fmt.Errorf("AO3 page load panic: %v", recovered))
		}
	}()
	err := s.fetchAO3ListingPages(ctx, job)
	s.finishAO3PageJob(job, ctx, err)
}

func (s *Server) fetchAO3ListingPages(ctx context.Context, job *ao3PageLoadJob) error {
	seen := map[string]bool{}
	cursor := job.URL
	all := job.Mode == "all"
	for cursor != "" && !seen[cursor] {
		seen[cursor] = true
		page, err := s.fetchAO3ListingPage(ctx, job, cursor, job.IncludeSeries)
		if err != nil {
			return err
		}
		if page == nil {
			return errors.New("AO3 returned no page")
		}
		total := ao3ListingTotalPages(page)
		s.updateAO3PageJob(job, func(j *ao3PageLoadJob) {
			j.CurrentPage = page.Page
			if total > 0 {
				j.TotalPages = total
			}
			j.Pages = append(j.Pages, page)
			j.Phase = "loading"
			j.Message = ""
		})
		if !all {
			return nil
		}
		next := strings.TrimSpace(page.NextURL)
		if next == "" || seen[next] {
			return nil
		}
		s.updateAO3PageJob(job, func(j *ao3PageLoadJob) {
			j.CurrentPage = page.Page + 1
			j.Phase = "loading"
			j.Message = ""
		})
		cursor = next
	}
	return nil
}

func ao3ListingTotalPages(page *ao3.SearchPage) int {
	if page == nil {
		return 0
	}
	pages := 0
	if page.Total > 0 {
		pages = (page.Total + 19) / 20
	}
	if page.NextURL != "" && pages <= page.Page {
		pages = page.Page + 1
	}
	if pages < page.Page {
		pages = page.Page
	}
	if pages < 1 {
		pages = 1
	}
	return pages
}

func ao3HTTPStatusFromError(message string) (int, bool) {
	var code int
	if _, err := fmt.Sscanf(message, "AO3 returned HTTP %d", &code); err == nil {
		return code, true
	}
	return 0, false
}

func ao3PageErrorRetryable(err error) bool {
	if err == nil {
		return false
	}
	var limited *ao3.RateLimitError
	if errors.As(err, &limited) {
		return true
	}
	// The work page parsed cleanly enough to say it is gone, hidden, or
	// needs a session. Trying the same request again cannot change that.
	if errors.Is(err, ao3.ErrLoginRequired) || errors.Is(err, ao3.ErrDeleted) || errors.Is(err, ao3.ErrHidden) {
		return false
	}
	message := err.Error()
	if strings.Contains(message, "only archiveofourown.org URLs are supported") ||
		strings.Contains(message, "AO3 search URL") {
		return false
	}
	if code, ok := ao3HTTPStatusFromError(message); ok {
		return code >= 500 || code == http.StatusTooManyRequests
	}
	return true
}

func ao3PageRetryMessage(err error) string {
	if strings.Contains(err.Error(), "bot-protection page") {
		return "AO3 bot check; retrying with the loader timers…"
	}
	if strings.Contains(err.Error(), "HTTP 5") {
		return "AO3 server error; retrying with the loader timers…"
	}
	return "AO3 request failed; retrying with the loader timers…"
}

// ao3RetryWithTimers keeps a retryable AO3 action alive until success,
// cancellation, or a fatal error. The client applies its own spacing,
// hourly cap, bot-check and transient retry policy; this outer loop starts
// another attempt cycle and waits through 429 cooldowns.
func (s *Server) ao3RetryWithTimers(ctx context.Context, fn func() error, onWait func(string)) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := fn()
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var limited *ao3.RateLimitError
		if errors.As(err, &limited) {
			deadline := time.Now().Add(limited.RetryAfter)
			for {
				if err := ctx.Err(); err != nil {
					return err
				}
				info := s.ao3.WaitInfo()
				if info.Kind == "rate limit" && !info.Until.IsZero() {
					deadline = info.Until
				} else if info.Kind != "rate limit" {
					break
				}
				left := time.Until(deadline)
				if left <= 0 {
					break
				}
				if onWait != nil {
					onWait(fmt.Sprintf("AO3 rate limit; waiting %ds…", int(left.Seconds())+1))
				}
				step := left
				if step > time.Second {
					step = time.Second
				}
				if err := crawlSleep(ctx, step); err != nil {
					return err
				}
			}
			if onWait != nil {
				onWait("")
			}
			continue
		}
		if !ao3PageErrorRetryable(err) {
			return err
		}
		if onWait != nil {
			onWait(ao3PageRetryMessage(err))
		}
		if err := crawlSleep(ctx, time.Second); err != nil {
			return err
		}
		if onWait != nil {
			onWait("")
		}
	}
}

func (s *Server) fetchAO3ListingPage(ctx context.Context, job *ao3PageLoadJob, rawURL string, includeSeries bool) (*ao3.SearchPage, error) {
	var page *ao3.SearchPage
	err := s.ao3RetryWithTimers(ctx, func() error {
		var fetchErr error
		page, fetchErr = s.ao3.FetchListing(ctx, rawURL, includeSeries)
		return fetchErr
	}, func(message string) {
		s.updateAO3PageJob(job, func(j *ao3PageLoadJob) {
			if message == "" {
				if j.Phase == "waiting" {
					j.Phase = "loading"
					j.Message = ""
				}
				return
			}
			j.Phase = "waiting"
			j.Message = message
		})
	})
	if err != nil {
		return nil, err
	}
	return page, nil
}
