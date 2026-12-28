package web

import (
	"time"

	"bookbooru/internal/library"
	"bookbooru/internal/shared/logx"
)

// ao3DownloadLogEntry is one finished AO3 download attempt (including skips,
// failures and cancellations). It is deliberately narrow: the download queue
// has the live state, this table is the searchable trail after the fact.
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

func (s *Server) ao3DownloadLogTarget(req downloadRequest) *library.Gallery {
	if req.Gallery != "" {
		if cx := s.get(req.Gallery); cx != nil && cx.DB != nil {
			return cx
		}
	}
	if cx := s.active(); cx != nil && cx.DB != nil {
		return cx
	}
	return nil
}

func (s *Server) appendAO3DownloadLog(req downloadRequest, status, summary, errMsg string) {
	if req.Source != "ao3" || req.AO3ID == 0 {
		return
	}
	cx := s.ao3DownloadLogTarget(req)
	if cx == nil {
		return
	}
	entry := ao3DownloadLogEntry{
		Time: time.Now().UTC(), WorkID: req.AO3ID, Title: req.Title, Format: req.Format,
		URL: req.AO3URL, Chapters: req.AO3Chapters, Status: status, Summary: summary, Error: errMsg,
	}
	s.ao3LogMu.Lock()
	defer s.ao3LogMu.Unlock()
	if _, err := cx.DB.Write.Exec(`INSERT INTO ao3_download_log
		(logged_at, work_id, title, format, url, chapters, status, summary, error)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		entry.Time.Format(time.RFC3339Nano), entry.WorkID, entry.Title, entry.Format, entry.URL,
		entry.Chapters, entry.Status, entry.Summary, entry.Error); err != nil {
		logx.Warnf("AO3 download log: save: %v", err)
	}
}

func (s *Server) loadAO3DownloadLog(limit int) []ao3DownloadLogEntry {
	if limit <= 0 {
		return nil
	}
	cx := s.active()
	if cx == nil || cx.DB == nil {
		return nil
	}
	rows, err := cx.DB.Read.Query(`SELECT logged_at, work_id, title, format, url, chapters, status, summary, error
		FROM ao3_download_log ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	entries := make([]ao3DownloadLogEntry, 0, limit)
	for rows.Next() {
		var entry ao3DownloadLogEntry
		var at string
		if rows.Scan(&at, &entry.WorkID, &entry.Title, &entry.Format, &entry.URL,
			&entry.Chapters, &entry.Status, &entry.Summary, &entry.Error) != nil {
			continue
		}
		if entry.WorkID == 0 {
			continue
		}
		if t, err := time.Parse(time.RFC3339Nano, at); err == nil {
			entry.Time = t
		}
		entries = append(entries, entry)
	}
	return entries
}
