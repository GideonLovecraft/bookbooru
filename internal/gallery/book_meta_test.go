package gallery

import (
	"path/filepath"
	"testing"

	"bookbooru/internal/book"
	"bookbooru/internal/db"
	"bookbooru/internal/models"
	"bookbooru/internal/tags"
)

func TestBookTagSource(t *testing.T) {
	cases := []struct {
		name  string
		extra map[string]any
		want  string
	}{
		{"local", nil, models.TagSourceBook},
		{"ao3", map[string]any{"ao3_id": 42}, models.TagSourceAO3},
		{"ranobelib", map[string]any{"ranobelib_id": 7}, models.TagSourceRanobeLIB},
		{"ffn", map[string]any{"ffn_id": 9}, models.TagSourceFFN},
		{"wattpad", map[string]any{"wattpad_id": "6315313"}, models.TagSourceWattpad},
		{"ficbook", map[string]any{"ficbook_id": "abc"}, models.TagSourceFicbook},
	}
	for _, tc := range cases {
		if got := bookTagSource(tc.extra); got != tc.want {
			t.Errorf("%s: bookTagSource = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestApplyBookTagsUsesDownloadSource(t *testing.T) {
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
	h := Handle{Name: "test", GalleryPath: dir, DBPath: filepath.Join(dir, "library.db"), DB: database, TagSvc: tags.New(database, nil)}
	res, err := database.Write.Exec(
		`INSERT INTO files (sha256, canonical_path, folder_path, file_type, file_size, origin)
		 VALUES ('sha-download', 'gallery/book.epub', '', 'epub', 10, 'test')`)
	if err != nil {
		t.Fatal(err)
	}
	fileID, _ := res.LastInsertId()

	tagsOut := []book.Tag{{Name: "Harry Potter", Category: "character"}}
	if err := ApplyBookTags(h, fileID, tagsOut, models.TagSourceAO3, "epub"); err != nil {
		t.Fatal(err)
	}
	sourceFor := func(name string) string {
		var source string
		if err := database.Read.QueryRow(
			`SELECT s.source FROM work_tag_sources s JOIN tags t ON t.id = s.tag_id
			 WHERE s.file_id = ? AND t.name = ? ORDER BY s.source LIMIT 1`, fileID, name,
		).Scan(&source); err != nil {
			t.Fatalf("source for %q: %v", name, err)
		}
		return source
	}
	metaCategory := func(name string) string {
		var category string
		if err := database.Read.QueryRow(
			`SELECT c.name FROM work_tags it JOIN tags t ON t.id = it.tag_id
			 JOIN tag_categories c ON c.id = t.category_id
			 WHERE it.file_id = ? AND t.name = ? LIMIT 1`, fileID, name,
		).Scan(&category); err != nil {
			t.Fatalf("category for %q: %v", name, err)
		}
		return category
	}
	if got := sourceFor("harry_potter"); got != models.TagSourceAO3 {
		t.Fatalf("AO3 tag source = %q, want %q", got, models.TagSourceAO3)
	}
	if got := sourceFor("epub"); got != models.TagSourceBook {
		t.Fatalf("format tag source = %q, want %q", got, models.TagSourceBook)
	}
	if got := sourceFor("ao3"); got != models.TagSourceAO3 {
		t.Fatalf("source tag source = %q, want %q", got, models.TagSourceAO3)
	}
	if got := metaCategory("epub"); got != "meta" {
		t.Fatalf("format tag category = %q, want meta", got)
	}
	if got := metaCategory("ao3"); got != "meta" {
		t.Fatalf("source tag category = %q, want meta", got)
	}

	if err := ApplyBookTags(h, fileID, []book.Tag{{Name: "Ranobe tag", Category: "general"}}, models.TagSourceRanobeLIB, "fb2"); err != nil {
		t.Fatal(err)
	}
	var old int
	if err := database.Read.QueryRow(
		`SELECT COUNT(*) FROM work_tags it JOIN tags t ON t.id = it.tag_id WHERE it.file_id = ? AND t.name = 'harry_potter'`, fileID,
	).Scan(&old); err != nil {
		t.Fatal(err)
	}
	if old != 0 {
		t.Fatalf("old AO3 tag survived refresh: %d", old)
	}
	if got := sourceFor("ranobe_tag"); got != models.TagSourceRanobeLIB {
		t.Fatalf("RanobeLIB tag source = %q, want %q", got, models.TagSourceRanobeLIB)
	}
	if got := sourceFor("fb2"); got != models.TagSourceBook {
		t.Fatalf("new format tag source = %q, want %q", got, models.TagSourceBook)
	}
	if got := sourceFor("ranobelib"); got != models.TagSourceRanobeLIB {
		t.Fatalf("RanobeLIB source tag source = %q, want %q", got, models.TagSourceRanobeLIB)
	}
	var oldSource int
	if err := database.Read.QueryRow(
		`SELECT COUNT(*) FROM work_tags it JOIN tags t ON t.id = it.tag_id
		 WHERE it.file_id = ? AND t.name = 'ao3'`, fileID,
	).Scan(&oldSource); err != nil {
		t.Fatal(err)
	}
	if oldSource != 0 {
		t.Fatalf("old AO3 source tag survived refresh: %d", oldSource)
	}
}
