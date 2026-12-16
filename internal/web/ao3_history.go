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

	"bookbooru/internal/ao3"
	"bookbooru/internal/book"
)

// ao3DownloadedWork is one AO3 work present in the library sidecars. Tags are
// only the work's membership list; their canonical definitions come from AO3
// tag pages.
type ao3DownloadedWork struct {
	ID           int64
	Title        string
	Author       string
	Format       string
	URL          string
	DownloadedAt time.Time
	Tags         []string
}

// ao3WorkTagHistory is the last tag-page pass for one downloaded work.
type ao3WorkTagHistory struct {
	WorkID         int64     `json:"work_id"`
	Title          string    `json:"title,omitempty"`
	Author         string    `json:"author,omitempty"`
	Format         string    `json:"format,omitempty"`
	UpdatedAt      time.Time `json:"updated_at,omitempty"`
	Status         string    `json:"status,omitempty"`
	Total          int       `json:"total"`
	Downloaded     int       `json:"downloaded"`
	Skipped        int       `json:"skipped"`
	Failed         int       `json:"failed"`
	DownloadedTags []string  `json:"downloaded_tags,omitempty"`
	SkippedTags    []string  `json:"skipped_tags,omitempty"`
	FailedTags     []string  `json:"failed_tags,omitempty"`
}

func ao3WorkHistoryKey(id int64) string { return strconv.FormatInt(id, 10) }

func ao3WorkFromSidecar(path string, m book.Metadata, info fs.FileInfo) (ao3DownloadedWork, bool) {
	id := int64(0)
	if raw, ok := m.Extra["ao3_id"].(float64); ok {
		id = int64(raw)
	}
	if id == 0 {
		id = ao3.WorkIDFromURL(m.Source)
	}
	source := strings.ToLower(strings.TrimSpace(m.Source))
	if id == 0 {
		return ao3DownloadedWork{}, false
	}
	if !strings.Contains(source, "archiveofourown.org") {
		// AO3 downloads always carry a work URL. A numeric id alone is enough
		// for a sidecar, but don't steal tags from unrelated book metadata.
		if _, ok := m.Extra["ao3_id"]; !ok {
			return ao3DownloadedWork{}, false
		}
	}
	format, _ := m.Extra["ao3_format"].(string)
	if format == "" {
		if ext := filepath.Ext(strings.TrimSuffix(path, ".json")); ext != "" {
			format = strings.TrimPrefix(ext, ".")
		}
	}
	url, _ := m.Extra["ao3_url"].(string)
	if url == "" {
		url = m.Source
	}
	if url == "" {
		url = strings.TrimRight(ao3.BaseURL, "/") + "/works/" + strconv.FormatInt(id, 10)
	}
	tags := ao3SidecarTagNames(m)
	return ao3DownloadedWork{
		ID: id, Title: m.Title, Author: m.Author, Format: format, URL: url,
		DownloadedAt: info.ModTime(), Tags: tags,
	}, true
}

