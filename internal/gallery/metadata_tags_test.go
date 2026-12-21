package gallery

import (
	"fmt"
	"path/filepath"
	"testing"

	"bookbooru/internal/db"
	"bookbooru/internal/models"
	"bookbooru/internal/tags"
)

func TestMetadataTagsResolveAliasesAndReplace(t *testing.T) {
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = database.Read.Close()
		_ = database.Write.Close()
	})
	if err := db.Bootstrap(database); err != nil {
		t.Fatal(err)
	}
	svc := tags.New(database, nil)
	h := Handle{Name: "test", GalleryPath: dir, DBPath: filepath.Join(dir, "library.db"), DB: database, TagSvc: svc}

	res, err := database.Write.Exec(
		`INSERT INTO files (sha256, canonical_path, folder_path, file_type, file_size, origin)
		 VALUES ('sha-meta', 'gallery/book.epub', '', 'epub', 10, 'test')`)
	if err != nil {
		t.Fatal(err)
	}
	fileID, _ := res.LastInsertId()
	if _, err := database.Write.Exec(
		`INSERT INTO book_metadata (file_id, title, author, series, year, language) VALUES (?, 'Book', 'Джо Аберкромби', 'The First Law', '2006', 'ru')`,
		fileID); err != nil {
		t.Fatal(err)
	}

	authorCat := mustCategory(t, database, "author")
	canon, err := svc.GetOrCreateTag("joe_abercrombie", authorCat)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateAlias("джо_аберкромби", authorCat, canon.ID); err != nil {
		t.Fatal(err)
	}

	if err := GenerateBookMetadataTags(h, fileID); err != nil {
		t.Fatal(err)
	}
	hasTag := func(tagID int64) bool {
		var n int
		_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_tags WHERE file_id = ? AND tag_id = ?`, fileID, tagID).Scan(&n)
		return n == 1
	}
	if !hasTag(canon.ID) {
		t.Fatalf("canonical author tag not attached")
	}
	var aliasID int64
	_ = database.Read.QueryRow(`SELECT id FROM tags WHERE name = 'джо_аберкромби' AND is_alias = 1`).Scan(&aliasID)
	if aliasID == 0 || hasTag(aliasID) {
		t.Fatalf("alias row should exist and not be attached directly (id=%d)", aliasID)
	}
	var yearID int64
	if err := database.Read.QueryRow(`SELECT t.id FROM tags t JOIN tag_categories c ON c.id = t.category_id
		WHERE c.name = 'year' AND t.name = '2006'`).Scan(&yearID); err != nil || !hasTag(yearID) {
		t.Fatalf("year tag not attached: %v", err)
	}
	var seriesID int64
	if err := database.Read.QueryRow(`SELECT t.id FROM tags t JOIN tag_categories c ON c.id = t.category_id
		WHERE c.name = 'series' AND t.name = 'the_first_law'`).Scan(&seriesID); err != nil || !hasTag(seriesID) {
		t.Fatalf("series tag not attached: %v", err)
	}
	var implications int
	if err := database.Read.QueryRow(`SELECT COUNT(*) FROM tag_implications ti
		JOIN tags p ON p.id = ti.parent_tag_id JOIN tag_categories pc ON pc.id = p.category_id
		JOIN tags i ON i.id = ti.implied_tag_id JOIN tag_categories ic ON ic.id = i.category_id
		WHERE pc.name = 'series' AND p.name = 'the_first_law' AND ic.name = 'author' AND i.id = ?`, canon.ID).
		Scan(&implications); err != nil || implications != 1 {
		t.Fatalf("series → author implication count=%d err=%v", implications, err)
	}
	var sources int
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_tag_sources WHERE file_id = ? AND tag_id = ? AND source = ?`,
		fileID, canon.ID, models.TagSourceMetadata).Scan(&sources)
	if sources != 1 {
		t.Fatalf("metadata ledger rows = %d", sources)
	}

	// Changing the metadata drops the old metadata-sourced tags and adds the
	// new canonical value.
	if _, err := database.Write.Exec(`UPDATE book_metadata SET author = 'Joe Abercrombie', year = '2007' WHERE file_id = ?`, fileID); err != nil {
		t.Fatal(err)
	}
	if err := GenerateBookMetadataTags(h, fileID); err != nil {
		t.Fatal(err)
	}
	if !hasTag(canon.ID) {
		t.Fatalf("canonical author tag lost after metadata refresh")
	}
	var oldYear int
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_tags WHERE file_id = ? AND tag_id = ?`, fileID, yearID).Scan(&oldYear)
	if oldYear != 0 {
		t.Fatalf("old year tag should be dropped, got %d", oldYear)
	}
	var newYear int
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_tags it JOIN tags t ON t.id = it.tag_id
		JOIN tag_categories c ON c.id = t.category_id WHERE it.file_id = ? AND c.name = 'year' AND t.name = '2007'`, fileID).Scan(&newYear)
	if newYear != 1 {
		t.Fatalf("new year tag missing: %d", newYear)
	}
}

func TestGhostMetadataTagAddedAndRemoved(t *testing.T) {
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = database.Read.Close()
		_ = database.Write.Close()
	})
	if err := db.Bootstrap(database); err != nil {
		t.Fatal(err)
	}
	svc := tags.New(database, nil)
	h := Handle{Name: "test", GalleryPath: dir, DBPath: filepath.Join(dir, "library.db"), DB: database, TagSvc: svc}

	res, err := database.Write.Exec(
		`INSERT INTO files (sha256, canonical_path, folder_path, file_type, file_size, is_ghost, origin)
		 VALUES ('sha-ghost', '', '', 'ghost', 0, 1, 'manual')`)
	if err != nil {
		t.Fatal(err)
	}
	fileID, _ := res.LastInsertId()
	if _, err := database.Write.Exec(`INSERT INTO book_metadata (file_id, title, author) VALUES (?, 'Ghost Book', 'Writer')`, fileID); err != nil {
		t.Fatal(err)
	}
	ghostTagCount := func() int {
		var n int
		if err := database.Read.QueryRow(`SELECT COUNT(*) FROM work_tags wt
			JOIN tags t ON t.id = wt.tag_id JOIN tag_categories c ON c.id = t.category_id
			WHERE wt.file_id = ? AND c.name = 'meta' AND t.name = 'ghost'`, fileID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if err := GenerateBookMetadataTags(h, fileID); err != nil {
		t.Fatal(err)
	}
	if got := ghostTagCount(); got != 1 {
		t.Fatalf("ghost metadata tag count = %d, want 1", got)
	}

	if _, err := database.Write.Exec(`UPDATE files SET is_ghost = 0, file_type = 'epub' WHERE id = ?`, fileID); err != nil {
		t.Fatal(err)
	}
	if err := GenerateBookMetadataTags(h, fileID); err != nil {
		t.Fatal(err)
	}
	if got := ghostTagCount(); got != 0 {
		t.Fatalf("ghost metadata tag count after attach = %d, want 0", got)
	}
}

func mustCategory(t *testing.T, database *db.DB, name string) int64 {
	t.Helper()
	var id int64
	if err := database.Read.QueryRow(`SELECT id FROM tag_categories WHERE name = ?`, name).Scan(&id); err != nil {
		t.Fatal(fmt.Errorf("category %q: %w", name, err))
	}
	return id
}
