package web

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"net/http"
	"sort"
	"strings"
	"time"

	"bookbooru/internal/ao3"
	"bookbooru/internal/library"
	"bookbooru/internal/ranobelib"
	"bookbooru/internal/shared/logx"
)

// downloadFailure is a failed request that can be retried without needing the
// original search page to still be open. Entries are kept across restarts.
type downloadFailure struct {
	Key                string                 `json:"key"`
	Source             string                 `json:"source,omitempty"`
	Title              string                 `json:"title,omitempty"`
	Format             string                 `json:"format,omitempty"`
	URL                string                 `json:"url,omitempty"`
	Slug               string                 `json:"slug,omitempty"`
	Lang               string                 `json:"lang,omitempty"`
	BatchID            string                 `json:"batch_id,omitempty"`
	BatchURL           string                 `json:"batch_url,omitempty"`
	AO3ID              int64                  `json:"ao3_id,omitempty"`
	AO3Chapters        string                 `json:"ao3_chapters,omitempty"`
	FFNID              int64                  `json:"ffn_id,omitempty"`
	FFNChapters        string                 `json:"ffn_chapters,omitempty"`
	WattpadChapters    string                 `json:"wattpad_chapters,omitempty"`
	BranchID           int64                  `json:"branch_id,omitempty"`
	Volume             string                 `json:"volume,omitempty"`
	Chapters           []ranobelib.ChapterKey `json:"chapters,omitempty"`
	Force              bool                   `json:"force,omitempty"`
	ChapterStart       int                    `json:"chapter_start,omitempty"`
	ChapterEnd         int                    `json:"chapter_end,omitempty"`
	SplitEvery         int                    `json:"split_every,omitempty"`
	SplitSeries        bool                   `json:"split_series,omitempty"`
	FanFicFareUpdate   bool                   `json:"fanficfare_update,omitempty"`
	FanFicFareDebug    bool                   `json:"fanficfare_debug,omitempty"`
	FanFicFareBegin    string                 `json:"fanficfare_begin,omitempty"`
	FanFicFareEnd      string                 `json:"fanficfare_end,omitempty"`
	FanFicFareCookies  string                 `json:"fanficfare_cookies,omitempty"`
	FanFicFareProgress bool                   `json:"fanficfare_progress,omitempty"`
	ExistingFileID     int64                  `json:"existing_file_id,omitempty"`
	Error              string                 `json:"error"`
	FailedAt           time.Time              `json:"failed_at"`
	Attempts           int                    `json:"attempts"`
}

func (s *Server) downloadFailureGallery(req downloadRequest) *library.Gallery {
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

func (s *Server) loadDownloadFailures(cx *library.Gallery) []downloadFailure {
	if cx == nil || cx.DB == nil {
		return nil
	}
	rows, err := cx.DB.Read.Query(`SELECT payload FROM download_failures`)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	var out []downloadFailure
	for rows.Next() {
		var raw string
		if rows.Scan(&raw) != nil {
			continue
		}
		var failure downloadFailure
		if json.Unmarshal([]byte(raw), &failure) == nil && failure.Key != "" {
			out = append(out, failure)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].FailedAt.Equal(out[j].FailedAt) {
			return out[i].FailedAt.After(out[j].FailedAt)
		}
		return out[i].Key < out[j].Key
	})
	return out
}

func (s *Server) saveDownloadFailures(cx *library.Gallery, failures []downloadFailure) error {
	if cx == nil || cx.DB == nil {
		return fmt.Errorf("no active library")
	}
	tx, err := cx.DB.Write.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM download_failures`); err != nil {
		return err
	}
	for _, failure := range failures {
		raw, err := json.Marshal(failure)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO download_failures (key, failed_at, payload) VALUES (?, ?, ?)`,
			failure.Key, failure.FailedAt.UTC().Format(time.RFC3339Nano), string(raw)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Server) downloadFailureList() []downloadFailure {
	return s.loadDownloadFailures(s.active())
}

