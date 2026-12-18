package web

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// ao3DownloadLogEntry is one finished AO3 download attempt (including skips,
// failures and cancellations). It is deliberately narrow: the download queue
// has the live state, this file is the searchable trail after the fact.
type ao3DownloadLogEntry struct {
	Time     time.Time `json:"time"`
	WorkID   int64     `json:"work_id"`
	Title    string    `json:"title,omitempty"`
	Format   string    `json:"format,omitempty"`
	URL      string    `json:"url,omitempty"`
	Chapters string    `json:"chapters,omitempty"`
	Status   string    `json:"status"`
	Summary  string    `json:"summary,omitempty"`
	Error    string    `json:"error,omitempty"`
}

func (s *Server) ao3DownloadLogPath() string {
	if s.dataPath() == "" {
		return ""
	}
	return filepath.Join(s.dataPath(), "ao3", "download-log.jsonl")
}

func (s *Server) appendAO3DownloadLog(req downloadRequest, status, summary, errMsg string) {
	if req.Source != "ao3" || req.AO3ID == 0 {
		return
	}
	path := s.ao3DownloadLogPath()
	if path == "" {
		return
	}
	entry := ao3DownloadLogEntry{
		Time: time.Now().UTC(), WorkID: req.AO3ID, Title: req.Title, Format: req.Format,
		URL: req.AO3URL, Chapters: req.AO3Chapters, Status: status, Summary: summary, Error: errMsg,
	}
	line, err := json.Marshal(entry)
	if err != nil {
		return
	}
	s.ao3LogMu.Lock()
	defer s.ao3LogMu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(line, '\n'))
}

func (s *Server) loadAO3DownloadLog(limit int) []ao3DownloadLogEntry {
	if limit <= 0 {
		return nil
	}
	path := s.ao3DownloadLogPath()
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	entries := make([]ao3DownloadLogEntry, 0, limit)
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	for scanner.Scan() {
		var entry ao3DownloadLogEntry
		if json.Unmarshal(scanner.Bytes(), &entry) != nil || entry.WorkID == 0 {
			continue
		}
		entries = append(entries, entry)
	}
	if len(entries) > limit {
		entries = entries[len(entries)-limit:]
	}
	for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}
	return entries
}
