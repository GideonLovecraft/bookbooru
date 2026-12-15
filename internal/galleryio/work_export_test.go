package galleryio

import (
	"bytes"
	"strings"
	"testing"

	"bookbooru/internal/db"
	"bookbooru/internal/works"
)

func TestExportImportPreservesWorkGrouping(t *testing.T) {
	database, h := newTestDB(t)
	insert := func(sha, title string) int64 {
		res, err := database.Write.Exec(
			`INSERT INTO files (sha256, canonical_path, folder_path, file_type, file_size, is_inbox, is_ghost, origin)
			 VALUES (?, ?, '', 'epub', 10, 0, 0, 'test')`, sha, title+".epub")
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		if _, err := database.Write.Exec(
			`INSERT INTO book_metadata (file_id, title, author, language) VALUES (?, ?, 'Author', 'ru')`,
			id, title); err != nil {
			t.Fatal(err)
		}
		return id
	}
	a := insert("sha-a", "Alpha")
	b := insert("sha-b", "Alpha")
	wa, _ := works.ByFile(database, a)
	wb, _ := works.ByFile(database, b)
	if _, err := works.Merge(database, wa.ID, []int64{wb.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(`INSERT INTO work_reviews (file_id, body) VALUES (?, 'note')`, a); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(
		`INSERT INTO file_paths (file_id, path, is_canonical, created_unix) VALUES (?, 'Alpha.epub', 1, 42)`, a); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(
		`INSERT INTO saved_searches (name, query, pinned) VALUES ('Pinned search', 'epub', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(
		`INSERT INTO comfyui_metadata (file_id, terms_version) VALUES (?, 7)`, a); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(`UPDATE files SET read_state = 'reading', meta_mtime = 123.5 WHERE id = ?`, a); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(`UPDATE files SET is_ghost = 1 WHERE id = ?`, b); err != nil {
		t.Fatal(err)
	}
	var generalID int64
	if err := database.Read.QueryRow(`SELECT id FROM tag_categories WHERE name = 'general'`).Scan(&generalID); err != nil {
		t.Fatal(err)
	}
	var tagID int64
	if err := database.Write.QueryRow(
		`INSERT INTO tags (name, category_id) VALUES ('testtag', ?) RETURNING id`, generalID).Scan(&tagID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(
		`INSERT INTO work_tags (file_id, tag_id) VALUES (?, ?)`, a, tagID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(
		`INSERT INTO work_tag_sources (file_id, tag_id, source) VALUES (?, ?, 'user')`, a, tagID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(
		`INSERT INTO work_shelves (file_id, name, position) VALUES (?, 'Test shelf', 0)`, a); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := ExportGalleryJSON(h, &buf, nil); err != nil {
		t.Fatal(err)
	}
	doc := buf.String()
	for _, key := range []string{"works", "editions", "work_files", "book_metadata", "work_reviews"} {
		if !strings.Contains(doc, `"`+key+`"`) {
			t.Errorf("export missing %q", key)
		}
	}

	// A second library imports the document with the work triggers dropped,
	// then Bootstraps to recreate them.
	dest, _ := newTestDB(t)
	if err := db.DropWorkModelTriggers(dest); err != nil {
		t.Fatal(err)
	}
	if err := loadExportStream(dest, strings.NewReader(doc)); err != nil {
		t.Fatal(err)
	}
	if err := db.Bootstrap(dest); err != nil {
		t.Fatal(err)
	}
	var worksN, editionsN, filesN, booksN, reviewsN int
	_ = dest.Read.QueryRow(`SELECT COUNT(*) FROM works`).Scan(&worksN)
	_ = dest.Read.QueryRow(`SELECT COUNT(*) FROM editions`).Scan(&editionsN)
	_ = dest.Read.QueryRow(`SELECT COUNT(*) FROM work_files`).Scan(&filesN)
	_ = dest.Read.QueryRow(`SELECT COUNT(*) FROM book_metadata`).Scan(&booksN)
	_ = dest.Read.QueryRow(`SELECT COUNT(*) FROM work_reviews`).Scan(&reviewsN)
	if worksN != 1 || editionsN != 1 || filesN != 2 || booksN != 2 || reviewsN != 1 {
		t.Fatalf("imported grouping works=%d editions=%d files=%d books=%d reviews=%d",
			worksN, editionsN, filesN, booksN, reviewsN)
	}
	var primary, other int
	_ = dest.Read.QueryRow(`SELECT COUNT(*) FROM work_files WHERE is_primary = 1`).Scan(&primary)
	_ = dest.Read.QueryRow(`SELECT COUNT(*) FROM work_files WHERE is_primary = 0`).Scan(&other)
	if primary != 1 || other != 1 {
		t.Fatalf("primary/copy = %d/%d", primary, other)
	}
	var readState string
	var metaMtime float64
	var ghost int
	if err := dest.Read.QueryRow(`SELECT read_state, meta_mtime FROM files WHERE id = ?`, a).Scan(&readState, &metaMtime); err != nil {
		t.Fatal(err)
	}
	if readState != "reading" || metaMtime != 123.5 {
		t.Fatalf("read_state/meta_mtime = %q/%v", readState, metaMtime)
	}
	if err := dest.Read.QueryRow(`SELECT is_ghost FROM files WHERE id = ?`, b).Scan(&ghost); err != nil || ghost != 1 {
		t.Fatalf("is_ghost = %d err=%v", ghost, err)
	}
	var createdUnix, pinned, termsVersion int64
	if err := dest.Read.QueryRow(`SELECT created_unix FROM file_paths WHERE file_id = ?`, a).Scan(&createdUnix); err != nil || createdUnix != 42 {
		t.Fatalf("created_unix = %d err=%v", createdUnix, err)
	}
	if err := dest.Read.QueryRow(`SELECT pinned FROM saved_searches`).Scan(&pinned); err != nil || pinned != 1 {
		t.Fatalf("pinned = %d err=%v", pinned, err)
	}
	if err := dest.Read.QueryRow(`SELECT terms_version FROM comfyui_metadata WHERE file_id = ?`, a).Scan(&termsVersion); err != nil || termsVersion != 7 {
		t.Fatalf("terms_version = %d err=%v", termsVersion, err)
	}
	var tags, sources, shelves, fts int
	_ = dest.Read.QueryRow(`SELECT COUNT(*) FROM work_tags WHERE file_id = ?`, a).Scan(&tags)
	_ = dest.Read.QueryRow(`SELECT COUNT(*) FROM work_tag_sources WHERE file_id = ?`, a).Scan(&sources)
	_ = dest.Read.QueryRow(`SELECT COUNT(*) FROM work_shelves WHERE file_id = ?`, a).Scan(&shelves)
	_ = dest.Read.QueryRow(`SELECT COUNT(*) FROM file_basename_canonical_fts WHERE file_basename_canonical_fts MATCH 'alpha'`).Scan(&fts)
	if tags != 1 || sources != 1 || shelves != 1 || fts == 0 {
		t.Fatalf("tags=%d sources=%d shelves=%d fts=%d", tags, sources, shelves, fts)
	}
}
