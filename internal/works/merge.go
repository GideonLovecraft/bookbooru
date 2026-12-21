package works

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"bookbooru/internal/db"
)

type MergeResult struct {
	Target          int64
	SourceWorks     int
	MovedFiles      int
	CreatedEditions int
}

// Merge folds every source work into target. Same-language files join the one
// edition for that language (formats/copies); other languages become editions.
// Tags, shelves and reviews move to the target primary file. Per-file reading
// state stays on the files. File bytes are never touched.
func Merge(database *db.DB, targetID int64, sourceIDs []int64) (MergeResult, error) {
	target, err := ByID(database, targetID)
	if err != nil {
		return MergeResult{}, err
	}
	targetPrimary := target.PrimaryFile()
	if targetPrimary == nil {
		return MergeResult{}, fmt.Errorf("target work %d has no primary file", targetID)
	}
	var sources []*Work
	for _, id := range sourceIDs {
		if id == 0 || id == targetID {
			continue
		}
		w, err := ByID(database, id)
		if err != nil {
			return MergeResult{}, err
		}
		sources = append(sources, w)
	}
	if len(sources) == 0 {
		return MergeResult{Target: targetID}, nil
	}
	involvesGhost := targetPrimary.Image.IsGhost
	for _, src := range sources {
		for _, f := range src.Files {
			if f.Image.IsGhost {
				involvesGhost = true
				break
			}
		}
	}
	res := MergeResult{Target: targetID}
	err = db.InWriteTx(database.Write, func(tx *sql.Tx) error {
		for _, src := range sources {
			if err := mergeOne(tx, target, targetPrimary.FileID, src, &res); err != nil {
				return fmt.Errorf("merge work %d into %d: %w", src.ID, targetID, err)
			}
			res.SourceWorks++
		}
		if involvesGhost {
			return normalizeMergedGhosts(tx, target.ID)
		}
		return nil
	})
	return res, err
}

