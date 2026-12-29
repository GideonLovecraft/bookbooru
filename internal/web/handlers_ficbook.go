package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/book"
	"bookbooru/internal/ficbook"
	"bookbooru/internal/i18n"
	"bookbooru/internal/models"
	"bookbooru/internal/ranobelib"
	"bookbooru/internal/shared/logx"
)

type ficbookPageData struct {
	baseData
	FicbookConnected bool
	FicbookUser      string
}

func (s *Server) downloadsFicbookPage(w http.ResponseWriter, r *http.Request) {
	connected, user := false, ""
	if s.ficbookAuth != nil {
		connected, user = s.ficbookAuth.Status()
	}
	s.renderTemplate(w, "ficbook.html", ficbookPageData{
		baseData:         s.base(r, "downloads", i18n.T("Download Ficbook - %s", s.booruName())),
		FicbookConnected: connected,
		FicbookUser:      user,
	})
}

func (s *Server) downloadsFicbookAuthStart(w http.ResponseWriter, r *http.Request) {
	if s.ficbookAuth == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "Ficbook browser session is unavailable"})
		return
	}
	// Ficbook's native downloads require an account, so this window opens the
	// login page and waits until the login form is gone.
	if err := s.ficbookAuth.StartWindowLogin(true); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) downloadsFicbookAuthStatus(w http.ResponseWriter, r *http.Request) {
	running, user, errMsg, connected, sessionUser := false, "", "", false, ""
	if s.ficbookAuth != nil {
		running, user, errMsg = s.ficbookAuth.BrowserWindowStatus()
		connected, sessionUser = s.ficbookAuth.Status()
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{
		"ok": true, "running": running, "user": user, "error": errMsg,
		"connected": connected, "session_user": sessionUser,
	})
}

func (s *Server) downloadsFicbookAuthClear(w http.ResponseWriter, r *http.Request) {
	if s.ficbookAuth != nil {
		if err := s.ficbookAuth.Clear(); err != nil {
			writeDownloadJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) downloadsFicbookSearch(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	raw := strings.TrimSpace(r.FormValue("url"))
	page, err := s.ficbook.FetchListing(r.Context(), raw)
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "page": page})
}

