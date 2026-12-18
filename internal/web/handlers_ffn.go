package web

import (
	"bytes"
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

	"bookbooru/internal/book"
	"bookbooru/internal/ffn"
	"bookbooru/internal/models"
	"bookbooru/internal/ranobelib"
	"bookbooru/internal/shared/logx"
)

type ffnPageData struct {
	baseData
	FFNConnected bool
	FFNUser      string
}

var ffnFormats = []string{"epub", "html"}

func ffnValidFormat(format string) bool {
	for _, f := range ffnFormats {
		if f == format {
			return true
		}
	}
	return false
}

func (s *Server) downloadsFFNPage(w http.ResponseWriter, r *http.Request) {
	connected, user := false, ""
	if s.ffnAuth != nil {
		connected = s.ffnAuth.BrowserVerified()
		if connected {
			_, user = s.ffnAuth.Status()
		}
	}
	s.renderTemplate(w, "ffn.html", ffnPageData{
		baseData:     s.base(r, "downloads", "Download FFN - "+s.booruName()),
		FFNConnected: connected,
		FFNUser:      user,
	})
}

func (s *Server) downloadsFFNAuthStart(w http.ResponseWriter, r *http.Request) {
	if s.ffnAuth == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "FFN browser session is unavailable"})
		return
	}
	if err := s.ffnAuth.StartWindowLogin(false); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) downloadsFFNAuthStatus(w http.ResponseWriter, r *http.Request) {
	running, user, errMsg, connected, sessionUser := false, "", "", false, ""
	if s.ffnAuth != nil {
		running, user, errMsg = s.ffnAuth.BrowserWindowStatus()
		connected = s.ffnAuth.BrowserVerified()
		_, sessionUser = s.ffnAuth.Status()
		if running && !connected && s.ffnAuth.BrowserBackgroundClosed() {
			running = false
			if errMsg == "" {
				errMsg = "FFN background browser closed — click Connect FFN browser to reopen it"
			}
		}
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{
		"ok": true, "running": running, "user": user, "error": errMsg,
		"connected": connected, "session_user": sessionUser,
	})
}

func (s *Server) downloadsFFNAuthClear(w http.ResponseWriter, r *http.Request) {
	if s.ffnAuth != nil {
		if err := s.ffnAuth.Clear(); err != nil {
			writeDownloadJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) writeFFNError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	var fetchErr *ffn.FetchError
	if errors.As(err, &fetchErr) {
		if fetchErr.Challenge {
			status = http.StatusForbidden
		} else if fetchErr.Status >= 400 {
			status = fetchErr.Status
		}
	}
	writeDownloadJSON(w, status, map[string]any{"ok": false, "error": err.Error()})
}

func (s *Server) downloadsFFNSearch(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	rawURL := strings.TrimSpace(r.FormValue("url"))
	if rawURL == "" {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "paste an FFN search or story URL"})
		return
	}
	if ffn.StoryIDFromURL(rawURL) > 0 && strings.Contains(rawURL, "/s/") {
		story, err := s.ffn.FetchStory(r.Context(), rawURL)
		if err != nil {
			s.writeFFNError(w, err)
			return
		}
		writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "page": &ffn.Listing{
			URL: rawURL, Total: 1, Page: 1, Works: []ffn.Story{*story},
		}})
		return
	}
	page, err := s.ffn.FetchListing(r.Context(), rawURL)
	if err != nil {
		s.writeFFNError(w, err)
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "page": page})
}

