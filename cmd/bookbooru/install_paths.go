package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"bookbooru/internal/config"
)

// runInstallPaths applies the Windows installer's folder choices to the
// existing configuration. It preserves every unrelated setting (gallery
// names, credentials, plugins, schedule) and updates only the configured
// data/logs/plugins folders and the default gallery's library folder.
func runInstallPaths(args []string) int {
	fs := flag.NewFlagSet("install-paths", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	configPath := fs.String("config", "", "bookbooru.toml to update")
	dataPath := fs.String("data", "", "data folder for the database, covers and caches")
	libraryPath := fs.String("library", "", "library folder for the default gallery")
	logsPath := fs.String("logs", "", "logs folder")
	pluginsPath := fs.String("plugins", "", "plugins folder")
	portable := fs.Bool("portable", false, "write paths relative to the config folder")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := applyInstallPaths(*configPath, *dataPath, *libraryPath, *logsPath, *pluginsPath, *portable); err != nil {
		fmt.Fprintln(os.Stderr, "install-paths:", err)
		return 1
	}
	return 0
}

func applyInstallPaths(configPath, dataPath, libraryPath, logsPath, pluginsPath string, portable bool) error {
	if configPath == "" || dataPath == "" || libraryPath == "" || logsPath == "" || pluginsPath == "" {
		return errors.New("-config, -data, -library, -logs and -plugins are required")
	}
	for _, p := range []*string{&configPath, &dataPath, &libraryPath, &logsPath, &pluginsPath} {
		abs, err := filepath.Abs(*p)
		if err != nil {
			return err
		}
		*p = filepath.Clean(abs)
	}
	if err := validateInstallLayout(dataPath, libraryPath, logsPath, pluginsPath); err != nil {
		return err
	}
	_, statErr := os.Stat(configPath)
	fresh := os.IsNotExist(statErr)
	load := config.LoadWithDefaults
	if portable {
		load = config.LoadPortable
	}
	cfg, err := load(configPath, nil)
	if err != nil {
		return err
	}
	cfg.Paths.DataPath = dataPath
	cfg.Paths.LogsPath = logsPath
	cfg.Paths.PluginsPath = pluginsPath
	if fresh {
		// Match the desktop first-run defaults, since this config is written
		// before the app's own seed runs.
		cfg.Log.Level = "info"
		cfg.Schedule.Mode = config.ScheduleAtTimeCatchup
	}
	if fresh || cfg.Paths.ModelPath == "" {
		cfg.Paths.ModelPath = filepath.Join(dataPath, "models")
	}
	gallery := cfg.FindGallery(cfg.DefaultGallery)
	if gallery == nil && len(cfg.Galleries) > 0 {
		gallery = &cfg.Galleries[0]
	}
	if gallery == nil {
		return errors.New("configuration has no gallery to point at the library")
	}
	gallery.GalleryPath = libraryPath
	cfg.GreetingPending = true
	if err := validateGalleryLayout(cfg.Galleries, dataPath, logsPath, pluginsPath); err != nil {
		return err
	}
	if err := config.Save(cfg, configPath); err != nil {
		return err
	}
	for _, dir := range []string{dataPath, libraryPath, logsPath, pluginsPath} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("creating %s: %w", dir, err)
		}
	}
	return nil
}

// The installer deletes data, plugins and configuration on request. Protect
// every configured gallery, not only the default one, before new paths are
// written.
func validateGalleryLayout(galleries []config.Gallery, dataPath, logsPath, pluginsPath string) error {
	for _, g := range galleries {
		for _, folder := range []string{dataPath, logsPath, pluginsPath} {
			if sameOrInside(g.GalleryPath, folder) || sameOrInside(folder, g.GalleryPath) {
				return fmt.Errorf("gallery %q (%s) must not overlap %s", g.Name, g.GalleryPath, folder)
			}
		}
	}
	return nil
}

// The uninstaller removes the data, logs and plugin folders. A library
// nested inside one of them would be unrecoverable, so refuse that layout
// before it is written to the configuration.
func validateInstallLayout(dataPath, libraryPath, logsPath, pluginsPath string) error {
	for _, pair := range []struct {
		name string
		a, b string
	}{
		{"library", libraryPath, dataPath},
		{"library", libraryPath, logsPath},
		{"library", libraryPath, pluginsPath},
		{"data folder", dataPath, libraryPath},
		{"logs folder", logsPath, libraryPath},
		{"plugins folder", pluginsPath, libraryPath},
	} {
		if sameOrInside(pair.a, pair.b) {
			return fmt.Errorf("%s (%s) must not overlap the library folder (%s)", pair.name, pair.a, pair.b)
		}
	}
	return nil
}

func sameOrInside(child, parent string) bool {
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