func downloadFailureKey(req downloadRequest) string {
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		format = "auto"
	}
	if req.Source == "ao3" || (req.Source == "" && req.AO3ID > 0) {
		if req.AO3ID > 0 {
			return fmt.Sprintf("ao3:%d:%s", req.AO3ID, format)
		}
		return "ao3:url:" + strings.TrimSpace(req.AO3URL)
	}
	if req.Source == "ranobelib" {
		h := fnv.New64a()
		fmt.Fprintf(h, "%s|%d|%s|", req.Slug, req.BranchID, req.Volume)
		for _, ch := range req.Chapters {
			fmt.Fprintf(h, "%s|%s|", ch.Volume, ch.Number)
		}
		return fmt.Sprintf("ranobelib:%s:%d:%x", req.Slug, req.BranchID, h.Sum64())
	}
	if req.Source == "ffn" {
		format := strings.ToLower(strings.TrimSpace(req.Format))
		if format == "" {
			format = "epub"
		}
		return fmt.Sprintf("ffn:%d:%s", req.FFNID, format)
	}
	if req.Source == "wattpad" {
		format := strings.ToLower(strings.TrimSpace(req.Format))
		if format == "" {
			format = "epub"
		}
		return fmt.Sprintf("wattpad:%s:%s", req.Slug, format)
	}
	if req.Source == "ficbook" {
		return fmt.Sprintf("ficbook:%s:epub", req.Slug)
	}
	if req.Source == "fanficfare" {
		format := strings.ToLower(strings.TrimSpace(req.Format))
		if format == "" {
			format = "epub"
		}
		url := strings.TrimSpace(req.FanFicFareURL)
		if url == "" {
			url = strings.TrimSpace(req.Slug)
		}
		return fmt.Sprintf("fanficfare:%s:%s", url, format)
	}
	return req.Source + ":" + req.Title
}

func downloadFailureFor(req downloadRequest, errMsg string) downloadFailure {
	if strings.TrimSpace(errMsg) == "" {
		errMsg = "download failed"
	}
	if strings.TrimSpace(req.Source) == "" && req.AO3ID > 0 {
		req.Source = "ao3"
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		if req.AO3ID > 0 {
			title = fmt.Sprintf("AO3 work %d", req.AO3ID)
		} else {
			title = req.Slug
		}
	}
	url := strings.TrimSpace(req.AO3URL)
	if url == "" && req.Source == "ao3" && req.AO3ID > 0 {
		url = strings.TrimRight(ao3.BaseURL, "/") + "/works/" + fmt.Sprintf("%d", req.AO3ID)
	}
	if url == "" && req.Source == "ranobelib" && req.Slug != "" {
		url = ranobelib.NovelURL(req.Slug)
	}
	if url == "" && req.Source == "ffn" {
		url = req.FFNURL
	}
	if url == "" && req.Source == "fanficfare" {
		url = strings.TrimSpace(req.FanFicFareURL)
	}
	if title == "" && req.Source == "ffn" && req.FFNID > 0 {
		title = fmt.Sprintf("FFN story %d", req.FFNID)
	}
	return downloadFailure{
		Key: downloadFailureKey(req), Source: req.Source, Title: title,
		Format: req.Format, URL: url, Slug: req.Slug, Lang: req.Lang,
		BatchID: req.BatchID, BatchURL: req.BatchURL,
		AO3ID: req.AO3ID, AO3Chapters: req.AO3Chapters, BranchID: req.BranchID,
		FFNID: req.FFNID, FFNChapters: req.FFNChapters,
		WattpadChapters: req.WattpadChapters,
		Volume:          req.Volume, Chapters: req.Chapters, Force: req.Force,
		ChapterStart: req.ChapterStart, ChapterEnd: req.ChapterEnd, SplitEvery: req.SplitEvery,
		SplitSeries:        req.SplitSeries,
		FanFicFareUpdate:   req.FanFicFareUpdate,
		FanFicFareDebug:    req.FanFicFareDebug,
		FanFicFareBegin:    req.FanFicFareBegin,
		FanFicFareEnd:      req.FanFicFareEnd,
		FanFicFareCookies:  req.FanFicFareCookies,
		FanFicFareProgress: req.FanFicFareProgress,
		ExistingFileID:     req.ExistingFileID,
		Error:              errMsg, FailedAt: time.Now().UTC(), Attempts: 1,
	}
}

func (s *Server) recordDownloadFailure(req downloadRequest, errMsg string) {
	failure := downloadFailureFor(req, errMsg)
	cx := s.downloadFailureGallery(req)
	if cx == nil {
		return
	}
	s.downloadFailuresMu.Lock()
	defer s.downloadFailuresMu.Unlock()
	failures := s.loadDownloadFailures(cx)
	found := false
	for i := range failures {
		if failures[i].Key != failure.Key {
			continue
		}
		failure.Attempts = failures[i].Attempts + 1
		failures[i] = failure
		found = true
		break
	}
	if !found {
		failures = append([]downloadFailure{failure}, failures...)
	}
	sort.SliceStable(failures, func(i, j int) bool {
		return failures[i].FailedAt.After(failures[j].FailedAt)
	})
	if len(failures) > 1000 {
		failures = failures[:1000]
	}
	if err := s.saveDownloadFailures(cx, failures); err != nil {
		logx.Warnf("download failures: save: %v", err)
	}
}

