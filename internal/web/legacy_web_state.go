package web

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bookbooru/internal/library"
	"bookbooru/internal/shared/logx"
)

// migrateLegacyWebState folds the old per-data-folder JSON/JSONL files into
// the gallery databases. Global legacy files are copied into every gallery so
// whichever library the user opens has the history; after this one-time move
// each gallery records its own future downloads. A file is removed only after
// every target gallery either accepted it or already had the data.
func (s *Server) migrateLegacyWebState() {
	if s == nil || s.set == nil {
		return
	}
	dir := s.dataPath()
	if dir == "" {
		return
	}
	galleries := s.set.All()
	if len(galleries) == 0 {
		return
	}
	s.migrateLegacyAO3TagState(dir, galleries)
	s.migrateLegacyJSONState(dir, galleries, "download-history.json", "download history",
		func(cx *library.Gallery) bool {
			var one int
			return cx.DB.Read.QueryRow(`SELECT 1 FROM download_history_state WHERE id = 1`).Scan(&one) == nil
		},
		func(cx *library.Gallery, raw []byte) error {
			st := emptyDownloadHistoryState()
			if json.Unmarshal(raw, &st) != nil {
				return errLegacyState
			}
			return s.saveDownloadHistoryState(cx, st)
		})
	s.migrateLegacyJSONState(dir, galleries, "download-failures.json", "download failures",
		func(cx *library.Gallery) bool {
			var one int
			return cx.DB.Read.QueryRow(`SELECT 1 FROM download_failures LIMIT 1`).Scan(&one) == nil
		},
		func(cx *library.Gallery, raw []byte) error {
			var failures []downloadFailure
			if len(strings.TrimSpace(string(raw))) > 0 && json.Unmarshal(raw, &failures) != nil {
				return errLegacyState
			}
			return s.saveDownloadFailures(cx, failures)
		})
	s.migrateLegacyAO3DownloadLog(dir, galleries)
}

var errLegacyState = &legacyStateError{}

type legacyStateError struct{}

func (*legacyStateError) Error() string { return "invalid legacy state file" }

func (s *Server) migrateLegacyJSONState(dir string, galleries []*library.Gallery,
	file, label string, hasData func(*library.Gallery) bool, importData func(*library.Gallery, []byte) error) {
	path := filepath.Join(dir, file)
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	ok := true
	for _, cx := range galleries {
		if cx == nil || cx.DB == nil || hasData(cx) {
			continue
		}
		if err := importData(cx, raw); err != nil {
			logx.Warnf("legacy %s: import into %q: %v", label, cx.Name, err)
			ok = false
			continue
		}
	}
	if !ok {
		return
	}
	if err := os.Remove(path); err != nil {
		logx.Warnf("legacy %s: remove %s: %v", label, path, err)
		return
	}
	logx.Infof("legacy %s: moved into %s", label, "the gallery database")
}

func (s *Server) migrateLegacyAO3TagState(dir string, galleries []*library.Gallery) {
	path := filepath.Join(dir, "ao3", "tag-sync.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var state ao3TagSyncState
	if json.Unmarshal(raw, &state) != nil {
		return
	}
	var target *library.Gallery
	if state.Gallery != "" {
		target = s.get(state.Gallery)
	}
	if target == nil {
		target = s.active()
	}
	if target == nil || target.DB == nil {
		return
	}
	var one int
	hasState := target.DB.Read.QueryRow(`SELECT 1 FROM ao3_tag_sync_state WHERE id = 1`).Scan(&one) == nil
	if !hasState {
		if state.Gallery == "" {
			state.Gallery = target.Name
		}
		if err := s.saveAO3TagStateFor(target, state); err != nil {
			logx.Warnf("legacy AO3 tag state: import into %q: %v", target.Name, err)
			return
		}
	}
	if err := os.Remove(path); err != nil {
		logx.Warnf("legacy AO3 tag state: remove %s: %v", path, err)
		return
	}
	logx.Infof("legacy AO3 tag state: moved into %q", target.Name)
}

func (s *Server) migrateLegacyAO3DownloadLog(dir string, galleries []*library.Gallery) {
	path := filepath.Join(dir, "ao3", "download-log.jsonl")
	f, err := os.Open(path)
	if err != nil {
		return
	}
	var entries []ao3DownloadLogEntry
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 4096), 1<<20)
	for scan.Scan() {
		var entry ao3DownloadLogEntry
		if json.Unmarshal(scan.Bytes(), &entry) == nil && entry.WorkID != 0 {
			entries = append(entries, entry)
		}
	}
	_ = f.Close()
	if err := scan.Err(); err != nil {
		logx.Warnf("legacy AO3 download log: read %s: %v", path, err)
		return
	}
	for _, cx := range galleries {
		if cx == nil || cx.DB == nil {
			continue
		}
		var one int
		if cx.DB.Read.QueryRow(`SELECT 1 FROM ao3_download_log LIMIT 1`).Scan(&one) == nil {
			continue
		}
		if err := insertAO3DownloadLog(cx, entries); err != nil {
			logx.Warnf("legacy AO3 download log: import into %q: %v", cx.Name, err)
			return
		}
	}
	if err := os.Remove(path); err != nil {
		logx.Warnf("legacy AO3 download log: remove %s: %v", path, err)
		return
	}
	logx.Infof("legacy AO3 download log: moved %d entries into the gallery database", len(entries))
}

func insertAO3DownloadLog(cx *library.Gallery, entries []ao3DownloadLogEntry) error {
	if cx == nil || cx.DB == nil {
		return nil
	}
	tx, err := cx.DB.Write.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, entry := range entries {
		at := entry.Time
		if at.IsZero() {
			at = time.Now().UTC()
		}
		if _, err := tx.Exec(`INSERT INTO ao3_download_log
			(logged_at, work_id, title, format, url, chapters, status, summary, error)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			at.UTC().Format(time.RFC3339Nano), entry.WorkID, entry.Title, entry.Format, entry.URL,
			entry.Chapters, entry.Status, entry.Summary, entry.Error); err != nil {
			return err
		}
	}
	return tx.Commit()
}
