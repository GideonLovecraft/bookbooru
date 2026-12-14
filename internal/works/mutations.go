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
	_, err := tx.Exec(
		`INSERT OR REPLACE INTO book_metadata
		 (image_id, title, author, book_type, series, series_index, language, summary,
		  rating, warnings, category, status, words, chapters, kudos, hits, bookmarks,
		  comments, published, updated, source, extra, year, characters)
		 SELECT ?, title, author, book_type, series, series_index, language, summary,
		        rating, warnings, category, status, words, chapters, kudos, hits, bookmarks,
		        comments, published, updated, source, extra, year, characters
		 FROM book_metadata WHERE image_id = ?`, to, from)
	return err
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
