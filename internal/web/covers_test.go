package web

import (
	"bytes"
	"image"
	_ "image/jpeg"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"bookbooru/internal/config"
	"bookbooru/internal/gallery"
	"bookbooru/internal/library"
)

func TestDefaultCoverAssetsAndTagNormalization(t *testing.T) {
	entries, err := fs.ReadDir(defaultCoverAssets, "cover_defaults")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 4 {
		t.Fatalf("embedded cover assets = %d, want 4", len(entries))
	}
	for _, entry := range entries {
		data, err := defaultCoverAssets.ReadFile("cover_defaults/" + entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s: %v", entry.Name(), err)
		}
		if cfg.Width != 300 || cfg.Height != 450 {
			t.Fatalf("%s = %dx%d, want 300x450", entry.Name(), cfg.Width, cfg.Height)
		}
	}
	got, err := normalizeCoverTag(" Fandom: Harry Potter - J. K. Rowling ")
	if err != nil {
		t.Fatal(err)
	}
	if got != "fandom:harry_potter_-_j._k._rowling" {
		t.Fatalf("normalized tag = %q", got)
	}
	targets, err := normalizeCoverTags("fandom:harry_potter_-_j._k._rowling, general:shared_cover; fandom:harry_potter_-_j._k._rowling")
	if err != nil {
		t.Fatal(err)
	}
	wantTargets := []string{"fandom:harry_potter_-_j._k._rowling", "general:shared_cover"}
	if len(targets) != len(wantTargets) || targets[0] != wantTargets[0] || targets[1] != wantTargets[1] {
		t.Fatalf("normalized tags = %v, want %v", targets, wantTargets)
	}
	targets, err = normalizeCoverTags("Fandom:Harry Potter - J. K. Rowling, general:shared cover")
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != len(wantTargets) || targets[0] != wantTargets[0] || targets[1] != "general:shared_cover" {
		t.Fatalf("spaced tag names = %v", targets)
	}
}

func TestCoverAssignmentViewsStableOrder(t *testing.T) {
	input := []config.CoverAssignment{
		{Kind: coverKindTag, Target: "general:a"},
		{Kind: coverKindLoader},
		{Kind: coverKindGhost},
		{Kind: coverKindTag, Target: "general:b"},
		{Kind: coverKindDefault},
	}
	got := coverAssignmentViews(input)
	wantKinds := []string{coverKindGhost, coverKindDefault, coverKindLoader, coverKindTag, coverKindTag}
	wantIndexes := []int{2, 4, 1, 0, 3}
	for i := range got {
		if got[i].Kind != wantKinds[i] || got[i].Index != wantIndexes[i] {
			t.Fatalf("view %d = %+v, want kind=%s index=%d", i, got[i], wantKinds[i], wantIndexes[i])
		}
	}
}

