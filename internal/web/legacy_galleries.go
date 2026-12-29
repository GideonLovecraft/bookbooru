package web

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	sqlite "modernc.org/sqlite"

	"bookbooru/internal/config"
	"bookbooru/internal/shared/logx"
)

// oldGalleryCandidate is a gallery database found during setup. Current
// galleries come from the previous configuration and are carried by default;
// old galleries are earlier databases found beside them and are optional.
type oldGalleryCandidate struct {
	DBPath      string
	DataRoot    string
	Name        string
	LibraryPath string
	Books       int
	Tags        int
	Links       int
	Modified    time.Time
	Note        string // "empty", "older", "newer"
}

// discoverSetupGalleries separates the galleries the previous configuration
// is actually using from earlier databases found on disk. The new root is
// skipped so the greeting never offers the placeholder created for the new
// installation as an old copy.
func discoverSetupGalleries(newDataRoot string) (current, old []oldGalleryCandidate) {
	legacy := readLegacyOldConfig(activeLegacyConfigPath())
	current = currentGalleriesFromLegacy(legacy)
	old = discoverOldGalleriesExcluding(legacyGalleryRoots(), newDataRoot, legacy.activeDBs())
	labelOldGalleryCopies(old, current)
	return current, old
}

// discoverOldGalleries returns only the inactive copies. Setup uses
// discoverSetupGalleries so it can offer the current galleries first.
func discoverOldGalleries(newDataRoot string) []oldGalleryCandidate {
	_, old := discoverSetupGalleries(newDataRoot)
	return old
}

func discoverOldGalleriesIn(roots []string, newDataRoot string) []oldGalleryCandidate {
	return discoverOldGalleriesExcluding(roots, newDataRoot, nil)
}

func discoverOldGalleriesExcluding(roots []string, newDataRoot string, skipDBs map[string]bool) []oldGalleryCandidate {
	seenDB := map[string]bool{}
	var out []oldGalleryCandidate
	for _, root := range roots {
		if strings.TrimSpace(root) == "" {
			continue
		}
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if pathSitsUnder(path, newDataRoot) {
					return fs.SkipDir
				}
				rel, _ := filepath.Rel(root, path)
				depth := 0
				if rel != "." {
					depth = strings.Count(rel, string(os.PathSeparator))
				}
				if depth > 4 {
					return fs.SkipDir
				}
				switch strings.ToLower(d.Name()) {
				case ".git", "thumbnails", "browser-profile", "models", "fanficfare", "ao3", "logs", "covers", "trash", "tools", "convert", "import":
					return fs.SkipDir
				}
				return nil
			}
			if !strings.EqualFold(d.Name(), "bookbooru.db") {
				return nil
			}
			dbPath := filepath.Clean(path)
			key := strings.ToLower(dbPath)
			if seenDB[key] || skipDBs[key] || pathSitsUnder(dbPath, newDataRoot) {
				return nil
			}
			seenDB[key] = true
			galleryDir := filepath.Dir(dbPath)
			candidate, ok := inspectOldGallery(dbPath, filepath.Base(galleryDir), filepath.Dir(galleryDir))
			if ok && candidate.Books > 0 {
				out = append(out, candidate)
			} else if ok {
				// Empty databases are still shown in the greeting, but
				// disabled there: there are no books to bring forward.
				out = append(out, candidate)
			}
			return nil
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Modified.Equal(out[j].Modified) {
			return out[i].Modified.After(out[j].Modified)
		}
		if out[i].Books != out[j].Books {
			return out[i].Books > out[j].Books
		}
		return strings.ToLower(out[i].DBPath) < strings.ToLower(out[j].DBPath)
	})
	labelOldGalleryCopies(out, nil)
	return out
}

func legacyGalleryRoots() []string {
	seen := map[string]bool{}
	var out []string
	add := func(dir string) {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			return
		}
		dir = filepath.Clean(dir)
		key := strings.ToLower(dir)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, dir)
	}
	if runtime.GOOS == "windows" {
		add(filepath.Join(os.Getenv("LOCALAPPDATA"), "bookbooru"))
	} else if cache, err := os.UserCacheDir(); err == nil {
		add(filepath.Join(cache, "bookbooru"))
	}
	if configDir, err := os.UserConfigDir(); err == nil {
		add(filepath.Join(configDir, "bookbooru"))
		if legacy := readLegacyOldConfig(filepath.Join(configDir, "bookbooru", "bookbooru.toml")); legacy.DataPath != "" {
			add(legacy.DataPath)
		}
	}
	return out
}

