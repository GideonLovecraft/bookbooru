// Package works reads the Work / Edition / File catalog rows.
package works

import (
	"database/sql"
	"errors"
	"fmt"

	"bookbooru/internal/db"
	"bookbooru/internal/models"
)

var ErrNotFound = errors.New("works: not found")

// Work is the book object. Metadata and tags still live on its primary file
// row for now; the identity, editions and format/copy list live here.
type Work struct {
	ID               int64
	UID              string
	PrimaryFileID    int64
	OriginalLanguage string
	Editions         []Edition
	Files            []File
}

// Edition is one language of a work. There is one edition per language.
type Edition struct {
	ID             int64
	UID            string
	WorkID         int64
	Language       string
	TitleOverride  string
	AuthorOverride string
	Translator     string
	Publisher      string
	Year           string
	ISBN           string
	IsOriginal     bool
	Position       int
}

// File is one format or copy of an edition, backed by an images row.
type File struct {
	FileID          int64
	WorkID          int64
	EditionID       int64
	Format          string
	IsPrimary       bool
	IsFormatPrimary bool
	Words           int64
	Characters      int64
	Chapters        string
	Image           models.Image
}

func (f File) IsCopy() bool {
	// A copy is a file whose edition+format already has a main file elsewhere.
	return !f.IsFormatPrimary
}

// ByID loads one work, its editions in order, and its files.
func ByID(database *db.DB, id int64) (*Work, error) {
	w := &Work{}
	var primary sql.NullInt64
	err := database.Read.QueryRow(
		`SELECT id, uid, primary_file_id, original_language FROM works WHERE id = ?`, id,
	).Scan(&w.ID, &w.UID, &primary, &w.OriginalLanguage)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load work %d: %w", id, err)
	}
	w.PrimaryFileID = primary.Int64

	rows, err := database.Read.Query(
		`SELECT id, uid, work_id, language, title_override, author_override,
		        translator, publisher, year, isbn, is_original, position
		 FROM editions WHERE work_id = ? ORDER BY is_original DESC, position, id`, id)
	if err != nil {
		return nil, fmt.Errorf("load editions of work %d: %w", id, err)
	}
	for rows.Next() {
		var e Edition
		var original int
		if err := rows.Scan(&e.ID, &e.UID, &e.WorkID, &e.Language, &e.TitleOverride,
			&e.AuthorOverride, &e.Translator, &e.Publisher, &e.Year, &e.ISBN,
			&original, &e.Position); err != nil {
			_ = rows.Close()
			return nil, err
		}
		e.IsOriginal = original == 1
		w.Editions = append(w.Editions, e)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	frows, err := database.Read.Query(
		`SELECT file_id, work_id, edition_id, format, is_primary, is_format_primary,
		        words, characters, chapters
		 FROM work_files WHERE work_id = ?
		 ORDER BY is_primary DESC, is_format_primary DESC, format, file_id`, id)
	if err != nil {
		return nil, fmt.Errorf("load files of work %d: %w", id, err)
	}
	for frows.Next() {
		var f File
		var primary, formatPrimary int
		if err := frows.Scan(&f.FileID, &f.WorkID, &f.EditionID, &f.Format, &primary,
			&formatPrimary, &f.Words, &f.Characters, &f.Chapters); err != nil {
			_ = frows.Close()
			return nil, err
		}
		f.IsPrimary = primary == 1
		f.IsFormatPrimary = formatPrimary == 1
		w.Files = append(w.Files, f)
	}
	if err := frows.Close(); err != nil {
		return nil, err
	}
	if err := frows.Err(); err != nil {
		return nil, err
	}
	if len(w.Files) == 0 {
		return w, nil
	}
	ids := make([]int64, len(w.Files))
	byID := make(map[int64]*File, len(w.Files))
	for i := range w.Files {
		ids[i] = w.Files[i].FileID
		byID[w.Files[i].FileID] = &w.Files[i]
	}
	placeholders, args := db.InPlaceholders(ids)
	irows, err := database.Read.Query(
		`SELECT `+models.ImageRowColumns+` FROM images i WHERE i.id IN (`+placeholders+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("load images of work %d: %w", id, err)
	}
	for irows.Next() {
		img, err := models.ScanImageRow(irows)
		if err != nil {
			_ = irows.Close()
			return nil, err
		}
		if f := byID[img.ID]; f != nil {
			f.Image = img
		}
	}
	if err := irows.Close(); err != nil {
		return nil, err
	}
	if err := irows.Err(); err != nil {
		return nil, err
	}
	return w, nil
}

// ByFile resolves a file row to its work.
func ByFile(database *db.DB, fileID int64) (*Work, error) {
	var workID int64
	err := database.Read.QueryRow(`SELECT work_id FROM work_files WHERE file_id = ?`, fileID).Scan(&workID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return ByID(database, workID)
}

// PrimaryFile returns the work's primary file row, or the first file if the
// primary was not set.
func (w *Work) PrimaryFile() *File {
	if w == nil {
		return nil
	}
	for i := range w.Files {
		if w.Files[i].FileID == w.PrimaryFileID {
			return &w.Files[i]
		}
	}
	if len(w.Files) > 0 {
		return &w.Files[0]
	}
	return nil
}

// EditionForFile returns the edition of a file.
func (w *Work) EditionForFile(fileID int64) *Edition {
	if w == nil {
		return nil
	}
	for i := range w.Files {
		if w.Files[i].FileID == fileID {
			for j := range w.Editions {
				if w.Editions[j].ID == w.Files[i].EditionID {
					return &w.Editions[j]
				}
			}
		}
	}
	return nil
}
