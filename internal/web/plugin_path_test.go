package web

import (
	"path/filepath"
	"testing"

	"bookbooru/internal/config"
)

func TestPluginsDirUsesConfiguredFolder(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config", "bookbooru.toml")
	custom := filepath.Join(dir, "plugin catalog")
	s := &Server{cfg: &config.Config{Paths: config.PathsConfig{PluginsPath: custom}}, configPath: configPath}
	if got := s.pluginsDir(); got != custom {
		t.Fatalf("configured plugins dir = %q, want %q", got, custom)
	}
	s.cfg.Paths.PluginsPath = ""
	if got, want := s.pluginsDir(), filepath.Join(dir, "config", "plugins"); got != want {
		t.Fatalf("fallback plugins dir = %q, want %q", got, want)
	}
}
