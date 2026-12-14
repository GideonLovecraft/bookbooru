package works

import (
	"database/sql"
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
	res := MergeResult{Target: targetID}
	err = db.InWriteTx(database.Write, func(tx *sql.Tx) error {
		for _, src := range sources {
			if err := mergeOne(tx, target, targetPrimary.FileID, src, &res); err != nil {
				return fmt.Errorf("merge work %d into %d: %w", src.ID, targetID, err)
			}
			res.SourceWorks++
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
			if f.EditionID == se.ID {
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
	if _, err := tx.Exec(`DELETE FROM works WHERE id = ?`, src.ID); err != nil {
		return err
	}
	return nil
}

func sourceBookMeta(tx *sql.Tx, primary *File) (title, author, year string) {
	if primary == nil {
		return "", "", ""
	}
	_ = tx.QueryRow(
		`SELECT title, author, year FROM book_metadata WHERE image_id = ?`, primary.FileID,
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
		`INSERT OR IGNORE INTO image_tags
		 (image_id, tag_id, is_auto, is_implied, confidence, tagger_name, created_at, stale)
		 SELECT ?, tag_id, is_auto, is_implied, confidence, tagger_name, created_at, stale
		 FROM image_tags WHERE image_id = ?`, target, source); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO image_tag_sources (image_id, tag_id, source, created_at)
		 SELECT ?, tag_id, source, created_at FROM image_tag_sources WHERE image_id = ?`,
		target, source); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM image_tags WHERE image_id = ?`, source); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO image_collections (image_id, name, position)
		 SELECT ?, name, position FROM image_collections WHERE image_id = ?`, target, source); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM image_collections WHERE image_id = ?`, source); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO collection_items (collection_id, image_id, position)
		 SELECT collection_id, ?, position FROM collection_items WHERE image_id = ?`, target, source); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM collection_items WHERE image_id = ?`, source); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE book_reviews SET image_id = ? WHERE image_id = ?`, target, source); err != nil {
		return err
	}
	return nil
}
