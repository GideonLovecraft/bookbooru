package works

import (
	"database/sql"
	"errors"

	"bookbooru/internal/db"
)

// AttachBySidecar honours work_uid/edition_uid written by the loader or an
// export. A new file starts in its own auto-created work; this function moves
// it under the existing work if the UID is known, or adopts the UID when this
// is the first file. Same-language files become format rows/copies; another
// language becomes a new edition.
func AttachBySidecar(database *db.DB, fileID int64, workUID, editionUID string) error {
	if workUID == "" {
		return nil
	}
	wk, err := ByFile(database, fileID)
	if err != nil {
		return err
	}
	if wk.UID == workUID {
		return setEditionUID(database, wk, fileID, editionUID)
	}
	var existing int64
	err = database.Read.QueryRow(`SELECT id FROM works WHERE uid = ?`, workUID).Scan(&existing)
	if errors.Is(err, sql.ErrNoRows) {
		// First file with this identity: adopt the sidecar's UID.
		if _, err := database.Write.Exec(`UPDATE works SET uid = ? WHERE id = ?`, workUID, wk.ID); err != nil {
			return err
		}
		return setEditionUID(database, wk, fileID, editionUID)
	}
	if err != nil {
		return err
	}
	if existing == wk.ID {
		return setEditionUID(database, wk, fileID, editionUID)
	}
	if _, err := Merge(database, existing, []int64{wk.ID}); err != nil {
		return err
	}
	merged, err := ByFile(database, fileID)
	if err != nil {
		return err
	}
	return setEditionUID(database, merged, fileID, editionUID)
}

// setEditionUID gives the file's edition the sidecar's UID when no other
// edition already owns it. When the intended edition already exists under
// that UID, the file is moved there (matching the loader's explicit edition).
func setEditionUID(database *db.DB, wk *Work, fileID int64, editionUID string) error {
	if editionUID == "" {
		return nil
	}
	e := wk.EditionForFile(fileID)
	if e == nil {
		return nil
	}
	if e.UID == editionUID {
		return nil
	}
	var other int64
	err := database.Read.QueryRow(`SELECT id FROM editions WHERE uid = ?`, editionUID).Scan(&other)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = database.Write.Exec(`UPDATE editions SET uid = ? WHERE id = ?`, editionUID, e.ID)
		return err
	}
	if err != nil {
		return err
	}
	if other == e.ID {
		return nil
	}
	// The loader named an existing edition; move this file into it.
	return db.InWriteTx(database.Write, func(tx *sql.Tx) error {
		var format string
		if err := tx.QueryRow(`SELECT format FROM work_files WHERE file_id = ?`, fileID).Scan(&format); err != nil {
			return err
		}
		var main int
		_ = tx.QueryRow(`SELECT COUNT(*) FROM work_files WHERE edition_id = ? AND format = ? AND is_format_primary = 1`,
			other, format).Scan(&main)
		if _, err := tx.Exec(`UPDATE work_files SET edition_id = ?, is_format_primary = ? WHERE file_id = ?`,
			other, boolInt(main == 0), fileID); err != nil {
			return err
		}
		var left int
		_ = tx.QueryRow(`SELECT COUNT(*) FROM work_files WHERE edition_id = ?`, e.ID).Scan(&left)
		if left == 0 {
			if _, err := tx.Exec(`DELETE FROM editions WHERE id = ?`, e.ID); err != nil {
				return err
			}
		}
		// If the file was the old edition's last progress target, aim the new
		// edition at it.
		_, _ = tx.Exec(
			`INSERT INTO edition_progress (edition_id, last_file_id, percent, finished, updated_at)
			 SELECT ?, ?, percent, 0, updated_at FROM book_progress WHERE file_id = ?`,
			other, fileID, fileID)
		return nil
	})
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
