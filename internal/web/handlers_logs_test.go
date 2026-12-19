package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bookbooru/internal/config"
	"bookbooru/internal/shared/logx"
)

func TestLogsLevelPostSavesAndApplies(t *testing.T) {
	old := logx.Get()
	defer logx.Set(old)
	path := filepath.Join(t.TempDir(), "bookbooru.toml")
	s := &Server{cfg: &config.Config{}, configPath: path}
	req := httptest.NewRequest(http.MethodPost, "/logs/level", strings.NewReader("level=debug"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.logsLevelPost(rec, req)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/logs" {
		t.Fatalf("response=%d location=%q", rec.Code, rec.Header().Get("Location"))
	}
	if logx.Get() != "debug" {
		t.Fatalf("live log level=%q", logx.Get())
	}
	raw, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(raw), `level = "debug"`) {
		t.Fatalf("saved config=%q err=%v", raw, err)
	}
}
