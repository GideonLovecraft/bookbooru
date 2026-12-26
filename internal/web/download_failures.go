package web

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"net/http"
	"os"
	"path/filepath"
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
	Key             string                 `json:"key"`
	Source          string                 `json:"source,omitempty"`
	Title           string                 `json:"title,omitempty"`
	Format          string                 `json:"format,omitempty"`
	URL             string                 `json:"url,omitempty"`
	Slug            string                 `json:"slug,omitempty"`
	Lang            string                 `json:"lang,omitempty"`
	AO3ID           int64                  `json:"ao3_id,omitempty"`
	AO3Chapters     string                 `json:"ao3_chapters,omitempty"`
	FFNID           int64                  `json:"ffn_id,omitempty"`
	FFNChapters     string                 `json:"ffn_chapters,omitempty"`
	WattpadChapters string                 `json:"wattpad_chapters,omitempty"`
	BranchID        int64                  `json:"branch_id,omitempty"`
	Volume          string                 `json:"volume,omitempty"`
	Chapters        []ranobelib.ChapterKey `json:"chapters,omitempty"`
	Force           bool                   `json:"force,omitempty"`
	ChapterStart    int                    `json:"chapter_start,omitempty"`
	ChapterEnd      int                    `json:"chapter_end,omitempty"`
	SplitEvery      int                    `json:"split_every,omitempty"`
	SplitSeries     bool                   `json:"split_series,omitempty"`
	Error           string                 `json:"error"`
	FailedAt        time.Time              `json:"failed_at"`
	Attempts        int                    `json:"attempts"`
}

func (s *Server) downloadFailuresPath() string {
	return filepath.Join(s.dataPath(), "download-failures.json")
}

func (s *Server) loadDownloadFailuresLocked() {
	if s.downloadFailuresLoaded {
		return
	}
	s.downloadFailuresLoaded = true
	raw, err := os.ReadFile(s.downloadFailuresPath())
	if err != nil {
		return
	}
	if err := json.Unmarshal(raw, &s.downloadFailures); err != nil {
		logx.Warnf("download failures: read saved failures: %v", err)
		s.downloadFailures = nil
	}
}

func (s *Server) saveDownloadFailuresLocked() error {
	raw, err := json.MarshalIndent(s.downloadFailures, "", "  ")
	if err != nil {
		return err
	}
	path := s.downloadFailuresPath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "download-failures-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	_ = os.Remove(path)
	return os.Rename(tmpName, path)
}

func (s *Server) downloadFailureList() []downloadFailure {
	s.downloadFailuresMu.Lock()
	defer s.downloadFailuresMu.Unlock()
	s.loadDownloadFailuresLocked()
	out := append([]downloadFailure(nil), s.downloadFailures...)
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].FailedAt.Equal(out[j].FailedAt) {
			return out[i].FailedAt.After(out[j].FailedAt)
		}
		return out[i].Key < out[j].Key
	})
	return out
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
	if title == "" && req.Source == "ffn" && req.FFNID > 0 {
		title = fmt.Sprintf("FFN story %d", req.FFNID)
	}
	return downloadFailure{
		Key: downloadFailureKey(req), Source: req.Source, Title: title,
		Format: req.Format, URL: url, Slug: req.Slug, Lang: req.Lang,
		AO3ID: req.AO3ID, AO3Chapters: req.AO3Chapters, BranchID: req.BranchID,
		FFNID: req.FFNID, FFNChapters: req.FFNChapters,
		WattpadChapters: req.WattpadChapters,
		Volume:          req.Volume, Chapters: req.Chapters, Force: req.Force,
		ChapterStart: req.ChapterStart, ChapterEnd: req.ChapterEnd, SplitEvery: req.SplitEvery,
		SplitSeries: req.SplitSeries,
		Error:       errMsg, FailedAt: time.Now().UTC(), Attempts: 1,
	}
}

func (s *Server) recordDownloadFailure(req downloadRequest, errMsg string) {
	failure := downloadFailureFor(req, errMsg)
	s.downloadFailuresMu.Lock()
	defer s.downloadFailuresMu.Unlock()
	s.loadDownloadFailuresLocked()
	found := false
	for i := range s.downloadFailures {
		if s.downloadFailures[i].Key != failure.Key {
			continue
		}
		failure.Attempts = s.downloadFailures[i].Attempts + 1
		s.downloadFailures[i] = failure
		found = true
		break
	}
	if !found {
		s.downloadFailures = append([]downloadFailure{failure}, s.downloadFailures...)
	}
	sort.SliceStable(s.downloadFailures, func(i, j int) bool {
		return s.downloadFailures[i].FailedAt.After(s.downloadFailures[j].FailedAt)
	})
	if len(s.downloadFailures) > 1000 {
		s.downloadFailures = s.downloadFailures[:1000]
	}
	if err := s.saveDownloadFailuresLocked(); err != nil {
		logx.Warnf("download failures: save: %v", err)
	}
}

func (s *Server) clearDownloadFailure(req downloadRequest) {
	key := downloadFailureKey(req)
	s.downloadFailuresMu.Lock()
	defer s.downloadFailuresMu.Unlock()
	s.loadDownloadFailuresLocked()
	for i := range s.downloadFailures {
		if s.downloadFailures[i].Key != key {
			continue
		}
		s.downloadFailures = append(s.downloadFailures[:i], s.downloadFailures[i+1:]...)
		if err := s.saveDownloadFailuresLocked(); err != nil {
			logx.Warnf("download failures: save: %v", err)
		}
		return
	}
}

func (s *Server) removeDownloadFailure(key string) bool {
	s.downloadFailuresMu.Lock()
	defer s.downloadFailuresMu.Unlock()
	s.loadDownloadFailuresLocked()
	for i := range s.downloadFailures {
		if s.downloadFailures[i].Key != key {
			continue
		}
		s.downloadFailures = append(s.downloadFailures[:i], s.downloadFailures[i+1:]...)
		if err := s.saveDownloadFailuresLocked(); err != nil {
			logx.Warnf("download failures: save: %v", err)
		}
		return true
	}
	return false
}

func (s *Server) clearDownloadFailures() {
	s.downloadFailuresMu.Lock()
	defer s.downloadFailuresMu.Unlock()
	s.downloadFailuresLoaded = true
	s.downloadFailures = nil
	if err := s.saveDownloadFailuresLocked(); err != nil {
		logx.Warnf("download failures: save: %v", err)
	}
}

func (s *Server) downloadRequestFromFailure(f downloadFailure, cx *library.Gallery) downloadRequest {
	return downloadRequest{
		Source: f.Source, Slug: f.Slug, Lang: f.Lang, Title: f.Title,
		Format: f.Format, AO3ID: f.AO3ID, AO3URL: f.URL, AO3Chapters: f.AO3Chapters,
		FFNID: f.FFNID, FFNURL: f.URL, FFNChapters: f.FFNChapters, WattpadChapters: f.WattpadChapters,
		BranchID: f.BranchID, Volume: f.Volume, Chapters: f.Chapters, Force: f.Force,
		ChapterStart: f.ChapterStart, ChapterEnd: f.ChapterEnd, SplitEvery: f.SplitEvery,
		SplitSeries: f.SplitSeries,
		Gallery:     s.activeGallery(), GalleryDir: cx.GalleryPath,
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
