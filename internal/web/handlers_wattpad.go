package web

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/book"
	"bookbooru/internal/i18n"
	"bookbooru/internal/models"
	"bookbooru/internal/ranobelib"
	"bookbooru/internal/shared/logx"
	"bookbooru/internal/wattpad"
)

type wattpadPageData struct {
	baseData
}

func (s *Server) downloadsWattpadPage(w http.ResponseWriter, r *http.Request) {
	s.renderTemplate(w, "wattpad.html", wattpadPageData{
		baseData: s.base(r, "downloads", i18n.T("Download Wattpad - %s", s.booruName())),
	})
}

func (s *Server) downloadsWattpadSearch(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	raw := strings.TrimSpace(r.FormValue("url"))
	page, err := s.wattpad.FetchListing(r.Context(), raw)
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "page": page})
}

func (s *Server) downloadsWattpadQueue(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	cx := s.active()
	if cx == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	format := wattpadNormalizeFormat(r.FormValue("format"))
	if !wattpadValidFormat(format) {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unsupported Wattpad format"})
		return
	}
	scope, err := parseDownloadScopeForm(r)
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	ids, titles, chapters := r.Form["id"], r.Form["title"], r.Form["chapters"]
	var reqs []downloadRequest
	skipped := 0
	batchID, batchURL := batchFromForm(r)
	for i, rawID := range ids {
		id := strings.TrimSpace(rawID)
		if id == "" {
			skipped++
			continue
		}
		title := ""
		if i < len(titles) {
			title = strings.TrimSpace(titles[i])
		}
		chapterText := ""
		if i < len(chapters) {
			chapterText = strings.TrimSpace(chapters[i])
		}
		reqs = append(reqs, downloadRequest{
			Source: "wattpad", Slug: id, Title: title, Format: format,
			BatchID: batchID, BatchURL: batchURL,
			WattpadChapters: chapterText, Gallery: s.activeGallery(), GalleryDir: cx.GalleryPath,
			ChapterStart: scope.Start, ChapterEnd: scope.End, SplitEvery: scope.SplitEvery,
		})
	}
	if len(reqs) == 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "select at least one Wattpad story"})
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
			if wattpadQueueMatches(q, req.Slug, format) {
				dup = true
				break
			}
		}
		if !dup && s.ranobeCurrent != nil && wattpadQueueMatches(*s.ranobeCurrent, req.Slug, format) {
			dup = true
		}
		if dup || (!scope.active() && wattpadShouldSkip(s.findWattpadExisting(req.Slug, format, false), req.WattpadChapters)) {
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

func wattpadWorkTags(w *wattpad.Story) []book.Tag {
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
	add("genre", w.Categories)
	add("general", w.Tags)
	return tags
}

func wattpadYear(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) < 4 {
		return ""
	}
	for _, r := range raw[:4] {
		if r < '0' || r > '9' {
			return ""
		}
	}
	return raw[:4]
}

func wattpadDownloadName(id, author, title string) string {
	return fmt.Sprintf("%s - %s - wattpad_%s", safeDownloadName(author), safeDownloadName(title), safeDownloadName(id))
}

