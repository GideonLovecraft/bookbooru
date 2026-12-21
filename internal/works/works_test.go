package works

import (
	"fmt"
	"path/filepath"
	"sync/atomic"
	"testing"

	"bookbooru/internal/db"
)

var testSHA atomic.Int64

func newTestDB(t *testing.T) *db.DB {
	t.Helper()
	dir := t.TempDir()
	database, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Bootstrap(database); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = database.Read.Close()
		_ = database.Write.Close()
	})
	return database
}

func addBook(t *testing.T, database *db.DB, fileType, title, author, language string) int64 {
	t.Helper()
	res, err := database.Write.Exec(
		`INSERT INTO files (sha256, canonical_path, folder_path, file_type, file_size, is_inbox, is_ghost, origin)
		 VALUES (?, ?, '', ?, 10, 0, 0, 'test')`,
		fmt.Sprintf("sha-%s-%s-%d", title, fileType, testSHA.Add(1)),
		filepath.Join("gallery", title+"."+fileType), fileType)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	if _, err := database.Write.Exec(
		`INSERT INTO book_metadata (file_id, title, author, language, year) VALUES (?, ?, ?, ?, '2020')`,
		id, title, author, language); err != nil {
		t.Fatal(err)
	}
	return id
}

func addGhost(t *testing.T, database *db.DB, title, author, language string) int64 {
	t.Helper()
	res, err := database.Write.Exec(
		`INSERT INTO files (sha256, canonical_path, folder_path, file_type, file_size, is_inbox, is_ghost, origin)
		 VALUES (?, '', '', 'ghost', 0, 0, 1, 'manual')`,
		fmt.Sprintf("ghost-test-%d", testSHA.Add(1)))
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	if _, err := database.Write.Exec(
		`INSERT INTO book_metadata (file_id, title, author, language) VALUES (?, ?, ?, ?)`,
		id, title, author, language); err != nil {
		t.Fatal(err)
	}
	return id
}

