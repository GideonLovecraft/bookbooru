package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"bookbooru/internal/book"
	"bookbooru/internal/library"
)

// Groups are built per page, so keep enough works on a page for a normal
// search request to stay together.
const downloadHistoryPageSize = 100

type downloadHistoryState struct {
	AO3Hidden       map[string]time.Time `json:"ao3_hidden,omitempty"`
	AO3ClearedAt    time.Time            `json:"ao3_cleared_at,omitempty"`
	RanobeHidden    map[string]time.Time `json:"ranobe_hidden,omitempty"`
	RanobeClearedAt time.Time            `json:"ranobe_cleared_at,omitempty"`
	BatchHidden     map[string]time.Time `json:"batch_hidden,omitempty"`
}

func emptyDownloadHistoryState() downloadHistoryState {
	return downloadHistoryState{
		AO3Hidden:    map[string]time.Time{},
		RanobeHidden: map[string]time.Time{},
		BatchHidden:  map[string]time.Time{},
	}
}

func (s *Server) loadDownloadHistoryState(cx *library.Gallery) downloadHistoryState {
	if cx == nil || cx.DB == nil {
		return emptyDownloadHistoryState()
	}
	var raw string
	if err := cx.DB.Read.QueryRow(`SELECT state FROM download_history_state WHERE id = 1`).Scan(&raw); err != nil {
		return emptyDownloadHistoryState()
	}
	st := downloadHistoryState{
		AO3Hidden:    map[string]time.Time{},
		RanobeHidden: map[string]time.Time{},
		BatchHidden:  map[string]time.Time{},
	}
	if json.Unmarshal([]byte(raw), &st) != nil {
		return emptyDownloadHistoryState()
	}
	if st.AO3Hidden == nil {
		st.AO3Hidden = map[string]time.Time{}
	}
	if st.RanobeHidden == nil {
		st.RanobeHidden = map[string]time.Time{}
	}
	if st.BatchHidden == nil {
		st.BatchHidden = map[string]time.Time{}
	}
	return st
}

func (s *Server) saveDownloadHistoryState(cx *library.Gallery, st downloadHistoryState) error {
	if cx == nil || cx.DB == nil {
		return fmt.Errorf("no active library")
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	_, err = cx.DB.Write.Exec(`INSERT INTO download_history_state (id, state) VALUES (1, ?)
		ON CONFLICT(id) DO UPDATE SET state = excluded.state`, string(raw))
	return err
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

func historyBatchKey(source, batch string) string {
	return source + "\x00" + batch
}

func historyBatchHidden(st downloadHistoryState, source, batch string) bool {
	if batch == "" {
		return false
	}
	_, ok := st.BatchHidden[historyBatchKey(source, batch)]
	return ok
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
	cx := s.active()
	if cx == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	s.downloadHistoryMu.Lock()
	st := s.loadDownloadHistoryState(cx)
	if source == "ao3" {
		st.AO3Hidden[key] = time.Now()
	} else {
		st.RanobeHidden[key] = time.Now()
	}
	err := s.saveDownloadHistoryState(cx, st)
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
	cx := s.active()
	if cx == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	s.downloadHistoryMu.Lock()
	st := s.loadDownloadHistoryState(cx)
	now := time.Now()
	if source == "ao3" {
		st.AO3Hidden = map[string]time.Time{}
		st.AO3ClearedAt = now
	} else {
		st.RanobeHidden = map[string]time.Time{}
		st.RanobeClearedAt = now
	}
	for key := range st.BatchHidden {
		if strings.HasPrefix(key, source+"\x00") {
			delete(st.BatchHidden, key)
		}
	}
	err := s.saveDownloadHistoryState(cx, st)
	s.downloadHistoryMu.Unlock()
	if err != nil {
		writeDownloadJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// downloadsHistoryDeleteGroup hides one download request from history without
// touching its books, tags or the library. Older entries without a recorded
// batch share a legacy bucket per source.
func (s *Server) downloadsHistoryDeleteGroup(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	source := strings.ToLower(strings.TrimSpace(r.FormValue("source")))
	batch := safeDownloadBatchID(r.FormValue("batch"))
	if batch == "" || !historyBatchSourceAllowed(source) {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid history group"})
		return
	}
	cx := s.active()
	if cx == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	s.downloadHistoryMu.Lock()
	st := s.loadDownloadHistoryState(cx)
	st.BatchHidden[historyBatchKey(source, batch)] = time.Now()
	err := s.saveDownloadHistoryState(cx, st)
	s.downloadHistoryMu.Unlock()
	if err != nil {
		writeDownloadJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func historyBatchSourceAllowed(source string) bool {
	switch source {
	case "ao3", "ffn", "wattpad", "ficbook", "ranobelib", "fanficfare":
		return true
	}
	return false
}
