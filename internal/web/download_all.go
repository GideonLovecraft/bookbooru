package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/ao3"
	"bookbooru/internal/ffn"
	"bookbooru/internal/wattpad"
)

type downloadAllSpec struct {
	source, url, format string
	includeSeries       bool
	form                url.Values
}

// downloadsQueueAll starts a background crawl which feeds every result page
// into the ordinary download queue. The browser can close immediately.
func (s *Server) downloadsQueueAll(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	source := strings.ToLower(strings.TrimSpace(r.FormValue("source")))
	raw := strings.TrimSpace(r.FormValue("url"))
	if raw == "" {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "paste a URL to download"})
		return
	}
	format := strings.ToLower(strings.TrimSpace(r.FormValue("format")))
	switch source {
	case "ao3":
		if format == "" {
			format = "auto"
		}
		valid := false
		for _, f := range ao3Formats {
			valid = valid || f == format
		}
		if !valid {
			writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unsupported AO3 format"})
			return
		}
	case "ffn":
		if format == "" {
			format = "epub"
		}
		if !ffnValidFormat(format) {
			writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unsupported FFN format"})
			return
		}
	case "wattpad":
		format = wattpadNormalizeFormat(format)
		if !wattpadValidFormat(format) {
			writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unsupported Wattpad format"})
			return
		}
	case "ficbook":
		format = ""
	default:
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unsupported download source"})
		return
	}
	scope, err := parseDownloadScopeValues(r.FormValue("chapter_start"), r.FormValue("chapter_end"), r.FormValue("split_every"))
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if s.active() == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	if st := s.jobs.Get(); st != nil && st.Running && st.JobType != "download" {
		writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "another job is already running"})
		return
	}
	form := url.Values{"format": {format}}
	if scope.Start > 0 {
		form.Set("chapter_start", strconv.Itoa(scope.Start))
	}
	if scope.End > 0 {
		form.Set("chapter_end", strconv.Itoa(scope.End))
	}
	if scope.SplitEvery > 0 {
		form.Set("split_every", strconv.Itoa(scope.SplitEvery))
	}
	spec := downloadAllSpec{source: source, url: raw, format: format, form: form,
		includeSeries: strings.TrimSpace(r.FormValue("include_series")) == "1"}
	scan, ctx, started := s.beginBackgroundScan(spec)
	if !started {
		writeDownloadJSON(w, http.StatusConflict, map[string]any{
			"ok":    false,
			"error": "that download is already being scanned in the background — see Background scans",
			"scan":  s.backgroundScanSnapshot(scan),
		})
		return
	}
	go s.runBackgroundScan(ctx, spec, scan)
	writeDownloadJSON(w, http.StatusAccepted, map[string]any{
		"ok": true, "background": true, "scan": s.backgroundScanSnapshot(scan),
	})
}

func cloneDownloadForm(base url.Values) url.Values {
	out := url.Values{}
	for k, v := range base {
		out[k] = append([]string(nil), v...)
	}
	return out
}

