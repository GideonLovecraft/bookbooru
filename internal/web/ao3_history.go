package web

import (
	"encoding/json"
	"fmt"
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
	"bookbooru/internal/library"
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
	Chapters     string
	Tags         []string
	WorkUID      string
	BatchID      string
	BatchURL     string
}

type ao3TagCount struct {
	Name  string
	Count int
}

// ao3CurrentBookTags is the exact tag set already on downloaded AO3 works. It
// is a no-request preview for the Download page; AO3 tag pages are only read
// when the user explicitly starts a sync.
func ao3CurrentBookTags(galleryPath string) ([]ao3TagCount, int) {
	works, err := ao3DownloadedWorks(galleryPath)
	if err != nil {
		return nil, 0
	}
	byKey := map[string]*ao3TagCount{}
	for _, work := range works {
		for _, name := range work.Tags {
			key := ao3TagKey(name)
			if key == "" {
				continue
			}
			tag := byKey[key]
			if tag == nil {
				tag = &ao3TagCount{Name: name}
				byKey[key] = tag
			}
			tag.Count++
		}
	}
	tags := make([]ao3TagCount, 0, len(byKey))
	for _, tag := range byKey {
		tags = append(tags, *tag)
	}
	sort.Slice(tags, func(i, j int) bool {
		if tags[i].Count != tags[j].Count {
			return tags[i].Count > tags[j].Count
		}
		return strings.ToLower(tags[i].Name) < strings.ToLower(tags[j].Name)
	})
	return tags, len(works)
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
	AddedTags      []string  `json:"added_tags,omitempty"`
	Error          string    `json:"error,omitempty"`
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
	batchID, batchURL := downloadBatchFromExtra(m.Extra, "ao3")
	return ao3DownloadedWork{
		ID: id, Title: m.Title, Author: m.Author, Format: format, URL: url,
		DownloadedAt: sidecarDownloadedAt(m, info.ModTime()), Chapters: m.Chapters, Tags: tags, WorkUID: m.WorkUID,
		BatchID: batchID, BatchURL: batchURL,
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
			if existing.WorkUID == "" {
				existing.WorkUID = work.WorkUID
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
	return names
}

func ao3UsedTags(galleryPath string) ([]string, error) {
	works, err := ao3DownloadedWorks(galleryPath)
	if err != nil {
		return nil, err
	}
	return ao3UniqueWorkTags(works), nil
}

// ao3WorkTagHistoryFor classifies each work tag against what this pass
// fetched, what was already cached, and what failed.
func ao3WorkTagHistoryFor(work ao3DownloadedWork, state ao3TagSyncState, fetched, failed map[string]bool) ao3WorkTagHistory {
	h := ao3WorkTagHistory{
		WorkID: work.ID, Title: work.Title, Author: work.Author, Format: work.Format,
		UpdatedAt: time.Now().UTC(), Total: len(work.Tags),
	}
	for _, name := range work.Tags {
		key := ao3TagKey(name)
		switch {
		case failed[key]:
			h.Failed++
			h.FailedTags = append(h.FailedTags, name)
		case fetched[key]:
			h.Downloaded++
			h.DownloadedTags = append(h.DownloadedTags, name)
		case state.Pages[key] != nil:
			h.Skipped++
			h.SkippedTags = append(h.SkippedTags, name)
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

func ao3HistoryError(h ao3WorkTagHistory, fetchErrors map[string]string) string {
	if h.Failed == 0 {
		return ""
	}
	var parts []string
	for _, tag := range h.FailedTags {
		if msg := fetchErrors[ao3TagKey(tag)]; msg != "" {
			parts = append(parts, tag+": "+msg)
			if len(parts) == 3 {
				break
			}
		}
	}
	if len(parts) == 0 {
		return fmt.Sprintf("%d tag page(s) could not be read; retry this work.", h.Failed)
	}
	if h.Failed > len(parts) {
		parts = append(parts, fmt.Sprintf("and %d more", h.Failed-len(parts)))
	}
	return strings.Join(parts, "; ")
}

type ao3HistoryRow struct {
	WorkID               int64
	Title                string
	Author               string
	Format               string
	URL                  string
	SourceURL            string
	BookURL              string
	DownloadedAt         time.Time
	Chapters             string
	Total                int
	Synced               int
	SyncedPct            int
	PendingCached        int
	PendingFetch         int
	Skipped              int
	SyncedTags           []string
	PendingCachedTags    []string
	PendingFetchTags     []string
	SkippedTags          []string
	FailedTags           []string
	PendingCachedReasons map[string]string
	HasHistory           bool
	Downloaded           int
	LastCached           int
	LastFailed           int
	UpdatedAt            time.Time
	Status               string
	Error                string
	BatchID              string
	BatchURL             string
}

type ao3HistoryPageData struct {
	baseData
	Rows        []ao3HistoryRow
	DownloadLog []ao3DownloadLogEntry
	Page        int
	TotalPages  int
	Total       int
	Base        string
}

func (s *Server) ao3HistoryRows(cx *library.Gallery) []ao3HistoryRow {
	if cx == nil {
		return nil
	}
	works, _ := ao3DownloadedWorksDB(cx.DB)
	historyState := s.loadDownloadHistoryState(cx)
	state := s.loadAO3TagStateFor(cx)
	readiness := newAO3TagReadiness(cx)
	rows := make([]ao3HistoryRow, 0, len(works))
	for _, work := range works {
		key := ao3WorkHistoryKey(work.ID)
		if historyTimeHidden(historyState.AO3Hidden, historyState.AO3ClearedAt, key, work.DownloadedAt) {
			continue
		}
		if historyBatchHidden(historyState, "ao3", work.BatchID) {
			continue
		}
		row := ao3HistoryRow{
			WorkID: work.ID, Title: work.Title, Author: work.Author, Format: work.Format,
			URL: work.URL, SourceURL: work.URL, DownloadedAt: work.DownloadedAt, Chapters: work.Chapters, Total: len(work.Tags),
			BookURL: s.localWorkURL(cx, work.WorkUID), BatchID: work.BatchID, BatchURL: work.BatchURL,
		}
		if row.Title == "" {
			row.Title = "AO3 work " + strconv.FormatInt(work.ID, 10)
		}
		history, hasHistory := state.History[ao3WorkHistoryKey(work.ID)]
		beforeLive, live := state.BeforeReady[ao3WorkHistoryKey(work.ID)]
		live = live && state.InProgress
		failedSet := map[string]bool{}
		addedSet := map[string]bool{}
		if live {
			for _, name := range work.Tags {
				key := ao3TagKey(name)
				if beforeLive[key] {
					continue
				}
				if page := state.Pages[key]; page != nil && readiness.pageReady(page, state.Pages) {
					addedSet[key] = true
				}
			}
		} else if hasHistory {
			for _, name := range history.FailedTags {
				failedSet[ao3TagKey(name)] = true
			}
			for _, name := range history.AddedTags {
				addedSet[ao3TagKey(name)] = true
			}
		}
		for _, tag := range work.Tags {
			key := ao3TagKey(tag)
			switch {
			case !live && failedSet[key]:
				row.Skipped++
				row.FailedTags = append(row.FailedTags, tag)
			case state.Pages[key] == nil:
				row.PendingFetch++
				row.PendingFetchTags = append(row.PendingFetchTags, tag)
			default:
				problem := readiness.pageProblem(state.Pages[key], state.Pages)
				switch {
				case problem != "":
					row.PendingCached++
					row.PendingCachedTags = append(row.PendingCachedTags, tag)
					if row.PendingCachedReasons == nil {
						row.PendingCachedReasons = map[string]string{}
					}
					row.PendingCachedReasons[tag] = problem
				case addedSet[key]:
					row.Synced++
					row.SyncedTags = append(row.SyncedTags, tag)
				default:
					row.Skipped++
					row.SkippedTags = append(row.SkippedTags, tag)
				}
			}
		}
		if row.Total > 0 {
			row.SyncedPct = row.Synced * 100 / row.Total
		}
		if hasHistory {
			row.HasHistory = true
			row.Downloaded, row.LastCached = history.Downloaded, history.Skipped
			row.LastFailed = history.Failed
			row.UpdatedAt, row.Status = history.UpdatedAt, history.Status
			row.Error = history.Error
		}
		rows = append(rows, row)
	}
	return rows
}

func (s *Server) ao3HistoryPage(cx *library.Gallery, page int) (rows []ao3HistoryRow, current, totalPages, total int) {
	all := s.ao3HistoryRows(cx)
	total = len(all)
	start, end, totalPages, current := historyPage(total, page)
	if start < 0 {
		start = 0
	}
	if end > len(all) {
		end = len(all)
	}
	return all[start:end], current, totalPages, total
}

func (s *Server) downloadsAO3HistoryPage(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	rows, current, totalPages, total := s.ao3HistoryPage(s.active(), page)
	back := parseBackContext(r)
	backQuery := string(back.QueryString("?"))
	for i := range rows {
		if rows[i].BookURL != "" {
			rows[i].BookURL += backQuery
		}
	}
	s.renderTemplate(w, "ao3_history.html", ao3HistoryPageData{
		baseData: s.base(r, "downloads", "AO3 downloads and tags - "+s.booruName()),
		Rows:     rows, DownloadLog: s.loadAO3DownloadLog(200), Page: current, TotalPages: totalPages, Total: total,
		Base: "/downloads/ao3/history?page=" + string(back.QueryString("&")),
	})
}

type ao3HistoryProgressRow struct {
	WorkID               int64             `json:"work_id"`
	Total                int               `json:"total"`
	Synced               int               `json:"synced"`
	PendingCached        int               `json:"pending_cached"`
	PendingFetch         int               `json:"pending_fetch"`
	Skipped              int               `json:"skipped"`
	SyncedTags           []string          `json:"synced_tags"`
	PendingCachedTags    []string          `json:"pending_cached_tags"`
	PendingFetchTags     []string          `json:"pending_fetch_tags"`
	SkippedTags          []string          `json:"skipped_tags"`
	FailedTags           []string          `json:"failed_tags"`
	PendingCachedReasons map[string]string `json:"pending_cached_reasons"`
}

func (s *Server) downloadsAO3HistoryProgress(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	rows, current, totalPages, total := s.ao3HistoryPage(s.active(), page)
	out := make([]ao3HistoryProgressRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, ao3HistoryProgressRow{
			WorkID: row.WorkID, Total: row.Total, Synced: row.Synced,
			PendingCached: row.PendingCached, PendingFetch: row.PendingFetch,
			Skipped: row.Skipped, SyncedTags: row.SyncedTags,
			PendingCachedTags: row.PendingCachedTags, PendingFetchTags: row.PendingFetchTags,
			SkippedTags: row.SkippedTags, FailedTags: row.FailedTags,
			PendingCachedReasons: row.PendingCachedReasons,
		})
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{
		"ok": true, "page": current, "pages": totalPages, "total": total, "rows": out,
	})
}

func (s *Server) downloadsAO3HistoryRetry(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	var ids []int64
	seen := map[int64]bool{}
	for _, raw := range r.Form["work_id"] {
		id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err != nil || id <= 0 {
			writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid AO3 work"})
			return
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid AO3 work"})
		return
	}
	s.startAO3TagSync(w, r, ids)
}

func (s *Server) downloadsAO3HistoryRedownload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	id, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("work_id")), 10, 64)
	if err != nil || id <= 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid AO3 work"})
		return
	}
	cx := s.active()
	if cx == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	format := strings.TrimSpace(r.FormValue("format"))
	title, sourceURL := "", ""
	batchID, batchURL := "", ""
	if works, err := ao3DownloadedWorksDB(cx.DB); err == nil {
		for _, work := range works {
			if work.ID != id {
				continue
			}
			if title == "" {
				title = work.Title
			}
			if sourceURL == "" {
				sourceURL = work.URL
			}
			if format == "" {
				format = work.Format
			}
			batchID, batchURL = work.BatchID, work.BatchURL
			break
		}
	}
	queued, err := s.startAO3Redownload(cx, id, format, title, sourceURL, batchID, batchURL)
	if err != nil {
		writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true, "queued": queued})
}

