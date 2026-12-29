package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bookbooru/internal/config"
)

func TestApplyInstallPathsCreatesConfigAndFolders(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "config", "bookbooru.toml")
	data := filepath.Join(root, "data folder")
	library := filepath.Join(root, "library folder")
	logs := filepath.Join(root, "logs folder")
	plugins := filepath.Join(root, "plugin folder")
	if err := applyInstallPaths(configPath, data, library, logs, plugins, false); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadWithDefaults(configPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Paths.DataPath != data || cfg.Paths.LogsPath != logs || cfg.Paths.PluginsPath != plugins || cfg.Paths.ModelPath != filepath.Join(data, "models") {
		t.Fatalf("paths = %+v", cfg.Paths)
	}
	if got := cfg.FindGallery(cfg.DefaultGallery); got == nil || got.GalleryPath != library {
		t.Fatalf("default gallery = %+v", got)
	}
	for _, dir := range []string{data, library, logs, plugins} {
		if _, err := os.Stat(dir); err != nil {
			t.Fatalf("folder %s: %v", dir, err)
		}
	}
}

func TestApplyInstallPathsWritesPortableRoot(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "bookbooru.toml")
	data := filepath.Join(root, "data")
	library := filepath.Join(root, "library")
	logs := filepath.Join(root, "logs")
	plugins := filepath.Join(root, "plugins")
	if err := applyInstallPaths(configPath, data, library, logs, plugins, true); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`data_path = "data"`, `logs_path = "logs"`, `plugins_path = "plugins"`,
		`gallery_path = "library"`, "setup_done = false",
	} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("portable config missing %q:\n%s", want, raw)
		}
	}
	cfg, err := config.LoadPortable(configPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Paths.DataPath != data || cfg.Paths.LogsPath != logs || cfg.Paths.PluginsPath != plugins ||
		cfg.FindGallery(cfg.DefaultGallery).GalleryPath != library {
		t.Fatalf("portable paths = %+v galleries=%+v", cfg.Paths, cfg.Galleries)
	}
}

func TestApplyInstallPathsKeepsOtherSettings(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "config", "bookbooru.toml")
	cfg := config.Default()
	cfg.DefaultGallery = "MAIN"
	cfg.Galleries = []config.Gallery{{Name: "MAIN", GalleryPath: filepath.Join(root, "old library")}}
	cfg.Server.BindAddress = "127.0.0.1:9123"
	cfg.UI.PageSize = 77
	if err := config.Save(cfg, configPath); err != nil {
		t.Fatal(err)
	}
	oldLibrary := cfg.Galleries[0].GalleryPath
	data := filepath.Join(root, "new data")
	library := filepath.Join(root, "new library")
	logs := filepath.Join(root, "new logs")
	plugins := filepath.Join(root, "new plugins")
	if err := applyInstallPaths(configPath, data, library, logs, plugins, false); err != nil {
		t.Fatal(err)
	}
	got, err := config.LoadWithDefaults(configPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.DefaultGallery != "MAIN" || len(got.Galleries) != 1 || got.Galleries[0].Name != "MAIN" ||
		got.Galleries[0].GalleryPath != library || got.Server.BindAddress != "127.0.0.1:9123" ||
		got.UI.PageSize != 77 {
		t.Fatalf("settings changed: galleries=%+v default=%q bind=%q page=%d old=%q",
			got.Galleries, got.DefaultGallery, got.Server.BindAddress, got.UI.PageSize, oldLibrary)
	}
	if got.Paths.DataPath != data || got.Paths.LogsPath != logs || got.Paths.PluginsPath != plugins {
		t.Fatalf("paths = %+v", got.Paths)
	}
	if !got.GreetingPending {
		t.Fatal("install/update must mark the greeting pending even when setup is done")
	}
}

func TestApplyInstallPathsRejectsLibraryInsideData(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "config", "bookbooru.toml")
	cfg := config.Default()
	cfg.Galleries = []config.Gallery{{Name: "default", GalleryPath: filepath.Join(root, "library")}}
	if err := config.Save(cfg, configPath); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(root, "data")
	if err := applyInstallPaths(configPath, data, filepath.Join(data, "books"), filepath.Join(root, "logs"), filepath.Join(root, "plugins"), false); err == nil {
		t.Fatal("overlapping library and data folder was accepted")
	}
	after, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("configuration changed after refused layout")
	}
}

func TestApplyInstallPathsProtectsEveryGallery(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "config", "bookbooru.toml")
	data := filepath.Join(root, "data")
	cfg := config.Default()
	cfg.DefaultGallery = "MAIN"
	cfg.Galleries = []config.Gallery{
		{Name: "MAIN", GalleryPath: filepath.Join(root, "main-library")},
		{Name: "SECOND", GalleryPath: filepath.Join(data, "second-library")},
	}
	if err := config.Save(cfg, configPath); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := applyInstallPaths(configPath, data, filepath.Join(root, "new-library"), filepath.Join(root, "logs"), filepath.Join(root, "plugins"), false); err == nil {
		t.Fatal("gallery inside the data folder was accepted")
	}
	after, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("configuration changed after refused layout")
	}
}
