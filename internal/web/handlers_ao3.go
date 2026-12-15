package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/ao3"
	"bookbooru/internal/book"
	"bookbooru/internal/models"
	"bookbooru/internal/shared/logx"
)

var ao3Formats = []string{"auto", "html", "epub", "pdf", "mobi", "azw3"}

func (s *Server) downloadsAO3AuthStart(w http.ResponseWriter, r *http.Request) {
	if s.ao3Auth == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "AO3 browser session is unavailable"})
		return
	}
	if err := s.ao3Auth.StartWindowLogin(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) downloadsAO3AuthStatus(w http.ResponseWriter, r *http.Request) {
	running, user, errMsg, connected, sessionUser := false, "", "", false, ""
	if s.ao3Auth != nil {
		running, user, errMsg = s.ao3Auth.BrowserWindowStatus()
		connected, sessionUser = s.ao3Auth.Status()
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{
		"ok": true, "running": running, "user": user, "error": errMsg,
		"connected": connected, "session_user": sessionUser,
	})
}

func (s *Server) downloadsAO3AuthClear(w http.ResponseWriter, r *http.Request) {
	if s.ao3Auth != nil {
		if err := s.ao3Auth.Clear(); err != nil {
			writeDownloadJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) downloadsAO3Search(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	page, err := s.ao3.FetchSearch(r.Context(), r.FormValue("url"))
	if err != nil {
		status := http.StatusBadRequest
		var limited *ao3.RateLimitError
		payload := map[string]any{"ok": false, "error": err.Error()}
		if errors.As(err, &limited) {
			status = http.StatusTooManyRequests
			payload["retry_after"] = int(limited.RetryAfter.Seconds())
		}
		writeDownloadJSON(w, status, payload)
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "page": page})
}

func (s *Server) hasAO3Download(id int64, format string) bool {
	cx := s.active()
	if cx == nil {
		return false
	}
	rows, err := cx.DB.Read.Query(`SELECT bm.extra FROM book_metadata bm
		JOIN files f ON f.id = bm.file_id WHERE f.is_missing = 0 AND bm.extra LIKE '%ao3_id%'`)
	if err != nil {
		return false
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var raw string
		if rows.Scan(&raw) != nil {
			continue
		}
		var extra map[string]any
		if json.Unmarshal([]byte(raw), &extra) != nil {
			continue
		}
		rid, _ := extra["ao3_id"].(float64)
		if int64(rid) != id {
			continue
		}
		if format == "" || format == "auto" {
			return true
		}
		if f, _ := extra["ao3_format"].(string); strings.EqualFold(f, format) {
			return true
		}
	}
	return false
}

func (s *Server) downloadsAO3Queue(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	cx := s.active()
	if cx == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	format := strings.ToLower(strings.TrimSpace(r.FormValue("format")))
	if format == "" {
		format = "auto"
	}
	validFormat := false
	for _, f := range ao3Formats {
		if f == format {
			validFormat = true
			break
		}
	}
	if !validFormat {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unsupported AO3 format"})
		return
	}
	ids := r.PostForm["id"]
	urls := r.PostForm["url"]
	titles := r.PostForm["title"]
	if len(ids) == 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "select at least one AO3 work"})
		return
	}
	var reqs []downloadRequest
	skipped := 0
	for i, rawID := range ids {
		id, err := strconv.ParseInt(strings.TrimSpace(rawID), 10, 64)
		if err != nil || id <= 0 {
			skipped++
			continue
		}
		workURL := ao3.BaseURL + "/works/" + strconv.FormatInt(id, 10)
		if i < len(urls) && strings.TrimSpace(urls[i]) != "" {
			workURL = strings.TrimSpace(urls[i])
		}
		title := ""
		if i < len(titles) {
			title = strings.TrimSpace(titles[i])
		}
		reqs = append(reqs, downloadRequest{
			Source: "ao3", Title: title, Format: format, AO3ID: id, AO3URL: workURL,
			Gallery: s.activeGallery(), GalleryDir: cx.GalleryPath,
		})
	}
	if len(reqs) == 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "no valid AO3 works selected"})
		return
	}
	s.ranobeQueueMu.Lock()
	if st := s.jobs.Get(); st != nil && st.Running && st.JobType != models.JobTypeDownload {
		s.ranobeQueueMu.Unlock()
		writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "another job is already running"})
		return
	}
	queued := 0
	for _, req := range reqs {
		dup := false
		for _, q := range s.ranobeQueue {
			if q.Source == "ao3" && q.AO3ID == req.AO3ID && (format == "auto" || strings.EqualFold(q.Format, format)) {
				dup = true
				break
			}
		}
		if dup || s.hasAO3Download(req.AO3ID, format) {
			skipped++
			continue
		}
		s.ranobeQueue = append(s.ranobeQueue, req)
		queued++
	}
	if queued > 0 && !s.jobs.IsRunning() {
		first := s.ranobeQueue[0]
		if err := s.launchDownloadLocked(first); err == nil {
			s.ranobeQueue = s.ranobeQueue[1:]
		}
	}
	s.ranobeQueueMu.Unlock()
	if queued == 0 {
		writeDownloadJSON(w, http.StatusConflict, map[string]any{
			"ok": false, "error": "already downloaded or already queued", "skipped": skipped,
		})
		return
	}
	writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true, "queued": queued, "skipped": skipped})
}