func addGhostMetaTag(t *testing.T, database *db.DB, fileID int64) int64 {
	t.Helper()
	var tagID, catID int64
	if err := database.Read.QueryRow(`SELECT id FROM tag_categories WHERE name = 'meta'`).Scan(&catID); err != nil {
		t.Fatal(err)
	}
	if err := database.Write.QueryRow(
		`INSERT INTO tags (name, category_id) VALUES ('ghost', ?)
		 ON CONFLICT(name, category_id) DO UPDATE SET name = name RETURNING id`, catID).Scan(&tagID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(
		`INSERT OR IGNORE INTO work_tags (file_id, tag_id, tagger_name) VALUES (?, ?, 'test')`, fileID, tagID); err != nil {
		t.Fatal(err)
	}
	return tagID
}

func addTag(t *testing.T, database *db.DB, fileID int64, name string) int64 {
	t.Helper()
	var tagID int64
	err := database.Write.QueryRow(
		`INSERT INTO tags (name, category_id) VALUES (?, (SELECT id FROM tag_categories WHERE name = 'general'))
		 ON CONFLICT(name, category_id) DO UPDATE SET name = name RETURNING id`, name).Scan(&tagID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(
		`INSERT OR IGNORE INTO work_tags (file_id, tag_id, tagger_name) VALUES (?, ?, 'test')`, fileID, tagID); err != nil {
		t.Fatal(err)
	}
	return tagID
}

func TestNewBookGetsWorkEditionFile(t *testing.T) {
	database := newTestDB(t)
	id := addBook(t, database, "epub", "Alpha", "Author", "ru")
	wk, err := ByFile(database, id)
	if err != nil {
		t.Fatal(err)
	}
	if wk.PrimaryFileID != id || len(wk.Files) != 1 || len(wk.Editions) != 1 {
		t.Fatalf("work = %+v", wk)
	}
	if wk.Editions[0].Language != "ru" || !wk.Editions[0].IsOriginal {
		t.Fatalf("edition = %+v", wk.Editions[0])
	}
	if wk.Files[0].Format != "epub" || !wk.Files[0].IsPrimary {
		t.Fatalf("file = %+v", wk.Files[0])
	}
}

func TestMergeSameLanguageAndBilingual(t *testing.T) {
	database := newTestDB(t)
	ru1 := addBook(t, database, "epub", "Русская книга", "Автор", "ru")
	ru2 := addBook(t, database, "epub", "Русская книга", "Автор", "ru")
	en := addBook(t, database, "pdf", "English Book", "Writer", "en")

	tagA := addTag(t, database, ru1, "fantasy")
	tagB := addTag(t, database, ru2, "adventure")
	if _, err := database.Write.Exec(`INSERT INTO work_shelves (file_id, name) VALUES (?, 'shelf1')`, ru2); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(`INSERT INTO work_reviews (file_id, body) VALUES (?, 'good')`, ru2); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(
		`INSERT INTO book_progress (file_id, locator_type, locator, percent) VALUES (?, 'cfi', 'x', 0.25)`, ru2); err != nil {
		t.Fatal(err)
	}

	target, err := ByFile(database, ru1)
	if err != nil {
		t.Fatal(err)
	}
	srcRu, _ := ByFile(database, ru2)
	srcEn, _ := ByFile(database, en)
	res, err := Merge(database, target.ID, []int64{srcRu.ID, srcEn.ID})
	if err != nil {
		t.Fatal(err)
	}
	if res.MovedFiles != 2 {
		t.Fatalf("moved = %d", res.MovedFiles)
	}
	wk, err := ByID(database, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(wk.Editions) != 2 {
		t.Fatalf("editions = %+v", wk.Editions)
	}
	if len(wk.Files) != 3 {
		t.Fatalf("files = %+v", wk.Files)
	}
	if wk.PrimaryFileID != ru1 {
		t.Fatalf("primary moved: %d", wk.PrimaryFileID)
	}
	// ru2 is a copy (ru1 already holds the EPUB format main).
	for _, f := range wk.Files {
		if f.FileID == ru2 && (f.IsPrimary || f.IsFormatPrimary) {
			t.Fatalf("ru2 should be a copy: %+v", f)
		}
		if f.FileID == en && f.Format != "pdf" {
			t.Fatalf("en file = %+v", f)
		}
	}
	// tags union on the target primary, source cleared
	for _, tagID := range []int64{tagA, tagB} {
		var n int
		if err := database.Read.QueryRow(`SELECT COUNT(*) FROM work_tags WHERE file_id = ? AND tag_id = ?`, ru1, tagID).Scan(&n); err != nil || n != 1 {
			t.Fatalf("target missing tag %d: n=%d err=%v", tagID, n, err)
		}
	}
	var srcTags int
	if err := database.Read.QueryRow(`SELECT COUNT(*) FROM work_tags WHERE file_id IN (?, ?)`, ru2, en).Scan(&srcTags); err != nil || srcTags != 0 {
		t.Fatalf("source tags remain: %d err=%v", srcTags, err)
	}
	var shelves, reviews int
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_shelves WHERE file_id = ? AND name = 'shelf1'`, ru1).Scan(&shelves)
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_reviews WHERE file_id = ?`, ru1).Scan(&reviews)
	if shelves != 1 || reviews != 1 {
		t.Fatalf("attachments shelves=%d reviews=%d", shelves, reviews)
	}
	// progress stays with the file and the edition summary exists
	var pct float64
	if err := database.Read.QueryRow(`SELECT percent FROM book_progress WHERE file_id = ?`, ru2).Scan(&pct); err != nil || pct != 0.25 {
		t.Fatalf("file progress = %v err=%v", pct, err)
	}
	var ep int
	if err := database.Read.QueryRow(`SELECT COUNT(*) FROM edition_progress WHERE edition_id = ?`, wk.Editions[0].ID).Scan(&ep); err != nil || ep != 1 {
		t.Fatalf("edition progress count=%d err=%v", ep, err)
	}
}

func TestSetPrimaryMovesMetadataAndTags(t *testing.T) {
	database := newTestDB(t)
	a := addBook(t, database, "epub", "Book A", "Author A", "ru")
	b := addBook(t, database, "pdf", "Книга Б", "Автор Б", "ru")
	target, _ := ByFile(database, a)
	src, _ := ByFile(database, b)
	if _, err := Merge(database, target.ID, []int64{src.ID}); err != nil {
		t.Fatal(err)
	}
	tag := addTag(t, database, a, "tag-a")
	if err := SetPrimary(database, target.ID, b); err != nil {
		t.Fatal(err)
	}
	wk, _ := ByID(database, target.ID)
	if wk.PrimaryFileID != b {
		t.Fatalf("primary = %d", wk.PrimaryFileID)
	}
	var title string
	if err := database.Read.QueryRow(`SELECT title FROM book_metadata WHERE file_id = ?`, b).Scan(&title); err != nil || title != "Book A" {
		t.Fatalf("metadata not carried: %q err=%v", title, err)
	}
	var n int
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_tags WHERE file_id = ? AND tag_id = ?`, b, tag).Scan(&n)
	if n != 1 {
		t.Fatalf("tag not carried: %d", n)
	}
}

func TestPrepareRemovePromotesAndCarries(t *testing.T) {
	database := newTestDB(t)
	a := addBook(t, database, "epub", "Book A", "Author A", "ru")
	b := addBook(t, database, "pdf", "Book B", "Author A", "ru")
	target, _ := ByFile(database, a)
	src, _ := ByFile(database, b)
	if _, err := Merge(database, target.ID, []int64{src.ID}); err != nil {
		t.Fatal(err)
	}
	tag := addTag(t, database, a, "tag-a")
	next, err := PrepareRemove(database, target.ID, a)
	if err != nil {
		t.Fatal(err)
	}
	if next != b {
		t.Fatalf("successor = %d", next)
	}
	wk, _ := ByID(database, target.ID)
	if wk.PrimaryFileID != b {
		t.Fatalf("primary = %d", wk.PrimaryFileID)
	}
	var n int
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_tags WHERE file_id = ? AND tag_id = ?`, b, tag).Scan(&n)
	if n != 1 {
		t.Fatalf("tag not carried: %d", n)
	}
	var title string
	if err := database.Read.QueryRow(`SELECT title FROM book_metadata WHERE file_id = ?`, b).Scan(&title); err != nil || title != "Book A" {
		t.Fatalf("metadata not carried: %q err=%v", title, err)
	}
}

func TestDetachFileAndEdition(t *testing.T) {
	database := newTestDB(t)
	ru1 := addBook(t, database, "epub", "Русская книга", "Автор", "ru")
	ru2 := addBook(t, database, "epub", "Русская книга", "Автор", "ru")
	en := addBook(t, database, "pdf", "English Book", "Writer", "en")
	target, _ := ByFile(database, ru1)
	srcRu, _ := ByFile(database, ru2)
	srcEn, _ := ByFile(database, en)
	if _, err := Merge(database, target.ID, []int64{srcRu.ID, srcEn.ID}); err != nil {
		t.Fatal(err)
	}
	addTag(t, database, ru1, "shared-tag")

	// Detach the Russian copy into its own work.
	neww, err := DetachFile(database, target.ID, ru2)
	if err != nil {
		t.Fatal(err)
	}
	nw, err := ByID(database, neww)
	if err != nil {
		t.Fatal(err)
	}
	if len(nw.Files) != 1 || nw.Files[0].FileID != ru2 || nw.PrimaryFileID != ru2 {
		t.Fatalf("detached work = %+v", nw)
	}
	if len(nw.Editions) != 1 || nw.Editions[0].Language != "ru" || !nw.Editions[0].IsOriginal {
		t.Fatalf("detached edition = %+v", nw.Editions)
	}
	var tags, oldTags int
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_tags WHERE file_id = ?`, ru2).Scan(&tags)
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_tags WHERE file_id = ?`, ru1).Scan(&oldTags)
	if tags == 0 || oldTags == 0 {
		t.Fatalf("detach must copy tags: new=%d old=%d", tags, oldTags)
	}

	// Detach the English edition into its own work.
	old, _ := ByID(database, target.ID)
	var enEdition int64
	for _, e := range old.Editions {
		if e.Language == "en" {
			enEdition = e.ID
		}
	}
	if enEdition == 0 {
		t.Fatalf("missing en edition: %+v", old.Editions)
	}
	enWorkID, err := DetachEdition(database, target.ID, enEdition)
	if err != nil {
		t.Fatal(err)
	}
	enWork, _ := ByID(database, enWorkID)
	if len(enWork.Editions) != 1 || enWork.Editions[0].Language != "en" {
		t.Fatalf("english work = %+v", enWork)
	}
	var title string
	_ = database.Read.QueryRow(`SELECT title FROM book_metadata WHERE file_id = ?`, en).Scan(&title)
	if title != "English Book" {
		t.Fatalf("english work title = %q", title)
	}
	old, _ = ByID(database, target.ID)
	if len(old.Editions) != 1 || old.Editions[0].Language != "ru" {
		t.Fatalf("old work editions = %+v", old.Editions)
	}
}

