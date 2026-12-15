package galleryio

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"bookbooru/internal/db"
	"bookbooru/internal/gallery"
)

func newTestDB(t *testing.T) (*db.DB, gallery.Handle) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	database, err := db.Open(path)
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
	return database, gallery.Handle{
		Name:           "test",
		GalleryPath:    dir,
		ThumbnailsPath: dir,
		DBPath:         path,
		DB:             database,
	}
}

func TestExportOmitsRetiredRelationSections(t *testing.T) {
	_, h := newTestDB(t)
	var buf bytes.Buffer
	if err := ExportGalleryJSON(h, &buf, nil); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{
		"collection_find_relations", "dup_groups", "dup_group_members",
		"alt_groups", "alt_group_members", "version_edges",
		"derivative_edges", "not_related_pairs",
	} {
		if strings.Contains(buf.String(), `"`+key+`"`) {
			t.Errorf("new export still carries retired section %q", key)
		}
	}
}

func TestLoadExportIgnoresRetiredRelationSections(t *testing.T) {
	database, _ := newTestDB(t)
	doc := `{
		"version": 18,
		"gallery_name": "old",
		"gallery_path": "",
		"tag_categories": [],
		"tags": [],
		"tag_implications": [],
		"files": [],
		"work_shelves": [],
		"collection_find_relations": [{"name": "Shelf"}],
		"dup_groups": [{"id": 1, "original_file_id": 1, "created_at": ""}],
		"dup_group_members": [{"file_id": 1, "group_id": 1, "created_at": ""}],
		"alt_groups": [{"id": 1, "created_at": ""}],
		"alt_group_members": [{"file_id": 1, "group_id": 1, "created_at": ""}],
		"version_edges": [{"child_file_id": 1, "parent_file_id": 2, "created_at": ""}],
		"derivative_edges": [{"derivative_file_id": 2, "source_file_id": 1, "created_at": ""}],
		"not_related_pairs": [{"a_file_id": 1, "b_file_id": 2, "created_at": ""}],
		"saved_searches": []
	}`
	if err := loadExportStream(database, strings.NewReader(doc)); err != nil {
		t.Fatalf("loading an older export: %v", err)
	}
}

func TestLoadExportRejectsPreV18(t *testing.T) {
	database, _ := newTestDB(t)
	doc := `{"version":17,"files":[]}`
	if err := loadExportStream(database, strings.NewReader(doc)); err == nil {
		t.Fatal("pre-v18 export should be refused, not silently imported")
	}
}