func ao3LanguageCode(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "english":
		return "en"
	case "russian", "русский":
		return "ru"
	case "spanish", "español":
		return "es"
	case "french", "français":
		return "fr"
	case "german", "deutsch":
		return "de"
	case "italian", "italiano":
		return "it"
	case "portuguese", "português":
		return "pt"
	case "chinese", "中文":
		return "zh"
	case "japanese", "日本語":
		return "ja"
	case "korean", "한국어":
		return "ko"
	case "ukrainian", "українська":
		return "uk"
	case "polish", "polski":
		return "pl"
	}
	if name == "" {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(name))
}

func ao3RatingValue(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "general audiences":
		return "general"
	case "teen and up audiences":
		return "teen"
	case "mature":
		return "mature"
	case "explicit":
		return "explicit"
	case "not rated":
		return ""
	}
	return strings.ToLower(strings.TrimSpace(raw))
}

func ao3WorkTags(w ao3.Work) []book.Tag {
	var tags []book.Tag
	seen := map[string]bool{}
	add := func(category string, names []string) {
		for _, name := range names {
			key := strings.ToLower(strings.TrimSpace(name))
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			tags = append(tags, book.Tag{Name: strings.TrimSpace(name), Category: category})
		}
	}
	add("fandom", w.Fandoms)
	add("warning", w.Warnings)
	add("ao3_category", w.Categories)
	add("relationship", w.Relationships)
	add("character", w.Characters)
	add("general", w.Tags)
	return tags
}

func ao3Year(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) >= 4 {
		for _, r := range raw[:4] {
			if r < '0' || r > '9' {
				return ""
			}
		}
		return raw[:4]
	}
	return ""
}

func ao3DownloadName(id int64, author, title string) string {
	return fmt.Sprintf("%s - %s - ao3_%d", safeDownloadName(author), safeDownloadName(title), id)
}