func mergeOne(tx *sql.Tx, target *Work, targetPrimary int64, src *Work, res *MergeResult) error {
	// Move everything the source primary carried to the target primary before
	// moving the files. Source secondaries may have stale rows too; move them
	// all and clear the source side.
	for _, f := range src.Files {
		if f.FileID == targetPrimary {
			continue
		}
		if err := moveBookAttachments(tx, targetPrimary, f.FileID); err != nil {
			return err
		}
	}

	// Match/adopt the edition for each language.
	targetEditions := map[string]int64{}
	rows, err := tx.Query(`SELECT id, language FROM editions WHERE work_id = ?`, target.ID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		var lang string
		if err := rows.Scan(&id, &lang); err != nil {
			_ = rows.Close()
			return err
		}
		targetEditions[strings.ToLower(lang)] = id
	}
	if err := rows.Close(); err != nil {
		return err
	}

	srcPrimary := src.PrimaryFile()
	for _, se := range src.Editions {
		var files []File
		for _, f := range src.Files {
			if f.EditionID == se.ID && !f.Image.IsGhost {
				files = append(files, f)
			}
		}
		if len(files) == 0 {
			continue
		}
		langKey := strings.ToLower(se.Language)
		targetEdition := targetEditions[langKey]
		if targetEdition == 0 {
			title, author, year := sourceBookMeta(tx, srcPrimary)
			// A translation's title/author differ from the work's primary
			// metadata; keep them on the edition. Same-language merges keep the
			// target metadata.
			titleOverride, authorOverride := "", ""
			if langKey != strings.ToLower(target.OriginalLanguage) {
				titleOverride, authorOverride = title, author
			}
			if year == "" {
				year = se.Year
			}
			id, err := insertEdition(tx, target.ID, se, titleOverride, authorOverride, year)
			if err != nil {
				return err
			}
			targetEdition = id
			res.CreatedEditions++
			targetEditions[langKey] = id
		}

		// Existing main file per format in the target edition.
		formatMain := map[string]int64{}
		prows, err := tx.Query(`SELECT format, file_id FROM work_files WHERE edition_id = ? AND is_format_primary = 1`, targetEdition)
		if err != nil {
			return err
		}
		for prows.Next() {
			var format string
			var id int64
			if err := prows.Scan(&format, &id); err != nil {
				_ = prows.Close()
				return err
			}
			formatMain[strings.ToLower(format)] = id
		}
		if err := prows.Close(); err != nil {
			return err
		}

		// Clear source primaries before moving so the unique partial indexes
		// are never violated mid-move.
		if _, err := tx.Exec(`UPDATE work_files SET is_primary = 0, is_format_primary = 0 WHERE work_id = ?`, src.ID); err != nil {
			return err
		}
		for _, f := range files {
			if _, err := tx.Exec(
				`UPDATE work_files SET work_id = ?, edition_id = ? WHERE file_id = ?`,
				target.ID, targetEdition, f.FileID); err != nil {
				return err
			}
			res.MovedFiles++
		}
		// Choose a main per format that the target edition did not already
		// have; prefer the source's own format main, otherwise the first file.
		chosenFile := map[string]int64{}
		for _, f := range files {
			key := strings.ToLower(f.Format)
			if _, exists := formatMain[key]; exists {
				continue
			}
			if f.IsFormatPrimary {
				chosenFile[key] = f.FileID
			}
		}
		for _, f := range files {
			key := strings.ToLower(f.Format)
			if _, exists := formatMain[key]; exists {
				continue
			}
			if _, ok := chosenFile[key]; !ok {
				chosenFile[key] = f.FileID
			}
		}
		for _, fileID := range chosenFile {
			if _, err := tx.Exec(`UPDATE work_files SET is_format_primary = 1 WHERE file_id = ?`, fileID); err != nil {
				return err
			}
		}

		// Copy edition progress from the source edition if the target edition
		// has none. Exact per-file locators stay with their files.
		var lastFile sql.NullInt64
		var pct float64
		var finished int
		var updated string
		err = tx.QueryRow(`SELECT last_file_id, percent, finished, updated_at FROM edition_progress WHERE edition_id = ?`, se.ID).Scan(&lastFile, &pct, &finished, &updated)
		if err == nil {
			var exists int
			_ = tx.QueryRow(`SELECT COUNT(*) FROM edition_progress WHERE edition_id = ?`, targetEdition).Scan(&exists)
			if exists == 0 {
				if _, err := tx.Exec(
					`INSERT INTO edition_progress (edition_id, last_file_id, percent, finished, updated_at) VALUES (?, ?, ?, ?, ?)`,
					targetEdition, lastFile, pct, finished, updated); err != nil {
					return err
				}
			}
		} else if err != sql.ErrNoRows {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM editions WHERE id = ?`, se.ID); err != nil {
			return err
		}
	}
	for _, f := range src.Files {
		if !f.Image.IsGhost {
			continue
		}
		if _, err := tx.Exec(`DELETE FROM files WHERE id = ?`, f.FileID); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM works WHERE id = ?`, src.ID); err != nil {
		return err
	}
	return nil
}

// Ghosts are metadata-only catalog rows, not formats. Once a work also has a
// real file, a phantom row would make a fake format and keep the ghost state
// alive. Carry its catalog data onto the real primary and delete the ghost.
func normalizeMergedGhosts(tx *sql.Tx, workID int64) error {
	rows, err := tx.Query(`SELECT wf.file_id, wf.is_primary
		FROM work_files wf JOIN files i ON i.id = wf.file_id
		WHERE wf.work_id = ? AND i.is_ghost = 1`, workID)
	if err != nil {
		return err
	}
	var ghosts []int64
	var primaryGhost int64
	for rows.Next() {
		var id int64
		var primary int
		if err := rows.Scan(&id, &primary); err != nil {
			_ = rows.Close()
			return err
		}
		ghosts = append(ghosts, id)
		if primary == 1 {
			primaryGhost = id
		}
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if len(ghosts) == 0 {
		var primary sql.NullInt64
		if err := tx.QueryRow(`SELECT primary_file_id FROM works WHERE id = ?`, workID).Scan(&primary); err != nil {
			return err
		}
		if !primary.Valid {
			return nil
		}
		return removeGhostTagTx(tx, primary.Int64)
	}

	var realID int64
	err = tx.QueryRow(`SELECT wf.file_id FROM work_files wf
		JOIN files i ON i.id = wf.file_id
		WHERE wf.work_id = ? AND i.is_ghost = 0
		ORDER BY wf.is_format_primary DESC, wf.file_id LIMIT 1`, workID).Scan(&realID)
	if errors.Is(err, sql.ErrNoRows) {
		// Merging ghost catalog entries only: keep one ghost as the work's
		// metadata holder and remove the duplicate placeholder rows.
		if primaryGhost == 0 {
			primaryGhost = ghosts[0]
		}
		for _, id := range ghosts {
			if id == primaryGhost {
				continue
			}
			if err := moveBookAttachments(tx, primaryGhost, id); err != nil {
				return err
			}
			if _, err := tx.Exec(`DELETE FROM files WHERE id = ?`, id); err != nil {
				return err
			}
		}
		return nil
	}
	if err != nil {
		return err
	}

	if primaryGhost != 0 {
		if err := moveBookAttachments(tx, realID, primaryGhost); err != nil {
			return err
		}
		// Ghost metadata is the catalog record's curated data. Attach-like
		// promotion keeps it while taking word/page facts from the real file.
		if err := copyBookMetadataTx(tx, primaryGhost, realID); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE work_files SET is_primary = 0 WHERE work_id = ?`, workID); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE work_files SET is_primary = 1 WHERE file_id = ?`, realID); err != nil {
			return err
		}
		var language string
		_ = tx.QueryRow(`SELECT e.language FROM work_files wf JOIN editions e ON e.id = wf.edition_id
			WHERE wf.file_id = ?`, realID).Scan(&language)
		_, err = tx.Exec(`UPDATE works
			SET primary_file_id = ?, original_language = CASE WHEN ? <> '' THEN ? ELSE original_language END,
			    updated_at = strftime('%Y-%m-%dT%H:%M:%SZ','now')
			WHERE id = ?`, realID, language, language, workID)
		if err != nil {
			return err
		}
	}

	for _, id := range ghosts {
		if id == realID {
			continue
		}
		if id != primaryGhost {
			if err := moveBookAttachments(tx, realID, id); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`DELETE FROM files WHERE id = ?`, id); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM editions WHERE work_id = ?
		AND NOT EXISTS (SELECT 1 FROM work_files wf WHERE wf.edition_id = editions.id)`, workID); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE editions SET is_original = CASE
		WHEN id = (SELECT edition_id FROM work_files WHERE file_id = ?) THEN 1 ELSE 0 END
		WHERE work_id = ?`, realID, workID); err != nil {
		return err
	}
	return removeGhostTagTx(tx, realID)
}

// The real file is now the work. Do not leave the metadata-only marker as an
// ordinary searchable tag on a real book.
func removeGhostTagTx(tx *sql.Tx, fileID int64) error {
	if _, err := tx.Exec(`DELETE FROM work_tags WHERE file_id = ? AND tag_id IN (
		SELECT t.id FROM tags t JOIN tag_categories c ON c.id = t.category_id
		WHERE c.name = 'meta' AND lower(t.name) = 'ghost')`, fileID); err != nil {
		return err
	}
	_, err := tx.Exec(`DELETE FROM work_tag_sources WHERE file_id = ? AND tag_id IN (
		SELECT t.id FROM tags t JOIN tag_categories c ON c.id = t.category_id
		WHERE c.name = 'meta' AND lower(t.name) = 'ghost')`, fileID)
	return err
}

func sourceBookMeta(tx *sql.Tx, primary *File) (title, author, year string) {
	if primary == nil {
		return "", "", ""
	}
	_ = tx.QueryRow(
		`SELECT title, author, year FROM book_metadata WHERE file_id = ?`, primary.FileID,
	).Scan(&title, &author, &year)
	return title, author, year
}

func insertEdition(tx *sql.Tx, workID int64, se Edition, titleOverride, authorOverride, year string) (int64, error) {
	var id int64
	err := tx.QueryRow(
		`INSERT INTO editions (uid, work_id, language, title_override, author_override,
		 translator, publisher, year, isbn, is_original, position)
		 VALUES (lower(hex(randomblob(16))), ?, ?, ?, ?, ?, ?, ?, ?, 0, ?)
		 RETURNING id`,
		workID, se.Language, titleOverride, authorOverride, se.Translator,
		se.Publisher, year, se.ISBN, se.Position,
	).Scan(&id)
	return id, err
}

// moveBookAttachments unions tags, shelves and collection membership from one
// file onto the target primary, then clears the source file's copies. Tag
// usage counts are recalculated by the caller after the merge.
func moveBookAttachments(tx *sql.Tx, target, source int64) error {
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
	if _, err := tx.Exec(`DELETE FROM work_tags WHERE file_id = ?`, source); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO work_shelves (file_id, name, position)
		 SELECT ?, name, position FROM work_shelves WHERE file_id = ?`, target, source); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM work_shelves WHERE file_id = ?`, source); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO collection_works (collection_id, file_id, position)
		 SELECT collection_id, ?, position FROM collection_works WHERE file_id = ?`, target, source); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM collection_works WHERE file_id = ?`, source); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE work_reviews SET file_id = ? WHERE file_id = ?`, target, source); err != nil {
		return err
	}
	return nil
}