func (s *Server) downloadsFicbookQueue(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	cx := s.active()
	if cx == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	ids, titles := r.Form["id"], r.Form["title"]
	scope, err := parseDownloadScopeForm(r)
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	var reqs []downloadRequest
	skippedInputs := 0
	batchID, batchURL := batchFromForm(r)
	for i, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			skippedInputs++
			continue
		}
		title := ""
		if i < len(titles) {
			title = strings.TrimSpace(titles[i])
		}
		reqs = append(reqs, downloadRequest{
			Source: "ficbook", Slug: id, Title: title, Format: "epub",
			BatchID: batchID, BatchURL: batchURL,
			ChapterStart: scope.Start, ChapterEnd: scope.End, SplitEvery: scope.SplitEvery,
			Gallery: s.activeGallery(), GalleryDir: cx.GalleryPath,
		})
	}
	if len(reqs) == 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "select at least one Ficbook work"})
		return
	}
	s.ranobeQueueMu.Lock()
	if st := s.jobs.Get(); st != nil && st.Running && st.JobType != models.JobTypeDownload {
		s.ranobeQueueMu.Unlock()
		writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "another job is already running"})
		return
	}
	queued, skipped := 0, skippedInputs
	for _, req := range reqs {
		dup := false
		for _, q := range s.ranobeQueue {
			if ficbookQueueMatches(q, req.Slug) {
				dup = true
				break
			}
		}
		if !dup && s.ranobeCurrent != nil && ficbookQueueMatches(*s.ranobeCurrent, req.Slug) {
			dup = true
		}
		if dup || (!scope.active() && ficbookShouldSkip(s.findFicbookExisting(req.Slug, false), "")) {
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

func ficbookQueueMatches(req downloadRequest, id string) bool {
	return req.Source == "ficbook" && req.Slug == id
}

type ficbookExisting struct {
	Path       string
	Chapters   string
	WorkUID    string
	EditionUID string
}

func ficbookShouldSkip(existing []ficbookExisting, newChapters string) bool {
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

func (s *Server) findFicbookExisting(id string, includeMissing bool) []ficbookExisting {
	if s.set == nil {
		return nil
	}
	cx := s.active()
	if cx == nil {
		return nil
	}
	where := `bm.extra LIKE '%ficbook_id%'`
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
	var out []ficbookExisting
	for rows.Next() {
		var path, chapters, extraRaw, workUID, editionUID string
		if rows.Scan(&path, &chapters, &extraRaw, &workUID, &editionUID) != nil {
			continue
		}
		var extra map[string]any
		if json.Unmarshal([]byte(extraRaw), &extra) != nil || extraStringValue(extra, "ficbook_id") != id {
			continue
		}
		out = append(out, ficbookExisting{Path: path, Chapters: chapters, WorkUID: workUID, EditionUID: editionUID})
	}
	return out
}

func ficbookWorkTags(w *ficbook.Story) []book.Tag {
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
	add("general", w.Tags)
	add("relationship", w.Relationships)
	add("character", w.Characters)
	add("direction", w.Directions)
	if len(w.Fandoms) > 1 {
		add("general", []string{"Кроссовер"})
	}
	return tags
}

var ficbookYearRE = regexp.MustCompile(`\b\d{4}\b`)

func ficbookYear(raw string) string {
	if m := ficbookYearRE.FindString(raw); m != "" {
		return m
	}
	return ""
}

func ficbookDownloadName(id, author, title string) string {
	return fmt.Sprintf("%s - %s - ficbook_%s", safeDownloadName(author), safeDownloadName(title), safeDownloadName(id))
}

func looksLikeEPUB(body []byte) bool {
	return len(body) > 4 && bytes.HasPrefix(body, []byte("PK\x03\x04"))
}

var ficbookChapterPace = 2 * time.Second

// runFicbookDownload prefers Ficbook's own EPUB download when the browser
// session is logged in. If that endpoint is unavailable it falls back to
// fetching the work's chapter pages and building the EPUB ourselves.
func (s *Server) runFicbookDownload(ctx context.Context, req downloadRequest) error {
	s.jobs.Update(0, 1, "Fetching Ficbook work…")
	story, err := s.ficbook.FetchStory(ctx, req.Slug)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	total := len(story.Chapters)
	if total == 0 {
		return fmt.Errorf("ficbook work %s has no chapters", story.ID)
	}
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
	existing := s.findFicbookExisting(story.ID, req.Force)
	if !req.Force && !scope.active() && ficbookShouldSkip(existing, strconv.Itoa(total)) {
		summary := fmt.Sprintf("Ficbook work %s is already up to date (%d chapters).", story.ID, total)
		s.recordRanobeResult("completed", summary, "", req, total, total)
		s.jobs.Complete(summary)
		return nil
	}
	author := firstNonEmpty(story.Author, "Unknown")
	title := firstNonEmpty(strings.TrimSuffix(strings.TrimSpace(story.Title), "+"), "Untitled Ficbook work")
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
		path, _ = uniqueDownloadTarget(downloadDestinationDir(req), ficbookDownloadName(story.ID, author, title)+".epub")
	}
	var epub []byte
	if !scope.active() {
		if links, linkErr := s.ficbook.FetchDownloadLinks(ctx, story.ID); linkErr == nil {
			if link := links["epub"]; link != "" {
				if body, _, dlErr := s.ficbook.FetchDownload(ctx, link); dlErr == nil && looksLikeEPUB(body) {
					epub = body
				}
			}
		}
	}
	if len(epub) == 0 {
		checkpointDir := ficbookCheckpointDir(s.dataPath(), story.ID)
		ebook := ranobelib.Ebook{
			Title: story.Title, Author: story.Author, Language: "ru",
			Description: story.Summary, SourceURL: story.URL, SourceID: story.ID, CoverURL: story.CoverURL,
		}
		pace := ficbookChapterPace
		if s.cfgSnapshot().Loaders.RequestDelayMaxSeconds > 0 {
			pace = 0
		}
		processed := 0
		for i, chapter := range story.Chapters {
			if !selected[i+1] {
				continue
			}
			title := chapter.Title
			if title == "" {
				title = fmt.Sprintf("Часть %d", chapter.Number)
			}
			key := ficbookChapterCheckpointKey(chapter.URL, chapter.Number)
			html, checkpointErr := readChapterCheckpoint(checkpointDir, key)
			if checkpointErr == nil && html != "" {
				ebook.Chapters = append(ebook.Chapters, ranobelib.EbookChapter{Title: title, HTML: html})
				processed++
				s.jobs.Update(processed, selectedTotal, fmt.Sprintf("Reusing cached Ficbook chapter %d/%d…", i+1, total))
				continue
			}
			if !isChapterCheckpointMissing(checkpointErr) {
				return fmt.Errorf("read Ficbook chapter %d checkpoint: %w", chapter.Number, checkpointErr)
			}
			s.jobs.Update(processed, selectedTotal, fmt.Sprintf("Downloading Ficbook chapter %d/%d…", i+1, total))
			rateLimitHits := s.ficbook.RateLimitHits()
			html, err := s.ficbook.FetchChapter(ctx, chapter.URL)
			if err != nil {
				return fmt.Errorf("ficbook chapter %d: %w", chapter.Number, err)
			}
			if s.ficbook.RateLimitHits() > rateLimitHits && pace < 15*time.Second {
				if pace <= 0 {
					pace = time.Duration(max(1, s.cfgSnapshot().Loaders.RequestDelayMinSeconds)) * time.Second
				}
				pace *= 2
				if pace > 15*time.Second {
					pace = 15 * time.Second
				}
			}
			if err := writeChapterCheckpoint(checkpointDir, key, html); err != nil {
				return fmt.Errorf("save Ficbook chapter %d checkpoint: %w", chapter.Number, err)
			}
			ebook.Chapters = append(ebook.Chapters, ranobelib.EbookChapter{Title: title, HTML: html})
			processed++
			if processed < selectedTotal {
				// Ficbook rate-limits bursts; slow down further after any 429.
				t := time.NewTimer(pace)
				select {
				case <-ctx.Done():
					t.Stop()
					return ctx.Err()
				case <-t.C:
				}
			}
		}
		if scope.active() {
			partRuns := runs
			offset := 0
			for _, run := range partRuns {
				runEbook := ebook
				count := run.End - run.Start + 1
				runEbook.Chapters = ebook.Chapters[offset : offset+count]
				offset += count
				runTitle := scope.partTitle(title, run)
				runEbook.Title = runTitle
				var part bytes.Buffer
				s.jobs.Update(total, total, "Building Ficbook EPUB…")
				if err := ranobelib.BuildEPUB(ctx, s.ficbook, runEbook, &part); err != nil {
					return fmt.Errorf("build Ficbook EPUB: %w", err)
				}
				partMeta := book.Metadata{
					WorkUID: randomUID(), EditionUID: randomUID(), IsOriginal: true,
					Title: runTitle, Author: author, Type: book.TypeFanfiction, Language: "ru", Summary: story.Summary,
					Rating: strings.ToLower(strings.TrimSpace(story.Rating)), Status: story.Status,
					Series: story.Series, SeriesIndex: story.SeriesIndex, Words: story.Words,
					Chapters: strconv.Itoa(count), Published: story.Published, Updated: story.Updated,
					Year: ficbookYear(firstNonEmpty(story.Updated, story.Published)), Source: story.URL,
					Tags: ficbookWorkTags(story),
					Extra: map[string]any{
						"ficbook_id": story.ID, "ficbook_format": "epub", "ficbook_url": story.URL,
						"downloaded_at": time.Now().UTC().Format(time.RFC3339Nano),
					},
				}
				setDownloadBatchMeta(partMeta.Extra, req)
				scope.applySplitSeries(&partMeta, title)
				base := ficbookDownloadName(story.ID, author, title) + " - " + run.rangeSuffix()
				partPath, _ := uniqueDownloadTarget(downloadDestinationDir(req), base+".epub")
				if err := s.commitDownloadedBook(req, partPath, part.Bytes(), partMeta); err != nil {
					return fmt.Errorf("save Ficbook EPUB: %w", err)
				}
			}
			if err := os.RemoveAll(checkpointDir); err != nil {
				logx.Warnf("Ficbook checkpoint cleanup %s: %v", story.ID, err)
			}
			summary := fmt.Sprintf("Saved Ficbook work %s in %d file(s) into %s.", title, len(runs), req.Gallery)
			s.recordRanobeResult("completed", summary, "", req, selectedTotal, selectedTotal)
			s.jobs.Complete(summary)
			return nil
		}
		var buf bytes.Buffer
		s.jobs.Update(len(story.Chapters), len(story.Chapters), "Building Ficbook EPUB…")
		if err := ranobelib.BuildEPUB(ctx, s.ficbook, ebook, &buf); err != nil {
			return fmt.Errorf("build Ficbook EPUB: %w", err)
		}
		epub = buf.Bytes()
	}
	meta := book.Metadata{
		WorkUID: workUID, EditionUID: editionUID, IsOriginal: true,
		Title: title, Author: author, Type: book.TypeFanfiction, Language: "ru", Summary: story.Summary,
		Rating: strings.ToLower(strings.TrimSpace(story.Rating)), Status: story.Status,
		Series: story.Series, SeriesIndex: story.SeriesIndex, Words: story.Words,
		Chapters: strconv.Itoa(len(story.Chapters)), Published: story.Published, Updated: story.Updated,
		Year: ficbookYear(firstNonEmpty(story.Updated, story.Published)), Source: story.URL,
		Tags: ficbookWorkTags(story),
		Extra: map[string]any{
			"ficbook_id":     story.ID,
			"ficbook_format": "epub",
			"ficbook_url":    story.URL,
			"downloaded_at":  time.Now().UTC().Format(time.RFC3339Nano),
		},
	}
	setDownloadBatchMeta(meta.Extra, req)
	if err := s.commitDownloadedBook(req, path, epub, meta); err != nil {
		return fmt.Errorf("save Ficbook EPUB: %w", err)
	}
	if err := os.RemoveAll(ficbookCheckpointDir(s.dataPath(), story.ID)); err != nil {
		logx.Warnf("Ficbook checkpoint cleanup %s: %v", story.ID, err)
	}
	summary := fmt.Sprintf("Saved Ficbook work %s into %s.", title, req.Gallery)
	s.recordRanobeResult("completed", summary, "", req, total, total)
	s.jobs.Complete(summary)
	logx.Infof("Ficbook downloaded work %s: %s", story.ID, filepath.Base(path))
	return nil
}