type legacyConfiguredGallery struct {
	Name        string
	GalleryPath string
}

type legacyOldConfig struct {
	DataPath       string
	DefaultGallery string
	Galleries      []legacyConfiguredGallery
}

func readLegacyOldConfig(path string) legacyOldConfig {
	var raw struct {
		DefaultGallery string `toml:"default_gallery"`
		Galleries      []struct {
			Name        string `toml:"name"`
			GalleryPath string `toml:"gallery_path"`
		} `toml:"galleries"`
		Paths struct {
			DataPath string `toml:"data_path"`
		} `toml:"paths"`
	}
	if _, err := toml.DecodeFile(path, &raw); err != nil {
		return legacyOldConfig{}
	}
	dataPath := strings.TrimSpace(raw.Paths.DataPath)
	if dataPath == "" {
		return legacyOldConfig{}
	}
	if !filepath.IsAbs(dataPath) {
		dataPath = filepath.Join(filepath.Dir(path), dataPath)
	}
	out := legacyOldConfig{DataPath: filepath.Clean(dataPath)}
	out.DefaultGallery = strings.TrimSpace(raw.DefaultGallery)
	for _, gallery := range raw.Galleries {
		name := strings.TrimSpace(gallery.Name)
		if name == "" {
			continue
		}
		galleryPath := strings.TrimSpace(gallery.GalleryPath)
		if galleryPath != "" && !filepath.IsAbs(galleryPath) {
			galleryPath = filepath.Join(filepath.Dir(path), galleryPath)
		}
		if galleryPath != "" {
			galleryPath = filepath.Clean(galleryPath)
		}
		out.Galleries = append(out.Galleries, legacyConfiguredGallery{Name: name, GalleryPath: galleryPath})
	}
	return out
}

func activeLegacyConfigPath() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(configDir, "bookbooru", "bookbooru.toml")
}

func (legacy legacyOldConfig) activeDBs() map[string]bool {
	if legacy.DataPath == "" {
		return nil
	}
	active := map[string]bool{}
	for _, gallery := range legacy.Galleries {
		db := filepath.Join(legacy.DataPath, gallery.Name, "bookbooru.db")
		active[strings.ToLower(filepath.Clean(db))] = true
	}
	return active
}

// currentGalleriesFromLegacy takes the galleries named by the previous
// configuration. Their gallery paths and names are authoritative, and their
// order puts the previous default gallery first so it stays the main one.
func currentGalleriesFromLegacy(legacy legacyOldConfig) []oldGalleryCandidate {
	if legacy.DataPath == "" || len(legacy.Galleries) == 0 {
		return nil
	}
	var out []oldGalleryCandidate
	for _, gallery := range legacy.Galleries {
		db := filepath.Join(legacy.DataPath, gallery.Name, "bookbooru.db")
		candidate, ok := inspectOldGallery(db, gallery.Name, legacy.DataPath)
		if !ok {
			logx.Warnf("old configuration gallery %q: database %s is missing or unreadable", gallery.Name, db)
			continue
		}
		if gallery.GalleryPath != "" {
			candidate.LibraryPath = gallery.GalleryPath
		}
		if candidate.Books == 0 {
			candidate.Note = "empty"
		}
		out = append(out, candidate)
	}
	defaultName := strings.ToLower(legacy.DefaultGallery)
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) == defaultName && strings.ToLower(out[j].Name) != defaultName
	})
	return out
}

func activeLegacyGalleryDBs() map[string]bool {
	return activeLegacyGalleryDBsFrom(activeLegacyConfigPath())
}

func activeLegacyGalleryDBsFrom(configPath string) map[string]bool {
	return readLegacyOldConfig(configPath).activeDBs()
}