func TestAttachBySidecar(t *testing.T) {
	database := newTestDB(t)
	a := addBook(t, database, "epub", "Book", "Author", "ru")
	b := addBook(t, database, "epub", "Book", "Author", "ru")
	c := addBook(t, database, "epub", "Book EN", "Author", "en")
	d := addBook(t, database, "epub", "Adopted", "Author", "fr")
	wa, _ := ByFile(database, a)

	// Same work+edition UID: group the second file under the first work.
	if err := AttachBySidecar(database, b, wa.UID, wa.Editions[0].UID); err != nil {
		t.Fatal(err)
	}
	wb, _ := ByFile(database, b)
	if wb.ID != wa.ID {
		t.Fatalf("b work = %d, want %d", wb.ID, wa.ID)
	}
	if len(wb.Files) != 2 || len(wb.Editions) != 1 {
		t.Fatalf("after format attach: %+v", wb)
	}
	// Same work, new edition UID + language: translation edition keeps UID.
	if err := AttachBySidecar(database, c, wa.UID, "edition-en"); err != nil {
		t.Fatal(err)
	}
	wc, _ := ByFile(database, c)
	if len(wc.Editions) != 2 {
		t.Fatalf("editions after translation: %+v", wc.Editions)
	}
	en := wc.EditionForFile(c)
	if en == nil || en.Language != "en" || en.UID != "edition-en" {
		t.Fatalf("translation edition = %+v", en)
	}
	// Unknown work UID: adopt it on the current work.
	if err := AttachBySidecar(database, d, "work-adopted", "edition-adopted"); err != nil {
		t.Fatal(err)
	}
	wd, _ := ByFile(database, d)
	if wd.UID != "work-adopted" || wd.Editions[0].UID != "edition-adopted" {
		t.Fatalf("adopted work = %+v", wd)
	}
}

