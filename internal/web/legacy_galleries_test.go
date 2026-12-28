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
	added, rollback, err := s.adoptGalleries(candidates, oldRoot)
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
	added, _, err := s.adoptGalleries([]oldGalleryCandidate{{
		Name: "MAIN", DataRoot: t.TempDir(), Books: 2,
		LibraryPath: filepath.Join(t.TempDir(), "gone"),
	}}, "")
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
	mainPath := filepath.Join(oldRoot, "MAIN", "bookbooru.db")
	now := time.Now()
	if err := os.Chtimes(mainPath, now, now); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(filepath.Join(oldRoot, "data", "BOOKS", "bookbooru.db"), now.Add(-time.Hour), now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}

	configPath := filepath.Join(t.TempDir(), "bookbooru.toml")
	legacy := "default_gallery = \"MAIN\"\n\n[[galleries]]\n  name = \"MAIN\"\n  gallery_path = \"Z:/Books\"\n\n[paths]\n  data_path = \"" +
		filepath.ToSlash(oldRoot) + "\"\n"
	legacy = strings.Replace(legacy, "Z:/Books", filepath.ToSlash(library), 1)
	if err := os.WriteFile(configPath, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	active := activeLegacyGalleryDBsFrom(configPath)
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
	current := currentGalleriesFromLegacy(readLegacyOldConfig(configPath))
	if len(current) != 1 || current[0].Name != "MAIN" || !samePath(current[0].LibraryPath, library) {
		t.Fatalf("current galleries = %+v, want MAIN at %s", current, library)
	}
	labelOldGalleryCopies(got, current)
	if got[0].Note != "older" {
		t.Fatalf("BOOKS note = %q, want older relative to current MAIN", got[0].Note)
	}
}

