package web

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/book"
	"bookbooru/internal/gallery"
	"bookbooru/internal/models"
	"bookbooru/internal/shared/logx"
	"bookbooru/internal/tags"
	"bookbooru/internal/works"
)

type bookFormData struct {
	baseData
	Editing   bool
	FileID    int64
	Book      models.BookMetadata
	Languages []bookLanguage
	Tags      string
	Error     string
	BackURL   string
	BackQuery string
}

type bookLanguage struct {
	Code  string
	Label string
}

func bookLanguageLabel(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "en":
		return "English"
	case "ru":
		return "Russian"
	case "la":
		return "Latin"
	case "el":
		return "Greek"
	case "de":
		return "German"
	case "fr":
		return "French"
	case "es":
		return "Spanish"
	case "it":
		return "Italian"
	case "uk":
		return "Ukrainian"
	case "pl":
		return "Polish"
	case "pt":
		return "Portuguese"
	case "zh":
		return "Chinese"
	case "ja":
		return "Japanese"
	case "ar":
		return "Arabic"
	case "he":
		return "Hebrew"
	case "tr":
		return "Turkish"
	default:
		return code
	}
}

func (s *Server) bookLanguageChoices(current string) []bookLanguage {
	codes := s.cfgSnapshot().UI.BookLanguages
	if len(codes) == 0 {
		codes = []string{"en", "ru"}
	}
	out := []bookLanguage{{Code: "", Label: "Unknown"}}
	seen := map[string]bool{"": true}
	for _, code := range codes {
		code = strings.ToLower(strings.TrimSpace(code))
		if code == "" || seen[code] {
			continue
		}
		seen[code] = true
		out = append(out, bookLanguage{Code: code, Label: bookLanguageLabel(code)})
	}
	current = strings.ToLower(strings.TrimSpace(current))
	if current != "" && !seen[current] {
		out = append(out, bookLanguage{Code: current, Label: bookLanguageLabel(current)})
	}
	return out
}

func (s *Server) legacyBookRedirect(w http.ResponseWriter, r *http.Request) {
	dst := "/books/" + r.PathValue("id")
	if r.URL.RawQuery != "" {
		dst += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, dst, http.StatusMovedPermanently)
}

func (s *Server) loadBookRecord(w http.ResponseWriter, r *http.Request) (*models.File, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFoundHandler(w, r)
		return nil, false
	}
	img, err := loadImage(r.Context(), s.db(), id)
	if err != nil || models.MediaKind(img.FileType) != "book" {
		s.notFoundHandler(w, r)
		return nil, false
	}
	return img, true
}

func (s *Server) bookNewForm(w http.ResponseWriter, r *http.Request) {
	s.renderTemplate(w, "book_form.html", bookFormData{
		baseData:  s.base(r, "gallery", "Add book - "+s.booruName()),
		Languages: s.bookLanguageChoices(""),
	})
}

func parseBookForm(r *http.Request) (models.BookMetadata, string) {
	bm := models.BookMetadata{
		Title:       strings.TrimSpace(r.FormValue("title")),
		Author:      strings.TrimSpace(r.FormValue("author")),
		BookType:    book.NormalizeType(r.FormValue("book_type")),
		Year:        strings.TrimSpace(r.FormValue("year")),
		Series:      strings.TrimSpace(r.FormValue("series")),
		SeriesIndex: strings.TrimSpace(r.FormValue("series_index")),
		Language:    strings.ToLower(strings.TrimSpace(r.FormValue("language"))),
		Summary:     strings.TrimSpace(r.FormValue("summary")),
		Rating:      book.NormalizeRating(r.FormValue("rating")),
		Status:      book.NormalizeStatus(r.FormValue("status")),
	}
	return bm, strings.TrimSpace(r.FormValue("tags"))
}

func ghostSHA() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("ghost-%d", time.Now().UnixNano())
	}
	return "ghost-" + hex.EncodeToString(b[:])
}