// runWattpadDownload assembles one story from the public Wattpad story API and
// its chapter-text endpoint. Tags are the story's tags plus its category names.
func (s *Server) runWattpadDownload(ctx context.Context, req downloadRequest) error {
	format := wattpadNormalizeFormat(req.Format)
	if !wattpadValidFormat(format) {
		return fmt.Errorf("unsupported Wattpad format %q", req.Format)
	}
	s.jobs.Update(0, 1, "Fetching Wattpad story…")
	s.clearRetryWait("wattpad")
	var story *wattpad.Story
	storyAttempt := 0
	err := ffnRetry(ctx, s.loaderDownloadRetryAttempts(), s.loaderDownloadRetryDelay, func(nextAttempt int, wait time.Duration) {
		s.setRetryWait("wattpad", wait, "Wattpad retry wait")
		s.jobs.Update(0, 1, fmt.Sprintf("Wattpad story fetch failed; retrying in %ds (attempt %d/%d)…",
			ffnRetrySeconds(wait), nextAttempt, s.loaderDownloadRetryAttempts()))
	}, func() error {
		storyAttempt++
		var err error
		story, err = s.wattpad.FetchStory(ctx, req.Slug)
		if err != nil {
			logx.Warnf("Wattpad story fetch failed (attempt %d/%d): %v", storyAttempt, s.loaderDownloadRetryAttempts(), err)
		}
		return err
	})
	s.clearRetryWait("wattpad")
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if len(story.Parts) == 0 {
		return fmt.Errorf("wattpad story %s has no parts", story.ID)
	}
	total := len(story.Parts)
	scope := req.scope()
	runs, err := scope.runs(total)
	if err != nil {
		return err
	}
	selected := map[int]bool{}
	selectedTotal := 0
	for _, run := range runs {
		for i := run.Start; i <= run.End; i++ {
			selected[i] = true
			selectedTotal++
		}
	}
	existing := s.findWattpadExisting(story.ID, format, req.Force)
	if !req.Force && !scope.active() && wattpadShouldSkip(existing, strconv.Itoa(total)) {
		summary := fmt.Sprintf("Wattpad story %s is already up to date (%d parts).", firstNonEmpty(story.Title, story.ID), total)
		s.recordRanobeResult("completed", summary, "", req, total, total)
		s.jobs.Complete(summary)
		return nil
	}
	author := firstNonEmpty(story.Author, "Unknown")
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
		path, _ = uniqueDownloadTarget(downloadDestinationDir(req), wattpadDownloadName(story.ID, author, story.Title)+"."+format)
	}
	checkpointDir := wattpadCheckpointDir(s.dataPath(), story.ID)
	ebook := ranobelib.Ebook{
		Title: story.Title, Author: story.Author, Language: ao3LanguageCode(story.Language),
		Description: story.Summary, SourceURL: story.URL, SourceID: story.ID, CoverURL: story.CoverURL,
	}
	processed := 0
	for i, part := range story.Parts {
		if !selected[i+1] {
			continue
		}
		title := part.Title
		if title == "" {
			title = fmt.Sprintf("Part %d", i+1)
		}
		html, checkpointErr := readChapterCheckpoint(checkpointDir, int(part.ID))
		if checkpointErr == nil && html != "" {
			ebook.Chapters = append(ebook.Chapters, ranobelib.EbookChapter{Title: title, HTML: html})
			processed++
			continue
		}
		if !isChapterCheckpointMissing(checkpointErr) {
			return fmt.Errorf("read Wattpad part checkpoint %d: %w", part.ID, checkpointErr)
		}
		s.jobs.Update(processed, selectedTotal, fmt.Sprintf("Downloading Wattpad part %d/%d…", i+1, total))
		chapterAttempt := 0
		err = ffnRetry(ctx, s.loaderDownloadRetryAttempts(), s.loaderDownloadRetryDelay, func(nextAttempt int, wait time.Duration) {
			s.setRetryWait("wattpad", wait, "Wattpad retry wait")
			s.jobs.Update(processed, selectedTotal, fmt.Sprintf("Wattpad part %d/%d failed; retrying in %ds (attempt %d/%d)…",
				i+1, total, ffnRetrySeconds(wait), nextAttempt, s.loaderDownloadRetryAttempts()))
		}, func() error {
			chapterAttempt++
			var fetchErr error
			html, fetchErr = s.wattpad.FetchChapter(ctx, part.ID)
			if fetchErr != nil {
				logx.Warnf("Wattpad part %d/%d failed (attempt %d/%d): %v", i+1, total, chapterAttempt, s.loaderDownloadRetryAttempts(), fetchErr)
			}
			return fetchErr
		})
		s.clearRetryWait("wattpad")
		if err != nil {
			return fmt.Errorf("wattpad paused at part %d/%d; progress is saved and Retry resumes at part %d: %w", i+1, total, i+1, err)
		}
		if err := writeChapterCheckpoint(checkpointDir, int(part.ID), html); err != nil {
			return fmt.Errorf("save Wattpad part %d checkpoint: %w", part.ID, err)
		}
		ebook.Chapters = append(ebook.Chapters, ranobelib.EbookChapter{Title: title, HTML: html})
		processed++
		s.jobs.Update(processed, selectedTotal, fmt.Sprintf("Downloaded Wattpad part %d/%d…", i+1, total))
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	title := firstNonEmpty(story.Title, "Untitled Wattpad story")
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
		runTitle := title
		if scope.active() {
			runTitle = scope.partTitle(title, run)
			runEbook.Title = runTitle
		}
		var output []byte
		if format == "epub" {
			var buf bytes.Buffer
			s.jobs.Update(total, total, "Building Wattpad EPUB…")
			if err := ranobelib.BuildEPUB(ctx, s.wattpad, runEbook, &buf); err != nil {
				return fmt.Errorf("build Wattpad EPUB: %w", err)
			}
			output = buf.Bytes()
		} else {
			output = buildWattpadHTML(story, runEbook)
		}
		partUID, editionUID := workUID, editionUID
		if scope.active() {
			partUID, editionUID = randomUID(), randomUID()
		}
		meta := book.Metadata{
			WorkUID: partUID, EditionUID: editionUID, IsOriginal: true,
			Title: runTitle, Author: author, Type: book.TypeFanfiction, Language: ao3LanguageCode(story.Language), Summary: story.Summary,
			Rating: story.Rating, Status: story.Status, Characters: story.Length,
			Chapters: strconv.Itoa(count), Kudos: story.Votes, Hits: story.Reads,
			Comments: story.Comments, Published: story.Published, Updated: story.Updated,
			Year: wattpadYear(story.Published), Source: story.URL, Tags: wattpadWorkTags(story),
			Extra: map[string]any{
				"wattpad_id": story.ID, "wattpad_format": format, "wattpad_url": story.URL,
				"downloaded_at": time.Now().UTC().Format(time.RFC3339Nano),
			},
		}
		setDownloadBatchMeta(meta.Extra, req)
		scope.applySplitSeries(&meta, title)
		partPath := path
		if scope.active() {
			base := wattpadDownloadName(story.ID, author, title) + " - " + run.rangeSuffix()
			partPath, _ = uniqueDownloadTarget(downloadDestinationDir(req), base+"."+format)
		}
		if err := s.commitDownloadedBook(req, partPath, output, meta); err != nil {
			return fmt.Errorf("save Wattpad %s: %w", format, err)
		}
	}
	if err := os.RemoveAll(checkpointDir); err != nil {
		logx.Warnf("Wattpad checkpoint cleanup %s: %v", story.ID, err)
	}
	verb := "Saved"
	if updating {
		verb = "Updated"
	}
	summary := fmt.Sprintf("%s Wattpad story %s into %s.", verb, title, req.Gallery)
	s.recordRanobeResult("completed", summary, "", req, selectedTotal, selectedTotal)
	s.jobs.Complete(summary)
	logx.Infof("Wattpad downloaded story %s (%d file(s))", story.ID, len(partRuns))
	return nil
}
