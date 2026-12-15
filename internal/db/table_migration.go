package db

import (
	"database/sql"
	"strings"
)

var tableVocabularyRenames = [][2]string{
	{"image_tag_sources", "work_tag_sources"},
	{"image_tags", "work_tags"},
	{"image_collections", "work_shelves"},
	{"collection_items", "collection_works"},
	{"book_reviews", "work_reviews"},
	{"image_sources", "file_sources"},
	{"image_annotations", "file_annotations"},
	{"image_lookups", "file_lookups"},
	{"image_tagger_runs", "file_tagger_runs"},
	{"work_tagger_runs", "file_tagger_runs"},
	{"image_source_urls", "file_source_urls"},
}

// migrateTableVocabulary renames the remaining image-named tables to the
// file/work vocabulary before schema.sql runs. Rows and file_id semantics do
// not change. Triggers/indexes are dropped and recreated from the new schema.
func migrateTableVocabulary(database *DB) error {
	return InWriteTx(database.Write, func(tx *sql.Tx) error {
		has := func(kind, name string) (bool, error) {
			var n int
			err := tx.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = ? AND name = ?`, kind, name).Scan(&n)
			return n > 0, err
		}
		pending := false
		for _, pair := range tableVocabularyRenames {
			ok, err := has("table", pair[0])
			if err != nil {
				return err
			}
			if ok {
				pending = true
				break
			}
		}
		oldCanonical, _ := has("table", "image_basename_canonical_fts")
		oldAlias, _ := has("table", "image_basename_alias_fts")
		if !pending && !oldCanonical && !oldAlias {
			return nil
		}
		triggers, err := QueryStrings(tx, `SELECT name FROM sqlite_master WHERE type = 'trigger'`)
		if err != nil {
			return err
		}
		for _, name := range triggers {
			if _, err := tx.Exec(`DROP TRIGGER IF EXISTS ` + quoteIdentifier(name)); err != nil {
				return err
			}
		}
		indexes, err := QueryStrings(tx, `SELECT name FROM sqlite_master
			WHERE type = 'index' AND sql IS NOT NULL
			  AND (name LIKE 'idx_image_%' OR name LIKE 'idx_images_%'
			       OR name IN ('idx_collection_items_image', 'idx_book_reviews_image'))`)
		if err != nil {
			return err
		}
		for _, name := range indexes {
			if _, err := tx.Exec(`DROP INDEX IF EXISTS ` + quoteIdentifier(name)); err != nil {
				return err
			}
		}
		for _, pair := range tableVocabularyRenames {
			oldExists, err := has("table", pair[0])
			if err != nil {
				return err
			}
			if !oldExists {
				continue
			}
			newExists, err := has("table", pair[1])
			if err != nil {
				return err
			}
			if newExists {
				if _, err := tx.Exec(`DROP TABLE IF EXISTS ` + quoteIdentifier(pair[0])); err != nil {
					return err
				}
				continue
			}
			if _, err := tx.Exec(`ALTER TABLE ` + quoteIdentifier(pair[0]) + ` RENAME TO ` + quoteIdentifier(pair[1])); err != nil {
				return err
			}
		}
		for _, pair := range [][2]string{
			{"image_basename_canonical_fts", "file_basename_canonical_fts"},
			{"image_basename_alias_fts", "file_basename_alias_fts"},
		} {
			oldExists, err := has("table", pair[0])
			if err != nil {
				return err
			}
			if !oldExists {
				continue
			}
			newExists, err := has("table", pair[1])
			if err != nil {
				return err
			}
			if newExists {
				if _, err := tx.Exec(`DROP TABLE IF EXISTS ` + pair[0]); err != nil {
					return err
				}
				continue
			}
			if _, err := tx.Exec(`ALTER TABLE ` + pair[0] + ` RENAME TO ` + pair[1]); err != nil {
				if strings.Contains(pair[0], "alias") {
					if _, err := tx.Exec(`CREATE VIRTUAL TABLE file_basename_alias_fts
						USING fts5(basename, file_id UNINDEXED, tokenize='trigram', content='', contentless_delete=1)`); err != nil {
						return err
					}
					if _, err := tx.Exec(`INSERT INTO file_basename_alias_fts (rowid, basename, file_id)
						SELECT id, basename_lower, file_id FROM file_paths
						WHERE is_canonical = 0 AND basename_lower != ''`); err != nil {
						return err
					}
				} else {
					if _, err := tx.Exec(`CREATE VIRTUAL TABLE file_basename_canonical_fts
						USING fts5(basename, tokenize='trigram', content='', contentless_delete=1)`); err != nil {
						return err
					}
					if _, err := tx.Exec(`INSERT INTO file_basename_canonical_fts (rowid, basename)
						SELECT id, basename_lower FROM files WHERE basename_lower != ''`); err != nil {
						return err
					}
				}
				if _, err := tx.Exec(`DROP TABLE IF EXISTS ` + pair[0]); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
