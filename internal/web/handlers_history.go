package web

import (
	"net/http"

	"bookbooru/internal/shared/logx"
)

type historyPageData struct {
	baseData
	Rows       []historyRow
	Opened     int
	InProgress int
	Finished   int
	PagesRead  int64
	WordsRead  int64
}

type historyRow struct {
	ID       int64
	Title    string
	Author   string
	Percent  int
	OpenedAt string
}

func (s *Server) historyHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db().Read.Query(
		`SELECT i.id, COALESCE(bm.title, ''), COALESCE(bm.author, ''),
		        COALESCE(p.percent, 0), h.opened_at
		 FROM book_history h
		 JOIN images i ON i.id = h.image_id
		 LEFT JOIN book_metadata bm ON bm.image_id = i.id
		 LEFT JOIN book_progress p ON p.image_id = i.id
		 ORDER BY h.opened_at DESC
		 LIMIT 20`)
	if err != nil {
		logx.Warnf("history: %v", err)
		http.Error(w, "Could not load reading history.", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var data historyPageData
	for rows.Next() {
		var row historyRow
		var percent float64
		if err := rows.Scan(&row.ID, &row.Title, &row.Author, &percent, &row.OpenedAt); err != nil {
			http.Error(w, "Could not load reading history.", http.StatusInternalServerError)
			return
		}
		row.Percent = int(percent*100 + 0.5)
		data.Rows = append(data.Rows, row)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "Could not load reading history.", http.StatusInternalServerError)
		return
	}

	_ = s.db().Read.QueryRow(`SELECT COUNT(*) FROM book_history`).Scan(&data.Opened)
	stats, err := s.db().Read.Query(
		`SELECT COALESCE(p.percent, 0), COALESCE(bm.characters, 0), COALESCE(bm.words, 0)
		 FROM book_progress p
		 JOIN images i ON i.id = p.image_id
		 LEFT JOIN book_metadata bm ON bm.image_id = i.id`)
	if err == nil {
		defer stats.Close()
		for stats.Next() {
			var percent float64
			var chars, words int64
			if err := stats.Scan(&percent, &chars, &words); err != nil {
				break
			}
			switch {
			case percent >= 0.98:
				data.Finished++
			case percent > 0:
				data.InProgress++
			}
			pages := (chars + 1799) / 1800
			if chars == 0 && words > 0 {
				pages = (words + 299) / 300
			}
			data.PagesRead += int64(float64(pages) * percent)
			data.WordsRead += int64(float64(words) * percent)
		}
	}

	data.baseData = s.base(r, "history", "Reading history - "+s.booruName())
	s.renderTemplate(w, "history.html", data)
}