package web

import (
	"os"
	"path/filepath"
	"testing"

	"bookbooru/internal/config"
	"bookbooru/internal/library"
)

func TestLibraryBookStatsGroupsByFirstRootFolder(t *testing.T) {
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
	for i, row := range []struct {
		path, fileType, folder string
		size                   int64
	}{
		{"root.epub", "epub", "", 100},
		{"AO3/deep/a.epub", "epub", "AO3", 200},
		{"AO3/deep/b.html", "html", "AO3/deep", 300},
		{"FanFiction.net/c.pdf", "pdf", "FanFiction.net", 50},
		{"AO3/ghost.epub", "ghost", "AO3", 999},
	} {
		if _, err := cx.DB.Write.Exec(`INSERT INTO files (sha256, canonical_path, folder_path, file_type, file_size, is_ghost, origin)
			VALUES (?, ?, ?, ?, ?, ?, 'test')`, "sha-"+string(rune('a'+i)), row.path, row.folder, row.fileType, row.size, map[bool]int{true: 1}[row.fileType == "ghost"]); err != nil {
			t.Fatal(err)
		}
	}
	stats := (&Server{}).collectLibraryBookStats(cx)
	if stats.Books != 4 || stats.Bytes != 650 {
		t.Fatalf("totals = %+v", stats)
	}
	if len(stats.Folders) != 3 {
		t.Fatalf("folders = %+v", stats.Folders)
	}
	want := map[string][2]int64{"": {1, 100}, "AO3": {2, 500}, "FanFiction.net": {1, 50}}
	for _, f := range stats.Folders {
		w := want[f.Folder]
		if int64(f.Books) != w[0] || f.Bytes != w[1] {
			t.Fatalf("folder %q = %d/%d, want %v", f.Folder, f.Books, f.Bytes, w)
		}
	}
}
