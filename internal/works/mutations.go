package works

import (
	"database/sql"
	"errors"
	"fmt"

	"bookbooru/internal/db"
)

// SetPrimary makes fileID the work's default file.
func SetPrimary(database *db.DB, workID, fileID int64) error {
	return db.InWriteTx(database.Write, func(tx *sql.Tx) error {
		var exists int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM work_files WHERE work_id = ? AND file_id = ?`, workID, fileID).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return errors.New("file is not in this work")
		}
		var oldPrimary int64
		_ = tx.QueryRow(`SELECT COALESCE(primary_file_id, 0) FROM works WHERE id = ?`, workID).Scan(&oldPrimary)
		if oldPrimary != 0 && oldPrimary != fileID {
			if err := carryCatalogTx(tx, oldPrimary, fileID); err != nil {
				return err
			}
		}
		// The default file is always the main file of its own format; when a
		// copy is promoted to default it also takes over as that format's main.
		var editionID int64
		var format string
		if err := tx.QueryRow(`SELECT edition_id, format FROM work_files WHERE work_id = ? AND file_id = ?`,
			workID, fileID).Scan(&editionID, &format); err != nil {
			return err
		}
		if format != "" {
			if _, err := tx.Exec(
				`UPDATE work_files SET is_format_primary = 0 WHERE edition_id = ? AND format = ? AND is_format_primary = 1`,
				editionID, format); err != nil {
				return err
			}
			if _, err := tx.Exec(`UPDATE work_files SET is_format_primary = 1 WHERE file_id = ?`, fileID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`UPDATE work_files SET is_primary = 0 WHERE work_id = ?`, workID); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE work_files SET is_primary = 1 WHERE file_id = ?`, fileID); err != nil {
			return err
		}
		_, err := tx.Exec(`UPDATE works SET primary_file_id = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ','now') WHERE id = ?`, fileID, workID)
		return err
	})
}

// SetFormatPrimary makes fileID the main file for its edition+format. Other
// files of that format become copies.
func SetFormatPrimary(database *db.DB, workID, fileID int64) error {
	return db.InWriteTx(database.Write, func(tx *sql.Tx) error {
		var editionID int64
		var format string
		err := tx.QueryRow(
			`SELECT edition_id, format FROM work_files WHERE work_id = ? AND file_id = ?`,
			workID, fileID,
		).Scan(&editionID, &format)
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("file is not in this work")
		}
		if err != nil {
			return err
		}
		// If the current default is another copy of this same edition+format,
		// the new main copy becomes the default too; the default file must
		// always be a format main.
		var oldPrimary int64
		var pEdition int64
		var pFormat string
		_ = tx.QueryRow(`SELECT COALESCE(primary_file_id, 0) FROM works WHERE id = ?`, workID).Scan(&oldPrimary)
		if oldPrimary != 0 && oldPrimary != fileID {
			_ = tx.QueryRow(`SELECT edition_id, format FROM work_files WHERE file_id = ?`, oldPrimary).Scan(&pEdition, &pFormat)
			if pEdition == editionID && pFormat == format {
				if err := carryCatalogTx(tx, oldPrimary, fileID); err != nil {
					return err
				}
				if _, err := tx.Exec(`UPDATE work_files SET is_primary = 0 WHERE work_id = ?`, workID); err != nil {
					return err
				}
				if _, err := tx.Exec(`UPDATE work_files SET is_primary = 1 WHERE file_id = ?`, fileID); err != nil {
					return err
				}
				if _, err := tx.Exec(`UPDATE works SET primary_file_id = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ','now') WHERE id = ?`,
					fileID, workID); err != nil {
					return err
				}
			}
		}
		if _, err := tx.Exec(
			`UPDATE work_files SET is_format_primary = 0 WHERE edition_id = ? AND format = ? AND is_format_primary = 1`,
			editionID, format); err != nil {
			return err
		}
		_, err = tx.Exec(`UPDATE work_files SET is_format_primary = 1 WHERE file_id = ?`, fileID)
		return err
	})
}