// downloadsAO3HistoryUpdate checks the AO3 source for a work the library
// already has and queues a fresh download only when AO3 reports more
// chapters. The regular Redownload button remains the forced path.
func (s *Server) downloadsAO3HistoryUpdate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	id, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("work_id")), 10, 64)
	if err != nil || id <= 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid AO3 work"})
		return
	}
	cx := s.active()
	if cx == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	works, err := ao3DownloadedWorksDB(cx.DB)
	if err != nil {
		writeDownloadJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	var work *ao3DownloadedWork
	for i := range works {
		if works[i].ID == id {
			work = &works[i]
			break
		}
	}
	if work == nil {
		writeDownloadJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "this AO3 work is not in the library history"})
		return
	}
	wp, err := s.ao3.FetchWork(r.Context(), work.URL)
	if err != nil {
		s.writeAO3Error(w, err)
		return
	}
	oldCount := ao3ChapterCount(work.Chapters)
	newCount := ao3ChapterCount(wp.Chapters)
	if oldCount > 0 && newCount <= oldCount {
		message := fmt.Sprintf("AO3 work %d is already up to date (%s chapters).", id, firstNonEmpty(wp.Chapters, work.Chapters, "same"))
		writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "up_to_date": true, "message": message})
		return
	}
	queued, err := s.startAO3Redownload(cx, id, work.Format, firstNonEmpty(wp.Title, work.Title), wp.URL, work.BatchID, work.BatchURL)
	if err != nil {
		writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	message := fmt.Sprintf("AO3 has %s chapters (was %s); queued an update.", firstNonEmpty(wp.Chapters, "more"), firstNonEmpty(work.Chapters, "unknown"))
	writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true, "queued": queued, "message": message})
}
