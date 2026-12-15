package db

import (
	"os"
	"path/filepath"
	"testing"
)

// TestBootstrapMigratesImageVocabulary builds a library on the last
// image-vocabulary schema marker, then verifies Bootstrap renames the
// physical tables/columns and leaves the FTS, trigger and Work model paths
// working.
func TestBootstrapMigratesImageVocabulary(t *testing.T) {
	legacySchema, err := os.ReadFile(filepath.Join("testdata", "legacy_schema_v20.sql"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "library.db")
	database, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = database.Read.Close()
		_ = database.Write.Close()
	})

	exec := func(sql string) {
		t.Helper()
		if _, err := database.Write.Exec(sql); err != nil {
			t.Fatalf("exec %q: %v", sql, err)
		}
	}
	exec(string(legacySchema))
	// Columns and tables the last release had added by its marker. Only the
	// ones this test's rows and the migration's FTS refill need are included;
	// Bootstrap adds the rest itself.
	for _, stmt := range []string{
		`ALTER TABLE images ADD COLUMN basename_lower TEXT GENERATED ALWAYS AS (lower(basename(canonical_path))) VIRTUAL`,
		`ALTER TABLE image_paths ADD COLUMN basename_lower TEXT GENERATED ALWAYS AS (lower(basename(path))) VIRTUAL`,
		`ALTER TABLE images ADD COLUMN tag_count INTEGER NOT NULL DEFAULT 0`,
		`CREATE VIRTUAL TABLE image_basename_canonical_fts USING fts5(basename, tokenize='trigram', content='', contentless_delete=1)`,
		`CREATE VIRTUAL TABLE image_basename_alias_fts USING fts5(basename, image_id UNINDEXED, tokenize='trigram', content='', contentless_delete=1)`,
		`CREATE TRIGGER trg_image_basename_canonical_fts_ai AFTER INSERT ON images
			WHEN NEW.basename_lower != '' BEGIN
				INSERT OR REPLACE INTO image_basename_canonical_fts (rowid, basename) VALUES (NEW.id, NEW.basename_lower);
			END`,
		`CREATE TRIGGER trg_image_basename_canonical_fts_ad AFTER DELETE ON images BEGIN
			DELETE FROM image_basename_canonical_fts WHERE rowid = OLD.id;
		END`,
		`CREATE TRIGGER trg_image_basename_alias_fts_ai AFTER INSERT ON image_paths
			WHEN NEW.is_canonical = 0 AND NEW.basename_lower != '' BEGIN
				INSERT OR REPLACE INTO image_basename_alias_fts (rowid, basename, image_id)
				VALUES (NEW.id, NEW.basename_lower, NEW.image_id);
			END`,
		`CREATE TRIGGER trg_image_tags_count_ai AFTER INSERT ON image_tags BEGIN
			UPDATE images SET tag_count = tag_count + 1 WHERE id = NEW.image_id;
		END`,
		`INSERT INTO tags (id, name, category_id) VALUES (10, 'legacy', 1)`,
		`INSERT INTO images (id, sha256, canonical_path, folder_path, file_type, file_size, origin)
		 VALUES (1, 'legacy-sha', '/gallery/legacybook.epub', '', 'epub', 100, 'ingest')`,
		`INSERT INTO image_paths (image_id, path, is_canonical)
		 VALUES (1, '/gallery/legacyalias.epub', 0)`,
		`INSERT INTO image_tags (image_id, tag_id, tagger_name) VALUES (1, 10, 'user')`,
		`INSERT INTO works (id, uid, primary_file_id, original_language) VALUES (1, 'legacy-work', 1, 'ru')`,
		`INSERT INTO editions (id, uid, work_id, language, is_original) VALUES (1, 'legacy-edition', 1, 'ru', 1)`,
		`INSERT INTO work_files (file_id, work_id, edition_id, is_primary, is_format_primary, format, words, characters, chapters)
		 VALUES (1, 1, 1, 1, 1, 'epub', 100, 500, '1')`,
		`INSERT INTO book_metadata (image_id, title, language, words, characters, chapters)
		 VALUES (1, 'Legacy Book', 'ru', 100, 500, '1')`,
		`PRAGMA user_version = 20`,
	} {
		exec(stmt)
	}
	if err := Bootstrap(database); err != nil {
		t.Fatalf("bootstrap legacy library: %v", err)
	}

	// The old physical names are gone and every file_id column was renamed.
	for _, table := range []string{"images", "image_paths", "image_tags", "image_collections"} {
		var n int
		if err := database.Read.QueryRow(
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, table,
		).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("legacy table %q still exists", table)
		}
	}
	tables, err := QueryStrings(database.Read, `SELECT name FROM sqlite_master
		WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		cols, err := QueryStrings(database.Read, `SELECT name FROM pragma_table_info(?) WHERE name = 'image_id'`, table)
		if err != nil {
			t.Fatal(err)
		}
		if len(cols) > 0 {
			t.Errorf("table %q still has an image_id column", table)
		}
	}
	for _, table := range []string{"file_paths", "work_tags", "book_metadata", "comfyui_terms"} {
		cols, err := QueryStrings(database.Read, `SELECT name FROM pragma_table_info(?) WHERE name = 'file_id'`, table)
		if err != nil {
			t.Fatal(err)
		}
		if len(cols) != 1 {
			t.Errorf("table %q has %d file_id columns, want 1", table, len(cols))
		}
	}

	// The legacy row, its alias FTS entry, the pre-existing work and its
	// trigger-maintained tag count all survived the rename.
	var tagCount int
	if err := database.Read.QueryRow(`SELECT tag_count FROM files WHERE id = 1`).Scan(&tagCount); err != nil {
		t.Fatal(err)
	}
	if tagCount != 1 {
		t.Errorf("tag_count = %d, want 1", tagCount)
	}
	var primary int64
	if err := database.Read.QueryRow(`SELECT primary_file_id FROM works WHERE id = 1`).Scan(&primary); err != nil {
		t.Fatal(err)
	}
	if primary != 1 {
		t.Errorf("works.primary_file_id = %d, want 1", primary)
	}
	var aliasID int64
	if err := database.Read.QueryRow(
		`SELECT fp.file_id FROM file_paths fp
		 WHERE fp.id IN (SELECT rowid FROM file_basename_alias_fts WHERE file_basename_alias_fts MATCH 'legacyalias')`,
	).Scan(&aliasID); err != nil {
		t.Fatalf("legacy alias FTS lookup: %v", err)
	}
	if aliasID != 1 {
		t.Errorf("alias FTS file_id = %d, want 1", aliasID)
	}

	// Book metadata updates flow through the renamed triggers into work_files
	// and the work's original language.
	if _, err := database.Write.Exec(
		`UPDATE book_metadata SET language = 'en', words = 200, characters = 700, chapters = '2' WHERE file_id = 1`,
	); err != nil {
		t.Fatal(err)
	}
	var words, characters int64
	var chapters, language string
	if err := database.Read.QueryRow(
		`SELECT words, characters, chapters, language FROM work_files
		 JOIN editions ON editions.id = work_files.edition_id WHERE work_files.file_id = 1`,
	).Scan(&words, &characters, &chapters, &language); err != nil {
		t.Fatal(err)
	}
	if words != 200 || characters != 700 || chapters != "2" || language != "en" {
		t.Errorf("book update did not reach the work: words=%d characters=%d chapters=%q language=%q",
			words, characters, chapters, language)
	}

	// A new book file still auto-creates its work/edition/file through the
	// renamed insert triggers, and a book_metadata insert updates it.
	if _, err := database.Write.Exec(
		`INSERT INTO files (sha256, canonical_path, folder_path, file_type, file_size, origin)
		 VALUES ('new-sha', '/gallery/newbook.epub', '', 'epub', 42, 'ingest')`,
	); err != nil {
		t.Fatal(err)
	}
	var newID int64
	if err := database.Read.QueryRow(`SELECT id FROM files WHERE sha256 = 'new-sha'`).Scan(&newID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(
		`INSERT INTO book_metadata (file_id, title, language, words, characters, chapters)
		 VALUES (?, 'New Book', 'fr', 11, 22, '3')`, newID,
	); err != nil {
		t.Fatal(err)
	}
	var workID, editionID int64
	var newWords int64
	var format string
	if err := database.Read.QueryRow(
		`SELECT wf.work_id, wf.edition_id, wf.words, wf.format FROM work_files wf WHERE wf.file_id = ?`, newID,
	).Scan(&workID, &editionID, &newWords, &format); err != nil {
		t.Fatal(err)
	}
	if workID == 0 || editionID == 0 || newWords != 11 || format != "epub" {
		t.Errorf("new book work row = work %d edition %d words %d format %q", workID, editionID, newWords, format)
	}
	if _, err := database.Write.Exec(
		`INSERT INTO book_progress (file_id, locator_type, locator, percent) VALUES (?, 'cfi', 'x', 0.5)`, newID,
	); err != nil {
		t.Fatal(err)
	}
	var progressFile int64
	if err := database.Read.QueryRow(
		`SELECT last_file_id FROM edition_progress WHERE edition_id = ?`, editionID,
	).Scan(&progressFile); err != nil {
		t.Fatal(err)
	}
	if progressFile != newID {
		t.Errorf("edition_progress.last_file_id = %d, want %d", progressFile, newID)
	}

	// The old tag-count trigger was rewritten by the table/column rename;
	// the alias FTS triggers were recreated with file_id.
	if _, err := database.Write.Exec(`INSERT INTO tags (id, name, category_id) VALUES (11, 'fresh', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(
		`INSERT INTO work_tags (file_id, tag_id, tagger_name) VALUES (?, 11, 'user')`, newID,
	); err != nil {
		t.Fatal(err)
	}
	var newTagCount int
	if err := database.Read.QueryRow(`SELECT tag_count FROM files WHERE id = ?`, newID).Scan(&newTagCount); err != nil {
		t.Fatal(err)
	}
	if newTagCount != 1 {
		t.Errorf("new file tag_count = %d, want 1", newTagCount)
	}
	if _, err := database.Write.Exec(
		`INSERT INTO file_paths (file_id, path, is_canonical) VALUES (?, '/gallery/newalias.epub', 0)`, newID,
	); err != nil {
		t.Fatal(err)
	}
	var newAliasID int64
	if err := database.Read.QueryRow(
		`SELECT fp.file_id FROM file_paths fp
		 WHERE fp.id IN (SELECT rowid FROM file_basename_alias_fts WHERE file_basename_alias_fts MATCH 'newalias')`,
	).Scan(&newAliasID); err != nil {
		t.Fatalf("new alias FTS lookup: %v", err)
	}
	if newAliasID != newID {
		t.Errorf("new alias FTS file_id = %d, want %d", newAliasID, newID)
	}
	var canonicalID int64
	if err := database.Read.QueryRow(
		`SELECT rowid FROM file_basename_canonical_fts WHERE file_basename_canonical_fts MATCH 'newbook'`,
	).Scan(&canonicalID); err != nil {
		t.Fatalf("canonical FTS lookup: %v", err)
	}
	if canonicalID != newID {
		t.Errorf("canonical FTS rowid = %d, want %d", canonicalID, newID)
	}

	// Re-running Bootstrap on the migrated library must be a no-op, the
	// schema marker must advance, and the database must stay consistent.
	if err := Bootstrap(database); err != nil {
		t.Fatalf("re-bootstrap migrated library: %v", err)
	}
	var version int
	if err := database.Read.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != bootstrapSchemaVersion {
		t.Errorf("user_version = %d, want %d", version, bootstrapSchemaVersion)
	}
	var integrity string
	if err := database.Read.QueryRow(`PRAGMA integrity_check`).Scan(&integrity); err != nil {
		t.Fatal(err)
	}
	if integrity != "ok" {
		t.Errorf("integrity_check = %q", integrity)
	}
	if _, err := database.Read.Exec(`PRAGMA foreign_key_check`); err != nil {
		t.Errorf("foreign_key_check: %v", err)
	}
}