func TestCurrentGalleriesUseConfiguredNamesAndDatabases(t *testing.T) {
	oldRoot := t.TempDir()
	libraryMain := filepath.Join(t.TempDir(), "Main Books")
	librarySecond := filepath.Join(t.TempDir(), "Second Books")
	mainDB, _ := openLegacyTestDB(t, filepath.Join(oldRoot, "MAIN"), []string{filepath.Join(libraryMain, "a.epub")}, 3, 4, false)
	closeLegacyTestDB(t, mainDB)
	secondDB, _ := openLegacyTestDB(t, filepath.Join(oldRoot, "SECOND"), []string{filepath.Join(librarySecond, "b.epub")}, 2, 2, false)
	closeLegacyTestDB(t, secondDB)
	configPath := filepath.Join(t.TempDir(), "bookbooru.toml")
	legacy := "default_gallery = \"SECOND\"\n\n[[galleries]]\n  name = \"MAIN\"\n  gallery_path = \"" +
		filepath.ToSlash(libraryMain) + "\"\n\n[[galleries]]\n  name = \"SECOND\"\n  gallery_path = \"" +
		filepath.ToSlash(librarySecond) + "\"\n\n[paths]\n  data_path = \"" + filepath.ToSlash(oldRoot) + "\"\n"
	if err := os.WriteFile(configPath, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	got := currentGalleriesFromLegacy(readLegacyOldConfig(configPath))
	if len(got) != 2 {
		t.Fatalf("current galleries = %+v, want 2", got)
	}
	if got[0].Name != "SECOND" || !samePath(got[0].LibraryPath, librarySecond) {
		t.Fatalf("default gallery not first or wrong path: %+v", got[0])
	}
	if got[1].Name != "MAIN" || !samePath(got[1].LibraryPath, libraryMain) {
		t.Fatalf("second gallery = %+v", got[1])
	}
	for _, c := range got {
		if c.DataRoot != oldRoot {
			t.Fatalf("gallery %q data root = %q, want %q", c.Name, c.DataRoot, oldRoot)
		}
	}
	if got[0].Books != 1 || got[0].Tags != 2 || got[0].Links != 2 {
		t.Fatalf("SECOND counts = %+v", got[0])
	}
}

func TestSelectCurrentGalleriesAllowsEmptyConfiguredGallery(t *testing.T) {
	current := []oldGalleryCandidate{
		{DBPath: filepath.Join(t.TempDir(), "EMPTY", "bookbooru.db"), Name: "EMPTY", Books: 0, LibraryPath: t.TempDir()},
		{DBPath: filepath.Join(t.TempDir(), "OTHER", "bookbooru.db"), Name: "OTHER", Books: 4, LibraryPath: t.TempDir()},
	}
	got := selectCurrentGalleries([]string{current[0].DBPath}, current)
	if len(got) != 1 || got[0].Name != "EMPTY" {
		t.Fatalf("selected current = %+v, want empty configured gallery", got)
	}
}

func TestRemoveUnselectedOldGalleryDeletesOnlyItsDatabase(t *testing.T) {
	oldRoot := t.TempDir()
	newRoot := t.TempDir()
	library := t.TempDir()
	oldDB, oldPath := openLegacyTestDB(t, filepath.Join(oldRoot, "data", "BOOKS"), []string{filepath.Join(library, "a.epub")}, 1, 1, false)
	closeLegacyTestDB(t, oldDB)
	mainDB, mainPath := openLegacyTestDB(t, filepath.Join(oldRoot, "MAIN"), []string{filepath.Join(library, "a.epub")}, 2, 2, false)
	closeLegacyTestDB(t, mainDB)
	if err := os.MkdirAll(filepath.Join(oldRoot, "data", "BOOKS", "thumbnails"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(oldRoot, "data", "BOOKS", "thumbnails", "a.jpg"), []byte("thumb"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := oldGalleryCandidate{Name: "BOOKS", DBPath: oldPath, DataRoot: filepath.Join(oldRoot, "data"), LibraryPath: library}
	protected := []oldGalleryCandidate{{Name: "MAIN", DBPath: mainPath, LibraryPath: library}}
	if err := removeUnselectedOldGallery(old, protected, newRoot, filepath.Join(newRoot, "library")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(oldRoot, "data", "BOOKS")); !os.IsNotExist(err) {
		t.Fatalf("unselected old gallery folder still exists: %v", err)
	}
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatalf("unselected old database still exists: %v", err)
	}
	if _, err := os.Stat(mainPath); err != nil {
		t.Fatalf("current MAIN database was touched: %v", err)
	}
	// The protected gallery itself can never be removed, even if passed in.
	main := oldGalleryCandidate{Name: "MAIN", DBPath: mainPath, DataRoot: oldRoot, LibraryPath: library}
	if err := removeUnselectedOldGallery(main, protected, newRoot, filepath.Join(newRoot, "library")); err == nil {
		t.Fatal("protected current gallery was accepted for removal")
	}
	if _, err := os.Stat(mainPath); err != nil {
		t.Fatalf("protected current database was removed: %v", err)
	}
}

func TestFreeGalleryNamesForImportMovesPlaceholder(t *testing.T) {
	s, _ := openStateTestServer(t, t.TempDir())
	if err := s.freeGalleryNamesForImport([]string{"default"}); err != nil {
		t.Fatal(err)
	}
	if s.set.Get("default") != nil {
		t.Fatal("placeholder still occupies the imported default name")
	}
	if s.set.Get("new_library") == nil {
		t.Fatalf("placeholder was not moved aside: %v", s.set.Names())
	}
	if s.defaultGallery() != "new_library" {
		t.Fatalf("default gallery after moving placeholder = %q", s.defaultGallery())
	}
	if _, err := os.Stat(filepath.Join(s.dataPath(), "new_library", "bookbooru.db")); err != nil {
		t.Fatalf("placeholder database not moved with its name: %v", err)
	}
	if err := s.renameGallery("new_library", "default"); err != nil {
		t.Fatalf("imported default name should be free now: %v", err)
	}
}

func TestAdoptGalleriesUsesChosenCurrentAO3Root(t *testing.T) {
	currentRoot := t.TempDir()
	oldRoot := t.TempDir()
	newRoot := t.TempDir()
	library := t.TempDir()
	currentDB, currentPath := openLegacyTestDB(t, filepath.Join(currentRoot, "MAIN"), []string{filepath.Join(library, "a.epub")}, 2, 2, false)
	closeLegacyTestDB(t, currentDB)
	oldDB, oldPath := openLegacyTestDB(t, filepath.Join(oldRoot, "data", "BOOKS"), []string{filepath.Join(library, "a.epub")}, 1, 1, false)
	closeLegacyTestDB(t, oldDB)
	for root, body := range map[string]string{
		filepath.Join(currentRoot, "ao3", "session.json"):     "current-session",
		filepath.Join(oldRoot, "data", "ao3", "session.json"): "old-session",
	} {
		if err := os.MkdirAll(filepath.Dir(root), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(root, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := config.Default()
	cfg.DefaultGallery = "default"
	cfg.Galleries = []config.Gallery{{Name: "default", GalleryPath: filepath.Join(newRoot, "library")}}
	cfg.Paths.DataPath = newRoot
	s := &Server{cfg: cfg}
	picked := []oldGalleryCandidate{
		{Name: "MAIN", DBPath: currentPath, DataRoot: currentRoot, LibraryPath: library, Books: 1},
		{Name: "BOOKS", DBPath: oldPath, DataRoot: filepath.Join(oldRoot, "data"), LibraryPath: library, Books: 1},
	}
	added, rollback, err := s.adoptGalleries(picked, currentRoot)
	if err != nil {
		t.Fatal(err)
	}
	defer rollback()
	if len(added) != 2 || added[0].Name != "MAIN" || added[1].Name != "BOOKS" {
		t.Fatalf("added = %+v", added)
	}
	body, err := os.ReadFile(filepath.Join(newRoot, "ao3", "session.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "current-session" {
		t.Fatalf("AO3 session = %q, want current root state", body)
	}
}
