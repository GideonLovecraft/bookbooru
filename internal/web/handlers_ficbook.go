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
	queued, skipped := 0, 0
	for i, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			skipped++
			continue
		}
		title := ""
		if i < len(titles) {
			title = strings.TrimSpace(titles[i])
		}
		req := downloadRequest{
			Source: "ficbook", Slug: id, Title: title, Format: "epub",
			Gallery: s.activeGallery(), GalleryDir: cx.GalleryPath,
		}
		if _, err := s.queueDownloadRequest(req); err != nil {
			writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		queued++
	}
	if queued == 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "select at least one Ficbook work"})
		return
	}
	writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true, "queued": queued, "skipped": skipped})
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
	var epub []byte
	if links, linkErr := s.ficbook.FetchDownloadLinks(ctx, story.ID); linkErr == nil {
		if link := links["epub"]; link != "" {
			if body, _, dlErr := s.ficbook.FetchDownload(ctx, link); dlErr == nil && looksLikeEPUB(body) {
				epub = body
			}
		}
	}
	if len(epub) == 0 {
		if len(story.Chapters) == 0 {
			return fmt.Errorf("Ficbook work %s has no chapters", story.ID)
		}
		checkpointDir := ficbookCheckpointDir(s.dataPath(), story.ID)
		ebook := ranobelib.Ebook{
			Title: story.Title, Author: story.Author, Language: "ru",
			Description: story.Summary, SourceURL: story.URL, SourceID: story.ID, CoverURL: story.CoverURL,
		}
		pace := ficbookChapterPace
		total := len(story.Chapters)
		for i, chapter := range story.Chapters {
			title := chapter.Title
			if title == "" {
				title = fmt.Sprintf("Часть %d", chapter.Number)
			}
			key := ficbookChapterCheckpointKey(chapter.URL, chapter.Number)
			html, checkpointErr := readChapterCheckpoint(checkpointDir, key)
			if checkpointErr == nil && html != "" {
				ebook.Chapters = append(ebook.Chapters, ranobelib.EbookChapter{Title: title, HTML: html})
				s.jobs.Update(i+1, total, fmt.Sprintf("Reusing cached Ficbook chapter %d/%d…", i+1, total))
				continue
			}
			if !isChapterCheckpointMissing(checkpointErr) {
				return fmt.Errorf("read Ficbook chapter %d checkpoint: %w", chapter.Number, checkpointErr)
			}
			s.jobs.Update(i, total, fmt.Sprintf("Downloading Ficbook chapter %d/%d…", i+1, total))
			rateLimitHits := s.ficbook.RateLimitHits()
			html, err := s.ficbook.FetchChapter(ctx, chapter.URL)
			if err != nil {
				return fmt.Errorf("Ficbook chapter %d: %w", chapter.Number, err)
			}
			if s.ficbook.RateLimitHits() > rateLimitHits && pace < 15*time.Second {
				pace *= 2
				if pace > 15*time.Second {
					pace = 15 * time.Second
				}
			}
			if err := writeChapterCheckpoint(checkpointDir, key, html); err != nil {
				return fmt.Errorf("save Ficbook chapter %d checkpoint: %w", chapter.Number, err)
			}
			ebook.Chapters = append(ebook.Chapters, ranobelib.EbookChapter{Title: title, HTML: html})
			if i+1 < total {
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
		var buf bytes.Buffer
		s.jobs.Update(len(story.Chapters), len(story.Chapters), "Building Ficbook EPUB…")
		if err := ranobelib.BuildEPUB(ctx, s.ficbook, ebook, &buf); err != nil {
			return fmt.Errorf("build Ficbook EPUB: %w", err)
		}
		epub = buf.Bytes()
	}
	author := firstNonEmpty(story.Author, "Unknown")
	title := firstNonEmpty(strings.TrimSuffix(strings.TrimSpace(story.Title), "+"), "Untitled Ficbook work")
	meta := book.Metadata{
		WorkUID: randomUID(), EditionUID: randomUID(), IsOriginal: true,
		Title: title, Author: author, Language: "ru", Summary: story.Summary,
		Rating: strings.ToLower(strings.TrimSpace(story.Rating)), Status: story.Status,
		Series: story.Series, SeriesIndex: story.SeriesIndex, Words: story.Words,
		Chapters: strconv.Itoa(len(story.Chapters)), Published: story.Published, Updated: story.Updated,
		Year: ficbookYear(firstNonEmpty(story.Updated, story.Published)), Source: story.URL,
		Tags: ficbookWorkTags(story),
		Extra: map[string]any{
			"ficbook_id":    story.ID,
			"ficbook_url":   story.URL,
			"downloaded_at": time.Now().UTC().Format(time.RFC3339Nano),
		},
	}
	sidecar, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	sidecar = append(sidecar, '\n')
	path, sidecarPath := uniqueDownloadTarget(req.GalleryDir, ficbookDownloadName(story.ID, author, title)+".epub")
	if err := writeFileAtomic(sidecarPath, sidecar); err != nil {
		return fmt.Errorf("write Ficbook sidecar: %w", err)
	}
	if err := writeFileAtomic(path, epub); err != nil {
		_ = os.Remove(sidecarPath)
		return fmt.Errorf("write Ficbook EPUB: %w", err)
	}
	if err := os.RemoveAll(ficbookCheckpointDir(s.dataPath(), story.ID)); err != nil {
		logx.Warnf("Ficbook checkpoint cleanup %s: %v", story.ID, err)
	}
	summary := fmt.Sprintf("Saved Ficbook work %s into %s; the library watcher will ingest it.", title, req.Gallery)
	s.recordRanobeResult("completed", summary, "", req, 1, 1)
	s.jobs.Complete(summary)
	logx.Infof("Ficbook downloaded work %s: %s", story.ID, filepath.Base(path))
	return nil
}