// queueCrawledPage invokes the same queue handler the Load button uses, so
// format validation, scope and duplicate skipping stay in one place.
func (s *Server) queueCrawledPage(source string, form url.Values) (queued, skipped int, err error) {
	req := httptest.NewRequest(http.MethodPost, "/downloads/"+source+"/queue", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	switch source {
	case "ao3":
		s.downloadsAO3Queue(rec, req)
	case "ffn":
		s.downloadsFFNQueue(rec, req)
	case "wattpad":
		s.downloadsWattpadQueue(rec, req)
	case "ficbook":
		s.downloadsFicbookQueue(rec, req)
	}
	var out struct {
		OK      bool   `json:"ok"`
		Queued  int    `json:"queued"`
		Skipped int    `json:"skipped"`
		Error   string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		return 0, 0, fmt.Errorf("queue page: %s", rec.Body.String())
	}
	if rec.Code < 200 || rec.Code >= 300 || !out.OK {
		return 0, 0, errors.New(out.Error)
	}
	return out.Queued, out.Skipped, nil
}

func crawlSleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (s *Server) runDownloadAll(ctx context.Context, spec downloadAllSpec, scan *backgroundScan) error {
	seen := map[string]bool{}
	urlCursor := spec.url
	pages, queued, skipped := 0, 0, 0
	s.updateBackgroundScan(scan, func(st *backgroundScan) { st.Phase = "scanning" })
	for urlCursor != "" && !seen[urlCursor] {
		seen[urlCursor] = true
		form := cloneDownloadForm(spec.form)
		if scan != nil && scan.BatchID != "" {
			form.Set("batch_id", scan.BatchID)
			form.Set("batch_url", spec.url)
		}
		var next string
		switch spec.source {
		case "ao3":
			var page *ao3.SearchPage
			for {
				p, err := s.ao3.FetchListing(ctx, urlCursor, spec.includeSeries)
				if err == nil {
					page = p
					break
				}
				var limited *ao3.RateLimitError
				if !errors.As(err, &limited) {
					return err
				}
				s.updateBackgroundScan(scan, func(st *backgroundScan) { st.Phase = "waiting" })
				// Recheck often so a timer change or reset takes effect promptly.
				wait := limited.RetryAfter
				if wait > time.Second {
					wait = time.Second
				}
				if wait < 200*time.Millisecond {
					wait = 200 * time.Millisecond
				}
				if err := crawlSleep(ctx, wait); err != nil {
					return err
				}
			}
			for _, work := range page.Works {
				form.Add("id", strconv.FormatInt(work.ID, 10))
				form.Add("url", work.URL)
				form.Add("title", work.Title)
				form.Add("chapters", work.Chapters)
			}
			next = page.NextURL
		case "ffn":
			var page *ffn.Listing
			err := ffnRetry(ctx, s.loaderDownloadRetryAttempts(), s.loaderDownloadRetryDelay, nil, func() error {
				var fetchErr error
				page, fetchErr = s.ffn.FetchListing(ctx, urlCursor)
				return fetchErr
			})
			if err != nil {
				return err
			}
			for _, work := range page.Works {
				form.Add("id", strconv.FormatInt(work.ID, 10))
				form.Add("url", work.URL)
				form.Add("title", work.Title)
				if work.ChapterCount > 0 {
					form.Add("chapters", strconv.Itoa(work.ChapterCount))
				}
			}
			next = page.NextURL
		case "wattpad":
			var page *wattpad.Listing
			err := ffnRetry(ctx, s.loaderDownloadRetryAttempts(), s.loaderDownloadRetryDelay, nil, func() error {
				var fetchErr error
				page, fetchErr = s.wattpad.FetchListing(ctx, urlCursor)
				return fetchErr
			})
			if err != nil {
				return err
			}
			for _, work := range page.Works {
				form.Add("id", work.ID)
				form.Add("title", work.Title)
				if work.PartCount > 0 {
					form.Add("chapters", strconv.Itoa(work.PartCount))
				}
			}
			next = page.NextURL
		case "ficbook":
			page, err := s.ficbook.FetchListing(ctx, urlCursor)
			if err != nil {
				return err
			}
			for _, work := range page.Works {
				form.Add("id", work.ID)
				form.Add("title", work.Title)
			}
			next = page.NextURL
		}
		pages++
		s.updateBackgroundScan(scan, func(st *backgroundScan) { st.Phase = "queueing" })
		q, sk, err := s.queueCrawledPage(spec.source, form)
		if err != nil {
			return fmt.Errorf("page %d: %w", pages, err)
		}
		queued += q
		skipped += sk
		s.updateBackgroundScan(scan, func(st *backgroundScan) {
			st.Phase = "scanning"
			st.Pages, st.Queued, st.Skipped = pages, queued, skipped
		})
		urlCursor = next
	}
	return nil
}
