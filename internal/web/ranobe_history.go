package web

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/book"
)

type ranobeDownloadedWork struct {
	Key          string
	WorkUID      string
	RanobeID     int64
	Title        string
	Author       string
	Format       string
	SourceURL    string
	Volume       string
	Branch       string
	Chapters     string
	Language     string
	DownloadedAt time.Time
}

func ranobeDownloadedWorks(galleryPath string) ([]ranobeDownloadedWork, error) {
	var works []ranobeDownloadedWork
	err := filepath.WalkDir(galleryPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".json") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		var m book.Metadata
		if json.Unmarshal(raw, &m) != nil {
			return nil
		}
		if _, ok := m.Extra["ranobelib_id"]; !ok {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		id := int64(0)
		switch rawID := m.Extra["ranobelib_id"].(type) {
		case float64:
			id = int64(rawID)
		case string:
			id, _ = strconv.ParseInt(rawID, 10, 64)
		}
		if id == 0 {
			return nil
		}
		volume, _ := m.Extra["ranobelib_volume"].(string)
		if volume == "" {
			switch rawVolume := m.Extra["ranobelib_volume"].(type) {
			case float64:
				volume = strconv.FormatInt(int64(rawVolume), 10)
			case string:
				volume = rawVolume
			}
		}
		branch, _ := m.Extra["ranobelib_branch"].(string)
		format := filepath.Ext(strings.TrimSuffix(path, ".json"))
		format = strings.TrimPrefix(format, ".")
		key := m.WorkUID
		if key == "" {
			key = "path:" + path
		}
		works = append(works, ranobeDownloadedWork{
			Key: key, WorkUID: m.WorkUID, RanobeID: id, Title: m.Title, Author: m.Author,
			Format: format, SourceURL: m.Source, Volume: volume, Branch: branch,
			Chapters: m.Chapters, Language: m.Language, DownloadedAt: sidecarDownloadedAt(m, info.ModTime()),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(works, func(i, j int) bool {
		if !works[i].DownloadedAt.Equal(works[j].DownloadedAt) {
			return works[i].DownloadedAt.After(works[j].DownloadedAt)
		}
		return works[i].RanobeID > works[j].RanobeID
	})
	return works, nil
}

type ranobeHistoryRow struct {
	Key          string
	Title        string
	Author       string
	Format       string
	SourceURL    string
	BookURL      string
	Volume       string
	Branch       string
	Chapters     string
	Language     string
	DownloadedAt time.Time
}

type ranobeHistoryPageData struct {
	baseData
	Rows       []ranobeHistoryRow
	Page       int
	TotalPages int
	Total      int
	Base       string
}

func (s *Server) downloadsRanobeHistoryPage(w http.ResponseWriter, r *http.Request) {
	cx := s.active()
	var works []ranobeDownloadedWork
	if cx != nil {
		works, _ = ranobeDownloadedWorks(cx.GalleryPath)
	}
	s.downloadHistoryMu.Lock()
	historyState := s.loadDownloadHistoryState()
	s.downloadHistoryMu.Unlock()
	rows := make([]ranobeHistoryRow, 0, len(works))
	for _, work := range works {
		if historyTimeHidden(historyState.RanobeHidden, historyState.RanobeClearedAt, work.Key, work.DownloadedAt) {
			continue
		}
		row := ranobeHistoryRow{
			Key: work.Key, Title: work.Title, Author: work.Author, Format: work.Format,
			SourceURL: work.SourceURL, Volume: work.Volume, Branch: work.Branch,
			Chapters: work.Chapters, Language: work.Language, DownloadedAt: work.DownloadedAt,
		}
		if row.Title == "" {
			row.Title = "RanobeLIB work " + strconv.FormatInt(work.RanobeID, 10)
		}
		if cx != nil {
			row.BookURL = s.localWorkURL(cx, work.WorkUID)
		}
		rows = append(rows, row)
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	start, end, totalPages, current := historyPage(len(rows), page)
	s.renderTemplate(w, "ranobe_history.html", ranobeHistoryPageData{
		baseData: s.base(r, "downloads", "RanobeLIB download history - "+s.booruName()),
		Rows:     rows[start:end], Page: current, TotalPages: totalPages, Total: len(rows),
		Base: "/downloads/ranobelib/history?page=",
	})
}
