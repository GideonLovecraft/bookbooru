package gallery

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestWalkGalleryFilesSkipsNonBookMedia(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "cover.jpg"), []byte{0xff, 0xd8, 0xff, 0xd9}, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "book.epub"), []byte("placeholder"), 0o644); err != nil {
		t.Fatal(err)
	}
	found, skips, err := walkGalleryFiles(context.Background(), NewBoundary(dir, nil, nil), 0, map[string]syncKnownEntry{})
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || filepath.Base(found[0].path) != "book.epub" {
		t.Fatalf("found = %#v, want only book.epub", found)
	}
	if _, ok := skips.files[filepath.Join(dir, "cover.jpg")]; !ok {
		t.Fatalf("cover.jpg not recorded as a skipped path: %#v", skips.files)
	}
}
