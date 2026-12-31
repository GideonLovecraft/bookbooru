package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bookbooru/internal/book"
	"bookbooru/internal/config"
	"bookbooru/internal/jobs"
)

func TestGalleryHTMXSortRendersInlineSidebar(t *testing.T) {
	root := t.TempDir()
	galleryDir := filepath.Join(root, "gallery")
	if err := os.MkdirAll(galleryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Server.Language = "en"
	cfg.Paths.DataPath = filepath.Join(root, "data")
	cfg.Paths.ModelPath = filepath.Join(root, "data", "models")
	cfg.Galleries = []config.Gallery{{Name: "default", GalleryPath: galleryDir}}
	cfg.DefaultGallery = "default"
	dbPath, thumbnailsPath := cfg.DerivePaths("default")
	cfg.Galleries[0].DBPath = dbPath
	cfg.Galleries[0].ThumbnailsPath = thumbnailsPath

	srv, err := NewServer(cfg, filepath.Join(root, "bookbooru.toml"), jobs.NewManager(), Desktop{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	cx := srv.active()
	if cx == nil {
		t.Fatal("no active gallery")
	}

	path := filepath.Join(cx.GalleryPath, "Sort Test.html")
	meta := book.Metadata{
		Title: "Sort Test", Author: "Sort Author", Type: book.TypeNovel,
		Tags: []book.Tag{{Name: "sidebar_test_tag", Category: "general"}},
	}
	data := []byte("<html><head><title>Sort Test</title></head><body><p>A test book.</p></body></html>")
	if err := commitDownloadedBookInGallery(cx, path, data, meta); err != nil {
		t.Fatal(err)
	}
	var tags int
	if err := cx.DB.Read.QueryRow(
		`SELECT COUNT(*) FROM work_tags wt JOIN files f ON f.id = wt.file_id WHERE f.canonical_path = ?`, path,
	).Scan(&tags); err != nil {
		t.Fatal(err)
	}
	if tags == 0 {
		t.Fatal("test book was seeded without any tags")
	}

	req := httptest.NewRequest(http.MethodGet, "/?sort=title&order=asc", nil)
	req.Header.Set("HX-Request", "true")
	req.Header.Set("HX-Target", "gallery-grid")
	w := httptest.NewRecorder()
	srv.galleryHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("sort request status = %d, body = %q", w.Code, w.Body.String())
	}
	body := w.Body.String()
	for _, want := range []string{
		`data-sort="title"`,
		`id="tag-groups"`,
		`data-name="sidebar_test_tag"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("sort response missing %q", want)
		}
	}
}
