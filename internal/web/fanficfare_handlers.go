package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"bookbooru/internal/config"
	"bookbooru/internal/library"
)

type fanficFarePageData struct {
	baseData
	Runtime        fanficFareRuntimeInfo
	Formats        []string
	SupportedSites []string
	SitesError     string
}

func (s *Server) downloadsFanFicFarePage(w http.ResponseWriter, r *http.Request) {
	data := fanficFarePageData{
		baseData: s.base(r, "downloads", "FanFicFare - "+s.booruName()),
		Runtime:  s.fanficFareRuntimeInfo(),
		Formats:  fanficFareFormats,
	}
	if sites, err := s.fanficFareSupportedSites(r.Context()); err != nil {
		data.SitesError = err.Error()
	} else {
		data.SupportedSites = fanficFareSiteNames(sites)
	}
	s.renderTemplate(w, "fanficfare.html", data)
}

type fanficFareStatusView struct {
	Runtime    fanficFareRuntimeInfo `json:"runtime"`
	Running    bool                  `json:"running"`
	Status     string                `json:"status"`
	Title      string                `json:"title,omitempty"`
	Log        string                `json:"log,omitempty"`
	Error      string                `json:"error,omitempty"`
	Message    string                `json:"message,omitempty"`
	QueueCount int                   `json:"queue_count"`
}

func (s *Server) readFanficFareLog(rel string) string {
	rel = strings.TrimSpace(strings.ReplaceAll(rel, "\\", "/"))
	if rel == "" {
		return ""
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return ""
	}
	return readTail(s.fanficFareDir(clean), fanficFareLogLimit)
}

func (s *Server) downloadsFanFicFareStatus(w http.ResponseWriter, r *http.Request) {
	info := s.fanficFareRuntimeInfo()
	out := fanficFareStatusView{Runtime: info, Status: "idle", QueueCount: len(s.ranobeQueueItems())}
	current := s.currentDownloadItem()
	if current != nil && current.Source == "fanficfare" {
		out.Running, out.Status = true, "running"
		out.Title = current.Title
		if s.jobs != nil {
			if st := s.jobs.Get(); st != nil {
				out.Message = st.Message
			}
		}
		if s.fanficfare != nil {
			s.fanficfare.mu.Lock()
			out.Log = s.readFanficFareLog(s.fanficfare.currentLog)
			s.fanficfare.mu.Unlock()
		}
		writeDownloadJSON(w, http.StatusOK, out)
		return
	}
	if s.fanficfare != nil {
		s.fanficfare.mu.Lock()
		last := s.fanficfare.last
		if last != nil {
			copy := *last
			out.Status, out.Title, out.Error = copy.Status, copy.Title, copy.Error
			out.Log = s.readFanficFareLog(copy.Log)
		}
		s.fanficfare.mu.Unlock()
	}
	writeDownloadJSON(w, http.StatusOK, out)
}

func (s *Server) downloadsFanFicFareInstall(w http.ResponseWriter, r *http.Request) {
	if s.fanficfare == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "FanFicFare manager is not initialized"})
		return
	}
	started := s.startFanFicFareInstall()
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "started": started})
}

func fanficFareChecked(r *http.Request, name string) bool {
	switch strings.ToLower(strings.TrimSpace(r.FormValue(name))) {
	case "1", "on", "true", "yes":
		return true
	}
	return false
}

func fanficFareIsFFNHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	return host == "fanfiction.net" || host == "www.fanfiction.net" || host == "m.fanfiction.net"
}

func (s *Server) ensureNativeFFNBrowser() error {
	if s.ffnAuth == nil {
		return fmt.Errorf("FFN browser session is unavailable")
	}
	if s.ffnAuth.BrowserVerified() {
		return nil
	}
	if err := s.ffnAuth.StartWindowLogin(false); err != nil {
		return err
	}
	deadline := time.Now().Add(45 * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(500 * time.Millisecond)
		if s.ffnAuth.BrowserVerified() {
			return nil
		}
		if _, _, errMsg := s.ffnAuth.BrowserWindowStatus(); errMsg != "" {
			return fmt.Errorf("FFN browser session: %s", errMsg)
		}
	}
	return fmt.Errorf("opened the FFN browser for verification; finish the Cloudflare step if shown, then retry")
}

