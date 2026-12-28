package web

import (
	"os"
	"path/filepath"
	"testing"

	"bookbooru/internal/config"
	"bookbooru/internal/jobs"
	"bookbooru/internal/library"
)

// openStateTestServer builds the smallest server with one real gallery DB,
// because downloader state now lives in the gallery database.
func openStateTestServer(t *testing.T, root string) (*Server, *library.Gallery) {
	t.Helper()
	galleryDir := filepath.Join(root, "gallery")
	if err := os.MkdirAll(galleryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Paths:          config.PathsConfig{DataPath: filepath.Join(root, "data")},
		Galleries:      []config.Gallery{{Name: "default", GalleryPath: galleryDir}},
		DefaultGallery: "default",
	}
	cfgPath := filepath.Join(root, "bookbooru.toml")
	dbPath, thumbnailsPath := cfg.DerivePaths("default")
	cfg.Galleries[0].DBPath = dbPath
	cfg.Galleries[0].ThumbnailsPath = thumbnailsPath
	s := &Server{cfg: cfg, configPath: cfgPath, jobs: jobs.NewManager()}
	set, err := library.OpenSet(setHost{s}, s.jobs, cfg.Galleries, cfg.DefaultGallery)
	if err != nil {
		t.Fatal(err)
	}
	s.set = set
	t.Cleanup(set.Close)
	return s, set.Active()
}

func newStateTestServer(t *testing.T) (*Server, *library.Gallery) {
	t.Helper()
	return openStateTestServer(t, t.TempDir())
}