// PrepareRemove moves a file's book-level attachments to the remaining
// primary file (or promotes a successor) before the caller deletes the file
// row. It returns the file that now holds the work's tags/shelves/reviews.
// The caller must delete the file through library.DeleteImages so bytes,
// thumbnails, aliases and visibility counts stay consistent.
func PrepareRemove(database *db.DB, workID, fileID int64) (int64, error) {
	wk, err := ByID(database, workID)
	if err != nil {
		return 0, err
	}
	if len(wk.Files) <= 1 {
		return 0, errors.New("last file: choose keep ghost or delete work")
	}
	var target int64
	for _, f := range wk.Files {
		if f.FileID == fileID {
			continue
		}
		if target == 0 || f.IsPrimary {
			target = f.FileID
		}
	}
	if target == 0 {
		return 0, errors.New("no remaining file")
	}
	err = db.InWriteTx(database.Write, func(tx *sql.Tx) error {
		if target != fileID {
			if err := moveBookAttachments(tx, target, fileID); err != nil {
				return err
			}
			var oldPrimary int64
			_ = tx.QueryRow(`SELECT COALESCE(primary_file_id, 0) FROM works WHERE id = ?`, workID).Scan(&oldPrimary)
			if oldPrimary == fileID {
				if err := copyBookMetadataTx(tx, fileID, target); err != nil {
					return err
				}
			}
		}
		// Clear the removed file's flags first so partial unique indexes are
		// free to promote a successor.
		if _, err := tx.Exec(`UPDATE work_files SET is_primary = 0, is_format_primary = 0 WHERE file_id = ?`, fileID); err != nil {
			return err
		}
		var isPrimary int
		if err := tx.QueryRow(`SELECT is_primary FROM work_files WHERE file_id = ?`, fileID).Scan(&isPrimary); err != nil {
			// The row was just cleared; read the work pointer instead.
		}
		// If the removed file was the work's primary, promote the target.
		var oldPrimary int64
		_ = tx.QueryRow(`SELECT COALESCE(primary_file_id, 0) FROM works WHERE id = ?`, workID).Scan(&oldPrimary)
		if oldPrimary == fileID {
			if _, err := tx.Exec(`UPDATE work_files SET is_primary = 0 WHERE work_id = ?`, workID); err != nil {
				return err
			}
			if _, err := tx.Exec(`UPDATE work_files SET is_primary = 1 WHERE file_id = ?`, target); err != nil {
				return err
			}
			if _, err := tx.Exec(`UPDATE works SET primary_file_id = ? WHERE id = ?`, target, workID); err != nil {
				return err
			}
		}
		// If the removed file was its format's main, promote a remaining copy.
		var editionID int64
		var format string
		_ = tx.QueryRow(`SELECT edition_id, format FROM work_files WHERE file_id = ?`, fileID).Scan(&editionID, &format)
		// The row is still present above (we have not deleted it yet), so the
		// query finds it. Only promote when no other main exists.
		var otherMain int
		_ = tx.QueryRow(`SELECT COUNT(*) FROM work_files WHERE edition_id = ? AND format = ? AND is_format_primary = 1 AND file_id != ?`,
			editionID, format, fileID).Scan(&otherMain)
		if otherMain == 0 {
			var copyID int64
			err := tx.QueryRow(`SELECT file_id FROM work_files WHERE edition_id = ? AND format = ? AND file_id != ? ORDER BY file_id LIMIT 1`,
				editionID, format, fileID).Scan(&copyID)
			if err == nil {
				if _, err := tx.Exec(`UPDATE work_files SET is_format_primary = 1 WHERE file_id = ?`, copyID); err != nil {
					return err
				}
			}
		}
		_, err := tx.Exec(
			`UPDATE edition_progress SET last_file_id = ? WHERE last_file_id = ? AND edition_id IN (SELECT edition_id FROM work_files WHERE file_id = ?)`,
			target, fileID, fileID)
		return err
	})
	return target, err
}