func inspectOldGallery(dbPath, name, dataRoot string) (oldGalleryCandidate, bool) {
	info, err := os.Stat(dbPath)
	if err != nil {
		return oldGalleryCandidate{}, false
	}
	db, cleanup, err := openOldGalleryDB(dbPath)
	if err != nil {
		return oldGalleryCandidate{}, false
	}
	defer cleanup()
	candidate := oldGalleryCandidate{DBPath: dbPath, DataRoot: dataRoot, Name: name, Modified: info.ModTime()}
	if err := db.QueryRow(`SELECT COUNT(*) FROM files`).Scan(&candidate.Books); err != nil {
		return oldGalleryCandidate{}, false
	}
	_ = db.QueryRow(`SELECT COUNT(*) FROM tags`).Scan(&candidate.Tags)
	_ = db.QueryRow(`SELECT COUNT(*) FROM work_tags`).Scan(&candidate.Links)
	rows, err := db.Query(`SELECT canonical_path FROM files WHERE canonical_path != ''`)
	if err != nil {
		return oldGalleryCandidate{}, false
	}
	defer func() { _ = rows.Close() }()
	common := ""
	for rows.Next() {
		var filePath string
		if rows.Scan(&filePath) != nil {
			continue
		}
		dir := filepath.Dir(filepath.Clean(filePath))
		if common == "" {
			common = dir
			continue
		}
		common = commonAncestor(common, dir)
		if common == "" {
			break
		}
	}
	candidate.LibraryPath = common
	return candidate, true
}

func sqliteURIPath(path string) string {
	return strings.NewReplacer("%", "%25", "?", "%3f", "#", "%23").Replace(filepath.ToSlash(path))
}

// openOldGalleryDB opens an old database without writing to its folder.
// mode=ro cannot create the -shm a WAL-mode database needs, so a clean
// database with no sidecars is opened immutable. If a WAL exists but the
// normal read-only open still fails, the files are copied to a temporary
// folder and recovered there; the original folder is never touched.
func openOldGalleryDB(dbPath string) (*sql.DB, func(), error) {
	normal := "file:" + sqliteURIPath(dbPath) + "?mode=ro&_pragma=busy_timeout(10000)"
	if db, err := tryOpenOldDB(normal); err == nil {
		return db, func() { _ = db.Close() }, nil
	}
	if _, err := os.Stat(dbPath + "-wal"); os.IsNotExist(err) {
		immutable := "file:" + sqliteURIPath(dbPath) + "?immutable=1&mode=ro"
		if db, immErr := tryOpenOldDB(immutable); immErr == nil {
			return db, func() { _ = db.Close() }, nil
		}
	}
	tmp, err := os.MkdirTemp("", "bookbooru-old-db-")
	if err != nil {
		return nil, nil, err
	}
	cleanup := func() { _ = os.RemoveAll(tmp) }
	copyPath := filepath.Join(tmp, "bookbooru.db")
	for _, name := range []string{"bookbooru.db", "bookbooru.db-wal", "bookbooru.db-shm"} {
		src := dbPath + strings.TrimPrefix(name, "bookbooru.db")
		if _, err := os.Stat(src); err != nil {
			if name == "bookbooru.db" {
				cleanup()
				return nil, nil, err
			}
			continue
		}
		if err := copyFile(src, filepath.Join(tmp, name)); err != nil {
			cleanup()
			return nil, nil, err
		}
	}
	db, err := tryOpenOldDB(copyPath)
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	return db, func() {
		_ = db.Close()
		cleanup()
	}, nil
}

func tryOpenOldDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func commonAncestor(a, b string) string {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if a == "" || b == "" {
		return ""
	}
	if _, err := filepath.Rel(a, b); err != nil {
		return ""
	}
	for {
		rel, err := filepath.Rel(a, b)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			return a
		}
		parent := filepath.Dir(a)
		if parent == a {
			return ""
		}
		a = parent
	}
}

// labelOldGalleryCopies marks old copies relative to every other database
// for the same library, including the currently configured galleries. That
// is what lets an older BOOKS database say so while MAIN stays the current one.
func labelOldGalleryCopies(candidates, current []oldGalleryCandidate) {
	newest := map[string]time.Time{}
	counts := map[string]int{}
	for _, c := range append(append([]oldGalleryCandidate{}, candidates...), current...) {
		if c.Books > 0 && c.LibraryPath != "" {
			key := strings.ToLower(filepath.Clean(c.LibraryPath))
			counts[key]++
			if c.Modified.After(newest[key]) {
				newest[key] = c.Modified
			}
		}
	}
	for i := range candidates {
		c := &candidates[i]
		if c.Books == 0 {
			c.Note = "empty"
			continue
		}
		if c.LibraryPath == "" {
			continue
		}
		key := strings.ToLower(filepath.Clean(c.LibraryPath))
		if counts[key] > 1 {
			if c.Modified.Before(newest[key]) {
				c.Note = "older"
			} else {
				c.Note = "newer"
			}
		}
	}
}