func (s *Server) insertGhost(bm models.BookMetadata) (int64, error) {
	res, err := s.db().Write.Exec(
		`INSERT INTO files (sha256, canonical_path, folder_path, file_type, file_size, is_inbox, is_ghost, origin)
		 VALUES (?, '', '', ?, 0, 0, 1, ?)`,
		ghostSHA(), models.FileTypeGhost, models.OriginManual)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	_, err = s.db().Write.Exec(
		`INSERT INTO book_metadata (file_id, title, author, book_type, year, series, series_index, language, summary, rating, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, bm.Title, bm.Author, bm.BookType, bm.Year, bm.Series, bm.SeriesIndex, bm.Language, bm.Summary, bm.Rating, bm.Status)
	if err != nil {
		_, _ = s.db().Write.Exec(`DELETE FROM files WHERE id = ?`, id)
		return 0, err
	}
	return id, nil
}

func (s *Server) updateGhost(id int64, bm models.BookMetadata) error {
	_, err := s.db().Write.Exec(
		`UPDATE book_metadata SET title = ?, author = ?, book_type = ?, year = ?, series = ?, series_index = ?,
		 language = ?, summary = ?, rating = ?, status = ? WHERE file_id = ?`,
		bm.Title, bm.Author, bm.BookType, bm.Year, bm.Series, bm.SeriesIndex,
		bm.Language, bm.Summary, bm.Rating, bm.Status, id)
	return err
}

func (s *Server) setBookTags(id int64, raw string) {
	_, current, _ := s.tagSvc().GetWorkTags(id)
	wanted := map[string]bool{}
	var names []string
	for _, part := range strings.Split(raw, ",") {
		name := strings.TrimSpace(part)
		if name == "" {
			continue
		}
		normalized := tags.NormalizeTagName(name)
		if normalized == "" || wanted[normalized] {
			continue
		}
		wanted[normalized] = true
		names = append(names, name)
	}
	existing := map[string]int64{}
	for _, t := range current {
		existing[t.TagName] = t.TagID
		if gallery.IsMetadataTagCategory(t.Category) {
			continue
		}
		if !wanted[t.TagName] {
			_, _ = s.tagSvc().RemoveTagFromImage(id, t.TagID)
		}
	}
	var categoryID int64
	if err := s.db().Read.QueryRow(`SELECT id FROM tag_categories WHERE name = 'general'`).Scan(&categoryID); err != nil {
		return
	}
	var add []int64
	for _, name := range names {
		if _, ok := existing[tags.NormalizeTagName(name)]; ok {
			continue
		}
		tag, err := s.tagSvc().GetOrCreateTag(name, categoryID)
		if err == nil && tag != nil {
			add = append(add, tag.ID)
		}
	}
	if len(add) > 0 {
		_, _ = s.tagSvc().AddTagsToOneImage(id, add, "")
	}
}

func (s *Server) writeBookSidecar(img *models.File, bm models.BookMetadata, formatOverride ...string) {
	if img.IsGhost || img.CanonicalPath == "" {
		return
	}
	_, workTags, _ := s.tagSvc().GetWorkTags(img.ID)
	meta := book.Metadata{
		ID:          img.ID,
		Title:       bm.Title,
		Author:      bm.Author,
		Type:        bm.BookType,
		Year:        bm.Year,
		Series:      bm.Series,
		SeriesIndex: bm.SeriesIndex,
		Language:    bm.Language,
		Summary:     bm.Summary,
		Rating:      bm.Rating,
		Warnings:    bm.Warnings,
		Category:    bm.Category,
		Status:      bm.Status,
		Words:       int(bm.Words),
		Chapters:    bm.Chapters,
		Kudos:       int(bm.Kudos),
		Hits:        int(bm.Hits),
		Bookmarks:   int(bm.Bookmarks),
		Comments:    int(bm.Comments),
		Published:   bm.Published,
		Updated:     bm.Updated,
		Source:      bm.Source,
	}
	if raw := strings.TrimSpace(bm.Extra); raw != "" {
		var extra map[string]any
		if json.Unmarshal([]byte(raw), &extra) == nil {
			meta.Extra = extra
		}
	}
	if meta.Extra == nil {
		if old, ok := book.ReadSidecar(img.CanonicalPath); ok {
			meta.Extra = old.Extra
		}
	}
	if wk, err := works.ByFile(s.db(), img.ID); err == nil && wk != nil {
		meta.WorkUID = wk.UID
		if e := wk.EditionForFile(img.ID); e != nil {
			meta.EditionUID = e.UID
			meta.IsOriginal = e.IsOriginal
			meta.Translator = e.Translator
			meta.Publisher = e.Publisher
			meta.ISBN = e.ISBN
			if e.Language != "" {
				meta.Language = e.Language
			}
		}
	}
	override := ""
	if len(formatOverride) > 0 {
		override = strings.ToLower(strings.TrimSpace(formatOverride[0]))
	}
	hasFormat := false
	for _, t := range workTags {
		if gallery.IsMetadataTagCategory(t.Category) {
			continue
		}
		if override != "" {
			known := false
			for _, f := range bookFormatTags {
				if strings.EqualFold(t.TagName, f) &&
					(strings.EqualFold(t.Category, "general") || strings.EqualFold(t.Category, "meta")) {
					known = true
					break
				}
			}
			if known {
				if strings.EqualFold(t.TagName, override) &&
					(strings.EqualFold(t.Category, "general") || strings.EqualFold(t.Category, "meta")) {
					hasFormat = true
				}
				continue
			}
		}
		meta.Tags = append(meta.Tags, book.Tag{Name: t.TagName, Category: t.Category})
	}
	if override != "" && !hasFormat {
		meta.Tags = append(meta.Tags, book.Tag{Name: override, Category: "meta"})
	}
	raw, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return
	}
	if err := os.WriteFile(book.SidecarPath(img.CanonicalPath), raw, 0o644); err != nil {
		logx.Warnf("write sidecar for book %d: %v", img.ID, err)
	}
}

func (s *Server) writeGhostCover(id int64) {
	if err := os.MkdirAll(s.thumbnailsPath(), 0o755); err != nil {
		return
	}
	path := filepath.Join(s.thumbnailsPath(), fmt.Sprintf("%d.jpg", id))
	_ = book.WriteGhostCover(path)
}

func (s *Server) bookCreatePost(w http.ResponseWriter, r *http.Request) {
	if !parseFormOK(w, r) {
		return
	}
	bm, tags := parseBookForm(r)
	if bm.Title == "" {
		s.renderTemplate(w, "book_form.html", bookFormData{
			baseData:  s.base(r, "gallery", "Add book - "+s.booruName()),
			Book:      bm,
			Languages: s.bookLanguageChoices(bm.Language),
			Tags:      tags,
			Error:     "A title is required.",
		})
		return
	}
	id, err := s.insertGhost(bm)
	if err != nil {
		s.renderTemplate(w, "book_form.html", bookFormData{
			baseData:  s.base(r, "gallery", "Add book - "+s.booruName()),
			Book:      bm,
			Languages: s.bookLanguageChoices(bm.Language),
			Tags:      tags,
			Error:     "Could not create the book: " + err.Error(),
		})
		return
	}
	s.setBookTags(id, tags)
	if err := s.generateBookTags(id); err != nil {
		logx.Warnf("ghost create: metadata tags for %d: %v", id, err)
	}
	s.writeGhostCover(id)
	http.Redirect(w, r, fmt.Sprintf("/books/%d", id), http.StatusSeeOther)
}

func (s *Server) bookEditForm(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	bm, err := gallery.LoadBookMeta(s.db().Read, img.ID)
	if err != nil {
		s.notFoundHandler(w, r)
		return
	}
	var tags []string
	if _, workTags, err := s.tagSvc().GetWorkTags(img.ID); err == nil {
		for _, t := range workTags {
			tags = append(tags, t.TagName)
		}
	}
	back := parseBackContext(r)
	s.renderTemplate(w, "book_form.html", bookFormData{
		baseData:  s.base(r, "gallery", "Edit "+bm.Title+" - "+s.booruName()),
		Editing:   true,
		FileID:    img.ID,
		Book:      *bm,
		Languages: s.bookLanguageChoices(bm.Language),
		Tags:      strings.Join(tags, ", "),
		BackURL:   back.GalleryURL(),
		BackQuery: string(back.QueryString("?")),
	})
}

func (s *Server) bookEditPost(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	if !parseFormOK(w, r) {
		return
	}
	back := parseBackContext(r)
	backURL, backQuery := back.GalleryURL(), string(back.QueryString("?"))
	bm, tags := parseBookForm(r)
	if bm.Title == "" {
		s.renderTemplate(w, "book_form.html", bookFormData{
			baseData:  s.base(r, "gallery", "Edit book - "+s.booruName()),
			Editing:   true,
			FileID:    img.ID,
			Book:      bm,
			Languages: s.bookLanguageChoices(bm.Language),
			Tags:      tags,
			Error:     "A title is required.",
			BackURL:   backURL,
			BackQuery: backQuery,
		})
		return
	}
	if err := s.updateGhost(img.ID, bm); err != nil {
		s.renderTemplate(w, "book_form.html", bookFormData{
			baseData:  s.base(r, "gallery", "Edit book - "+s.booruName()),
			Editing:   true,
			FileID:    img.ID,
			Book:      bm,
			Languages: s.bookLanguageChoices(bm.Language),
			Tags:      tags,
			Error:     "Could not save: " + err.Error(),
			BackURL:   backURL,
			BackQuery: backQuery,
		})
		return
	}
	s.setBookTags(img.ID, tags)
	// Metadata generates the author/series/year/type/status/rating tags
	// immediately, resolving existing aliases to their canonical tags.
	if err := s.generateBookTags(img.ID); err != nil {
		logx.Warnf("book edit: metadata tags for %d: %v", img.ID, err)
	}
	if img.IsGhost {
		s.writeGhostCover(img.ID)
	}
	http.Redirect(w, r, fmt.Sprintf("/books/%d%s", img.ID, backQuery), http.StatusSeeOther)
}

func (s *Server) workReviews(id int64) []models.WorkReview {
	rows, err := s.db().Read.Query(
		`SELECT id, file_id, rating, body, created_at, updated_at FROM work_reviews WHERE file_id = ? ORDER BY created_at DESC`, id)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	out := []models.WorkReview{}
	for rows.Next() {
		var rev models.WorkReview
		if err := rows.Scan(&rev.ID, &rev.FileID, &rev.Rating, &rev.Body, &rev.CreatedAt, &rev.UpdatedAt); err != nil {
			break
		}
		out = append(out, rev)
	}
	return out
}

func (s *Server) workReviewPost(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	if !parseFormOK(w, r) {
		return
	}
	rating, _ := strconv.Atoi(strings.TrimSpace(r.FormValue("rating")))
	rating = min(max(rating, 0), 5)
	body := strings.TrimSpace(r.FormValue("body"))
	if rating == 0 && body == "" {
		http.Redirect(w, r, fmt.Sprintf("/books/%d#reviews", img.ID), http.StatusSeeOther)
		return
	}
	_, _ = s.db().Write.Exec(
		`INSERT INTO work_reviews (file_id, rating, body) VALUES (?, ?, ?)`, img.ID, rating, body)
	http.Redirect(w, r, fmt.Sprintf("/books/%d#reviews", img.ID), http.StatusSeeOther)
}

func (s *Server) workReviewDelete(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	reviewID, err := strconv.ParseInt(r.PathValue("reviewID"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	_, _ = s.db().Write.Exec(`DELETE FROM work_reviews WHERE id = ? AND file_id = ?`, reviewID, img.ID)
	http.Redirect(w, r, fmt.Sprintf("/books/%d#reviews", img.ID), http.StatusSeeOther)
}
