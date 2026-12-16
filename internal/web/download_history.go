package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bookbooru/internal/book"
	"bookbooru/internal/library"
)

const downloadHistoryPageSize = 25

type downloadHistoryState struct {
	AO3Hidden       map[string]time.Time `json:"ao3_hidden,omitempty"`
	AO3ClearedAt    time.Time            `json:"ao3_cleared_at,omitempty"`
	RanobeHidden    map[string]time.Time `json:"ranobe_hidden,omitempty"`
	RanobeClearedAt time.Time            `json:"ranobe_cleared_at,omitempty"`
}

func (s *Server) downloadHistoryStatePath() string {
	return filepath.Join(s.dataPath(), "download-history.json")
}

func (s *Server) loadDownloadHistoryState() downloadHistoryState {
	st := downloadHistoryState{
		AO3Hidden:    map[string]time.Time{},
		RanobeHidden: map[string]time.Time{},
	}
	raw, err := os.ReadFile(s.downloadHistoryStatePath())
	if err != nil || json.Unmarshal(raw, &st) != nil {
		return downloadHistoryState{AO3Hidden: map[string]time.Time{}, RanobeHidden: map[string]time.Time{}}
	}
	if st.AO3Hidden == nil {
		st.AO3Hidden = map[string]time.Time{}
	}
	if st.RanobeHidden == nil {
		st.RanobeHidden = map[string]time.Time{}
	}
	return st
}

func (s *Server) saveDownloadHistoryState(st downloadHistoryState) error {
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	path := s.downloadHistoryStatePath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "download-history-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	_ = os.Remove(path)
	return os.Rename(tmpName, path)
}

func historyTimeHidden(hidden map[string]time.Time, cleared time.Time, key string, at time.Time) bool {
	if !cleared.IsZero() && !at.After(cleared) {
		return true
	}
	if until, ok := hidden[key]; ok && !at.After(until) {
		return true
	}
	return false
}

func sidecarDownloadedAt(m book.Metadata, fallback time.Time) time.Time {
	if raw, ok := m.Extra["downloaded_at"].(string); ok {
		if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
			return t
		}
	}
	return fallback
}

func (s *Server) localWorkURL(cx *library.Gallery, uid string) string {
	if cx == nil || uid == "" {
		return ""
	}
	var id int64
	if err := cx.DB.Read.QueryRow(`SELECT id FROM works WHERE uid = ?`, uid).Scan(&id); err != nil || id == 0 {
		return ""
	}
	return fmt.Sprintf("/works/%d", id)
}

func historyPage(total, page int) (start, end, totalPages, current int) {
	totalPages = (total + downloadHistoryPageSize - 1) / downloadHistoryPageSize
	current = page
	if current < 1 {
		current = 1
	}
	if totalPages == 0 {
		current = 1
	} else if current > totalPages {
		current = totalPages
	}
	start = (current - 1) * downloadHistoryPageSize
	if start > total {
		start = total
	}
	end = start + downloadHistoryPageSize
	if end > total {
		end = total
	}
	return start, end, totalPages, current
}

func (s *Server) downloadsHistoryDelete(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	source := strings.ToLower(strings.TrimSpace(r.FormValue("source")))
	key := strings.TrimSpace(r.FormValue("key"))
	if key == "" || (source != "ao3" && source != "ranobelib") {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid history entry"})
		return
	}
	s.downloadHistoryMu.Lock()
	st := s.loadDownloadHistoryState()
	if source == "ao3" {
		st.AO3Hidden[key] = time.Now()
	} else {
		st.RanobeHidden[key] = time.Now()
	}
	err := s.saveDownloadHistoryState(st)
	s.downloadHistoryMu.Unlock()
	if err != nil {
		writeDownloadJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) downloadsHistoryClear(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	source := strings.ToLower(strings.TrimSpace(r.FormValue("source")))
	if source != "ao3" && source != "ranobelib" {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid history source"})
		return
	}
	s.downloadHistoryMu.Lock()
	st := s.loadDownloadHistoryState()
	now := time.Now()
	if source == "ao3" {
		st.AO3Hidden = map[string]time.Time{}
		st.AO3ClearedAt = now
	} else {
		st.RanobeHidden = map[string]time.Time{}
		st.RanobeClearedAt = now
	}
	err := s.saveDownloadHistoryState(st)
	s.downloadHistoryMu.Unlock()
	if err != nil {
		writeDownloadJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}