func pathSitsUnder(child, parent string) bool {
	if strings.TrimSpace(child) == "" || strings.TrimSpace(parent) == "" {
		return false
	}
	child, parent = filepath.Clean(child), filepath.Clean(parent)
	if runtime.GOOS == "windows" {
		child, parent = strings.ToLower(child), strings.ToLower(parent)
	}
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)))
}

func selectOldGalleries(selected []string, candidates []oldGalleryCandidate) []oldGalleryCandidate {
	want := map[string]bool{}
	for _, path := range selected {
		want[strings.ToLower(filepath.Clean(strings.TrimSpace(path)))] = true
	}
	var picked []oldGalleryCandidate
	for _, c := range candidates {
		if c.Books <= 0 || c.LibraryPath == "" {
			continue
		}
		if want[strings.ToLower(filepath.Clean(c.DBPath))] {
			picked = append(picked, c)
		}
	}
	return picked
}

// selectCurrentGalleries honors the preselected current galleries. An empty
// current database is still a real gallery, unlike an old UI placeholder.
func selectCurrentGalleries(selected []string, candidates []oldGalleryCandidate) []oldGalleryCandidate {
	want := map[string]bool{}
	for _, path := range selected {
		want[strings.ToLower(filepath.Clean(strings.TrimSpace(path)))] = true
	}
	var picked []oldGalleryCandidate
	for _, c := range candidates {
		if c.LibraryPath == "" {
			continue
		}
		if want[strings.ToLower(filepath.Clean(c.DBPath))] {
			picked = append(picked, c)
		}
	}
	return picked
}