// carryCatalogTx moves the work's tags, shelves, reviews and metadata row to
// a new primary file. Attachments are unioned; the metadata row is copied so
// the old primary keeps its own copy for a later detach.
func carryCatalogTx(tx *sql.Tx, from, to int64) error {
	if from == to {
		return nil
	}
	if err := moveBookAttachments(tx, to, from); err != nil {
		return err
	}
	return copyBookMetadataTx(tx, from, to)
}

func copyBookMetadataTx(tx *sql.Tx, from, to int64) error {
	// Bibliographic fields travel with the work; per-file facts (words,
	// characters, chapters) stay the target file's own so Details reflect the
	// newly chosen default file instead of the old default's numbers.
	_, err := tx.Exec(
		`INSERT OR REPLACE INTO book_metadata
		 (file_id, title, author, book_type, series, series_index, language, summary,
		  rating, warnings, category, status, words, chapters, kudos, hits, bookmarks,
		  comments, published, updated, source, extra, year, characters)
		 SELECT ?, title, author, book_type, series, series_index, language, summary,
		        rating, warnings, category, status,
		        COALESCE((SELECT words FROM work_files WHERE file_id = ?),
		                 (SELECT words FROM book_metadata WHERE file_id = ?), words),
		        COALESCE((SELECT chapters FROM work_files WHERE file_id = ?),
		                 (SELECT chapters FROM book_metadata WHERE file_id = ?), chapters),
		        kudos, hits, bookmarks, comments, published, updated, source, extra, year,
		        COALESCE((SELECT characters FROM work_files WHERE file_id = ?),
		                 (SELECT characters FROM book_metadata WHERE file_id = ?), characters)
		 FROM book_metadata WHERE file_id = ?`, to, to, to, to, to, to, to, from)
	return err
}

func hasBookMetadataTx(tx *sql.Tx, fileID int64) (bool, error) {
	var n int
	err := tx.QueryRow(`SELECT COUNT(*) FROM book_metadata WHERE file_id = ?`, fileID).Scan(&n)
	return n > 0, err
}

// copyBookAttachments gives target a copy of the work-level attachments while
// leaving the source ownership in place. Used when ungrouping a file/edition.
func copyBookAttachments(tx *sql.Tx, target, source int64) error {
	if target == source {
		return nil
	}
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO work_tags
		 (file_id, tag_id, is_auto, is_implied, confidence, tagger_name, created_at, stale)
		 SELECT ?, tag_id, is_auto, is_implied, confidence, tagger_name, created_at, stale
		 FROM work_tags WHERE file_id = ?`, target, source); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO work_tag_sources (file_id, tag_id, source, created_at)
		 SELECT ?, tag_id, source, created_at FROM work_tag_sources WHERE file_id = ?`,
		target, source); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO work_shelves (file_id, name, position)
		 SELECT ?, name, position FROM work_shelves WHERE file_id = ?`, target, source); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO collection_works (collection_id, file_id, position)
		 SELECT collection_id, ?, position FROM collection_works WHERE file_id = ?`, target, source); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`INSERT INTO work_reviews (file_id, rating, body, created_at, updated_at)
		 SELECT ?, rating, body, created_at, updated_at FROM work_reviews WHERE file_id = ?`, target, source); err != nil {
		return err
	}
	return nil
}

