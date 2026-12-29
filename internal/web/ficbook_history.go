package web

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"time"

	"bookbooru/internal/library"
)

type ficbookHistoryRow struct {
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

type ficbookHistoryPageData struct {
	baseData
	Rows []ficbookHistoryRow
}

func (s *Server) ficbookHistoryRows(cx *library.Gallery) []ficbookHistoryRow {
	if cx == nil {
		return nil
	}
	rows, err := cx.DB.Read.Query(`SELECT f.id, COALESCE(bm.title, ''), COALESCE(bm.author, ''),
		COALESCE(bm.chapters, ''), COALESCE(bm.extra, ''), f.canonical_path
		FROM book_metadata bm
		JOIN files f ON f.id = bm.file_id
		WHERE bm.extra LIKE '%ficbook_id%' AND f.is_missing = 0
		ORDER BY f.id DESC`)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	historyState := s.loadDownloadHistoryState(cx)
	var out []ficbookHistoryRow
	for rows.Next() {
		var row ficbookHistoryRow
		var extraRaw, path string
		if rows.Scan(&row.FileID, &row.Title, &row.Author, &row.Chapters, &extraRaw, &path) != nil {
			continue
		}
		var extra map[string]any
		if json.Unmarshal([]byte(extraRaw), &extra) != nil {
			continue
		}
		row.WorkID = extraStringValue(extra, "ficbook_id")
		if row.WorkID == "" {
			continue
		}
		row.Format = "epub"
		row.Downloaded = extraStringValue(extra, "downloaded_at")
		if t, err := time.Parse(time.RFC3339Nano, row.Downloaded); err == nil {
			row.Downloaded = t.Local().Format("2006-01-02 15:04")
		}
		row.FileName = filepath.Base(path)
		row.SourceURL = extraStringValue(extra, "ficbook_url")
		row.BatchID, row.BatchURL = downloadBatchFromExtra(extra, "ficbook")
		if historyBatchHidden(historyState, "ficbook", row.BatchID) {
			continue
		}
		out = append(out, row)
	}
	return out
}

func (s *Server) downloadsFicbookHistoryPage(w http.ResponseWriter, r *http.Request) {
	s.renderTemplate(w, "ficbook_history.html", ficbookHistoryPageData{
		baseData: s.base(r, "downloads", "Ficbook download history - "+s.booruName()),
		Rows:     s.ficbookHistoryRows(s.active()),
	})
}