// removeUnselectedOldGallery deletes only the database and thumbnails of an
// old gallery the user left unchecked. The folder itself is removed only when
// nothing else remains, so unrelated files in a shared directory are kept.
// Current galleries, selected old galleries, libraries and the new data root
// are protected from this cleanup.
func removeUnselectedOldGallery(old oldGalleryCandidate, protected []oldGalleryCandidate, newDataRoot, newLibrary string) error {
	dir := filepath.Dir(old.DBPath)
	if !strings.EqualFold(filepath.Base(old.DBPath), "bookbooru.db") {
		return fmt.Errorf("not a gallery database: %s", old.DBPath)
	}
	for _, keep := range protected {
		if keep.DBPath != "" && pathSitsUnder(keep.DBPath, dir) {
			return fmt.Errorf("old gallery folder %s also holds gallery %q", dir, keep.Name)
		}
		if keep.LibraryPath != "" && (pathSitsUnder(keep.LibraryPath, dir) || pathSitsUnder(dir, keep.LibraryPath)) {
			return fmt.Errorf("old gallery folder %s overlaps library %q", dir, keep.Name)
		}
	}
	if samePath(dir, newDataRoot) || pathSitsUnder(newDataRoot, dir) ||
		(newLibrary != "" && (samePath(dir, newLibrary) || pathSitsUnder(newLibrary, dir) || pathSitsUnder(dir, newLibrary))) {
		return fmt.Errorf("old gallery folder %s overlaps the new installation", dir)
	}
	for _, name := range []string{"bookbooru.db", "bookbooru.db-wal", "bookbooru.db-shm", "bookbooru.db-journal"} {
		path := filepath.Join(dir, name)
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if err := os.RemoveAll(filepath.Join(dir, "thumbnails")); err != nil {
		return err
	}
	if entries, err := os.ReadDir(dir); err == nil && len(entries) == 0 {
		_ = os.Remove(dir)
	}
	return nil
}

// adoptGalleries copies the picked current and old galleries into the new data
// root. The source data roots are never modified. The returned galleries are
// not yet in the config; the caller appends them and restarts so the new set
// opens them. ao3Root selects which old data root supplies the AO3 state; when
// empty, the newest selected old data root is used.
func (s *Server) adoptGalleries(picked []oldGalleryCandidate, ao3Root string) ([]config.Gallery, func(), error) {
	return s.adoptGalleriesMode(picked, ao3Root, true)
}

// adoptGalleriesWithoutAO3 is the update-greeting path: the running install
// already has its AO3 state, so copying an old AO3 folder would overwrite it.
func (s *Server) adoptGalleriesWithoutAO3(picked []oldGalleryCandidate) ([]config.Gallery, func(), error) {
	return s.adoptGalleriesMode(picked, "", false)
}

func (s *Server) adoptGalleriesMode(picked []oldGalleryCandidate, ao3Root string, copyAO3 bool) ([]config.Gallery, func(), error) {
	if len(picked) == 0 {
		return nil, func() {}, nil
	}
	dataRoot := s.dataPath()
	if dataRoot == "" {
		return nil, func() {}, fmt.Errorf("new data folder is unavailable")
	}
	cfg := s.cfgSnapshot()
	taken := map[string]bool{}
	for _, g := range cfg.Galleries {
		taken[strings.ToLower(g.Name)] = true
	}
	var created []string
	var ao3Rollback func()
	ok := false
	rollback := func() {
		for _, dir := range created {
			_ = os.RemoveAll(dir)
		}
		if ao3Rollback != nil {
			ao3Rollback()
		}
	}
	defer func() {
		if !ok {
			rollback()
		}
	}()
	var added []config.Gallery
	for _, old := range picked {
		if old.LibraryPath == "" {
			continue
		}
		if info, err := os.Stat(old.LibraryPath); err != nil || !info.IsDir() {
			return nil, func() {}, fmt.Errorf("old gallery %q: library folder %q is not available", old.Name, old.LibraryPath)
		}
		name := uniqueGalleryName(old.Name, taken, dataRoot)
		taken[strings.ToLower(name)] = true
		targetDir := filepath.Join(dataRoot, name)
		if err := copyOldGalleryData(filepath.Dir(old.DBPath), targetDir); err != nil {
			return nil, func() {}, fmt.Errorf("copy old gallery %q: %w", old.Name, err)
		}
		created = append(created, targetDir)
		added = append(added, config.Gallery{Name: name, GalleryPath: old.LibraryPath})
	}
	if copyAO3 {
		src := ao3Root
		if src == "" {
			src = newestAO3Root(picked)
		}
		if src != "" {
			cleanup, err := copyOldAO3Data(src, dataRoot)
			if err != nil {
				return nil, func() {}, fmt.Errorf("copy old AO3 data from %s: %w", src, err)
			}
			ao3Rollback = cleanup
		}
	}
	ok = true
	return added, rollback, nil
}

func uniqueGalleryName(base string, taken map[string]bool, dataRoot string) string {
	base = strings.TrimSpace(base)
	if config.ValidateGalleryName(base) != nil {
		base = "old_gallery"
	}
	for i := 1; ; i++ {
		name := base
		if i > 1 {
			name = fmt.Sprintf("%s_%d", base, i)
		}
		if taken[strings.ToLower(name)] {
			continue
		}
		if _, err := os.Stat(filepath.Join(dataRoot, name)); err == nil {
			continue
		}
		return name
	}
}

func copyOldGalleryData(srcDir, dstDir string) error {
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return err
	}
	srcDB := filepath.Join(srcDir, "bookbooru.db")
	if _, err := os.Stat(srcDB); err != nil {
		return fmt.Errorf("missing bookbooru.db: %w", err)
	}
	// Online backup gives one consistent database even if the old app is
	// still running and has uncheckpointed WAL frames. Raw copying the db,
	// WAL and shm could tear a page out from under a live writer.
	if err := snapshotOldDatabase(srcDB, filepath.Join(dstDir, "bookbooru.db")); err != nil {
		return err
	}
	srcThumbs := filepath.Join(srcDir, "thumbnails")
	if info, err := os.Stat(srcThumbs); err == nil && info.IsDir() {
		if err := copyTree(srcThumbs, filepath.Join(dstDir, "thumbnails")); err != nil {
			return err
		}
	}
	return nil
}