// DetachFile splits one file out of a work into its own single-file work. The
// new work gets a copy of the work's metadata/tags/shelves/reviews; the old
// work keeps its own. The old work promotes another file when the detached one
// was its primary. A work with only one file cannot be detached.
func DetachFile(database *db.DB, workID, fileID int64) (int64, error) {
	wk, err := ByID(database, workID)
	if err != nil {
		return 0, err
	}
	var detached *File
	for i := range wk.Files {
		if wk.Files[i].FileID == fileID {
			detached = &wk.Files[i]
			break
		}
	}
	if detached == nil {
		return 0, errors.New("file is not in this work")
	}
	if len(wk.Files) <= 1 {
		return 0, errors.New("already its own work")
	}
	edition := wk.EditionForFile(fileID)
	if edition == nil {
		return 0, errors.New("file has no edition")
	}
	oldPrimary := wk.PrimaryFileID
	successor := int64(0)
	for _, f := range wk.Files {
		if f.FileID == fileID {
			continue
		}
		if successor == 0 || f.FileID == oldPrimary || f.IsFormatPrimary {
			successor = f.FileID
		}
	}
	if successor == 0 {
		return 0, errors.New("no remaining file")
	}
	var newWorkID int64
	err = db.InWriteTx(database.Write, func(tx *sql.Tx) error {
		if oldPrimary == fileID {
			if _, err := tx.Exec(`UPDATE works SET primary_file_id = ? WHERE id = ?`, successor, workID); err != nil {
				return err
			}
		}
		if err := tx.QueryRow(
			`INSERT INTO works (uid, primary_file_id, original_language)
			 VALUES (lower(hex(randomblob(16))), ?, ?) RETURNING id`,
			fileID, edition.Language,
		).Scan(&newWorkID); err != nil {
			return err
		}
		var newEditionID int64
		if err := tx.QueryRow(
			`INSERT INTO editions (uid, work_id, language, title_override, author_override,
			 translator, publisher, year, isbn, is_original, position)
			 VALUES (lower(hex(randomblob(16))), ?, ?, ?, ?, ?, ?, ?, ?, 1, 0) RETURNING id`,
			newWorkID, edition.Language, edition.TitleOverride, edition.AuthorOverride,
			edition.Translator, edition.Publisher, edition.Year, edition.ISBN,
		).Scan(&newEditionID); err != nil {
			return err
		}
		// New work keeps the work-level tags/shelves/reviews. A detached file
		// keeps its own book_metadata when it has one (its own page); only a
		// file without its own row inherits the work's metadata. The old work
		// gets its catalog copied to the successor when the primary leaves.
		if oldPrimary != fileID {
			if err := copyBookAttachments(tx, fileID, oldPrimary); err != nil {
				return err
			}
			hasOwn, err := hasBookMetadataTx(tx, fileID)
			if err != nil {
				return err
			}
			if !hasOwn {
				if err := copyBookMetadataTx(tx, oldPrimary, fileID); err != nil {
					return err
				}
			}
			if !hasOwn && (edition.TitleOverride != "" || edition.AuthorOverride != "") {
				if _, err := tx.Exec(
					`UPDATE book_metadata SET title = CASE WHEN ? != '' THEN ? ELSE title END,
					 author = CASE WHEN ? != '' THEN ? ELSE author END WHERE file_id = ?`,
					edition.TitleOverride, edition.TitleOverride, edition.AuthorOverride, edition.AuthorOverride, fileID); err != nil {
					return err
				}
			}
		} else {
			// New work is the old primary: keep its catalog, and give the old
			// work's successor a copy before detaching.
			if err := copyBookMetadataTx(tx, fileID, successor); err != nil {
				return err
			}
			if err := copyBookAttachments(tx, successor, fileID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(
			`UPDATE work_files SET work_id = ?, edition_id = ?, is_primary = 1, is_format_primary = 1 WHERE file_id = ?`,
			newWorkID, newEditionID, fileID); err != nil {
			return err
		}
		// Remove the file's old format-main competition before promoting.
		if _, err := tx.Exec(`UPDATE work_files SET is_format_primary = 0 WHERE edition_id = ? AND format = ? AND file_id != ? AND is_format_primary = 1`,
			edition.ID, detached.Format, fileID); err != nil {
			return err
		}
		if oldPrimary == fileID {
			if _, err := tx.Exec(`UPDATE work_files SET is_primary = 0 WHERE work_id = ?`, workID); err != nil {
				return err
			}
			if _, err := tx.Exec(`UPDATE work_files SET is_primary = 1 WHERE file_id = ?`, successor); err != nil {
				return err
			}
			if _, err := tx.Exec(`UPDATE works SET primary_file_id = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ','now') WHERE id = ?`, successor, workID); err != nil {
				return err
			}
		}
		// The old edition may now be empty.
		var left int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM work_files WHERE edition_id = ?`, edition.ID).Scan(&left); err != nil {
			return err
		}
		if left == 0 {
			if _, err := tx.Exec(`DELETE FROM editions WHERE id = ?`, edition.ID); err != nil {
				return err
			}
		} else {
			var otherMain int
			_ = tx.QueryRow(`SELECT COUNT(*) FROM work_files WHERE edition_id = ? AND format = ? AND is_format_primary = 1`,
				edition.ID, detached.Format).Scan(&otherMain)
			if otherMain == 0 {
				var pick int64
				if err := tx.QueryRow(`SELECT file_id FROM work_files WHERE edition_id = ? AND format = ? ORDER BY file_id LIMIT 1`,
					edition.ID, detached.Format).Scan(&pick); err == nil {
					if _, err := tx.Exec(`UPDATE work_files SET is_format_primary = 1 WHERE file_id = ?`, pick); err != nil {
						return err
					}
				}
			}
			if _, err := tx.Exec(`UPDATE edition_progress SET last_file_id = ? WHERE edition_id = ? AND last_file_id = ?`, successor, edition.ID, fileID); err != nil {
				return err
			}
		}
		// Seed the new edition summary from the detached file's progress.
		_, _ = tx.Exec(
			`INSERT OR IGNORE INTO edition_progress (edition_id, last_file_id, percent, finished, updated_at)
			 SELECT ?, ?, percent, 0, updated_at FROM book_progress WHERE file_id = ?`,
			newEditionID, fileID, fileID)
		return nil
	})
	return newWorkID, err
}

// DetachEdition splits a whole language edition out of a work into its own
// work. The new work gets a copy of the work's catalog; the old work keeps its
// other editions. A work with only one edition cannot detach one.
func DetachEdition(database *db.DB, workID, editionID int64) (int64, error) {
	wk, err := ByID(database, workID)
	if err != nil {
		return 0, err
	}
	if len(wk.Editions) <= 1 {
		return 0, errors.New("already its own work")
	}
	var edition *Edition
	for i := range wk.Editions {
		if wk.Editions[i].ID == editionID {
			edition = &wk.Editions[i]
			break
		}
	}
	if edition == nil {
		return 0, errors.New("edition is not in this work")
	}
	var files []File
	for _, f := range wk.Files {
		if f.EditionID == editionID {
			files = append(files, f)
		}
	}
	if len(files) == 0 {
		return 0, errors.New("edition has no files")
	}
	oldPrimary := wk.PrimaryFileID
	newPrimary := files[0].FileID
	primaryMoved := false
	for _, f := range files {
		if f.FileID == oldPrimary {
			newPrimary = f.FileID
			primaryMoved = true
		}
	}
	successor := int64(0)
	for _, f := range wk.Files {
		if f.EditionID == editionID {
			continue
		}
		if successor == 0 || f.FileID == oldPrimary || f.IsFormatPrimary {
			successor = f.FileID
		}
	}
	if primaryMoved && successor == 0 {
		return 0, errors.New("no remaining file")
	}
	var newWorkID int64
	err = db.InWriteTx(database.Write, func(tx *sql.Tx) error {
		if primaryMoved {
			if _, err := tx.Exec(`UPDATE works SET primary_file_id = ? WHERE id = ?`, successor, workID); err != nil {
				return err
			}
		}
		if err := tx.QueryRow(
			`INSERT INTO works (uid, primary_file_id, original_language)
			 VALUES (lower(hex(randomblob(16))), ?, ?) RETURNING id`,
			newPrimary, edition.Language,
		).Scan(&newWorkID); err != nil {
			return err
		}
		var newEditionID int64
		if err := tx.QueryRow(
			`INSERT INTO editions (uid, work_id, language, title_override, author_override,
			 translator, publisher, year, isbn, is_original, position)
			 VALUES (lower(hex(randomblob(16))), ?, ?, ?, ?, ?, ?, ?, ?, 1, 0) RETURNING id`,
			newWorkID, edition.Language, edition.TitleOverride, edition.AuthorOverride,
			edition.Translator, edition.Publisher, edition.Year, edition.ISBN,
		).Scan(&newEditionID); err != nil {
			return err
		}
		if !primaryMoved {
			if err := copyBookAttachments(tx, newPrimary, oldPrimary); err != nil {
				return err
			}
			hasOwn, err := hasBookMetadataTx(tx, newPrimary)
			if err != nil {
				return err
			}
			if !hasOwn {
				if err := copyBookMetadataTx(tx, oldPrimary, newPrimary); err != nil {
					return err
				}
			}
			if !hasOwn && (edition.TitleOverride != "" || edition.AuthorOverride != "") {
				_, err := tx.Exec(
					`UPDATE book_metadata SET title = CASE WHEN ? != '' THEN ? ELSE title END,
					 author = CASE WHEN ? != '' THEN ? ELSE author END WHERE file_id = ?`,
					edition.TitleOverride, edition.TitleOverride, edition.AuthorOverride, edition.AuthorOverride, newPrimary)
				if err != nil {
					return err
				}
			}
		} else {
			if err := copyBookMetadataTx(tx, oldPrimary, successor); err != nil {
				return err
			}
			if err := copyBookAttachments(tx, successor, oldPrimary); err != nil {
				return err
			}
			if _, err := tx.Exec(`UPDATE work_files SET is_primary = 0 WHERE work_id = ?`, workID); err != nil {
				return err
			}
			if _, err := tx.Exec(`UPDATE work_files SET is_primary = 1 WHERE file_id = ?`, successor); err != nil {
				return err
			}
			if _, err := tx.Exec(`UPDATE works SET primary_file_id = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ','now') WHERE id = ?`, successor, workID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`UPDATE work_files SET work_id = ?, edition_id = ?, is_primary = 0 WHERE edition_id = ?`,
			newWorkID, newEditionID, editionID); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE work_files SET is_primary = 1 WHERE file_id = ?`, newPrimary); err != nil {
			return err
		}
		// The old edition is gone; its progress row cascades with the delete.
		if _, err := tx.Exec(`DELETE FROM editions WHERE id = ?`, editionID); err != nil {
			return err
		}
		if primaryMoved {
			var otherMain int
			var format string
			_ = tx.QueryRow(`SELECT format FROM work_files WHERE file_id = ?`, successor).Scan(&format)
			_ = tx.QueryRow(`SELECT COUNT(*) FROM work_files WHERE edition_id = (SELECT edition_id FROM work_files WHERE file_id = ?) AND format = ? AND is_format_primary = 1`,
				successor, format).Scan(&otherMain)
			if otherMain == 0 {
				if _, err := tx.Exec(`UPDATE work_files SET is_format_primary = 1 WHERE file_id = ?`, successor); err != nil {
					return err
				}
			}
		}
		_, _ = tx.Exec(
			`INSERT OR IGNORE INTO edition_progress (edition_id, last_file_id, percent, finished, updated_at)
			 SELECT ?, ?, percent, 0, updated_at FROM book_progress WHERE file_id = ?`,
			newEditionID, newPrimary, newPrimary)
		return nil
	})
	return newWorkID, err
}

// Verify a work file belongs to the given work.
func fileInWork(tx *sql.Tx, workID, fileID int64) error {
	var n int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM work_files WHERE work_id = ? AND file_id = ?`, workID, fileID).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("file %d is not in work %d", fileID, workID)
	}
	return nil
}
