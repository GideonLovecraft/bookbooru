package web

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bookbooru/internal/config"
)

// openLegacyTestDB writes only the records the old-gallery inspector reads.
func openLegacyTestDB(t *testing.T, dir string, books []string, tags, links int, wal bool) (*sql.DB, string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dir, "bookbooru.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if wal {
		if _, err := db.Exec(`PRAGMA journal_mode=WAL`); err != nil {
			_ = db.Close()
			t.Fatal(err)
		}
	}
	for _, stmt := range []string{
		`CREATE TABLE files (canonical_path TEXT NOT NULL)`,
		`CREATE TABLE tags (id INTEGER PRIMARY KEY, name TEXT NOT NULL)`,
		`CREATE TABLE work_tags (work_id INTEGER NOT NULL, tag_id INTEGER NOT NULL)`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			_ = db.Close()
			t.Fatal(err)
		}
	}
	for _, path := range books {
		if _, err := db.Exec(`INSERT INTO files (canonical_path) VALUES (?)`, path); err != nil {
			_ = db.Close()
			t.Fatal(err)
		}
	}
	for i := 0; i < tags; i++ {
		if _, err := db.Exec(`INSERT INTO tags (id, name) VALUES (?, ?)`, i+1, "tag"); err != nil {
			_ = db.Close()
			t.Fatal(err)
		}
	}
	for i := 0; i < links; i++ {
		if _, err := db.Exec(`INSERT INTO work_tags (work_id, tag_id) VALUES (?, ?)`, i+1, 1); err != nil {
			_ = db.Close()
			t.Fatal(err)
		}
	}
	return db, dbPath
}

