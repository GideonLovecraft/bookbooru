package db

import (
	"path/filepath"
	"testing"
)

func TestBootstrapDropsRetiredRelationStack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.db")
	database, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = database.Read.Close()
		_ = database.Write.Close()
	})

	if err := Bootstrap(database); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(
		`INSERT INTO images (sha256, canonical_path, folder_path, file_type, file_size, origin)
		 VALUES ('old-sha', 'gallery/old.epub', '', 'epub', 10, 'ingest')`,
	); err != nil {
		t.Fatal(err)
	}

	// Put the library back on the last marker and restore the retired graph
	// and the triggers the previous release left on surviving tables.
	setup := []string{
		`CREATE TABLE potential_relation_pairs (a_image_id INTEGER, b_image_id INTEGER, max_rating_rank INTEGER, collection_hidden INTEGER)`,
		`CREATE TABLE collection_find_relations (name TEXT)`,
		`CREATE TABLE dup_group_members (image_id INTEGER PRIMARY KEY, group_id INTEGER)`,
		`CREATE TABLE alt_group_members (image_id INTEGER PRIMARY KEY, group_id INTEGER)`,
		`CREATE TABLE dup_groups (id INTEGER PRIMARY KEY, original_image_id INTEGER)`,
		`CREATE TABLE alt_groups (id INTEGER PRIMARY KEY)`,
		`CREATE TABLE version_edges (child_image_id INTEGER PRIMARY KEY, parent_image_id INTEGER)`,
		`CREATE TABLE derivative_edges (derivative_image_id INTEGER, source_image_id INTEGER, PRIMARY KEY (derivative_image_id, source_image_id))`,
		`CREATE TABLE not_related_pairs (a_image_id INTEGER, b_image_id INTEGER, PRIMARY KEY (a_image_id, b_image_id))`,
		`CREATE TABLE relation_session (id INTEGER PRIMARY KEY)`,
		`CREATE TRIGGER trg_images_pairs_rank_au AFTER UPDATE OF rating_rank ON images BEGIN
			UPDATE potential_relation_pairs SET max_rating_rank = NEW.rating_rank WHERE b_image_id = NEW.id;
		END`,
		`CREATE TRIGGER trg_image_collections_pairs_ai AFTER INSERT ON image_collections BEGIN
			UPDATE potential_relation_pairs SET collection_hidden = 1 WHERE a_image_id = NEW.image_id;
		END`,
		`PRAGMA user_version = 19`,
	}
	for _, stmt := range setup {
		if _, err := database.Write.Exec(stmt); err != nil {
			t.Fatalf("setup %q: %v", stmt, err)
		}
	}

	if err := Bootstrap(database); err != nil {
		t.Fatalf("migrating old library: %v", err)
	}

	for _, table := range relationTables {
		var n int
		if err := database.Read.QueryRow(
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, table,
		).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("retired table %q still exists", table)
		}
	}
	for _, trigger := range []string{"trg_images_pairs_rank_au", "trg_image_collections_pairs_ai"} {
		var n int
		if err := database.Read.QueryRow(
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'trigger' AND name = ?`, trigger,
		).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("retired trigger %q still exists", trigger)
		}
	}
	var live int
	if err := database.Read.QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'trigger' AND name = 'trg_image_collections_count_ai'`,
	).Scan(&live); err != nil {
		t.Fatal(err)
	}
	if live != 1 {
		t.Errorf("a surviving trigger was dropped")
	}
	var version int
	if err := database.Read.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != bootstrapSchemaVersion {
		t.Errorf("user_version = %d, want %d", version, bootstrapSchemaVersion)
	}

	// A surviving-table trigger that referenced the retired tables must no
	// longer break the writes it used to hook.
	if _, err := database.Write.Exec(`UPDATE images SET rating_rank = rating_rank WHERE sha256 = 'old-sha'`); err != nil {
		t.Fatalf("update images after drop: %v", err)
	}
	if _, err := database.Write.Exec(
		`INSERT INTO image_collections (image_id, name) SELECT id, 'Shelf' FROM images WHERE sha256 = 'old-sha'`,
	); err != nil {
		t.Fatalf("insert image_collections after drop: %v", err)
	}
	if _, err := database.Write.Exec(`UPDATE image_collections SET name = 'Shelf 2'`); err != nil {
		t.Fatalf("rename collection after drop: %v", err)
	}

	// Re-running bootstrap on the migrated library must stay a no-op.
	if err := Bootstrap(database); err != nil {
		t.Fatalf("re-bootstrap migrated library: %v", err)
	}
}
