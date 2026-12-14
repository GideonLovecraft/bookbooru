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
			`INSERT INTO images (sha256, canonical_path, folder_path, file_type, file_size, is_inbox, is_ghost, origin)
			 VALUES (?, ?, '', 'epub', 10, 0, 0, 'test')`, sha, title+".epub")
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		if _, err := database.Write.Exec(
			`INSERT INTO book_metadata (image_id, title, author, language) VALUES (?, ?, 'Author', 'ru')`,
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
	if _, err := database.Write.Exec(`INSERT INTO book_reviews (image_id, body) VALUES (?, 'note')`, a); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := ExportGalleryJSON(h, &buf, nil); err != nil {
		t.Fatal(err)
	}
	doc := buf.String()
	for _, key := range []string{"works", "editions", "work_files", "book_metadata", "book_reviews"} {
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
	_ = dest.Read.QueryRow(`SELECT COUNT(*) FROM book_reviews`).Scan(&reviewsN)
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
}