func TestDetachRestoresOwnMetadata(t *testing.T) {
	database := newTestDB(t)
	a := addBook(t, database, "epub", "Book A", "Author A", "ru")
	b := addBook(t, database, "epub", "Book B", "Author B", "ru")
	wa, _ := ByFile(database, a)
	wb, _ := ByFile(database, b)
	if _, err := Merge(database, wa.ID, []int64{wb.ID}); err != nil {
		t.Fatal(err)
	}
	newID, err := DetachFile(database, wa.ID, b)
	if err != nil {
		t.Fatal(err)
	}
	var ownTitle string
	if err := database.Read.QueryRow(`SELECT title FROM book_metadata WHERE file_id = ?`, b).Scan(&ownTitle); err != nil {
		t.Fatal(err)
	}
	if ownTitle != "Book B" {
		t.Fatalf("detached file should restore its own metadata, got %q", ownTitle)
	}
	var oldTitle string
	if err := database.Read.QueryRow(`SELECT title FROM book_metadata WHERE file_id = ?`, a).Scan(&oldTitle); err != nil {
		t.Fatal(err)
	}
	if oldTitle != "Book A" {
		t.Fatalf("old work title = %q, want Book A", oldTitle)
	}
	nw, err := ByID(database, newID)
	if err != nil || nw.PrimaryFileID != b {
		t.Fatalf("new work = %+v err=%v", nw, err)
	}
}

