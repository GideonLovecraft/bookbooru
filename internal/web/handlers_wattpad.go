package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/book"
	"bookbooru/internal/ranobelib"
	"bookbooru/internal/shared/logx"
	"bookbooru/internal/wattpad"
)

type wattpadPageData struct {
	baseData
}

func (s *Server) downloadsWattpadPage(w http.ResponseWriter, r *http.Request) {
	s.renderTemplate(w, "wattpad.html", wattpadPageData{
		baseData: s.base(r, "downloads", "Download Wattpad - "+s.booruName()),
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
			Source: "wattpad", Slug: id, Title: title, Format: "epub",
			Gallery: s.activeGallery(), GalleryDir: cx.GalleryPath,
		}
		if _, err := s.queueDownloadRequest(req); err != nil {
			writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		queued++
	}
	if queued == 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "select at least one Wattpad story"})
		return
	}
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
	s.jobs.Update(0, 1, "Fetching Wattpad story…")
	story, err := s.wattpad.FetchStory(ctx, req.Slug)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if len(story.Parts) == 0 {
		return fmt.Errorf("Wattpad story %s has no parts", story.ID)
	}
	total := len(story.Parts)
	ebook := ranobelib.Ebook{
		Title: story.Title, Author: story.Author, Language: ao3LanguageCode(story.Language),
		Description: story.Summary, SourceURL: story.URL, SourceID: story.ID, CoverURL: story.CoverURL,
	}
	for i, part := range story.Parts {
		s.jobs.Update(i, total, fmt.Sprintf("Downloading Wattpad chapter %d/%d…", i+1, total))
		html, err := s.wattpad.FetchChapter(ctx, part.ID)
		if err != nil {
			return fmt.Errorf("Wattpad part %d: %w", part.ID, err)
		}
		title := part.Title
		if title == "" {
			title = fmt.Sprintf("Part %d", i+1)
		}
		ebook.Chapters = append(ebook.Chapters, ranobelib.EbookChapter{Title: title, HTML: html})
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var buf bytes.Buffer
	s.jobs.Update(total, total, "Building Wattpad EPUB…")
	if err := ranobelib.BuildEPUB(ctx, s.wattpad, ebook, &buf); err != nil {
		return fmt.Errorf("build Wattpad EPUB: %w", err)
	}
	author := firstNonEmpty(story.Author, "Unknown")
	title := firstNonEmpty(story.Title, "Untitled Wattpad story")
	meta := book.Metadata{
		WorkUID: randomUID(), EditionUID: randomUID(), IsOriginal: true,
		Title: title, Author: author, Language: ao3LanguageCode(story.Language), Summary: story.Summary,
		Rating: story.Rating, Status: story.Status, Characters: story.Length,
		Chapters: strconv.Itoa(len(story.Parts)), Kudos: story.Votes, Hits: story.Reads,
		Comments: story.Comments, Published: story.Published, Updated: story.Updated,
		Year: wattpadYear(story.Published), Source: story.URL, Tags: wattpadWorkTags(story),
		Extra: map[string]any{
			"wattpad_id":    story.ID,
			"wattpad_url":   story.URL,
			"downloaded_at": time.Now().UTC().Format(time.RFC3339Nano),
		},
	}
	sidecar, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	sidecar = append(sidecar, '\n')
	path, sidecarPath := uniqueDownloadTarget(req.GalleryDir, wattpadDownloadName(story.ID, author, title)+".epub")
	if err := writeFileAtomic(sidecarPath, sidecar); err != nil {
		return fmt.Errorf("write Wattpad sidecar: %w", err)
	}
	if err := writeFileAtomic(path, buf.Bytes()); err != nil {
		_ = os.Remove(sidecarPath)
		return fmt.Errorf("write Wattpad EPUB: %w", err)
	}
	summary := fmt.Sprintf("Saved Wattpad story %s into %s; the library watcher will ingest it.", title, req.Gallery)
	s.recordRanobeResult("completed", summary, "", req, 1, 1)
	s.jobs.Complete(summary)
	logx.Infof("Wattpad downloaded story %s: %s", story.ID, filepath.Base(path))
	return nil
}
