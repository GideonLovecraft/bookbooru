package web

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"bookbooru/internal/library"
)

type wattpadHistoryRow struct {
	FileID     int64
	WorkID     string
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

type wattpadHistoryPageData struct {
	baseData
	Rows []wattpadHistoryRow
}

func (s *Server) wattpadHistoryRows(cx *library.Gallery) []wattpadHistoryRow {
	if cx == nil {
		return nil
	}
	rows, err := cx.DB.Read.Query(`SELECT f.id, COALESCE(bm.title, ''), COALESCE(bm.author, ''),
		COALESCE(bm.chapters, ''), COALESCE(bm.extra, ''), f.canonical_path
		FROM book_metadata bm
		JOIN files f ON f.id = bm.file_id
		WHERE bm.extra LIKE '%wattpad_id%' AND f.is_missing = 0
		ORDER BY f.id DESC`)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	historyState := s.loadDownloadHistoryState(cx)
	var out []wattpadHistoryRow
	for rows.Next() {
		var row wattpadHistoryRow
		var extraRaw, path string
		if rows.Scan(&row.FileID, &row.Title, &row.Author, &row.Chapters, &extraRaw, &path) != nil {
			continue
		}
		var extra map[string]any
		if json.Unmarshal([]byte(extraRaw), &extra) != nil {
			continue
		}
		row.WorkID = extraStringValue(extra, "wattpad_id")
		if row.WorkID == "" {
			continue
		}
		row.Format = wattpadNormalizeFormat(extraStringValue(extra, "wattpad_format"))
		if extraStringValue(extra, "wattpad_format") == "" {
			row.Format = wattpadNormalizeFormat(strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), "."))
		}
		row.Downloaded = extraStringValue(extra, "downloaded_at")
		if t, err := time.Parse(time.RFC3339Nano, row.Downloaded); err == nil {
			row.Downloaded = t.Local().Format("2006-01-02 15:04")
		}
		row.FileName = filepath.Base(path)
		row.SourceURL = extraStringValue(extra, "wattpad_url")
		row.BatchID, row.BatchURL = downloadBatchFromExtra(extra, "wattpad")
		if historyBatchHidden(historyState, "wattpad", row.BatchID) {
			continue
		}
		out = append(out, row)
	}
	return out
}

func (s *Server) downloadsWattpadHistoryPage(w http.ResponseWriter, r *http.Request) {
	s.renderTemplate(w, "wattpad_history.html", wattpadHistoryPageData{
		baseData: s.base(r, "downloads", "Wattpad download history - "+s.booruName()),
		Rows:     s.wattpadHistoryRows(s.active()),
	})
}
