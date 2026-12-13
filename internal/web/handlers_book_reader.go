package web

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"bookbooru/internal/book"
	"bookbooru/internal/gallery"
	"bookbooru/internal/models"
)

type bookReaderData struct {
	baseData
	Image               models.Image
	Book                models.BookMetadata
	Content             template.HTML
	ProgressLocator     string
	ProgressLocatorType string
	ProgressPercent     float64
	ProgressLabel       string
	BookmarksJSON       template.JS
	AnnotationsJSON     template.JS
}

type bookAnnotationPayload struct {
	LocatorType string `json:"locator_type"`
	Locator     string `json:"locator"`
	Quote       string `json:"quote"`
	Note        string `json:"note"`
	Color       string `json:"color"`
}

type bookProgressPayload struct {
	LocatorType string  `json:"locator_type"`
	Locator     string  `json:"locator"`
	Percent     float64 `json:"percent"`
}

type bookBookmarkPayload struct {
	LocatorType string `json:"locator_type"`
	Locator     string `json:"locator"`
	Note        string `json:"note"`
}

func (s *Server) loadBookImage(w http.ResponseWriter, r *http.Request) (*models.Image, bool) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return nil, false
	}
	if img.IsGhost {
		s.notFoundHandler(w, r)
		return nil, false
	}
	return img, true
}

func (s *Server) bookReaderHandler(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookImage(w, r)
	if !ok {
		return
	}
	_, _ = s.db().Write.Exec(
		`INSERT INTO book_history (image_id, opened_at) VALUES (?, datetime('now'))
		 ON CONFLICT(image_id) DO UPDATE SET opened_at = datetime('now')`,
		img.ID,
	)
	bm, err := gallery.LoadBookMeta(s.db().Read, img.ID)
	if err != nil {
		bm = &models.BookMetadata{
			ImageID: img.ID,
			Title:   strings.TrimSuffix(filepath.Base(img.CanonicalPath), filepath.Ext(img.CanonicalPath)),
		}
	}
	s.ensureBookStats(img, bm)
	var locator, locatorType string
	var percent float64
	_ = s.db().Read.QueryRow(
		`SELECT locator_type, locator, percent FROM book_progress WHERE image_id = ?`, img.ID,
	).Scan(&locatorType, &locator, &percent)
	if bookmarkID, err := strconv.ParseInt(r.URL.Query().Get("bookmark"), 10, 64); err == nil && bookmarkID > 0 {
		var bType, bLocator string
		if err := s.db().Read.QueryRow(
			`SELECT locator_type, locator FROM book_bookmarks WHERE id = ? AND image_id = ?`,
			bookmarkID, img.ID,
		).Scan(&bType, &bLocator); err == nil {
			locatorType, locator = bType, bLocator
			if bType == "scroll" {
				if p, err := strconv.ParseFloat(bLocator, 64); err == nil {
					percent = p
				}
			}
		}
	}

	bookmarks := []map[string]any{}
	rows, err := s.db().Read.Query(
		`SELECT id, locator_type, locator, note, created_at FROM book_bookmarks WHERE image_id = ? ORDER BY created_at`, img.ID)
	if err == nil {
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var id int64
			var lt, loc, note, created string
			if err := rows.Scan(&id, &lt, &loc, &note, &created); err != nil {
				break
			}
			bookmarks = append(bookmarks, map[string]any{
				"id": id, "locator_type": lt, "locator": loc, "note": note, "created_at": created,
			})
		}
	}
	rawBookmarks, _ := json.Marshal(bookmarks)
	annotations := []map[string]any{}
	annRows, annErr := s.db().Read.Query(
		`SELECT id, locator_type, locator, quote, note, color, created_at
		 FROM book_annotations WHERE image_id = ? ORDER BY created_at`, img.ID)
	if annErr == nil {
		defer func() { _ = annRows.Close() }()
		for annRows.Next() {
			var id int64
			var lt, loc, quote, note, color, created string
			if err := annRows.Scan(&id, &lt, &loc, &quote, &note, &color, &created); err != nil {
				break
			}
			annotations = append(annotations, map[string]any{
				"id": id, "locator_type": lt, "locator": loc,
				"quote": quote, "note": note, "color": color, "created_at": created,
			})
		}
	}
	rawAnnotations, _ := json.Marshal(annotations)

	var content string
	switch img.FileType {
	case models.FileTypeHTML:
		if f, openErr := os.Open(img.CanonicalPath); openErr == nil {
			raw, _ := io.ReadAll(io.LimitReader(f, 4<<20))
			_ = f.Close()
			content = book.SanitizeHTML(string(raw))
		}
	}

	data := bookReaderData{
		baseData:            s.base(r, "gallery", bm.Title+" - Reader - "+s.booruName()),
		Image:               *img,
		Book:                *bm,
		Content:             template.HTML(content),
		ProgressLocator:     locator,
		ProgressLocatorType: locatorType,
		ProgressPercent:     percent,
		ProgressLabel:       fmt.Sprintf("%.0f%%", percent*100),
		BookmarksJSON:       template.JS(rawBookmarks),
		AnnotationsJSON:     template.JS(rawAnnotations),
	}
	s.renderTemplate(w, "book_reader.html", data)
}