func (s *Server) clearDownloadFailure(req downloadRequest) {
	key := downloadFailureKey(req)
	cx := s.downloadFailureGallery(req)
	if cx == nil {
		return
	}
	s.downloadFailuresMu.Lock()
	defer s.downloadFailuresMu.Unlock()
	failures := s.loadDownloadFailures(cx)
	for i := range failures {
		if failures[i].Key != key {
			continue
		}
		failures = append(failures[:i], failures[i+1:]...)
		if err := s.saveDownloadFailures(cx, failures); err != nil {
			logx.Warnf("download failures: save: %v", err)
		}
		return
	}
}

func (s *Server) removeDownloadFailure(key string) bool {
	cx := s.active()
	if cx == nil {
		return false
	}
	s.downloadFailuresMu.Lock()
	defer s.downloadFailuresMu.Unlock()
	failures := s.loadDownloadFailures(cx)
	for i := range failures {
		if failures[i].Key != key {
			continue
		}
		failures = append(failures[:i], failures[i+1:]...)
		if err := s.saveDownloadFailures(cx, failures); err != nil {
			logx.Warnf("download failures: save: %v", err)
		}
		return true
	}
	return false
}

func (s *Server) clearDownloadFailures() {
	cx := s.active()
	if cx == nil {
		return
	}
	s.downloadFailuresMu.Lock()
	defer s.downloadFailuresMu.Unlock()
	if err := s.saveDownloadFailures(cx, nil); err != nil {
		logx.Warnf("download failures: save: %v", err)
	}
}

func (s *Server) downloadRequestFromFailure(f downloadFailure, cx *library.Gallery) downloadRequest {
	return downloadRequest{
		Source: f.Source, Slug: f.Slug, Lang: f.Lang, Title: f.Title,
		Format: f.Format, AO3ID: f.AO3ID, AO3URL: f.URL, AO3Chapters: f.AO3Chapters,
		BatchID: f.BatchID, BatchURL: f.BatchURL,
		FFNID: f.FFNID, FFNURL: f.URL, FFNChapters: f.FFNChapters, WattpadChapters: f.WattpadChapters,
		BranchID: f.BranchID, Volume: f.Volume, Chapters: f.Chapters, Force: f.Force,
		ChapterStart: f.ChapterStart, ChapterEnd: f.ChapterEnd, SplitEvery: f.SplitEvery,
		SplitSeries:   f.SplitSeries,
		FanFicFareURL: f.URL, FanFicFareUpdate: f.FanFicFareUpdate, FanFicFareDebug: f.FanFicFareDebug,
		FanFicFareBegin: f.FanFicFareBegin, FanFicFareEnd: f.FanFicFareEnd,
		FanFicFareCookies: f.FanFicFareCookies, FanFicFareProgress: f.FanFicFareProgress,
		ExistingFileID: f.ExistingFileID,
		Gallery:        s.activeGallery(), GalleryDir: cx.GalleryPath,
	}
}

func (s *Server) downloadsFailureRetry(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	key := strings.TrimSpace(r.FormValue("key"))
	if key == "" {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid failure"})
		return
	}
	cx := s.active()
	if cx == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	for _, failure := range s.downloadFailureList() {
		if failure.Key != key {
			continue
		}
		queued, err := s.queueDownloadRequest(s.downloadRequestFromFailure(failure, cx))
		if err != nil {
			writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true, "queued": queued})
		return
	}
	writeDownloadJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "failure not found"})
}

func (s *Server) downloadsFailureRetryAll(w http.ResponseWriter, r *http.Request) {
	cx := s.active()
	if cx == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	failures := s.downloadFailureList()
	queued, failed := 0, 0
	var firstErr error
	for _, failure := range failures {
		if _, err := s.queueDownloadRequest(s.downloadRequestFromFailure(failure, cx)); err != nil {
			failed++
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		queued++
	}
	if queued == 0 && firstErr != nil {
		writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": firstErr.Error(), "queued": 0})
		return
	}
	errMsg := ""
	if firstErr != nil {
		errMsg = firstErr.Error()
	}
	writeDownloadJSON(w, http.StatusAccepted, map[string]any{
		"ok": true, "queued": queued, "failed_to_queue": failed, "error": errMsg,
	})
}

func (s *Server) downloadsFailureRemove(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	key := strings.TrimSpace(r.FormValue("key"))
	if key == "" {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid failure"})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "removed": s.removeDownloadFailure(key)})
}

func (s *Server) downloadsFailureClear(w http.ResponseWriter, r *http.Request) {
	s.clearDownloadFailures()
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}
