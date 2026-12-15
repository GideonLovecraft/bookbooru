package db

import (
	"database/sql"
	"strings"
)

// migrateFileVocabulary renames the legacy image-centric physical schema to
// the file vocabulary before schema.sql runs: images -> files, image_paths ->
// file_paths and every image_id/cover_image_id column -> file_id/cover_file_id.
// The remaining image-named tables (tags, shelves, reviews, provenance) are
// renamed by migrateTableVocabulary.
func migrateFileVocabulary(database *DB) error {
	return InWriteTx(database.Write, func(tx *sql.Tx) error {
		exists := func(name string) (bool, error) {
			var n int
			err := tx.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&n)
			return n > 0, err
		}
		images, err := exists("images")
		if err != nil {
			return err
		}
		files, err := exists("files")
		if err != nil {
			return err
		}
		if !images || files {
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
		// The alias FTS table is rebuilt below with file_id; the canonical one
		// is renamed by migrateTableVocabulary.
		if _, err := tx.Exec(`DROP TABLE IF EXISTS image_basename_alias_fts`); err != nil {
			return err
		}

		if _, err := tx.Exec(`ALTER TABLE images RENAME TO files`); err != nil {
			return err
		}
		paths, err := exists("image_paths")
		if err != nil {
			return err
		}
		if paths {
			if _, err := tx.Exec(`ALTER TABLE image_paths RENAME TO file_paths`); err != nil {
				return err
			}
			for _, index := range []string{"idx_image_paths_image", "idx_image_paths_aliases"} {
				if _, err := tx.Exec(`DROP INDEX IF EXISTS ` + index); err != nil {
					return err
				}
			}
		}

		tables, err := QueryStrings(tx, `SELECT name FROM sqlite_master
			WHERE type = 'table' AND name NOT LIKE 'sqlite_%' AND sql NOT LIKE 'CREATE VIRTUAL TABLE%'`)
		if err != nil {
			return err
		}
		for _, table := range tables {
			cols, err := QueryStrings(tx,
				`SELECT name FROM pragma_table_xinfo(?) WHERE name IN ('image_id', 'cover_image_id')`, table)
			if err != nil {
				return err
			}
			for _, col := range cols {
				to := "file_id"
				if col == "cover_image_id" {
					to = "cover_file_id"
				}
				if _, err := tx.Exec(`ALTER TABLE ` + quoteIdentifier(table) +
					` RENAME COLUMN ` + quoteIdentifier(col) + ` TO ` + quoteIdentifier(to)); err != nil {
					return err
				}
			}
		}

		if paths {
			if _, err := tx.Exec(`CREATE VIRTUAL TABLE IF NOT EXISTS file_basename_alias_fts
				USING fts5(basename, file_id UNINDEXED, tokenize='trigram', content='', contentless_delete=1)`); err != nil {
				return err
			}
			if _, err := tx.Exec(`INSERT INTO file_basename_alias_fts (rowid, basename, file_id)
				SELECT id, basename_lower, file_id FROM file_paths
				WHERE is_canonical = 0 AND basename_lower != ''`); err != nil {
				return err
			}
		}
		return nil
	})
}

func quoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