func (s *Server) bookFileHandler(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookImage(w, r)
	if !ok {
		return
	}
	f, err := os.Open(img.CanonicalPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	mime := "application/octet-stream"
	if ft, found := models.LookupFileType(img.FileType); found && ft.MIME != "" {
		mime = ft.MIME
	}
	if img.FileType == models.FileTypeHTML {
		mime = "text/html; charset=utf-8"
	}
	name := filepath.Base(img.CanonicalPath)
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename*=UTF-8''%s", url.PathEscape(name)))
	w.Header().Set("Cache-Control", "private, max-age=0")
	http.ServeContent(w, r, name, info.ModTime(), f)
}

func (s *Server) bookProgressPost(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookImage(w, r)
	if !ok {
		return
	}
	var p bookProgressPayload
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	switch p.LocatorType {
	case "cfi", "page", "scroll", "chapter":
	default:
		http.Error(w, "bad locator type", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(p.Locator) == "" {
		http.Error(w, "empty locator", http.StatusBadRequest)
		return
	}
	p.Percent = min(max(p.Percent, 0), 1)
	if _, err := s.db().Write.Exec(
		`INSERT INTO book_progress (image_id, locator_type, locator, percent, updated_at)
		 VALUES (?, ?, ?, ?, datetime('now'))
		 ON CONFLICT(image_id) DO UPDATE SET
		   locator_type = excluded.locator_type,
		   locator = excluded.locator,
		   percent = excluded.percent,
		   updated_at = excluded.updated_at`,
		img.ID, p.LocatorType, p.Locator, p.Percent,
	); err != nil {
		http.Error(w, "could not save progress", http.StatusInternalServerError)
		return
	}
	state := "reading"
	if p.Percent >= 0.98 {
		state = "read"
	}
	_, _ = s.db().Write.Exec(`UPDATE images SET read_state = ? WHERE id = ?`, state, img.ID)
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"ok":true}`))
}

func (s *Server) bookBookmarksGet(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookImage(w, r)
	if !ok {
		return
	}
	rows, err := s.db().Read.Query(
		`SELECT id, locator_type, locator, note, created_at FROM book_bookmarks WHERE image_id = ? ORDER BY created_at`, img.ID)
	if err != nil {
		http.Error(w, "could not read bookmarks", http.StatusInternalServerError)
		return
	}
	defer func() { _ = rows.Close() }()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var lt, loc, note, created string
		if err := rows.Scan(&id, &lt, &loc, &note, &created); err != nil {
			break
		}
		out = append(out, map[string]any{"id": id, "locator_type": lt, "locator": loc, "note": note, "created_at": created})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (s *Server) bookBookmarksPost(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookImage(w, r)
	if !ok {
		return
	}
	var p bookBookmarkPayload
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	switch p.LocatorType {
	case "cfi", "page", "scroll", "chapter":
	default:
		http.Error(w, "bad locator type", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(p.Locator) == "" {
		http.Error(w, "empty locator", http.StatusBadRequest)
		return
	}
	res, err := s.db().Write.Exec(
		`INSERT INTO book_bookmarks (image_id, locator_type, locator, note) VALUES (?, ?, ?, ?)`,
		img.ID, p.LocatorType, p.Locator, p.Note)
	if err != nil {
		http.Error(w, "could not save bookmark", http.StatusInternalServerError)
		return
	}
	id, _ := res.LastInsertId()
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprintf(w, `{"ok":true,"id":%d}`, id)
}

func (s *Server) bookAnnotationsGet(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookImage(w, r)
	if !ok {
		return
	}
	rows, err := s.db().Read.Query(
		`SELECT id, locator_type, locator, quote, note, color, created_at
		 FROM book_annotations WHERE image_id = ? ORDER BY created_at`, img.ID)
	if err != nil {
		http.Error(w, "could not read annotations", http.StatusInternalServerError)
		return
	}
	defer func() { _ = rows.Close() }()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var lt, loc, quote, note, color, created string
		if err := rows.Scan(&id, &lt, &loc, &quote, &note, &color, &created); err != nil {
			break
		}
		out = append(out, map[string]any{
			"id": id, "locator_type": lt, "locator": loc,
			"quote": quote, "note": note, "color": color, "created_at": created,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (s *Server) bookAnnotationsPost(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookImage(w, r)
	if !ok {
		return
	}
	var p bookAnnotationPayload
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	switch p.LocatorType {
	case "cfi", "page", "scroll", "chapter", "rects":
	default:
		http.Error(w, "bad locator type", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(p.Locator) == "" {
		http.Error(w, "empty locator", http.StatusBadRequest)
		return
	}
	color := strings.TrimSpace(p.Color)
	if color == "" {
		color = "#ffd54f"
	}
	res, err := s.db().Write.Exec(
		`INSERT INTO book_annotations (image_id, locator_type, locator, quote, note, color)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		img.ID, p.LocatorType, p.Locator, p.Quote, p.Note, color)
	if err != nil {
		http.Error(w, "could not save annotation", http.StatusInternalServerError)
		return
	}
	id, _ := res.LastInsertId()
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprintf(w, `{"ok":true,"id":%d}`, id)
}

func (s *Server) bookAnnotationDelete(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookImage(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("annotationID"), 10, 64)
	if err != nil {
		http.Error(w, "bad annotation", http.StatusBadRequest)
		return
	}
	if _, err := s.db().Write.Exec(
		`DELETE FROM book_annotations WHERE id = ? AND image_id = ?`, id, img.ID); err != nil {
		http.Error(w, "could not delete annotation", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"ok":true}`))
}

func (s *Server) bookBookmarkDelete(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookImage(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("bookmarkID"), 10, 64)
	if err != nil {
		http.Error(w, "bad bookmark", http.StatusBadRequest)
		return
	}
	if _, err := s.db().Write.Exec(`DELETE FROM book_bookmarks WHERE id = ? AND image_id = ?`, id, img.ID); err != nil {
		http.Error(w, "could not delete bookmark", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"ok":true}`))
}
