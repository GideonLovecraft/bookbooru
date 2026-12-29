package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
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
	if err := s.ao3Auth.StartWindowLogin(strings.EqualFold(r.FormValue("mode"), "login")); err != nil {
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
	rawURL := strings.TrimSpace(r.FormValue("url"))
	includeSeries := strings.TrimSpace(r.FormValue("include_series")) == "1"
	page, err := s.ao3.FetchListing(r.Context(), rawURL, includeSeries)
	if err != nil {
		s.writeAO3Error(w, err)
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "page": page})
}

func (s *Server) writeAO3Error(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	payload := map[string]any{"ok": false, "error": err.Error()}
	var limited *ao3.RateLimitError
	if errors.As(err, &limited) {
		status = http.StatusTooManyRequests
		payload["retry_after"] = int(limited.RetryAfter.Seconds())
	}
	writeDownloadJSON(w, status, payload)
}

type ao3Existing struct {
	Path       string
	Chapters   string
	Format     string
	WorkUID    string
	EditionUID string
}

func ao3ChapterCount(raw string) int {
	raw = strings.TrimSpace(raw)
	if i := strings.IndexByte(raw, '/'); i >= 0 {
		raw = raw[:i]
	}
	raw = strings.ReplaceAll(raw, ",", "")
	n, _ := strconv.Atoi(strings.TrimSpace(raw))
	return n
}

// findAO3Existing returns library files for the same AO3 work. format "auto"
// considers every format; an explicit format only that format.
func (s *Server) findAO3Existing(id int64, format string) []ao3Existing {
	return s.findAO3ExistingMode(id, format, false)
}

func (s *Server) findAO3ExistingMode(id int64, format string, includeMissing bool) []ao3Existing {
	cx := s.active()
	if cx == nil {
		return nil
	}
	where := `bm.extra LIKE '%ao3_id%'`
	if !includeMissing {
		where += ` AND f.is_missing = 0`
	}
	rows, err := cx.DB.Read.Query(`SELECT f.canonical_path, bm.chapters, bm.extra,
		COALESCE(w.uid, ''), COALESCE(e.uid, '')
		FROM book_metadata bm
		JOIN files f ON f.id = bm.file_id
		LEFT JOIN work_files wf ON wf.file_id = f.id
		LEFT JOIN works w ON w.id = wf.work_id
		LEFT JOIN editions e ON e.id = wf.edition_id
		WHERE ` + where + ` ORDER BY f.is_missing, f.id`)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	var out []ao3Existing
	for rows.Next() {
		var path, existingChapters, extraRaw, workUID, editionUID string
		if rows.Scan(&path, &existingChapters, &extraRaw, &workUID, &editionUID) != nil {
			continue
		}
		var extra map[string]any
		if json.Unmarshal([]byte(extraRaw), &extra) != nil {
			continue
		}
		rid, _ := extra["ao3_id"].(float64)
		if int64(rid) != id {
			continue
		}
		existingFormat, _ := extra["ao3_format"].(string)
		if format != "" && format != "auto" && !strings.EqualFold(existingFormat, format) {
			continue
		}
		out = append(out, ao3Existing{
			Path: path, Chapters: existingChapters, Format: existingFormat,
			WorkUID: workUID, EditionUID: editionUID,
		})
	}
	return out
}

// ao3ShouldSkip is true while an existing copy has at least as many chapters
// as the source now shows. More chapters means an update should be downloaded.
func ao3ShouldSkip(existing []ao3Existing, newChapters string) bool {
	if len(existing) == 0 {
		return false
	}
	newCount := ao3ChapterCount(newChapters)
	if newCount <= 0 {
		return true
	}
	for _, e := range existing {
		oldCount := ao3ChapterCount(e.Chapters)
		if oldCount > 0 && oldCount >= newCount {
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
	scope, err := parseDownloadScopeForm(r)
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	ids := r.PostForm["id"]
	urls := r.PostForm["url"]
	titles := r.PostForm["title"]
	chapters := r.PostForm["chapters"]
	if len(ids) == 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "select at least one AO3 work"})
		return
	}
	var reqs []downloadRequest
	skipped := 0
	batchID, batchURL := batchFromForm(r)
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
		chapterCount := ""
		if i < len(chapters) {
			chapterCount = strings.TrimSpace(chapters[i])
		}
		reqs = append(reqs, downloadRequest{
			Source: "ao3", Title: title, Format: format, AO3ID: id, AO3URL: workURL,
			BatchID: batchID, BatchURL: batchURL,
			AO3Chapters:  chapterCount,
			ChapterStart: scope.Start, ChapterEnd: scope.End, SplitEvery: scope.SplitEvery,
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
			if ao3QueueMatches(q, req.AO3ID, format) {
				dup = true
				break
			}
		}
		if !dup && s.ranobeCurrent != nil && ao3QueueMatches(*s.ranobeCurrent, req.AO3ID, format) {
			dup = true
		}
		if dup || (!scope.active() && ao3ShouldSkip(s.findAO3Existing(req.AO3ID, format), req.AO3Chapters)) {
			skipped++
			continue
		}
		s.queueSeq++
		req.ID = s.queueSeq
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
	writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true, "queued": queued, "skipped": skipped})
}