func ao3SidecarTagNames(m book.Metadata) []string {
	seen := map[string]bool{}
	var names []string
	for _, tag := range m.Tags {
		switch strings.ToLower(strings.TrimSpace(tag.Category)) {
		case "fandom", "warning", "ao3_category", "relationship", "character", "general":
		default:
			continue
		}
		name := strings.TrimSpace(tag.Name)
		if name == "" {
			continue
		}
		key := ao3TagKey(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		names = append(names, name)
	}
	return names
}

// ao3DownloadedWorks returns one row per AO3 work, merging files that hold
// different formats of the same work.
func ao3DownloadedWorks(galleryPath string) ([]ao3DownloadedWork, error) {
	byID := map[int64]*ao3DownloadedWork{}
	seen := map[int64]map[string]bool{}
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
		info, err := d.Info()
		if err != nil {
			return nil
		}
		work, ok := ao3WorkFromSidecar(path, m, info)
		if !ok {
			return nil
		}
		if existing := byID[work.ID]; existing != nil {
			if existing.Title == "" {
				existing.Title = work.Title
			}
			if existing.Author == "" {
				existing.Author = work.Author
			}
			if existing.Format == "" {
				existing.Format = work.Format
			}
			if existing.URL == "" {
				existing.URL = work.URL
			}
			if work.DownloadedAt.After(existing.DownloadedAt) {
				existing.DownloadedAt = work.DownloadedAt
			}
			for _, tag := range work.Tags {
				if seen[work.ID][ao3TagKey(tag)] {
					continue
				}
				seen[work.ID][ao3TagKey(tag)] = true
				existing.Tags = append(existing.Tags, tag)
			}
			return nil
		}
		copyWork := work
		byID[work.ID] = &copyWork
		seen[work.ID] = map[string]bool{}
		for _, tag := range work.Tags {
			seen[work.ID][ao3TagKey(tag)] = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]ao3DownloadedWork, 0, len(byID))
	for _, work := range byID {
		out = append(out, *work)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].DownloadedAt.Equal(out[j].DownloadedAt) {
			return out[i].DownloadedAt.After(out[j].DownloadedAt)
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}

func ao3UniqueWorkTags(works []ao3DownloadedWork) []string {
	seen := map[string]bool{}
	var names []string
	for _, work := range works {
		for _, name := range work.Tags {
			key := ao3TagKey(name)
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

func ao3UsedTags(galleryPath string) ([]string, error) {
	works, err := ao3DownloadedWorks(galleryPath)
	if err != nil {
		return nil, err
	}
	return ao3UniqueWorkTags(works), nil
}

// ao3WorkTagHistoryFor classifies each work tag against the tag-page cache.
// A cache hit means this pass reused an existing AO3 tag page.
func ao3WorkTagHistoryFor(work ao3DownloadedWork, state ao3TagSyncState, cacheBefore map[string]bool) ao3WorkTagHistory {
	h := ao3WorkTagHistory{
		WorkID: work.ID, Title: work.Title, Author: work.Author, Format: work.Format,
		UpdatedAt: time.Now().UTC(), Total: len(work.Tags),
	}
	for _, name := range work.Tags {
		key := ao3TagKey(name)
		switch {
		case cacheBefore[key]:
			h.Skipped++
			h.SkippedTags = append(h.SkippedTags, name)
		case state.Pages[key] != nil:
			h.Downloaded++
			h.DownloadedTags = append(h.DownloadedTags, name)
		default:
			h.Failed++
			h.FailedTags = append(h.FailedTags, name)
		}
	}
	switch {
	case h.Total == 0:
		h.Status = "empty"
	case h.Failed > 0:
		h.Status = "partial"
	default:
		h.Status = "complete"
	}
	return h
}

type ao3HistoryRow struct {
	WorkID         int64
	Title          string
	Author         string
	Format         string
	URL            string
	DownloadedAt   time.Time
	Total          int
	Cached         int
	HasHistory     bool
	Downloaded     int
	Skipped        int
	Failed         int
	DownloadedTags []string
	SkippedTags    []string
	FailedTags     []string
	UpdatedAt      time.Time
	Status         string
}

type ao3HistoryPageData struct {
	baseData
	Rows []ao3HistoryRow
}

func (s *Server) downloadsAO3HistoryPage(w http.ResponseWriter, r *http.Request) {
	cx := s.active()
	var works []ao3DownloadedWork
	if cx != nil {
		works, _ = ao3DownloadedWorks(cx.GalleryPath)
	}
	state := s.loadAO3TagState()
	rows := make([]ao3HistoryRow, 0, len(works))
	for _, work := range works {
		row := ao3HistoryRow{
			WorkID: work.ID, Title: work.Title, Author: work.Author, Format: work.Format,
			URL: work.URL, DownloadedAt: work.DownloadedAt, Total: len(work.Tags),
		}
		for _, tag := range work.Tags {
			if state.Pages[ao3TagKey(tag)] != nil {
				row.Cached++
			}
		}
		if row.Title == "" {
			row.Title = "AO3 work " + strconv.FormatInt(work.ID, 10)
		}
		if h, ok := state.History[ao3WorkHistoryKey(work.ID)]; ok {
			row.HasHistory = true
			row.Downloaded, row.Skipped, row.Failed = h.Downloaded, h.Skipped, h.Failed
			row.DownloadedTags, row.SkippedTags, row.FailedTags = h.DownloadedTags, h.SkippedTags, h.FailedTags
			row.UpdatedAt, row.Status = h.UpdatedAt, h.Status
		}
		rows = append(rows, row)
	}
	s.renderTemplate(w, "ao3_history.html", ao3HistoryPageData{
		baseData: s.base(r, "downloads", "AO3 download history - "+s.booruName()),
		Rows:     rows,
	})
}

func (s *Server) downloadsAO3HistoryRetry(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	id, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("work_id")), 10, 64)
	if err != nil || id <= 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid AO3 work"})
		return
	}
	s.startAO3TagSync(w, r, id)
}
