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
			image_id, title, author, book_type, year, series, series_index, language, summary,
			rating, warnings, category, status, words, chapters, kudos, hits,
			bookmarks, comments, published, updated, source, extra
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ImageID, m.Title, m.Author, m.BookType, m.Year, m.Series, m.SeriesIndex, m.Language,
		m.Summary, m.Rating, m.Warnings, m.Category, m.Status, m.Words,
		m.Chapters, m.Kudos, m.Hits, m.Bookmarks, m.Comments, m.Published,
		m.Updated, m.Source, m.Extra,
	)
	return err
}

// LoadBookMeta reads one book's side table. sql.ErrNoRows means the row is
// not a book (or the side table has not been written yet).
func LoadBookMeta(q db.Querier, imageID int64) (*models.BookMetadata, error) {
	rows, err := db.QueryAll(q, db.ScanRow(func(m *models.BookMetadata) []any {
		return []any{
			&m.ImageID, &m.Title, &m.Author, &m.BookType, &m.Year, &m.Series, &m.SeriesIndex,
			&m.Language, &m.Summary, &m.Rating, &m.Warnings, &m.Category, &m.Status,
			&m.Words, &m.Chapters, &m.Kudos, &m.Hits, &m.Bookmarks, &m.Comments,
			&m.Published, &m.Updated, &m.Source, &m.Extra,
		}
	}), `SELECT image_id, title, author, book_type, year, series, series_index, language,
		summary, rating, warnings, category, status, words, chapters, kudos, hits,
		bookmarks, comments, published, updated, source, extra
		FROM book_metadata WHERE image_id = ?`, imageID)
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
	if m.Source == "" && m.ID != 0 {
		m.Source = fmt.Sprintf("https://archiveofourown.org/works/%d", m.ID)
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
		BookType:    book.NormalizeType(m.Type),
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
	var imageID int64
	if err := h.DB.Read.QueryRow(`SELECT image_id FROM image_paths WHERE path = ?`, path).Scan(&imageID); err != nil {
		return fmt.Errorf("book: locate %q: %w", path, err)
	}
	meta.ImageID = imageID
	var metaMtime float64
	if sc, statErr := os.Stat(book.SidecarPath(path)); statErr == nil {
		metaMtime = float64(sc.ModTime().UnixNano()) / 1e9
	}
	if err := db.InWriteTx(h.DB.Write, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`DELETE FROM book_metadata WHERE image_id = ?`, imageID); err != nil {
			return err
		}
		if err := insertBookMeta(tx, meta); err != nil {
			return err
		}
		_, err := tx.Exec(`UPDATE images SET meta_mtime = ? WHERE id = ?`, metaMtime, imageID)
		return err
	}); err != nil {
		return err
	}
	return ApplyBookTags(h, imageID, res.Meta.Tags)
}

// ApplyBookTags replaces the book-file-derived tags, keeping manual tags.
func ApplyBookTags(h Handle, imageID int64, bookTags []book.Tag) error {
	if _, _, err := h.TagSvc.DropSourceFromImageTags(imageID, models.TagSourceBook, nil); err != nil {
		return fmt.Errorf("drop old book tags: %w", err)
	}
	if len(bookTags) == 0 {
		return nil
	}
	groups := make(map[int64][]string)
	for _, t := range bookTags {
		name := strings.TrimSpace(t.Name)
		if name == "" {
			continue
		}
		category := strings.TrimSpace(t.Category)
		if category == "" {
			category = "general"
		}
		catID, err := ensureTagCategory(h.DB, h.TagSvc, category)
		if err != nil {
			return err
		}
		groups[catID] = append(groups[catID], name)
	}
	for catID, names := range groups {
		ids, err := h.TagSvc.GetOrCreateTagsFrom(names, catID, models.TagSourceBook)
		if err != nil {
			return fmt.Errorf("create book tags: %w", err)
		}
		if _, err := h.TagSvc.SyncSourceTags(imageID, ids, models.TagSourceBook, false); err != nil {
			return fmt.Errorf("apply book tags: %w", err)
		}
	}
	return nil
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
	if cat, createErr := svc.CreateCategory(name, "#888888"); createErr == nil {
		return cat.ID, nil
	}
	if err := database.Read.QueryRow(`SELECT id FROM tag_categories WHERE name = 'general'`).Scan(&id); err == nil {
		return id, nil
	}
	return 0, err
}
