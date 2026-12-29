package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"bookbooru/internal/config"
)

func TestGreetingShownAfterInstallOrUpdate(t *testing.T) {
	old := Version
	Version = "v-test"
	t.Cleanup(func() { Version = old })

	s := &Server{desktop: true, cfg: &config.Config{}}
	s.cfg.SetupDone = false
	if !s.setupPending() || s.updateGreetingMode() {
		t.Fatal("fresh install must use first-run setup")
	}
	s.cfg.SetupDone = true
	s.cfg.LastGreetingVersion = Version
	if s.setupPending() {
		t.Fatal("acknowledged version must not show the greeting")
	}
	s.cfg.GreetingPending = true
	if !s.setupPending() || !s.updateGreetingMode() {
		t.Fatal("installer greeting flag must show the update greeting")
	}
	s.cfg.GreetingPending = false
	s.cfg.LastGreetingVersion = "v-old"
	if !s.setupPending() {
		t.Fatal("version change must show the greeting")
	}
	s.desktop = false
	if s.setupPending() {
		t.Fatal("server mode has no setup greeting")
	}
}

// isolateLegacyRoots points every legacy data location at temp folders, so a
// greeting test can never remove the real computer's old gallery databases.
func isolateLegacyRoots(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	local := filepath.Join(root, "local")
	roaming := filepath.Join(root, "roaming")
	cache := filepath.Join(root, "cache")
	configHome := filepath.Join(root, "config")
	home := filepath.Join(root, "home")
	for key, value := range map[string]string{
		"LOCALAPPDATA": local, "APPDATA": roaming,
		"XDG_CACHE_HOME": cache, "XDG_CONFIG_HOME": configHome,
		"HOME": home, "USERPROFILE": home,
	} {
		t.Setenv(key, value)
	}
	if runtime.GOOS == "windows" {
		return filepath.Join(local, "bookbooru")
	}
	return filepath.Join(cache, "bookbooru")
}

func TestUpdateGreetingKeepsCurrentAndRemovesUncheckedOld(t *testing.T) {
	oldVersion := Version
	Version = "v-test"
	t.Cleanup(func() { Version = oldVersion })
	legacyRoot := isolateLegacyRoots(t)
	oldDir := filepath.Join(legacyRoot, "OLD")
	lib := filepath.Join(t.TempDir(), "Old Books")
	if err := os.MkdirAll(lib, 0o755); err != nil {
		t.Fatal(err)
	}
	oldDB, _ := openLegacyTestDB(t, oldDir, []string{filepath.Join(lib, "a.epub")}, 1, 1, false)
	closeLegacyTestDB(t, oldDB)

	s, _ := newStateTestServer(t)
	s.desktop = true
	s.cfg.SetupDone = true
	s.cfg.GreetingPending = true
	s.cfg.LastGreetingVersion = Version
	current := s.currentGreetingGalleries()
	if len(current) != 1 || current[0].Name != "default" {
		t.Fatalf("current galleries = %+v", current)
	}
	found := s.updateGreetingOldGalleries(current)
	if len(found) != 1 || found[0].Name != "OLD" || found[0].DBPath != filepath.Join(oldDir, "bookbooru.db") {
		t.Fatalf("old galleries = %+v", found)
	}

	req := httptest.NewRequest(http.MethodPost, "/setup", strings.NewReader(url.Values{}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := req.ParseForm(); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	s.setupUpdatePost(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("greeting post status = %d body = %s", rec.Code, rec.Body.String())
	}
	if s.setupPending() {
		t.Fatal("greeting still pending after acknowledgement")
	}
	if len(s.cfgSnapshot().Galleries) != 1 || s.cfgSnapshot().Galleries[0].Name != "default" {
		t.Fatalf("current galleries changed = %+v", s.cfgSnapshot().Galleries)
	}
	if _, err := os.Stat(filepath.Join(oldDir, "bookbooru.db")); !os.IsNotExist(err) {
		t.Fatalf("unchecked old gallery database still exists: %v", err)
	}
	if _, err := os.Stat(s.cfgSnapshot().Galleries[0].DBPath); err != nil {
		t.Fatalf("current library database removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(lib, "a.epub")); !os.IsNotExist(err) {
		t.Fatalf("old library book folder was touched: %v", err)
	}
	// A greeting tab left open in another window can still refresh or submit
	// after the first tab acknowledged the update. Send it to the library
	// instead of showing a 404.
	getRec := httptest.NewRecorder()
	s.setupPage(getRec, httptest.NewRequest(http.MethodGet, "/setup", nil))
	if getRec.Code != http.StatusSeeOther || getRec.Header().Get("Location") != "/" {
		t.Fatalf("stale greeting GET = %d location %q", getRec.Code, getRec.Header().Get("Location"))
	}
	postRec := httptest.NewRecorder()
	s.setupPost(postRec, httptest.NewRequest(http.MethodPost, "/setup", nil))
	if postRec.Code != http.StatusSeeOther || postRec.Header().Get("Location") != "/" {
		t.Fatalf("stale greeting POST = %d location %q", postRec.Code, postRec.Header().Get("Location"))
	}
}

func TestUpdateGreetingAdoptsOldGalleryWithoutOverwritingAO3(t *testing.T) {
	oldRoot := t.TempDir()
	lib := filepath.Join(t.TempDir(), "Old Books")
	if err := os.MkdirAll(lib, 0o755); err != nil {
		t.Fatal(err)
	}
	oldDB, dbPath := openLegacyTestDB(t, filepath.Join(oldRoot, "OLD"), []string{filepath.Join(lib, "a.epub")}, 1, 1, false)
	closeLegacyTestDB(t, oldDB)
	if err := os.MkdirAll(filepath.Join(oldRoot, "ao3"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(oldRoot, "ao3", "session.json"), []byte(`{"user":"old"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	newRoot := t.TempDir()
	cfg := config.Default()
	cfg.Paths.DataPath = newRoot
	cfg.Galleries = []config.Gallery{{Name: "MAIN", GalleryPath: lib}}
	s := &Server{cfg: cfg}
	picked := []oldGalleryCandidate{{
		Name: "OLD", DataRoot: oldRoot, LibraryPath: lib, DBPath: dbPath, Books: 1,
	}}
	added, rollback, err := s.adoptGalleriesWithoutAO3(picked)
	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 1 || added[0].Name != "OLD" || added[0].GalleryPath != lib {
		t.Fatalf("added = %+v", added)
	}
	if _, err := os.Stat(filepath.Join(newRoot, "OLD", "bookbooru.db")); err != nil {
		t.Fatalf("copied old gallery database missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(newRoot, "ao3")); !os.IsNotExist(err) {
		t.Fatalf("update greeting copied old AO3 state: %v", err)
	}
	rollback()
	if _, err := os.Stat(filepath.Join(newRoot, "OLD")); !os.IsNotExist(err) {
		t.Fatalf("rollback left copied gallery: %v", err)
	}
}
