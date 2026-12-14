package db

import (
	"database/sql"
	"strings"
)

// migrateFileVocabulary renames the legacy image-centric physical schema to
// the file vocabulary before schema.sql runs: images -> files, image_paths ->
// file_paths, every image_id column -> file_id, and collections.cover_image_id
// -> cover_file_id. SQLite updates foreign keys and trigger bodies in place on
// a rename; the alias FTS table's column cannot be renamed (it is a virtual
// table), so that table is dropped and rebuilt from file_paths.
func migrateFileVocabulary(database *DB) error {
	return InWriteTx(database.Write, func(tx *sql.Tx) error {
		tableExists := func(name string) (bool, error) {
			var n int
			err := tx.QueryRow(
				`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name,
			).Scan(&n)
			return n > 0, err
		}
		images, err := tableExists("images")
		if err != nil {
			return err
		}
		files, err := tableExists("files")
		if err != nil {
			return err
		}
		if !images || files {
			return nil
		}

		// Every trigger is internal and Bootstrap recreates all of them from
		// the new definitions. Drop them first: ALTER TABLE RENAME COLUMN can
		// fail while rewriting a trigger that reaches the column through an
		// alias in a subquery.
		triggers, err := QueryStrings(tx, `SELECT name FROM sqlite_master WHERE type = 'trigger'`)
		if err != nil {
			return err
		}
		for _, name := range triggers {
			if _, err := tx.Exec(`DROP TRIGGER IF EXISTS ` + quoteIdentifier(name)); err != nil {
				return err
			}
		}
		// The alias FTS table has an image_id column, which a virtual table
		// cannot rename. Rebuild it with file_id and refill it below.
		if _, err := tx.Exec(`DROP TABLE IF EXISTS image_basename_alias_fts`); err != nil {
			return err
		}

		if _, err := tx.Exec(`ALTER TABLE images RENAME TO files`); err != nil {
			return err
		}
		paths, err := tableExists("image_paths")
		if err != nil {
			return err
		}
		if paths {
			if _, err := tx.Exec(`ALTER TABLE image_paths RENAME TO file_paths`); err != nil {
				return err
			}
			// schema.sql recreates these under their file_paths names.
			for _, index := range []string{"idx_image_paths_image", "idx_image_paths_aliases"} {
				if _, err := tx.Exec(`DROP INDEX IF EXISTS ` + index); err != nil {
					return err
				}
			}
		}

		// Rename every exact image_id column, in file-scoped tables, joins'
		// tables and any surviving legacy relation table. Ordinary tables
		// only; virtual tables were handled above.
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
			if _, err := tx.Exec(`CREATE VIRTUAL TABLE IF NOT EXISTS image_basename_alias_fts
				USING fts5(basename, file_id UNINDEXED, tokenize='trigram', content='', contentless_delete=1)`); err != nil {
				return err
			}
			if _, err := tx.Exec(`INSERT INTO image_basename_alias_fts (rowid, basename, file_id)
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