func closeLegacyTestDB(t *testing.T, db *sql.DB) {
	t.Helper()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestDiscoverOldGalleriesLabelsCopiesAndSkipsNewRoot(t *testing.T) {
	oldRoot := t.TempDir()
	newRoot := t.TempDir()
	library := filepath.Join(t.TempDir(), "Books")
	books := []string{
		filepath.Join(library, "a.epub"),
		filepath.Join(library, "sub", "b.epub"),
	}
	mainDB, _ := openLegacyTestDB(t, filepath.Join(oldRoot, "MAIN"), books, 3, 5, false)
	closeLegacyTestDB(t, mainDB)
	// A clean WAL-mode database has no -shm after close; the reader must
	// still be able to open it without writing into the old folder.
	oldDB, _ := openLegacyTestDB(t, filepath.Join(oldRoot, "data", "BOOKS"), books, 1, 2, true)
	closeLegacyTestDB(t, oldDB)
	emptyDB, _ := openLegacyTestDB(t, filepath.Join(oldRoot, "data", "default"), nil, 152, 0, false)
	closeLegacyTestDB(t, emptyDB)
	newDB, _ := openLegacyTestDB(t, filepath.Join(newRoot, "default"), books, 1, 1, false)
	closeLegacyTestDB(t, newDB)

	newest := time.Date(2026, 12, 29, 0, 15, 0, 0, time.UTC)
	older := time.Date(2026, 12, 28, 19, 37, 0, 0, time.UTC)
	for path, at := range map[string]time.Time{
		filepath.Join(oldRoot, "MAIN", "bookbooru.db"):            newest,
		filepath.Join(oldRoot, "data", "BOOKS", "bookbooru.db"):   older,
		filepath.Join(oldRoot, "data", "default", "bookbooru.db"): older,
		filepath.Join(newRoot, "default", "bookbooru.db"):         newest,
	} {
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}

	got := discoverOldGalleriesIn([]string{oldRoot, newRoot}, newRoot)
	if len(got) != 3 {
		t.Fatalf("found %d old galleries, want 3: %+v", len(got), got)
	}
	wantNames := []string{"MAIN", "BOOKS", "default"}
	wantNotes := []string{"newer", "older", "empty"}
	for i, name := range wantNames {
		if got[i].Name != name || got[i].Note != wantNotes[i] {
			t.Fatalf("candidate %d = %q note %q, want %q note %q", i, got[i].Name, got[i].Note, name, wantNotes[i])
		}
		if got[i].Books > 0 && got[i].LibraryPath != library {
			t.Fatalf("candidate %q library = %q, want %q", name, got[i].LibraryPath, library)
		}
	}
	if got[0].Books != 2 || got[0].Tags != 3 || got[0].Links != 5 {
		t.Fatalf("MAIN counts = %+v", got[0])
	}
	if got[0].DataRoot != oldRoot || got[1].DataRoot != filepath.Join(oldRoot, "data") {
		t.Fatalf("data roots = %q, %q", got[0].DataRoot, got[1].DataRoot)
	}
	selected := selectOldGalleries([]string{got[2].DBPath, got[1].DBPath, "unknown"}, got)
	if len(selected) != 1 || selected[0].Name != "BOOKS" {
		t.Fatalf("selected = %+v, want only BOOKS", selected)
	}
}

func TestAdoptOldGalleriesSnapshotsDatabaseAndCanRollBack(t *testing.T) {
	oldRoot := t.TempDir()
	newRoot := t.TempDir()
	oldLibrary := filepath.Join(t.TempDir(), "Old Books")
	newLibrary := filepath.Join(t.TempDir(), "New Books")
	for _, dir := range []string{oldLibrary, newLibrary} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	oldDir := filepath.Join(oldRoot, "MAIN")
	db, dbPath := openLegacyTestDB(t, oldDir, []string{
		filepath.Join(oldLibrary, "a.epub"),
		filepath.Join(oldLibrary, "b.epub"),
	}, 4, 6, true)
	defer func() { _ = db.Close() }()
	// Committed while the old app's WAL is still open and uncheckpointed.
	if _, err := db.Exec(`INSERT INTO files (canonical_path) VALUES (?)`, filepath.Join(oldLibrary, "c.epub")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(oldDir, "thumbnails"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(oldDir, "thumbnails", "a.jpg"), []byte("thumb"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldAO3 := filepath.Join(oldRoot, "ao3")
	if err := os.MkdirAll(filepath.Join(oldAO3, "browser-profile"), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{
		filepath.Join(oldAO3, "session.json"):               `{"user":"reader"}`,
		filepath.Join(oldAO3, "tag-sync.json"):              `{"gallery":"MAIN","in_progress":true}`,
		filepath.Join(oldAO3, "browser-profile", "Cookies"): `cookie`,
		filepath.Join(oldRoot, "download-history.json"):     `{"history":[]}`,
		filepath.Join(oldRoot, "download-failures.json"):    `[]`,
	} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	candidates := discoverOldGalleriesIn([]string{oldRoot}, newRoot)
	if len(candidates) != 1 || candidates[0].Books != 3 || candidates[0].Name != "MAIN" {
		t.Fatalf("candidates = %+v", candidates)
	}
	cfg := config.Default()
	cfg.DefaultGallery = "default"
	cfg.Galleries = []config.Gallery{{Name: "default", GalleryPath: newLibrary}}
	cfg.Paths.DataPath = newRoot
	s := &Server{cfg: cfg}
	added, rollback, err := s.adoptOldGalleries(candidates)
	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 1 || added[0].Name != "MAIN" || added[0].GalleryPath != oldLibrary {
		t.Fatalf("added = %+v", added)
	}
	copiedDB, err := sql.Open("sqlite", filepath.Join(newRoot, "MAIN", "bookbooru.db"))
	if err != nil {
		t.Fatal(err)
	}
	var books, tags, links int
	if err := copiedDB.QueryRow(`SELECT COUNT(*) FROM files`).Scan(&books); err != nil {
		t.Fatal(err)
	}
	if err := copiedDB.QueryRow(`SELECT COUNT(*) FROM tags`).Scan(&tags); err != nil {
		t.Fatal(err)
	}
	if err := copiedDB.QueryRow(`SELECT COUNT(*) FROM work_tags`).Scan(&links); err != nil {
		t.Fatal(err)
	}
	_ = copiedDB.Close()
	if books != 3 || tags != 4 || links != 6 {
		t.Fatalf("copied counts = %d books, %d tags, %d links", books, tags, links)
	}
	if _, err := os.Stat(filepath.Join(newRoot, "MAIN", "thumbnails", "a.jpg")); err != nil {
		t.Fatalf("thumbnail not copied: %v", err)
	}
	for _, rel := range []string{
		"ao3/session.json", "ao3/tag-sync.json", "ao3/browser-profile/Cookies",
		"download-history.json", "download-failures.json",
	} {
		if _, err := os.Stat(filepath.Join(newRoot, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("old state %s not copied: %v", rel, err)
		}
	}
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("original database moved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(oldAO3, "session.json")); err != nil {
		t.Fatalf("original AO3 state moved: %v", err)
	}

	rollback()
	for _, rel := range []string{"MAIN", "ao3", "download-history.json", "download-failures.json"} {
		if _, err := os.Stat(filepath.Join(newRoot, rel)); !os.IsNotExist(err) {
			t.Fatalf("rollback left %s: %v", rel, err)
		}
	}
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("rollback touched the original: %v", err)
	}
}

func TestAdoptOldGalleriesRejectsMissingLibrary(t *testing.T) {
	newRoot := t.TempDir()
	cfg := config.Default()
	cfg.Paths.DataPath = newRoot
	s := &Server{cfg: cfg}
	added, _, err := s.adoptOldGalleries([]oldGalleryCandidate{{
		Name: "MAIN", DataRoot: t.TempDir(), Books: 2,
		LibraryPath: filepath.Join(t.TempDir(), "gone"),
	}})
	if err == nil {
		t.Fatal("missing old library was accepted")
	}
	if len(added) != 0 {
		t.Fatalf("added = %+v", added)
	}
}

func TestDiscoverOldGalleriesSkipsConfiguredLiveGallery(t *testing.T) {
	oldRoot := t.TempDir()
	newRoot := t.TempDir()
	library := filepath.Join(t.TempDir(), "Books")
	mainDB, _ := openLegacyTestDB(t, filepath.Join(oldRoot, "MAIN"), []string{filepath.Join(library, "a.epub")}, 2, 3, false)
	closeLegacyTestDB(t, mainDB)
	oldDB, _ := openLegacyTestDB(t, filepath.Join(oldRoot, "data", "BOOKS"), []string{filepath.Join(library, "a.epub")}, 1, 1, true)
	closeLegacyTestDB(t, oldDB)

	configPath := filepath.Join(t.TempDir(), "bookbooru.toml")
	legacy := "default_gallery = \"MAIN\"\n\n[[galleries]]\n  name = \"MAIN\"\n  gallery_path = \"Z:/Books\"\n\n[paths]\n  data_path = \"" +
		filepath.ToSlash(oldRoot) + "\"\n"
	if err := os.WriteFile(configPath, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	active := activeLegacyGalleryDBsFrom(configPath)
	mainPath := filepath.Join(oldRoot, "MAIN", "bookbooru.db")
	if !active[strings.ToLower(mainPath)] {
		t.Fatalf("active DBs = %v, want %s", active, mainPath)
	}
	got := discoverOldGalleriesExcluding([]string{oldRoot}, newRoot, active)
	if len(got) != 1 || got[0].Name != "BOOKS" {
		t.Fatalf("old galleries = %+v, want only the inactive BOOKS copy", got)
	}
	for _, candidate := range got {
		if samePath(candidate.DBPath, mainPath) {
			t.Fatal("the live gallery was offered as an old gallery")
		}
	}
}