func ao3QueueMatches(req downloadRequest, id int64, format string) bool {
	return req.Source == "ao3" && req.AO3ID == id &&
		(format == "auto" || strings.EqualFold(req.Format, format))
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
	if err := s.ao3RetryWithTimers(ctx, func() error {
		wp, err = s.ao3.FetchWork(ctx, req.AO3URL)
		return err
	}, func(message string) {
		if message == "" {
			message = "Fetching AO3 work…"
		}
		s.jobs.Update(0, 1, message)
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
			return ao3NoDownloadMenuError(wp)
		}
	} else if _, ok := wp.Links[format]; !ok {
		if len(wp.Links) == 0 {
			return ao3NoDownloadMenuError(wp)
		}
		var available []string
		for _, f := range []string{"epub", "html", "pdf", "mobi", "azw3"} {
			if _, ok := wp.Links[f]; ok {
				available = append(available, strings.ToUpper(f))
			}
		}
		return fmt.Errorf("AO3 does not offer %s for this work (available: %s)", strings.ToUpper(format), firstNonEmpty(strings.Join(available, ", "), "none"))
	}
	if req.scope().active() {
		return s.runAO3ScopedDownload(ctx, req, wp, format)
	}
	existing := s.findAO3Existing(wp.ID, format)
	if req.Force {
		existing = s.findAO3ExistingMode(wp.ID, format, true)
	}
	if !req.Force && ao3ShouldSkip(existing, wp.Chapters) {
		summary := fmt.Sprintf("AO3 work %d is already up to date (%s chapters).", wp.ID, firstNonEmpty(wp.Chapters, "same"))
		s.recordRanobeResult("completed", summary, "", req, 1, 1)
		s.jobs.Complete(summary)
		return nil
	}
	updating := len(existing) > 0
	downloadMessage := "Downloading AO3 " + strings.ToUpper(format) + "…"
	s.jobs.Update(0, 1, downloadMessage)
	var body []byte
	if err := s.ao3RetryWithTimers(ctx, func() error {
		body, err = s.ao3.Download(ctx, wp.Links[format])
		return err
	}, func(message string) {
		if message == "" {
			message = downloadMessage
		}
		s.jobs.Update(0, 1, message)
	}); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	title := firstNonEmpty(wp.Title, req.Title, "Untitled AO3 work")
	req.Title = title
	author := firstNonEmpty(strings.Join(wp.Authors, ", "), "Unknown")
	ext := format
	base := ao3DownloadName(wp.ID, author, title)
	workUID, editionUID := randomUID(), randomUID()
	var path string
	if updating && existing[0].Path != "" {
		path = existing[0].Path
		if old, ok := book.ReadSidecar(path); ok {
			if old.WorkUID != "" {
				workUID = old.WorkUID
			}
			if old.EditionUID != "" {
				editionUID = old.EditionUID
			}
		}
		if existing[0].WorkUID != "" {
			workUID = existing[0].WorkUID
		}
		if existing[0].EditionUID != "" {
			editionUID = existing[0].EditionUID
		}
	} else {
		updating = false
		path, _ = uniqueDownloadTarget(downloadDestinationDir(req), base+"."+ext)
	}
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
		WorkUID: workUID, EditionUID: editionUID, IsOriginal: true,
		Title: title, Author: author, Type: book.TypeFanfiction,
		Series: seriesTitle, SeriesIndex: seriesIndex,
		Language: ao3LanguageCode(wp.Language), Summary: wp.Summary,
		Rating: ao3RatingValue(wp.Rating), Warnings: strings.Join(wp.Warnings, ", "),
		Category: strings.Join(wp.Categories, ", "), Status: status,
		Words: wp.Words, Chapters: wp.Chapters,
		Kudos: wp.Kudos, Hits: wp.Hits, Bookmarks: wp.Bookmarks, Comments: wp.Comments,
		Published: wp.Published, Updated: wp.Updated, Year: ao3Year(wp.Published),
		Source: wp.URL, Tags: ao3WorkTags(wp.Work),
		Extra: map[string]any{
			"ao3_id":        wp.ID,
			"ao3_format":    format,
			"ao3_url":       wp.URL,
			"ao3_language":  wp.Language,
			"downloaded_at": time.Now().UTC().Format(time.RFC3339Nano),
		},
	}
	meta.Extra["ao3_tags"] = ao3SidecarTagNames(meta)
	setDownloadBatchMeta(meta.Extra, req)
	if err := s.commitDownloadedBook(req, path, body, meta); err != nil {
		return fmt.Errorf("save AO3 download: %w", err)
	}
	verb := "Saved"
	if updating {
		verb = "Updated"
	}
	summary := fmt.Sprintf("%s AO3 %s into %s.", verb, strings.ToUpper(format), req.Gallery)
	s.recordRanobeResult("completed", summary, "", req, 1, 1)
	s.jobs.Complete(summary)
	logx.Infof("AO3 downloaded work %d (%s): %s", wp.ID, format, filepath.Base(path))
	return nil
}

func ao3NoDownloadMenuError(wp *ao3.WorkPage) error {
	label := strings.TrimSpace(wp.Title)
	if label == "" {
		label = fmt.Sprintf("work %d", wp.ID)
	}
	return fmt.Errorf("AO3 work %d (%s) has no Download menu; it may be hidden, in an unrevealed collection, or have downloads disabled", wp.ID, label)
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
			processed, total := 0, 0
			if st := s.jobs.Get(); st != nil {
				processed, total = st.Processed, st.Total
			}
			msg := "AO3 returned HTTP 429; waiting %ds…"
			if limited.Cached {
				msg = "AO3 rate limit still active; waiting %ds…"
			}
			s.jobs.Update(processed, total, fmt.Sprintf(msg, int(left.Seconds())+1))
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