func TestMergeGhostIntoRealBookDropsGhost(t *testing.T) {
	database := newTestDB(t)
	real := addBook(t, database, "epub", "Real Book", "Writer", "en")
	ghost := addGhost(t, database, "Ghost Catalog Entry", "Ghost Writer", "en")
	wr, _ := ByFile(database, real)
	wg, _ := ByFile(database, ghost)
	ghostTag := addGhostMetaTag(t, database, ghost)
	keepTag := addTag(t, database, ghost, "kept-from-ghost")
	if _, err := database.Write.Exec(`INSERT INTO work_reviews (file_id, body) VALUES (?, 'kept review')`, ghost); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write.Exec(`INSERT INTO work_shelves (file_id, name) VALUES (?, 'kept-shelf')`, ghost); err != nil {
		t.Fatal(err)
	}

	res, err := Merge(database, wr.ID, []int64{wg.ID})
	if err != nil {
		t.Fatal(err)
	}
	if res.MovedFiles != 0 {
		t.Fatalf("ghost counted as a moved file: %d", res.MovedFiles)
	}
	wk, err := ByID(database, wr.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(wk.Files) != 1 || wk.Files[0].FileID != real || wk.Files[0].Image.IsGhost {
		t.Fatalf("target files = %+v", wk.Files)
	}
	var ghosts, works int
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM files WHERE is_ghost = 1`).Scan(&ghosts)
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM works WHERE id = ?`, wg.ID).Scan(&works)
	if ghosts != 0 || works != 0 {
		t.Fatalf("ghost remains: files=%d works=%d", ghosts, works)
	}
	var ghostTagCount, keepTagCount, reviews, shelves int
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_tags WHERE file_id = ? AND tag_id = ?`, real, ghostTag).Scan(&ghostTagCount)
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_tags WHERE file_id = ? AND tag_id = ?`, real, keepTag).Scan(&keepTagCount)
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_reviews WHERE file_id = ?`, real).Scan(&reviews)
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_shelves WHERE file_id = ? AND name = 'kept-shelf'`, real).Scan(&shelves)
	if ghostTagCount != 0 || keepTagCount != 1 || reviews != 1 || shelves != 1 {
		t.Fatalf("merged ghost attachments: meta=%d keep=%d reviews=%d shelves=%d", ghostTagCount, keepTagCount, reviews, shelves)
	}
}

func TestMergeRealFileIntoGhostPromotesReal(t *testing.T) {
	database := newTestDB(t)
	ghost := addGhost(t, database, "Curated Title", "Curated Author", "ru")
	real := addBook(t, database, "epub", "File Title", "File Author", "en")
	wg, _ := ByFile(database, ghost)
	wr, _ := ByFile(database, real)
	ghostTag := addGhostMetaTag(t, database, ghost)
	keepTag := addTag(t, database, ghost, "kept-from-ghost")

	res, err := Merge(database, wg.ID, []int64{wr.ID})
	if err != nil {
		t.Fatal(err)
	}
	if res.MovedFiles != 1 {
		t.Fatalf("moved files = %d", res.MovedFiles)
	}
	wk, err := ByID(database, wg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if wk.PrimaryFileID != real || len(wk.Files) != 1 || wk.Files[0].FileID != real || wk.Files[0].Image.IsGhost {
		t.Fatalf("promoted work = %+v", wk)
	}
	if wk.OriginalLanguage != "en" || len(wk.Editions) != 1 || wk.Editions[0].Language != "en" || !wk.Editions[0].IsOriginal {
		t.Fatalf("promoted editions = %+v original=%q", wk.Editions, wk.OriginalLanguage)
	}
	var title, author string
	if err := database.Read.QueryRow(`SELECT title, author FROM book_metadata WHERE file_id = ?`, real).Scan(&title, &author); err != nil {
		t.Fatal(err)
	}
	if title != "Curated Title" || author != "Curated Author" {
		t.Fatalf("ghost metadata lost: title=%q author=%q", title, author)
	}
	var ghosts, ghostTagCount, keepTagCount int
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM files WHERE is_ghost = 1`).Scan(&ghosts)
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_tags WHERE file_id = ? AND tag_id = ?`, real, ghostTag).Scan(&ghostTagCount)
	_ = database.Read.QueryRow(`SELECT COUNT(*) FROM work_tags WHERE file_id = ? AND tag_id = ?`, real, keepTag).Scan(&keepTagCount)
	if ghosts != 0 || ghostTagCount != 0 || keepTagCount != 1 {
		t.Fatalf("after promotion: ghosts=%d meta=%d keep=%d", ghosts, ghostTagCount, keepTagCount)
	}
}