func TestCoverFallbackPriority(t *testing.T) {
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
	cfg := &config.Config{Paths: config.PathsConfig{DataPath: dir}}
	cfg.Covers.Assignments = []config.CoverAssignment{
		{Kind: coverKindGhost, Image: "ghost.jpg"},
		{Kind: coverKindDefault, Image: "default.jpg"},
		{Kind: coverKindLoader, Image: "loader.jpg"},
		{Kind: coverKindTag, Targets: []string{"fandom:harry_potter_-_j._k._rowling", "general:shared_cover"}, Image: "tag.jpg"},
	}
	s := &Server{cfg: cfg}
	if err := os.MkdirAll(s.coversDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"ghost.jpg", "default.jpg", "loader.jpg", "tag.jpg"} {
		if err := os.WriteFile(filepath.Join(s.coversDir(), name), []byte("cover"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var catID int64
	if err := cx.DB.Read.QueryRow(`SELECT id FROM tag_categories WHERE name = 'fandom'`).Scan(&catID); err != nil {
		res, err := cx.DB.Write.Exec(`INSERT INTO tag_categories (name, color, is_builtin, position) VALUES ('fandom', '#888888', 0, 99)`)
		if err != nil {
			t.Fatal(err)
		}
		catID, _ = res.LastInsertId()
	}
	res, err := cx.DB.Write.Exec(`INSERT INTO tags (name, category_id, usage_count) VALUES (?, ?, 1)`,
		"harry_potter_-_j._k._rowling", catID)
	if err != nil {
		t.Fatal(err)
	}
	tagID, _ := res.LastInsertId()
	var generalID int64
	if err := cx.DB.Read.QueryRow(`SELECT id FROM tag_categories WHERE name = 'general'`).Scan(&generalID); err != nil {
		t.Fatal(err)
	}
	res, err = cx.DB.Write.Exec(`INSERT INTO tags (name, category_id, usage_count) VALUES (?, ?, 1)`, "shared_cover", generalID)
	if err != nil {
		t.Fatal(err)
	}
	sharedTagID, _ := res.LastInsertId()
	serial := 0
	insert := func(ghost int, extra string, tagged, shared, own bool) int64 {
		serial++
		key := extra + "-" + string(rune('a'+ghost)) + "-" + string(rune('a'+serial))
		res, err := cx.DB.Write.Exec(`INSERT INTO files (sha256, canonical_path, file_type, file_size, is_ghost, origin, is_missing)
			VALUES (?, ?, 'epub', 1, ?, 'test', 0)`, key, key+".epub", ghost)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		if extra != "" {
			if _, err := cx.DB.Write.Exec(`INSERT INTO book_metadata (file_id, title, extra) VALUES (?, 'Book', ?)`, id, extra); err != nil {
				t.Fatal(err)
			}
		} else if _, err := cx.DB.Write.Exec(`INSERT INTO book_metadata (file_id, title) VALUES (?, 'Book')`, id); err != nil {
			t.Fatal(err)
		}
		if tagged {
			if _, err := cx.DB.Write.Exec(`INSERT INTO work_tags (file_id, tag_id) VALUES (?, ?)`, id, tagID); err != nil {
				t.Fatal(err)
			}
		}
		if shared {
			if _, err := cx.DB.Write.Exec(`INSERT INTO work_tags (file_id, tag_id) VALUES (?, ?)`, id, sharedTagID); err != nil {
				t.Fatal(err)
			}
		}
		marker := gallery.CoverFallbackMarkerPath(cx.ThumbnailsPath, id)
		if own {
			marker = gallery.CoverOwnMarkerPath(cx.ThumbnailsPath, id)
		}
		if err := os.WriteFile(marker, []byte("1"), 0o644); err != nil {
			t.Fatal(err)
		}
		return id
	}
	cases := []struct {
		name   string
		ghost  int
		extra  string
		tagged bool
		shared bool
		own    bool
		want   string
	}{
		{"ghost", 1, `{}`, false, false, false, "ghost.jpg"},
		{"tag overrides ghost", 1, `{"ao3_id":5}`, true, false, false, "tag.jpg"},
		{"loader overrides embedded", 0, `{"ao3_id":5}`, false, false, true, "loader.jpg"},
		{"tag overrides loader", 0, `{"ao3_id":5}`, true, false, true, "tag.jpg"},
		{"second tag shares image", 0, `{"ao3_id":5}`, false, true, true, "tag.jpg"},
		{"local keeps embedded cover", 0, `{}`, false, false, true, ""},
		{"local default", 0, `{}`, false, false, false, "default.jpg"},
	}
	for _, tc := range cases {
		id := insert(tc.ghost, tc.extra, tc.tagged, tc.shared, tc.own)
		got := ""
		if path := s.coverAssignedPath(cx, id); path != "" {
			got = filepath.Base(path)
		}
		if got != tc.want {
			t.Errorf("%s = %q, want %q", tc.name, got, tc.want)
		}
	}
}