func snapshotOldDatabase(src, dst string) error {
	db, cleanup, err := openOldGalleryDB(src)
	if err != nil {
		return err
	}
	defer cleanup()
	conn, err := db.Conn(context.Background())
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	return conn.Raw(func(driverConn any) error {
		backuper, ok := driverConn.(interface {
			NewBackup(string) (*sqlite.Backup, error)
		})
		if !ok {
			return fmt.Errorf("sqlite driver cannot back up a database")
		}
		backup, err := backuper.NewBackup(dst)
		if err != nil {
			return err
		}
		for {
			more, stepErr := backup.Step(-1)
			if stepErr != nil {
				_ = backup.Finish()
				return stepErr
			}
			if !more {
				break
			}
		}
		return backup.Finish()
	})
}

func newestAO3Root(picked []oldGalleryCandidate) string {
	best := ""
	var bestTime time.Time
	for _, old := range picked {
		root := old.DataRoot
		if root == "" || !dirExists(filepath.Join(root, "ao3")) {
			continue
		}
		for _, rel := range []string{"ao3/tag-sync.json", "ao3/download-log.jsonl", "ao3/session.json"} {
			if info, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil && info.ModTime().After(bestTime) {
				bestTime = info.ModTime()
				best = root
			}
		}
	}
	return best
}

// copyOldAO3Data stages the old AO3 folder and installs it as a whole, so a
// failed copy leaves no half-imported browser profile or session behind. The
// returned cleanup undoes only what this call created, for a later config-save
// failure in the setup handler.
func copyOldAO3Data(oldRoot, newDataRoot string) (func(), error) {
	cleanup := func() {}
	if samePath(oldRoot, newDataRoot) {
		return cleanup, nil
	}
	oldAO3 := filepath.Join(oldRoot, "ao3")
	newAO3 := filepath.Join(newDataRoot, "ao3")
	installedAO3 := ""
	if info, err := os.Stat(oldAO3); err == nil && info.IsDir() {
		if existing, err := os.Stat(newAO3); err == nil {
			if !existing.IsDir() {
				return cleanup, fmt.Errorf("%s exists and is not a folder", newAO3)
			}
			entries, readErr := os.ReadDir(newAO3)
			if readErr != nil {
				return cleanup, readErr
			}
			if len(entries) > 0 {
				return cleanup, fmt.Errorf("the new AO3 folder %s already contains data", newAO3)
			}
		}
		stage, err := os.MkdirTemp(newDataRoot, ".adopt-ao3-")
		if err != nil {
			return cleanup, err
		}
		cleanup = func() { _ = os.RemoveAll(stage) }
		if err := copyTree(oldAO3, stage); err != nil {
			cleanup()
			return func() {}, err
		}
		if _, err := os.Stat(newAO3); err == nil {
			if err := os.Remove(newAO3); err != nil {
				cleanup()
				return func() {}, err
			}
		}
		if err := os.Rename(stage, newAO3); err != nil {
			cleanup()
			return func() {}, err
		}
		installedAO3 = newAO3
	}
	var createdFiles []string
	cleanup = func() {
		if installedAO3 != "" {
			_ = os.RemoveAll(installedAO3)
		}
		for _, path := range createdFiles {
			_ = os.Remove(path)
		}
	}
	for _, name := range []string{"download-history.json", "download-failures.json"} {
		src := filepath.Join(oldRoot, name)
		if _, err := os.Stat(src); err != nil {
			continue
		}
		dst := filepath.Join(newDataRoot, name)
		if _, err := os.Stat(dst); err == nil {
			continue // never replace history the new root already has
		}
		if err := copyFile(src, dst); err != nil {
			cleanup()
			return func() {}, err
		}
		createdFiles = append(createdFiles, dst)
	}
	return cleanup, nil
}

func copyTree(src, dst string) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if d.Type()&os.ModeSymlink != 0 {
			logx.Warnf("legacy gallery copy: skipping symlink %s", path)
			return nil
		}
		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func samePath(a, b string) bool {
	if runtime.GOOS == "windows" {
		a, b = strings.ToLower(filepath.Clean(a)), strings.ToLower(filepath.Clean(b))
	}
	return filepath.Clean(a) == filepath.Clean(b)
}
