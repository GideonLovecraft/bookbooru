package web

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"bookbooru/internal/config"
	"bookbooru/internal/shared/logx"
)

type logsPageData struct {
	baseData
	LogPath  string
	LogLevel string
}

func (s *Server) logFilePath() string {
	if s.logDir == "" {
		return ""
	}
	return filepath.Join(s.logDir, "bookbooru.log")
}

func (s *Server) logsPage(w http.ResponseWriter, r *http.Request) {
	s.renderTemplate(w, "logs.html", logsPageData{
		baseData: s.base(r, "logs", "Logs - "+s.booruName()),
		LogPath:  s.logFilePath(),
		LogLevel: logx.Get(),
	})
}

func (s *Server) logsLevelPost(w http.ResponseWriter, r *http.Request) {
	if !parseFormOK(w, r) {
		return
	}
	level := strings.ToLower(strings.TrimSpace(r.FormValue("level")))
	if level != "debug" && level != "info" && level != "warn" {
		http.Error(w, "invalid log level", http.StatusBadRequest)
		return
	}
	if err := s.withConfig(func(c *config.Config) error {
		c.Log.Level = level
		return nil
	}); err != nil {
		http.Error(w, "Could not save log level: "+err.Error(), http.StatusInternalServerError)
		return
	}
	logx.Set(level)
	http.Redirect(w, r, "/logs", http.StatusSeeOther)
}

func (s *Server) logsData(w http.ResponseWriter, r *http.Request) {
	path := s.logFilePath()
	if path == "" {
		writeDownloadJSON(w, http.StatusOK, map[string]any{
			"ok": true, "text": "", "next": 0, "size": 0, "reset": false,
			"note": "No log file is configured for this run.",
		})
		return
	}
	offset, _ := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
	text, next, reset, size, err := readLogFrom(path, offset)
	if err != nil {
		writeDownloadJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	note := ""
	if size == 0 && text == "" {
		note = "The log file is empty."
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{
		"ok": true, "text": text, "next": next, "size": size, "reset": reset, "note": note,
	})
}

// readLogFrom returns bytes appended since offset. An offset past the current
// size means the file was rotated or truncated, so it starts over there.
func readLogFrom(path string, offset int64) (text string, next int64, reset bool, size int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", 0, false, 0, nil
		}
		return "", 0, false, 0, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", 0, false, 0, err
	}
	size = st.Size()
	if offset < 0 || offset > size {
		offset = 0
		reset = true
	}
	if offset > 0 {
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			return "", 0, false, 0, err
		}
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return "", 0, false, 0, err
	}
	return string(b), offset + int64(len(b)), reset, size, nil
}
