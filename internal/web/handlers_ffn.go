package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/book"
	"bookbooru/internal/ffn"
	"bookbooru/internal/i18n"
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
		baseData:     s.base(r, "downloads", i18n.T("Download FFN - %s", s.booruName())),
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
	scope, err := parseDownloadScopeForm(r)
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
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
			BatchID: batchID, BatchURL: batchURL,
			Title: title, Format: format, Gallery: s.activeGallery(), GalleryDir: cx.GalleryPath,
			ChapterStart: scope.Start, ChapterEnd: scope.End, SplitEvery: scope.SplitEvery,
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
		if dup || (!scope.active() && ffnShouldSkip(s.findFFNExisting(req.FFNID, format, false), req.FFNChapters)) {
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

type ffnExisting struct {
	Path       string
	Chapters   string
	Format     string
	WorkUID    string
	EditionUID string
}

func ffnShouldSkip(existing []ffnExisting, newChapters string) bool {
	if len(existing) == 0 {
		return false
	}
	newCount := ao3ChapterCount(newChapters)
	if newCount <= 0 {
		return true
	}
	for _, e := range existing {
		if n := ao3ChapterCount(e.Chapters); n > 0 && n >= newCount {
			return true
		}
	}
	return false
}

// findFFNExisting returns FFN copies already in the active library, matching
// the AO3 existing-work lookup.
func (s *Server) findFFNExisting(id int64, format string, includeMissing bool) []ffnExisting {
	cx := s.active()
	if cx == nil {
		return nil
	}
	where := `bm.extra LIKE '%ffn_id%'`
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
	var out []ffnExisting
	for rows.Next() {
		var path, chapters, extraRaw, workUID, editionUID string
		if rows.Scan(&path, &chapters, &extraRaw, &workUID, &editionUID) != nil {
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
		out = append(out, ffnExisting{
			Path: path, Chapters: chapters, Format: existingFormat,
			WorkUID: workUID, EditionUID: editionUID,
		})
	}
	return out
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
	s.clearRetryWait("ffn")
	var story *ffn.Story
	storyAttempt := 0
	err := ffnRetry(ctx, s.loaderDownloadRetryAttempts(), s.loaderDownloadRetryDelay, func(nextAttempt int, wait time.Duration) {
		s.setRetryWait("ffn", wait, "FFN retry wait")
		s.jobs.Update(0, 1, fmt.Sprintf("FFN story fetch failed; retrying in %ds (attempt %d/%d)…",
			ffnRetrySeconds(wait), nextAttempt, s.loaderDownloadRetryAttempts()))
	}, func() error {
		storyAttempt++
		var err error
		story, err = s.ffn.FetchStory(ctx, req.FFNURL)
		if err != nil {
			logx.Warnf("FFN story fetch failed (attempt %d/%d): %v", storyAttempt, s.loaderDownloadRetryAttempts(), err)
		}
		return err
	})
	s.clearRetryWait("ffn")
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
	scope := req.scope()
	runs, err := scope.runs(total)
	if err != nil {
		return err
	}
	selected := make(map[int]bool)
	selectedTotal := 0
	for _, run := range runs {
		for i := run.Start; i <= run.End; i++ {
			selected[i] = true
			selectedTotal++
		}
	}
	existing := s.findFFNExisting(story.ID, format, req.Force)
	if !req.Force && !scope.active() && ffnShouldSkip(existing, strconv.Itoa(total)) {
		summary := fmt.Sprintf("FFN story %d is already up to date (%d chapters).", story.ID, total)
		s.recordRanobeResult("completed", summary, "", req, total, total)
		s.jobs.Complete(summary)
		return nil
	}
	author := story.Author
	if author == "" {
		author = "Unknown"
	}
	workUID, editionUID := randomUID(), randomUID()
	updating := len(existing) > 0 && !scope.active()
	var path string
	if updating {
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
		path, _ = uniqueDownloadTarget(downloadDestinationDir(req), ffnDownloadName(story.ID, author, story.Title)+"."+format)
	}
	checkpointDir := ffnCheckpointDir(s.dataPath(), story.ID)
	ebook := ranobelib.Ebook{
		Title: story.Title, Author: story.Author, Language: ao3LanguageCode(story.Language),
		Description: story.Summary, SourceURL: story.URL, SourceID: strconv.FormatInt(story.ID, 10),
		CoverURL: story.CoverURL,
	}
	processed := 0
	for i, chapter := range story.Chapters {
		if !selected[i+1] {
			continue
		}
		number := chapter.Number
		if number <= 0 {
			number = i + 1
		}
		title := chapter.Title
		if title == "" {
			title = fmt.Sprintf("Chapter %d", number)
		}
		html, checkpointErr := readChapterCheckpoint(checkpointDir, number)
		if checkpointErr == nil && html != "" {
			ebook.Chapters = append(ebook.Chapters, ranobelib.EbookChapter{Title: title, HTML: html})
			processed++
			continue
		}
		if !isChapterCheckpointMissing(checkpointErr) {
			return fmt.Errorf("read FFN chapter checkpoint %d: %w", number, checkpointErr)
		}
		s.jobs.Update(processed, selectedTotal, fmt.Sprintf("Downloading FFN chapter %d/%d…", i+1, total))
		chapterAttempt := 0
		err = ffnRetry(ctx, s.loaderDownloadRetryAttempts(), s.loaderDownloadRetryDelay, func(nextAttempt int, wait time.Duration) {
			s.setRetryWait("ffn", wait, "FFN retry wait")
			s.jobs.Update(processed, selectedTotal, fmt.Sprintf("FFN chapter %d/%d failed; retrying in %ds (attempt %d/%d)…",
				i+1, total, ffnRetrySeconds(wait), nextAttempt, s.loaderDownloadRetryAttempts()))
		}, func() error {
			chapterAttempt++
			var fetchErr error
			html, fetchErr = s.ffn.FetchChapter(ctx, chapter.URL)
			if fetchErr != nil {
				logx.Warnf("FFN chapter %d/%d failed (attempt %d/%d): %v", i+1, total, chapterAttempt, s.loaderDownloadRetryAttempts(), fetchErr)
			}
			return fetchErr
		})
		s.clearRetryWait("ffn")
		if err != nil {
			return fmt.Errorf("FFN paused at chapter %d/%d; progress is saved and Retry resumes at chapter %d: %w", i+1, total, i+1, err)
		}
		if err := writeChapterCheckpoint(checkpointDir, number, html); err != nil {
			return fmt.Errorf("save FFN chapter %d checkpoint: %w", number, err)
		}
		ebook.Chapters = append(ebook.Chapters, ranobelib.EbookChapter{Title: title, HTML: html})
		processed++
		s.jobs.Update(processed, selectedTotal, fmt.Sprintf("Downloaded FFN chapter %d/%d…", i+1, total))
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	partRuns := runs
	if !scope.active() {
		partRuns = []chapterRun{{Start: 1, End: total}}
	}
	offset := 0
	for _, run := range partRuns {
		runEbook := ebook
		count := run.End - run.Start + 1
		runEbook.Chapters = ebook.Chapters[offset : offset+count]
		offset += count
		runTitle := story.Title
		if scope.active() {
			runTitle = scope.partTitle(story.Title, run)
			runEbook.Title = runTitle
		}
		var output []byte
		if format == "epub" {
			var epub bytes.Buffer
			s.jobs.Update(total, total, "Building FFN EPUB…")
			if err := ranobelib.BuildEPUB(ctx, s.ffn, runEbook, &epub); err != nil {
				return fmt.Errorf("build FFN EPUB: %w", err)
			}
			output = epub.Bytes()
		} else {
			output = buildFFNHTML(story, runEbook)
		}
		partUID, editionUID := workUID, editionUID
		if scope.active() {
			partUID, editionUID = randomUID(), randomUID()
		}
		meta := book.Metadata{
			WorkUID: partUID, EditionUID: editionUID, IsOriginal: true,
			Title: runTitle, Author: author, Type: book.TypeFanfiction, Language: ao3LanguageCode(story.Language),
			Summary: story.Summary, Rating: strings.ToLower(strings.TrimSpace(story.Rating)),
			Status: story.Status, Words: story.Words, Chapters: strconv.Itoa(count),
			Comments: story.Reviews, Kudos: story.Favs, Bookmarks: story.Follows,
			Published: story.Published, Updated: story.Updated, Year: ffnYear(story.Published),
			Source: story.URL, Tags: ffnWorkTags(story),
			Extra: map[string]any{
				"ffn_id": story.ID, "ffn_format": format, "ffn_url": story.URL,
				"downloaded_at": time.Now().UTC().Format(time.RFC3339Nano),
			},
		}
		setDownloadBatchMeta(meta.Extra, req)
		scope.applySplitSeries(&meta, story.Title)
		partPath := path
		if scope.active() {
			base := ffnDownloadName(story.ID, author, story.Title) + " - " + run.rangeSuffix()
			partPath, _ = uniqueDownloadTarget(downloadDestinationDir(req), base+"."+format)
		}
		if err := s.commitDownloadedBook(req, partPath, output, meta); err != nil {
			return fmt.Errorf("save FFN download: %w", err)
		}
	}
	if err := os.RemoveAll(checkpointDir); err != nil {
		logx.Warnf("FFN checkpoint cleanup %d: %v", story.ID, err)
	}
	verb := "Saved"
	if updating {
		verb = "Updated"
	}
	summary := fmt.Sprintf("%s FFN story %s into %s.", verb, firstNonEmpty(story.Title, strconv.FormatInt(story.ID, 10)), req.Gallery)
	s.recordRanobeResult("completed", summary, "", req, selectedTotal, selectedTotal)
	s.jobs.Complete(summary)
	logx.Infof("FFN downloaded story %d (%d file(s))", story.ID, len(partRuns))
	return nil
}
