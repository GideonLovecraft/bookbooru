package web

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"bookbooru/internal/library"
)

type ffnHistoryRow struct {
	FileID     int64
	WorkID     int64
	Title      string
	Author     string
	Format     string
	Chapters   string
	Downloaded string
	FileName   string
	SourceURL  string
	BatchID    string
	BatchURL   string
}

type ffnHistoryPageData struct {
	baseData
	Rows []ffnHistoryRow
}

func (s *Server) ffnHistoryRows(cx *library.Gallery) []ffnHistoryRow {
	if cx == nil {
		return nil
	}
	rows, err := cx.DB.Read.Query(`SELECT f.id, COALESCE(bm.title, ''), COALESCE(bm.author, ''),
		COALESCE(bm.chapters, ''), COALESCE(bm.extra, ''), f.canonical_path
		FROM book_metadata bm
		JOIN files f ON f.id = bm.file_id
		WHERE bm.extra LIKE '%ffn_id%' AND f.is_missing = 0
		ORDER BY f.id DESC`)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	historyState := s.loadDownloadHistoryState(cx)
	var out []ffnHistoryRow
	for rows.Next() {
		var row ffnHistoryRow
		var extraRaw, path string
		if rows.Scan(&row.FileID, &row.Title, &row.Author, &row.Chapters, &extraRaw, &path) != nil {
			continue
		}
		var extra map[string]any
		if json.Unmarshal([]byte(extraRaw), &extra) != nil {
			continue
		}
		row.WorkID = extraInt64Value(extra, "ffn_id")
		if row.WorkID <= 0 {
			continue
		}
		row.Format = strings.ToLower(extraStringValue(extra, "ffn_format"))
		if row.Format == "" {
			row.Format = strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
		}
		row.Downloaded = extraStringValue(extra, "downloaded_at")
		if t, err := time.Parse(time.RFC3339Nano, row.Downloaded); err == nil {
			row.Downloaded = t.Local().Format("2006-01-02 15:04")
		}
		row.FileName = filepath.Base(path)
		row.SourceURL = extraStringValue(extra, "ffn_url")
		row.BatchID, row.BatchURL = downloadBatchFromExtra(extra, "ffn")
		if historyBatchHidden(historyState, "ffn", row.BatchID) {
			continue
		}
		out = append(out, row)
	}
	return out
}

func (s *Server) downloadsFFNHistoryPage(w http.ResponseWriter, r *http.Request) {
	s.renderTemplate(w, "ffn_history.html", ffnHistoryPageData{
		baseData: s.base(r, "downloads", "FFN download history - "+s.booruName()),
		Rows:     s.ffnHistoryRows(s.active()),
	})
}