func (s *Server) downloadsFFNQueue(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	cx := s.active()
	if cx == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	ids, urls, titles, chapters := r.Form["id"], r.Form["url"], r.Form["title"], r.Form["chapters"]
	format := strings.ToLower(strings.TrimSpace(r.FormValue("format")))
	if format == "" {
		format = "epub"
	}
	if !ffnValidFormat(format) {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unsupported FFN format"})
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
		url := ""
		if i < len(urls) {
			url = strings.TrimSpace(urls[i])
		}
		if url == "" {
			url = strings.TrimRight(ffn.BaseURL, "/") + "/s/" + rawID + "/1/"
		}
		title := ""
		if i < len(titles) {
			title = strings.TrimSpace(titles[i])
		}
		chapterText := ""
		if i < len(chapters) {
			chapterText = strings.TrimSpace(chapters[i])
		}
		req := downloadRequest{
			Source: "ffn", FFNID: id, FFNURL: url, FFNChapters: chapterText,
			Title: title, Format: format, Gallery: s.activeGallery(), GalleryDir: cx.GalleryPath,
		}
		reqs = append(reqs, req)
	}
	if len(reqs) == 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "select at least one FFN story"})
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
			if ffnQueueMatches(q, req.FFNID, format) {
				dup = true
				break
			}
		}
		if !dup && s.ranobeCurrent != nil && ffnQueueMatches(*s.ranobeCurrent, req.FFNID, format) {
			dup = true
		}
		if dup || ffnShouldSkip(s.findFFNExisting(req.FFNID, format), req.FFNChapters) {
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

func ffnQueueMatches(req downloadRequest, id int64, format string) bool {
	if req.Source != "ffn" || req.FFNID != id {
		return false
	}
	reqFormat := strings.ToLower(strings.TrimSpace(req.Format))
	if reqFormat == "" {
		reqFormat = "epub"
	}
	return reqFormat == format
}

func ffnShouldSkip(existingChapters int, newChapters string) bool {
	newCount := ao3ChapterCount(newChapters)
	return existingChapters > 0 && (newCount <= 0 || existingChapters >= newCount)
}

// findFFNExisting returns the highest chapter count of a non-missing FFN copy
// already in the active library. It is the FFN equivalent of findAO3Existing.
func (s *Server) findFFNExisting(id int64, format string) int {
	cx := s.active()
	if cx == nil {
		return 0
	}
	rows, err := cx.DB.Read.Query(`SELECT bm.chapters, bm.extra
		FROM book_metadata bm
		JOIN files f ON f.id = bm.file_id
		WHERE bm.extra LIKE '%ffn_id%' AND f.is_missing = 0`)
	if err != nil {
		return 0
	}
	defer func() { _ = rows.Close() }()
	best := 0
	for rows.Next() {
		var chapters, extraRaw string
		if rows.Scan(&chapters, &extraRaw) != nil {
			continue
		}
		var extra map[string]any
		if json.Unmarshal([]byte(extraRaw), &extra) != nil {
			continue
		}
		rid, _ := extra["ffn_id"].(float64)
		if int64(rid) != id {
			continue
		}
		existingFormat, _ := extra["ffn_format"].(string)
		if existingFormat == "" {
			existingFormat = "epub"
		}
		if !strings.EqualFold(existingFormat, format) {
			continue
		}
		if n := ao3ChapterCount(chapters); n > best {
			best = n
		}
	}
	return best
}

func ffnWorkTags(w *ffn.Story) []book.Tag {
	var tags []book.Tag
	seen := map[string]bool{}
	add := func(category string, names []string) {
		for _, name := range names {
			name = strings.TrimSpace(name)
			key := strings.ToLower(name)
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			tags = append(tags, book.Tag{Name: name, Category: category})
		}
	}
	add("fandom", w.Fandoms)
	add("genre", w.Genres)
	add("character", w.Characters)
	add("relationship", w.Relationships)
	return tags
}

func ffnYear(raw string) string {
	parts := strings.Split(strings.TrimSpace(raw), "-")
	if len(parts) != 3 {
		return ""
	}
	year := strings.TrimSpace(parts[2])
	if len(year) == 2 {
		year = "20" + year
	}
	if len(year) == 4 {
		for _, r := range year {
			if r < '0' || r > '9' {
				return ""
			}
		}
		return year
	}
	return ""
}

func ffnDownloadName(id int64, author, title string) string {
	return fmt.Sprintf("%s - %s - ffn_%d", safeDownloadName(author), safeDownloadName(title), id)
}

// runFFNDownload turns an FFN story into an EPUB with the metadata and tag
// list in its sidecar. FFN has no official export link, so chapters are fetched
// and assembled here.
func (s *Server) runFFNDownload(ctx context.Context, req downloadRequest) error {
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		format = "epub"
	}
	if !ffnValidFormat(format) {
		return fmt.Errorf("unsupported FFN format %q", format)
	}
	s.jobs.Update(0, 1, "Fetching FFN story…")
	story, err := s.ffn.FetchStory(ctx, req.FFNURL)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if len(story.Chapters) == 0 {
		return fmt.Errorf("FFN story %d has no chapters", story.ID)
	}
	total := len(story.Chapters)
	checkpointDir := ffnCheckpointDir(s.dataPath(), story.ID)
	ebook := ranobelib.Ebook{
		Title: story.Title, Author: story.Author, Language: ao3LanguageCode(story.Language),
		Description: story.Summary, SourceURL: story.URL, SourceID: strconv.FormatInt(story.ID, 10),
		CoverURL: story.CoverURL,
	}
	for i, chapter := range story.Chapters {
		number := chapter.Number
		if number <= 0 {
			number = i + 1
		}
		title := chapter.Title
		if title == "" {
			title = fmt.Sprintf("Chapter %d", number)
		}
		html, checkpointErr := readFFNChapterCheckpoint(checkpointDir, number)
		if checkpointErr == nil && html != "" {
			ebook.Chapters = append(ebook.Chapters, ranobelib.EbookChapter{Title: title, HTML: html})
			continue
		}
		if !isFFNCheckpointMissing(checkpointErr) {
			return fmt.Errorf("read FFN chapter checkpoint %d: %w", number, checkpointErr)
		}
		s.jobs.Update(i, total, fmt.Sprintf("Downloading FFN chapter %d/%d…", i+1, total))
		html, err = s.ffn.FetchChapter(ctx, chapter.URL)
		if err != nil {
			return fmt.Errorf("FFN paused at chapter %d/%d; progress is saved and Retry resumes at chapter %d: %w", i+1, total, i+1, err)
		}
		if err := writeFFNChapterCheckpoint(checkpointDir, number, html); err != nil {
			return fmt.Errorf("save FFN chapter %d checkpoint: %w", number, err)
		}
		ebook.Chapters = append(ebook.Chapters, ranobelib.EbookChapter{Title: title, HTML: html})
		s.jobs.Update(i+1, total, fmt.Sprintf("Downloaded FFN chapter %d/%d…", i+1, total))
		if i < total-1 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(450 * time.Millisecond):
			}
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var output []byte
	if format == "epub" {
		var epub bytes.Buffer
		s.jobs.Update(total, total, "Building FFN EPUB…")
		if err := ranobelib.BuildEPUB(ctx, s.ffn, ebook, &epub); err != nil {
			return fmt.Errorf("build FFN EPUB: %w", err)
		}
		output = epub.Bytes()
	} else {
		output = buildFFNHTML(ebook)
	}
	author := story.Author
	if author == "" {
		author = "Unknown"
	}
	meta := book.Metadata{
		WorkUID: randomUID(), EditionUID: randomUID(), IsOriginal: true,
		Title: story.Title, Author: author, Language: ao3LanguageCode(story.Language),
		Summary: story.Summary, Rating: strings.ToLower(strings.TrimSpace(story.Rating)),
		Status: story.Status, Words: story.Words, Chapters: strconv.Itoa(len(story.Chapters)),
		Comments: story.Reviews, Kudos: story.Favs, Bookmarks: story.Follows,
		Published: story.Published, Updated: story.Updated, Year: ffnYear(story.Published),
		Source: story.URL, Tags: ffnWorkTags(story),
		Extra: map[string]any{
			"ffn_id":        story.ID,
			"ffn_format":    format,
			"ffn_url":       story.URL,
			"downloaded_at": time.Now().UTC().Format(time.RFC3339Nano),
		},
	}
	sidecar, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	sidecar = append(sidecar, '\n')
	path, sidecarPath := uniqueDownloadTarget(req.GalleryDir, ffnDownloadName(story.ID, author, story.Title)+"."+format)
	if err := writeFileAtomic(sidecarPath, sidecar); err != nil {
		return fmt.Errorf("write FFN sidecar: %w", err)
	}
	if err := writeFileAtomic(path, output); err != nil {
		_ = os.Remove(sidecarPath)
		return fmt.Errorf("write FFN EPUB: %w", err)
	}
	if err := os.RemoveAll(checkpointDir); err != nil {
		logx.Warnf("FFN checkpoint cleanup %d: %v", story.ID, err)
	}
	summary := fmt.Sprintf("Saved FFN story %s into %s; the library watcher will ingest it.", firstNonEmpty(story.Title, strconv.FormatInt(story.ID, 10)), req.Gallery)
	s.recordRanobeResult("completed", summary, "", req, total, total)
	s.jobs.Complete(summary)
	logx.Infof("FFN downloaded story %d: %s", story.ID, filepath.Base(path))
	return nil
}
