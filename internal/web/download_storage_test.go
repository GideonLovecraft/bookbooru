package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"bookbooru/internal/book"
	"bookbooru/internal/config"
	"bookbooru/internal/library"
)

func TestCommitDownloadedBookKeepsMetadataInDBAndRemovesSidecar(t *testing.T) {
	dir := t.TempDir()
	galleryDir := filepath.Join(dir, "gallery")
	if err := os.MkdirAll(galleryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cx, err := library.Open(config.Gallery{
		Name: "test", GalleryPath: galleryDir,
		DBPath: filepath.Join(dir, "library.db"), ThumbnailsPath: filepath.Join(dir, "thumbs"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cx.Close()
	req := downloadRequest{Source: "ao3", Gallery: "test", GalleryDir: galleryDir}
	path := filepath.Join(downloadDestinationDir(req), "Author - Title - ao3_42.html")
	meta := book.Metadata{
		Title: "Database Title", Author: "Author", Type: book.TypeFanfiction,
		Source: "https://archiveofourown.org/works/42",
		Extra: map[string]any{
			"ao3_id": 42, "ao3_format": "html", "ao3_tags": []string{"Fluff", "First Kiss"},
		},
		Tags: []book.Tag{{Name: "Fluff", Category: "general"}, {Name: "First Kiss", Category: "relationship"}},
	}
	data := []byte("<html><head><title>Embedded Title</title></head><body><p>Story</p></body></html>")
	if err := commitDownloadedBookInGallery(cx, path, data, meta); err != nil {
		t.Fatal(err)
	}
	if got := filepath.Base(filepath.Dir(path)); got != "AO3" {
		t.Fatalf("download folder = %q, want AO3", got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("book missing after commit: %v", err)
	}
	if _, err := os.Stat(book.SidecarPath(path)); !os.IsNotExist(err) {
		t.Fatalf("sidecar left behind: %v", err)
	}
	var fileID int64
	var title, source, rawExtra string
	var metaMtime float64
	if err := cx.DB.Read.QueryRow(`SELECT f.id, bm.title, bm.source, bm.extra, f.meta_mtime
		FROM files f JOIN book_metadata bm ON bm.file_id = f.id
		WHERE f.canonical_path = ?`, path).Scan(&fileID, &title, &source, &rawExtra, &metaMtime); err != nil {
		t.Fatal(err)
	}
	if title != "Database Title" || source != meta.Source || metaMtime != 0 {
		t.Fatalf("stored title=%q source=%q meta_mtime=%v", title, source, metaMtime)
	}
	var extra map[string]any
	if err := json.Unmarshal([]byte(rawExtra), &extra); err != nil {
		t.Fatal(err)
	}
	if extraInt64Value(extra, "ao3_id") != 42 {
		t.Fatalf("stored extra = %v", extra)
	}
	var tagCount int
	if err := cx.DB.Read.QueryRow(`SELECT COUNT(*) FROM work_tag_sources s
		JOIN tags t ON t.id = s.tag_id JOIN tag_categories c ON c.id = t.category_id
		WHERE s.file_id = ? AND s.source = 'ao3' AND c.name <> 'meta'`, fileID).Scan(&tagCount); err != nil {
		t.Fatal(err)
	}
	if tagCount != 2 {
		t.Fatalf("AO3 source tags = %d, want 2", tagCount)
	}
}

func TestDownloadLoaderFolders(t *testing.T) {
	want := map[string]string{
		"ao3": "AO3", "ffn": "FanFiction.net", "wattpad": "Wattpad",
		"ficbook": "Ficbook", "ranobelib": "RanobeLIB",
	}
	for source, folder := range want {
		if got := downloadLoaderFolder(source); got != folder {
			t.Fatalf("downloadLoaderFolder(%q) = %q, want %q", source, got, folder)
		}
		req := downloadRequest{GalleryDir: filepath.Join("gallery"), Source: source}
		if got := downloadDestinationDir(req); filepath.Base(got) != folder {
			t.Fatalf("downloadDestinationDir(%q) = %q", source, got)
		}
	}
}

func TestCleanupOrphanDownloaderSidecars(t *testing.T) {
	dir := t.TempDir()
	downloaded := filepath.Join(dir, "downloaded.json")
	manual := filepath.Join(dir, "manual.json")
	if err := os.WriteFile(downloaded, []byte(`{"title":"Old download","extra":{"ao3_id":42}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manual, []byte(`{"title":"My manual metadata"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := cleanupOrphanDownloaderSidecars(dir); got != 1 {
		t.Fatalf("removed = %d, want 1", got)
	}
	if _, err := os.Stat(downloaded); !os.IsNotExist(err) {
		t.Fatalf("downloader sidecar remains: %v", err)
	}
	if _, err := os.Stat(manual); err != nil {
		t.Fatalf("manual JSON was removed: %v", err)
	}
}