func (s *Server) downloadsFanFicFareQueue(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	rawURL := strings.TrimSpace(r.FormValue("url"))
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "paste a complete http(s) story URL"})
		return
	}
	if sites, siteErr := s.fanficFareSupportedSites(r.Context()); siteErr == nil && len(sites) > 0 && !fanficFareSiteMatches(rawURL, sites) {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": fmt.Sprintf("FanFicFare does not support site %q with the installed adapters. Expand Supported sites on the FanFicFare page to choose a supported site.", u.Hostname())})
		return
	}
	format := strings.ToLower(strings.TrimSpace(r.FormValue("format")))
	if format == "" {
		format = "epub"
	}
	if !fanficFareValidFormat(format) {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "choose EPUB, HTML, or MOBI"})
		return
	}
	update, force, debug := fanficFareChecked(r, "update"), fanficFareChecked(r, "force"), fanficFareChecked(r, "debug")
	if update && format != "epub" {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Update only works with EPUB"})
		return
	}
	if update && force {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "choose Update or Force overwrite, not both"})
		return
	}
	begin, end, err := normalizeFanficFareRange(r.FormValue("begin"), r.FormValue("end"))
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	scope, scopeErr := parseDownloadScopeValues(begin, end, r.FormValue("split_every"))
	if scopeErr != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": scopeErr.Error()})
		return
	}
	if update && scope.splits() {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "chapter splitting cannot be combined with Update existing EPUB"})
		return
	}
	if update && (begin != "" || end != "") {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "chapter range cannot be combined with Update existing EPUB"})
		return
	}
	cookies, err := normalizeFanficFareCookieFile(r.FormValue("cookies"))
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if !s.fanficFareRuntimeInfo().Ready {
		writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "FanFicFare is still being installed. Wait for the runtime status to become ready."})
		return
	}
	cx := s.active()
	if cx == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	req := downloadRequest{
		Source: "fanficfare", Slug: rawURL, Title: u.Hostname(), Format: format, FanFicFareURL: rawURL,
		FanFicFareUpdate: update, FanFicFareDebug: debug, Force: force,
		FanFicFareBegin: begin, FanFicFareEnd: end, FanFicFareCookies: cookies, FanFicFareProgress: fanficFareChecked(r, "progressbar"),
		ChapterStart: scope.Start, ChapterEnd: scope.End, SplitEvery: scope.SplitEvery,
		Gallery: s.activeGallery(), GalleryDir: cx.GalleryPath,
	}
	queued, err := s.queueDownloadRequest(req)
	if err != nil {
		writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true, "queued": queued})
}

func (s *Server) downloadsFanFicFareSettings(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	auto := fanficFareChecked(r, "auto_update")
	if err := s.withConfig(func(c *config.Config) error {
		c.FanFicFare.AutoUpdate = auto
		if r.Form.Has("python") {
			c.FanFicFare.Python = strings.TrimSpace(r.FormValue("python"))
		}
		return nil
	}); err != nil {
		writeDownloadJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "auto_update": auto})
}

type fanficFareHistoryRow struct {
	FileID     int64
	Title      string
	Author     string
	Format     string
	Chapters   string
	Downloaded string
	FileName   string
	SourceURL  string
	Site       string
	StoryID    string
	Log        string
	BatchID    string
	BatchURL   string
}

type fanficFareHistoryPageData struct {
	baseData
	Rows []fanficFareHistoryRow
}

func (s *Server) fanficFareHistoryRows(cx *library.Gallery) []fanficFareHistoryRow {
	if cx == nil {
		return nil
	}
	rows, err := cx.DB.Read.Query(`SELECT f.id, COALESCE(bm.title, ''), COALESCE(bm.author, ''),
		COALESCE(bm.chapters, ''), COALESCE(bm.extra, ''), f.canonical_path
		FROM book_metadata bm JOIN files f ON f.id = bm.file_id
		WHERE bm.extra LIKE '%fanficfare_id%' AND f.is_missing = 0
		ORDER BY f.id DESC`)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	historyState := s.loadDownloadHistoryState(cx)
	var out []fanficFareHistoryRow
	for rows.Next() {
		var row fanficFareHistoryRow
		var extraRaw, filePath string
		if rows.Scan(&row.FileID, &row.Title, &row.Author, &row.Chapters, &extraRaw, &filePath) != nil {
			continue
		}
		var extra map[string]any
		if json.Unmarshal([]byte(extraRaw), &extra) != nil {
			continue
		}
		row.StoryID = extraStringValue(extra, "fanficfare_id")
		if row.StoryID == "" {
			continue
		}
		row.Format = strings.ToLower(extraStringValue(extra, "fanficfare_format"))
		if row.Format == "" {
			row.Format = strings.TrimPrefix(strings.ToLower(filepath.Ext(filePath)), ".")
		}
		row.Downloaded = extraStringValue(extra, "downloaded_at")
		if t, err := time.Parse(time.RFC3339Nano, row.Downloaded); err == nil {
			row.Downloaded = t.Local().Format("2006-01-02 15:04")
		}
		row.FileName = filepath.Base(filePath)
		row.SourceURL = extraStringValue(extra, "fanficfare_url")
		row.Site = extraStringValue(extra, "fanficfare_siteabbrev")
		if row.Site == "" {
			row.Site = extraStringValue(extra, "fanficfare_site")
		}
		row.Log = s.readFanficFareLog(extraStringValue(extra, "fanficfare_log"))
		row.BatchID, row.BatchURL = downloadBatchFromExtra(extra, "fanficfare")
		if historyBatchHidden(historyState, "fanficfare", row.BatchID) {
			continue
		}
		out = append(out, row)
	}
	return out
}

func (s *Server) downloadsFanFicFareHistoryPage(w http.ResponseWriter, r *http.Request) {
	s.renderTemplate(w, "fanficfare_history.html", fanficFareHistoryPageData{
		baseData: s.base(r, "downloads", "FanFicFare download history - "+s.booruName()),
		Rows:     s.fanficFareHistoryRows(s.active()),
	})
}
