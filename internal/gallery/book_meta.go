package gallery

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"bookbooru/internal/book"
	"bookbooru/internal/db"
	"bookbooru/internal/models"
	"bookbooru/internal/tags"
)

func bookYear(year, published string) string {
	year = strings.TrimSpace(year)
	if len(year) >= 4 {
		return year[:4]
	}
	published = strings.TrimSpace(published)
	if len(published) >= 4 && published[:4] >= "1000" && published[:4] <= "2999" {
		return published[:4]
	}
	return ""
}

// insertBookMeta upserts the bibliographic side table for one book file.
func insertBookMeta(tx *sql.Tx, m *models.BookMetadata) error {
	m.Status = book.NormalizeStatus(m.Status)
	m.Rating = book.NormalizeRating(m.Rating)
	m.Language = strings.ToLower(strings.TrimSpace(m.Language))
	m.Year = bookYear(m.Year, m.Published)
	_, err := tx.Exec(
		`INSERT OR REPLACE INTO book_metadata (
			file_id, title, author, book_type, year, series, series_index, language, summary,
			rating, warnings, category, status, words, characters, chapters, kudos, hits,
			bookmarks, comments, published, updated, source, extra
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.FileID, m.Title, m.Author, m.BookType, m.Year, m.Series, m.SeriesIndex, m.Language,
		m.Summary, m.Rating, m.Warnings, m.Category, m.Status, m.Words, m.Characters,
		m.Chapters, m.Kudos, m.Hits, m.Bookmarks, m.Comments, m.Published,
		m.Updated, m.Source, m.Extra,
	)
	return err
}

// LoadBookMeta reads one book's side table. sql.ErrNoRows means the row is
// not a book (or the side table has not been written yet).
func LoadBookMeta(q db.Querier, fileID int64) (*models.BookMetadata, error) {
	rows, err := db.QueryAll(q, db.ScanRow(func(m *models.BookMetadata) []any {
		return []any{
			&m.FileID, &m.Title, &m.Author, &m.BookType, &m.Year, &m.Series, &m.SeriesIndex,
			&m.Language, &m.Summary, &m.Rating, &m.Warnings, &m.Category, &m.Status,
			&m.Words, &m.Characters, &m.Chapters, &m.Kudos, &m.Hits, &m.Bookmarks, &m.Comments,
			&m.Published, &m.Updated, &m.Source, &m.Extra,
		}
	}), `SELECT file_id, title, author, book_type, year, series, series_index, language,
		summary, rating, warnings, category, status, words, characters, chapters, kudos, hits,
		bookmarks, comments, published, updated, source, extra
		FROM book_metadata WHERE file_id = ?`, fileID)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, sql.ErrNoRows
	}
	rows[0].Status = book.NormalizeStatus(rows[0].Status)
	rows[0].Rating = book.NormalizeRating(rows[0].Rating)
	rows[0].Language = strings.ToLower(strings.TrimSpace(rows[0].Language))
	return &rows[0], nil
}

// bookMetaFromResult fills the DB row, falling back to the [id] Title -
// Author filename when the format carries no title.
func bookMetaFromResult(path string, res book.Result) *models.BookMetadata {
	m := res.Meta
	if m.Title == "" {
		_, title, author := book.ParseFilename(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
		m.Title, m.Author = title, author
	}
	bookType := book.NormalizeType(m.Type)
	if bookType == "" {
		switch bookTagSource(m.Extra) {
		case models.TagSourceAO3, models.TagSourceFFN, models.TagSourceWattpad, models.TagSourceFicbook, models.TagSourceFanFicFare:
			bookType = book.TypeFanfiction
		case models.TagSourceRanobeLIB:
			bookType = book.TypeLightNovel
		}
	}
	extra := ""
	if len(m.Extra) > 0 {
		if raw, err := json.Marshal(m.Extra); err == nil {
			extra = string(raw)
		}
	}
	return &models.BookMetadata{
		Title:       m.Title,
		Author:      m.Author,
		BookType:    bookType,
		Year:        bookYear(m.Year, m.Published),
		Series:      m.Series,
		SeriesIndex: m.SeriesIndex,
		Language:    m.Language,
		Summary:     m.Summary,
		Rating:      book.NormalizeRating(m.Rating),
		Warnings:    m.Warnings,
		Category:    m.Category,
		Status:      book.NormalizeStatus(m.Status),
		Words:       int64(m.Words),
		Characters:  int64(m.Characters),
		Chapters:    m.Chapters,
		Kudos:       int64(m.Kudos),
		Hits:        int64(m.Hits),
		Bookmarks:   int64(m.Bookmarks),
		Comments:    int64(m.Comments),
		Published:   m.Published,
		Updated:     m.Updated,
		Source:      m.Source,
		Extra:       extra,
	}
}

// RefreshBookMeta re-reads a book's sidecar (and embedded metadata) for an
// existing row: the watcher calls it when a .json changes, and ingest calls
// it when the bytes did not change but the sidecar did.
func RefreshBookMeta(h Handle, path string) error {
	fileType := models.ExtFileType(path)
	if fileType == "" {
		return fmt.Errorf("book: unknown file type for %q", path)
	}
	res, err := book.ReadWithSidecar(path, fileType)
	if err != nil {
		return err
	}
	meta := bookMetaFromResult(path, res)
	var fileID int64
	if err := h.DB.Read.QueryRow(`SELECT file_id FROM file_paths WHERE path = ?`, path).Scan(&fileID); err != nil {
		return fmt.Errorf("book: locate %q: %w", path, err)
	}
	meta.FileID = fileID
	var metaMtime float64
	if sc, statErr := os.Stat(book.SidecarPath(path)); statErr == nil {
		metaMtime = float64(sc.ModTime().UnixNano()) / 1e9
	}
	if err := db.InWriteTx(h.DB.Write, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`DELETE FROM book_metadata WHERE file_id = ?`, fileID); err != nil {
			return err
		}
		if err := insertBookMeta(tx, meta); err != nil {
			return err
		}
		_, err := tx.Exec(`UPDATE files SET meta_mtime = ? WHERE id = ?`, metaMtime, fileID)
		return err
	}); err != nil {
		return err
	}
	if err := ApplyBookTags(h, fileID, res.Meta.Tags, bookTagSource(res.Meta.Extra), fileType); err != nil {
		return err
	}
	return GenerateBookMetadataTags(h, fileID)
}

// RestoreEmbeddedBookMeta replaces the bibliographic fields of a file's
// book_metadata with what its own file carries (EPUB/FB2/HTML; never the
// sidecar). It is used when ungrouping a copy whose metadata was inherited
// from the work, so its own page comes back instead of the work's title.
// Per-file facts (words/characters/chapters) and the work-level catalog fields
// stay as they are.
func RestoreEmbeddedBookMeta(database *db.DB, fileID int64) (bool, error) {
	var path, fileType string
	if err := database.Read.QueryRow(`SELECT canonical_path, file_type FROM files WHERE id = ?`, fileID).
		Scan(&path, &fileType); err != nil || path == "" {
		return false, nil
	}
	res, err := book.Read(path, fileType)
	if err != nil {
		return false, nil
	}
	m := bookMetaFromResult(path, res)
	if strings.TrimSpace(m.Title) == "" {
		return false, nil
	}
	if _, err := database.Write.Exec(
		`UPDATE book_metadata SET title = ?, author = ?, series = ?, series_index = ?,
		 language = ?, summary = ?, year = ?, book_type = ? WHERE file_id = ?`,
		m.Title, m.Author, m.Series, m.SeriesIndex, m.Language, m.Summary, m.Year, m.BookType, fileID); err != nil {
		return false, err
	}
	return true, nil
}

// bookTagSource reads the download identity already stored in a book sidecar.
// Local books and manually authored sidecars stay under the generic book source.
func bookTagSource(extra map[string]any) string {
	if _, ok := extra["ao3_id"]; ok {
		return models.TagSourceAO3
	}
	if _, ok := extra["ranobelib_id"]; ok {
		return models.TagSourceRanobeLIB
	}
	if _, ok := extra["ffn_id"]; ok {
		return models.TagSourceFFN
	}
	if _, ok := extra["wattpad_id"]; ok {
		return models.TagSourceWattpad
	}
	if _, ok := extra["ficbook_id"]; ok {
		return models.TagSourceFicbook
	}
	if _, ok := extra["fanficfare_id"]; ok {
		return models.TagSourceFanFicFare
	}
	return models.TagSourceBook
}

// ApplyBookTags replaces the book-file-derived tags, keeping manual tags.
// source is where the sidecar tags came from; the file's format tag stays under
// the generic book source, not a download source tag.
func ApplyBookTags(h Handle, fileID int64, bookTags []book.Tag, source, fileType string) error {
	for _, drop := range []string{models.TagSourceBook, models.TagSourceAO3, models.TagSourceRanobeLIB, models.TagSourceFFN, models.TagSourceWattpad, models.TagSourceFicbook, models.TagSourceFanFicFare} {
		if _, _, err := h.TagSvc.DropSourceFromWorkTags(fileID, drop, nil); err != nil {
			return fmt.Errorf("drop old book tags: %w", err)
		}
	}
	source = strings.TrimSpace(source)
	if source == "" {
		source = models.TagSourceBook
	}
	format := ""
	if models.MediaKind(fileType) == "book" {
		format = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(fileType), "."))
	}
	hasFormat := false
	groups := make(map[string]map[int64][]string)
	add := func(tagSource string, catID int64, name string) {
		if groups[tagSource] == nil {
			groups[tagSource] = make(map[int64][]string)
		}
		groups[tagSource][catID] = append(groups[tagSource][catID], name)
	}
	if sourceTag := downloadSourceTagName(source); sourceTag != "" {
		catID, err := ensureTagCategory(h.DB, h.TagSvc, "meta")
		if err != nil {
			return err
		}
		add(source, catID, sourceTag)
	}
	for _, t := range bookTags {
		name := strings.TrimSpace(t.Name)
		if name == "" {
			continue
		}
		category := strings.TrimSpace(t.Category)
		if category == "" {
			category = "general"
		}
		// Author/series/year/type/status/rating belong to metadata and are
		// regenerated from it; old sidecars that still carry them must not
		// resurrect a tag after the metadata changed.
		if IsMetadataTagCategory(category) {
			continue
		}
		tagSource := source
		if format != "" && strings.EqualFold(name, format) &&
			(strings.EqualFold(category, "general") || strings.EqualFold(category, "meta")) {
			category = "meta"
			tagSource = models.TagSourceBook
			hasFormat = true
		}
		catID, err := ensureTagCategory(h.DB, h.TagSvc, category)
		if err != nil {
			return err
		}
		add(tagSource, catID, name)
	}
	if format != "" && !hasFormat {
		catID, err := ensureTagCategory(h.DB, h.TagSvc, "meta")
		if err != nil {
			return err
		}
		add(models.TagSourceBook, catID, format)
	}
	for tagSource, byCat := range groups {
		for catID, names := range byCat {
			ids, err := h.TagSvc.GetOrCreateTagsFrom(names, catID, tagSource)
			if err != nil {
				return fmt.Errorf("create book tags: %w", err)
			}
			if _, err := h.TagSvc.SyncSourceTags(fileID, ids, tagSource, false); err != nil {
				return fmt.Errorf("apply book tags: %w", err)
			}
		}
	}
	return nil
}

// IsMetadataTagCategory reports whether a category's tags are derived from
// book metadata (and therefore owned by GenerateBookMetadataTags, not the
// sidecar or the edit form's free-form tag list).
func IsMetadataTagCategory(category string) bool {
	switch strings.ToLower(strings.TrimSpace(category)) {
	case "author", "series", "year", "booktype", "status", "rating":
		return true
	}
	return false
}

func ensureTagCategory(database *db.DB, svc *tags.Service, name string) (int64, error) {
	var id int64
	err := database.Read.QueryRow(`SELECT id FROM tag_categories WHERE name = ?`, name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	color := tags.DefaultCategoryColor(name)
	if color == "" {
		color = "#888888"
	}
	if cat, createErr := svc.CreateCategory(name, color); createErr == nil {
		return cat.ID, nil
	}
	if err := database.Read.QueryRow(`SELECT id FROM tag_categories WHERE name = 'general'`).Scan(&id); err == nil {
		return id, nil
	}
	return 0, err
}