func (s *Server) runAO3Download(ctx context.Context, req downloadRequest) error {
	s.jobs.Update(0, 1, "Fetching AO3 work…")
	var wp *ao3.WorkPage
	var err error
	if err := s.ao3Retry(ctx, func() error {
		wp, err = s.ao3.FetchWork(ctx, req.AO3URL)
		return err
	}); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	format := req.Format
	if format == "" {
		format = "auto"
	}
	if format == "auto" {
		format = ""
		for _, candidate := range []string{"epub", "html", "pdf", "mobi", "azw3"} {
			if _, ok := wp.Links[candidate]; ok {
				format = candidate
				break
			}
		}
		if format == "" {
			return errors.New("AO3 offers no download format for this work")
		}
	} else if _, ok := wp.Links[format]; !ok {
		var available []string
		for _, f := range []string{"epub", "html", "pdf", "mobi", "azw3"} {
			if _, ok := wp.Links[f]; ok {
				available = append(available, strings.ToUpper(f))
			}
		}
		return fmt.Errorf("AO3 does not offer %s for this work (available: %s)", strings.ToUpper(format), firstNonEmpty(strings.Join(available, ", "), "none"))
	}
	if s.hasAO3Download(wp.ID, format) {
		summary := fmt.Sprintf("AO3 work %d is already in the library.", wp.ID)
		s.recordRanobeResult("completed", summary, "", req, 1, 1)
		s.jobs.Complete(summary)
		return nil
	}
	s.jobs.Update(0, 1, "Downloading AO3 "+strings.ToUpper(format)+"…")
	var body []byte
	if err := s.ao3Retry(ctx, func() error {
		body, err = s.ao3.Download(ctx, wp.Links[format])
		return err
	}); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	title := firstNonEmpty(wp.Title, req.Title, "Untitled AO3 work")
	author := firstNonEmpty(strings.Join(wp.Authors, ", "), "Unknown")
	ext := format
	base := ao3DownloadName(wp.ID, author, title)
	path, sidecarPath := uniqueDownloadTarget(req.GalleryDir, base+"."+ext)
	var seriesTitle, seriesIndex string
	if len(wp.Series) > 0 {
		seriesTitle = wp.Series[0].Title
		seriesIndex = wp.Series[0].Index
	}
	status := "in_progress"
	if wp.Complete {
		status = "complete"
	}
	meta := book.Metadata{
		WorkUID: randomUID(), EditionUID: randomUID(), IsOriginal: true,
		Title: title, Author: author,
		Series: seriesTitle, SeriesIndex: seriesIndex,
		Language: ao3LanguageCode(wp.Language), Summary: wp.Summary,
		Rating: ao3RatingValue(wp.Rating), Warnings: strings.Join(wp.Warnings, ", "),
		Category: strings.Join(wp.Categories, ", "), Status: status,
		Words: wp.Words, Chapters: wp.Chapters,
		Kudos: wp.Kudos, Hits: wp.Hits, Bookmarks: wp.Bookmarks, Comments: wp.Comments,
		Published: wp.Published, Updated: wp.Updated, Year: ao3Year(wp.Published),
		Source: wp.URL, Tags: ao3WorkTags(wp.Work),
		Extra: map[string]any{
			"ao3_id":       wp.ID,
			"ao3_format":   format,
			"ao3_url":      wp.URL,
			"ao3_language": wp.Language,
		},
	}
	sidecar, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	sidecar = append(sidecar, '\n')
	if err := writeFileAtomic(sidecarPath, sidecar); err != nil {
		return fmt.Errorf("write sidecar: %w", err)
	}
	if err := writeFileAtomic(path, body); err != nil {
		_ = os.Remove(sidecarPath)
		return fmt.Errorf("write AO3 download: %w", err)
	}
	summary := fmt.Sprintf("Saved AO3 %s into %s; the library watcher will ingest it.", strings.ToUpper(format), req.Gallery)
	s.recordRanobeResult("completed", summary, "", req, 1, 1)
	s.jobs.Complete(summary)
	logx.Infof("AO3 downloaded work %d (%s): %s", wp.ID, format, filepath.Base(path))
	return nil
}

// ao3Retry waits through AO3's rate-limit window for a queued download; the
// job message keeps a countdown so the user can cancel if the wait is long.
func (s *Server) ao3Retry(ctx context.Context, fn func() error) error {
	for {
		err := fn()
		if err == nil {
			return nil
		}
		var limited *ao3.RateLimitError
		if !errors.As(err, &limited) || limited.RetryAfter <= 0 {
			return err
		}
		deadline := time.Now().Add(limited.RetryAfter)
		for {
			left := time.Until(deadline)
			if left <= 0 {
				break
			}
			s.jobs.Update(0, 1, fmt.Sprintf("AO3 rate-limited; waiting %ds…", int(left.Seconds())+1))
			step := time.Second
			if left < step {
				step = left
			}
			t := time.NewTimer(step)
			select {
			case <-ctx.Done():
				t.Stop()
				return ctx.Err()
			case <-t.C:
			}
		}
	}
}
