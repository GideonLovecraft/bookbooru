package web

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/book"
	"bookbooru/internal/i18n"
	"bookbooru/internal/models"
	"bookbooru/internal/ranobelib"
	"bookbooru/internal/shared/logx"
)

type downloadsPageData struct {
	baseData
	Source              string
	LoggedIn            bool
	User                string
	AO3Connected        bool
	AO3User             string
	APIBase             string
	LoginURL            string
	QueueOnly           bool
	AO3CurrentTags      []ao3TagCount
	AO3CurrentWorkCount int
}

func (s *Server) downloadsIndex(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/downloads/ao3", http.StatusFound)
}

func (s *Server) downloadsRanobePage(w http.ResponseWriter, r *http.Request) {
	logged, user := false, ""
	if s.ranobeAuth != nil {
		logged, user = s.ranobeAuth.Status()
	}
	loginURL := ""
	if !logged && s.ranobeAuth != nil {
		if u, err := s.ranobeAuth.StartBrowserAuth(); err == nil {
			loginURL = u
		}
	}
	s.renderTemplate(w, "downloads.html", downloadsPageData{
		baseData: s.base(r, "downloads", i18n.T("Download - %s", s.booruName())),
		Source:   "ranobelib",
		LoggedIn: logged,
		User:     user,
		APIBase:  ranobelib.DefaultAPI,
		LoginURL: loginURL,
	})
}

func (s *Server) downloadsAO3Page(w http.ResponseWriter, r *http.Request) {
	connected, user := false, ""
	if s.ao3Auth != nil {
		connected, user = s.ao3Auth.Status()
	}
	var currentTags []ao3TagCount
	currentWorks := 0
	if cx := s.active(); cx != nil {
		currentTags, currentWorks = ao3CurrentBookTagsDB(cx.DB)
	}
	s.renderTemplate(w, "downloads.html", downloadsPageData{
		baseData:            s.base(r, "downloads", i18n.T("Download AO3 - %s", s.booruName())),
		Source:              "ao3",
		AO3Connected:        connected,
		AO3User:             user,
		AO3CurrentTags:      currentTags,
		AO3CurrentWorkCount: currentWorks,
	})
}

func (s *Server) downloadsQueuePage(w http.ResponseWriter, r *http.Request) {
	s.renderTemplate(w, "downloads.html", downloadsPageData{
		baseData:  s.base(r, "downloads", i18n.T("Download queue - %s", s.booruName())),
		QueueOnly: true,
	})
}

func writeDownloadJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

var ranobeSlugRe = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// parseRanobeInput accepts a full book URL or its slug_url. A bare numeric id
// cannot be resolved by the API, so it is rejected with a useful message.
func parseRanobeInput(raw string) (slug, lang string, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", fmt.Errorf("paste a RanobeLIB book URL")
	}
	lang = "ru"
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		u, e := url.Parse(raw)
		if e != nil {
			return "", "", fmt.Errorf("invalid RanobeLIB URL")
		}
		host := strings.ToLower(u.Hostname())
		if host != "ranobelib.me" && host != "www.ranobelib.me" {
			return "", "", fmt.Errorf("only ranobelib.me links are supported")
		}
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		for i := 0; i < len(parts)-1; i++ {
			if parts[i] == "book" {
				if i > 0 && (parts[i-1] == "ru" || parts[i-1] == "en") {
					lang = parts[i-1]
				}
				slug = parts[i+1]
				break
			}
		}
	} else {
		raw = strings.Trim(raw, "/")
		parts := strings.Split(raw, "/")
		if len(parts) >= 2 && parts[len(parts)-2] == "book" {
			slug = parts[len(parts)-1]
			if len(parts) >= 3 && (parts[len(parts)-3] == "ru" || parts[len(parts)-3] == "en") {
				lang = parts[len(parts)-3]
			}
		} else if strings.Contains(raw, "--") {
			slug = raw
		}
	}
	if slug == "" {
		return "", "", fmt.Errorf("use a full RanobeLIB book URL (for example https://ranobelib.me/ru/book/26690--...)")
	}
	if !strings.Contains(slug, "--") {
		return "", "", fmt.Errorf("paste the full book URL: the slug must include the numeric id (26690--title)")
	}
	if !ranobeSlugRe.MatchString(slug) {
		return "", "", fmt.Errorf("book slug contains unsupported characters")
	}
	return slug, lang, nil
}

func (s *Server) ranobeAuthOrFail() *ranobelib.Auth {
	if s.ranobeAuth == nil {
		s.ranobeAuth = ranobelib.NewAuth(ranobelib.NewClient(), s.cfgSnapshot().Paths.DataPath)
	}
	return s.ranobeAuth
}

func (s *Server) newRanobeClient(ctx context.Context) *ranobelib.Client {
	if s.ranobeClientOverride != nil {
		return s.ranobeClientOverride
	}
	c := ranobelib.NewClient()
	c.BaseURL = ranobelib.ResolveAPIBase(ctx, s.cfgSnapshot().Paths.DataPath)
	if s.ranobeAuth != nil {
		s.ranobeAuth.Client.BaseURL = c.BaseURL
		if tok, err := s.ranobeAuth.Load(); err == nil && tok.AccessToken != "" {
			c.SetToken(tok.AccessToken)
		}
	}
	return c
}

func (s *Server) refreshRanobe(ctx context.Context, c *ranobelib.Client) bool {
	if s.ranobeAuth == nil {
		return false
	}
	if err := s.ranobeAuth.Refresh(ctx); err != nil {
		return false
	}
	if tok, err := s.ranobeAuth.Load(); err == nil {
		c.SetToken(tok.AccessToken)
		return true
	}
	return false
}

type dlBranch struct {
	ID    int64  `json:"id"`
	Teams string `json:"teams"`
	Count int    `json:"count"`
}

type dlChapter struct {
	Volume string `json:"volume"`
	Number string `json:"number"`
	Name   string `json:"name"`
}

type dlNovel struct {
	ID       int64    `json:"id"`
	Title    string   `json:"title"`
	Author   string   `json:"author"`
	Tags     []string `json:"tags"`
	Summary  string   `json:"summary"`
	CoverURL string   `json:"cover_url"`
	Source   string   `json:"source"`
	Status   string   `json:"status"`
	Year     string   `json:"year"`
	Language string   `json:"language"`
	Slug     string   `json:"slug"`
	Licensed bool     `json:"licensed"`
}

func (s *Server) downloadsNovel(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	slug, lang, err := parseRanobeInput(r.FormValue("url"))
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	c := s.newRanobeClient(ctx)
	novel, err := c.GetNovel(ctx, slug)
	if err != nil && ranobelib.IsUnauthorized(err) && s.refreshRanobe(ctx, c) {
		novel, err = c.GetNovel(ctx, slug)
	}
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	chapters, err := c.GetChapters(ctx, slug)
	if err != nil && ranobelib.IsUnauthorized(err) && s.refreshRanobe(ctx, c) {
		chapters, err = c.GetChapters(ctx, slug)
	}
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if len(chapters) == 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "this novel has no available chapters"})
		return
	}
	branches := ranobelib.BranchOptions(chapters)
	dlb := make([]dlBranch, 0, len(branches))
	for _, b := range branches {
		dlb = append(dlb, dlBranch{ID: b.ID, Teams: b.Teams, Count: b.Count})
	}
	dlc := make([]dlChapter, 0, len(chapters))
	for _, ch := range chapters {
		dlc = append(dlc, dlChapter{Volume: ch.Volume, Number: ch.Number, Name: ch.Name})
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{
		"ok": true,
		"novel": dlNovel{
			ID: novel.ID, Title: novel.Title(), Author: novel.Author(), Tags: novel.TagNames(),
			Summary: ranobelib.SummaryPlain(novel.Summary), CoverURL: novel.CoverURL(),
			Source: ranobelib.NovelURL(novel.SlugURL), Status: novel.StatusLabel(),
			Year: novel.Year(), Language: lang, Slug: novel.SlugURL, Licensed: novel.IsLicensed,
		},
		"branches": dlb,
		"chapters": dlc,
	})
}

func (s *Server) downloadsAuthStart(w http.ResponseWriter, r *http.Request) {
	if s.ranobeAuth == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "downloader is not initialized"})
		return
	}
	u, err := s.ranobeAuth.StartBrowserAuth()
	if err != nil {
		writeDownloadJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "url": u})
}

func (s *Server) downloadsAuthComplete(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	value := strings.TrimSpace(r.FormValue("value"))
	kind := strings.TrimSpace(r.FormValue("kind"))
	if value == "" {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "paste the callback URL or token"})
		return
	}
	if strings.Contains(value, "auth.lib.social/auth/oauth/authorize") {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "That is the login page URL, not the callback. Open it in your browser, sign in, then copy the final URL (it contains /callback?code=...&state=...) from the address bar.",
		})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	var (
		user string
		err  error
	)
	auth := s.ranobeAuthOrFail()
	auth.Client.BaseURL = ranobelib.ResolveAPIBase(ctx, s.cfgSnapshot().Paths.DataPath)
	switch kind {
	case "token":
		user, err = auth.DirectTokenData(ctx, value, r.FormValue("refresh"))
	case "code":
		user, err = auth.CompleteBrowserAuth(ctx, value)
	default:
		if strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") ||
			strings.HasPrefix(value, "/") || strings.Contains(value, "code=") || strings.Contains(value, "?") {
			user, err = auth.CompleteBrowserAuth(ctx, value)
		} else {
			user, err = auth.DirectToken(ctx, value)
		}
	}
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "user": user})
}

func (s *Server) downloadsAuthLogout(w http.ResponseWriter, r *http.Request) {
	if s.ranobeAuth == nil {
		writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	if err := s.ranobeAuth.Clear(); err != nil {
		writeDownloadJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) downloadsAuthWindowStart(w http.ResponseWriter, r *http.Request) {
	auth := s.ranobeAuthOrFail()
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	auth.Client.BaseURL = ranobelib.ResolveAPIBase(ctx, s.cfgSnapshot().Paths.DataPath)
	if err := auth.StartWindowLogin(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) downloadsAuthWindowStatus(w http.ResponseWriter, r *http.Request) {
	running, user, errMsg := false, "", ""
	if s.ranobeAuth != nil {
		running, user, errMsg = s.ranobeAuth.BrowserWindowStatus()
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{
		"ok": true, "running": running, "user": user, "error": errMsg,
	})
}

func (s *Server) downloadsAuthWindowCancel(w http.ResponseWriter, r *http.Request) {
	if s.ranobeAuth != nil {
		s.ranobeAuth.CancelWindowLogin()
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type downloadJobStatus struct {
	Running    bool                `json:"running"`
	Total      int                 `json:"total"`
	Processed  int                 `json:"processed"`
	Message    string              `json:"message"`
	Summary    string              `json:"summary"`
	Error      string              `json:"error"`
	WaitUntil  int64               `json:"wait_until,omitempty"`
	WaitKind   string              `json:"wait_kind,omitempty"`
	WaitReason string              `json:"wait_reason,omitempty"`
	Queue      []downloadQueueItem `json:"queue,omitempty"`
	QueueCount int                 `json:"queue_count"`
	Current    *downloadQueueItem  `json:"current,omitempty"`
	Last       *downloadLastResult `json:"last,omitempty"`
	Failures   []downloadFailure   `json:"failures,omitempty"`
}

type downloadQueueItem struct {
	ID       int64  `json:"id"`
	Source   string `json:"source,omitempty"`
	Format   string `json:"format,omitempty"`
	Slug     string `json:"slug"`
	Title    string `json:"title,omitempty"`
	Chapters int    `json:"chapters"`
	Force    bool   `json:"force,omitempty"`
}

type downloadLastResult struct {
	Status     string `json:"status"`
	Title      string `json:"title,omitempty"`
	Source     string `json:"source,omitempty"`
	Format     string `json:"format,omitempty"`
	Slug       string `json:"slug,omitempty"`
	Summary    string `json:"summary,omitempty"`
	Error      string `json:"error,omitempty"`
	Total      int    `json:"total"`
	Processed  int    `json:"processed"`
	FinishedAt int64  `json:"finished_at"`
}

func (s *Server) ranobeLastResult() *downloadLastResult {
	s.ranobeQueueMu.Lock()
	defer s.ranobeQueueMu.Unlock()
	if s.ranobeLast == nil {
		return nil
	}
	copy := *s.ranobeLast
	return &copy
}

func (s *Server) recordRanobeResult(status, summary, errMsg string, req downloadRequest, total, processed int) {
	title := req.Title
	if title == "" {
		title = req.Slug
	}
	s.ranobeQueueMu.Lock()
	s.ranobeLast = &downloadLastResult{
		Status: status, Title: title, Source: req.Source, Format: req.Format, Slug: downloadSlug(req),
		Summary: summary, Error: errMsg,
		Total: total, Processed: processed, FinishedAt: time.Now().UnixMilli(),
	}
	s.ranobeQueueMu.Unlock()
	switch status {
	case "failed":
		s.recordDownloadFailure(req, errMsg)
	case "completed":
		s.clearDownloadFailure(req)
	}
	s.appendAO3DownloadLog(req, status, summary, errMsg)
}

func (s *Server) ranobeQueueItems() []downloadQueueItem {
	s.ranobeQueueMu.Lock()
	defer s.ranobeQueueMu.Unlock()
	out := make([]downloadQueueItem, 0, len(s.ranobeQueue))
	for _, req := range s.ranobeQueue {
		out = append(out, downloadQueueItemFor(req))
	}
	return out
}

func downloadSlug(req downloadRequest) string {
	if req.Source == "ao3" {
		return strconv.FormatInt(req.AO3ID, 10)
	}
	if req.Source == "ffn" {
		return strconv.FormatInt(req.FFNID, 10)
	}
	return req.Slug
}

func downloadQueueItemFor(req downloadRequest) downloadQueueItem {
	chapters := len(req.Chapters)
	if req.Source == "ao3" {
		chapters = ao3ChapterCount(req.AO3Chapters)
	}
	if req.Source == "ffn" {
		chapters = ao3ChapterCount(req.FFNChapters)
	}
	return downloadQueueItem{
		ID: req.ID, Source: req.Source, Format: req.Format, Slug: downloadSlug(req),
		Title: req.Title, Chapters: chapters, Force: req.Force,
	}
}

func (s *Server) currentDownloadItem() *downloadQueueItem {
	s.ranobeQueueMu.Lock()
	defer s.ranobeQueueMu.Unlock()
	if s.ranobeCurrent == nil {
		return nil
	}
	item := downloadQueueItemFor(*s.ranobeCurrent)
	return &item
}

func (s *Server) downloadsStatus(w http.ResponseWriter, r *http.Request) {
	st := s.jobs.Get()
	out := downloadJobStatus{Queue: s.ranobeQueueItems()}
	out.QueueCount = len(out.Queue)
	out.Current = s.currentDownloadItem()
	out.Last = s.ranobeLastResult()
	out.Failures = s.downloadFailureList()
	if out.Current != nil && out.Current.Source == "ao3" {
		if s.ao3 != nil {
			if wait := s.ao3.WaitInfo(); !wait.Until.IsZero() {
				out.WaitUntil, out.WaitKind, out.WaitReason = wait.Until.UnixMilli(), wait.Kind, wait.Reason
			}
		}
	} else if out.Current != nil && out.Current.Source == "ficbook" {
		if s.ficbook != nil {
			if until, reason := s.ficbook.WaitInfo(); !until.IsZero() {
				out.WaitUntil, out.WaitKind, out.WaitReason = until.UnixMilli(), "rate limit", reason
			}
		}
	} else if out.Current != nil && (out.Current.Source == "ffn" || out.Current.Source == "wattpad") {
		if until, reason := s.retryWaitInfo(out.Current.Source); !until.IsZero() {
			out.WaitUntil, out.WaitKind, out.WaitReason = until.UnixMilli(), "retry", reason
		}
	} else if out.Current == nil || out.Current.Source == "" || out.Current.Source == "ranobelib" {
		if until, kind, reason := ranobelib.DefaultLimiters().WaitInfo(); !until.IsZero() {
			out.WaitUntil, out.WaitKind, out.WaitReason = until.UnixMilli(), kind, reason
		}
	}
	if st != nil && st.JobType == models.JobTypeDownload {
		out.Running = st.Running
		out.Total, out.Processed = st.Total, st.Processed
		out.Message, out.Summary, out.Error = st.Message, st.Summary, st.Error
	}
	writeDownloadJSON(w, http.StatusOK, out)
}

func (s *Server) downloadsCancel(w http.ResponseWriter, r *http.Request) {
	st := s.jobs.Get()
	if st == nil || st.JobType != models.JobTypeDownload || !st.Running {
		writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}
	s.jobs.Cancel()
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) downloadsQueueClear(w http.ResponseWriter, r *http.Request) {
	s.ranobeQueueMu.Lock()
	s.ranobeQueue = nil
	s.ranobeQueueMu.Unlock()
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) downloadsQueueRemove(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	id, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("id")), 10, 64)
	if err != nil || id <= 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid queue item"})
		return
	}
	removed := false
	s.ranobeQueueMu.Lock()
	for i := range s.ranobeQueue {
		if s.ranobeQueue[i].ID == id {
			s.ranobeQueue = append(s.ranobeQueue[:i], s.ranobeQueue[i+1:]...)
			removed = true
			break
		}
	}
	s.ranobeQueueMu.Unlock()
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "removed": removed})
}

type downloadRequest struct {
	ID                 int64
	Source             string
	BatchID            string
	BatchURL           string
	Slug               string
	Lang               string
	Title              string
	Format             string
	AO3ID              int64
	AO3URL             string
	AO3Chapters        string
	FFNID              int64
	FFNURL             string
	FFNChapters        string
	WattpadChapters    string
	BranchID           int64
	Volume             string
	Chapters           []ranobelib.ChapterKey
	Force              bool
	FanFicFareURL      string
	FanFicFareUpdate   bool
	FanFicFareDebug    bool
	FanFicFareBegin    string
	FanFicFareEnd      string
	FanFicFareCookies  string
	FanFicFareProgress bool
	ChapterStart       int
	ChapterEnd         int
	SplitEvery         int
	SplitSeries        bool
	NestedScope        bool
	ExistingFileID     int64
	Gallery            string
	GalleryDir         string
}

// queueDownloadRequest adds a request to the single download lane. It queues
// behind a download but refuses to displace another kind of job.
func (s *Server) queueDownloadRequest(req downloadRequest) (bool, error) {
	if safeDownloadBatchID(req.BatchID) == "" {
		req.BatchID = newDownloadBatchID()
	}
	if strings.TrimSpace(req.BatchURL) == "" {
		req.BatchURL = downloadBatchURLForRequest(req)
	}
	s.ranobeQueueMu.Lock()
	defer s.ranobeQueueMu.Unlock()
	st := s.jobs.Get()
	if st != nil && st.Running && st.JobType != models.JobTypeDownload {
		return false, fmt.Errorf("another job is running")
	}
	s.queueSeq++
	req.ID = s.queueSeq
	if st != nil && st.Running {
		s.ranobeQueue = append(s.ranobeQueue, req)
		return true, nil
	}
	if len(s.ranobeQueue) > 0 {
		s.ranobeQueue = append(s.ranobeQueue, req)
		req = s.ranobeQueue[0]
		s.ranobeQueue = s.ranobeQueue[1:]
	}
	if err := s.launchDownloadLocked(req); err != nil {
		return false, err
	}
	return false, nil
}

// launchDownloadLocked starts one download; the caller holds
// ranobeQueueMu. OnEnd drains the queue after this job ends.
func (s *Server) launchDownloadLocked(req downloadRequest) error {
	if err := s.jobs.Start(models.JobTypeDownload, req.Gallery); err != nil {
		return err
	}
	current := req
	s.ranobeCurrent = &current
	ctx := s.jobs.Context()
	go func() {
		defer func() {
			s.ranobeQueueMu.Lock()
			if s.ranobeCurrent == &current {
				s.ranobeCurrent = nil
			}
			s.ranobeQueueMu.Unlock()
		}()
		defer func() {
			if v := recover(); v != nil {
				logx.Errorf("Download panic: %v", v)
				total, processed := 0, 0
				if st := s.jobs.Get(); st != nil {
					total, processed = st.Total, st.Processed
				}
				s.recordRanobeResult("failed", "", "download failed unexpectedly", req, total, processed)
				s.jobs.Fail("download failed unexpectedly")
			}
		}()
		var err error
		switch req.Source {
		case "ao3":
			err = s.runAO3Download(ctx, req)
		case "ffn":
			err = s.runFFNDownload(ctx, req)
		case "wattpad":
			err = s.runWattpadDownload(ctx, req)
		case "ficbook":
			err = s.runFicbookDownload(ctx, req)
		case "fanficfare":
			err = s.runFanFicFareDownload(ctx, req)
		default:
			err = s.runRanobeDownload(ctx, req)
		}
		if err != nil {
			total, processed := 0, 0
			if st := s.jobs.Get(); st != nil {
				total, processed = st.Total, st.Processed
			}
			if ctx.Err() != nil {
				s.recordRanobeResult("cancelled", "Download cancelled", "", req, total, processed)
				s.jobs.Complete("Download cancelled")
				return
			}
			s.recordRanobeResult("failed", "", err.Error(), req, total, processed)
			s.jobs.Fail(err.Error())
		}
	}()
	return nil
}

// startNextQueuedDownload is called by the job manager after any job ends.
func (s *Server) startNextQueuedDownload() {
	s.ranobeQueueMu.Lock()
	defer s.ranobeQueueMu.Unlock()
	if s.jobs.IsRunning() || len(s.ranobeQueue) == 0 {
		return
	}
	req := s.ranobeQueue[0]
	if err := s.launchDownloadLocked(req); err != nil {
		logx.Warnf("Queued download did not start: %v", err)
		return
	}
	s.ranobeQueue = s.ranobeQueue[1:]
}

func (s *Server) downloadsStart(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	slug, lang, err := parseRanobeInput(r.FormValue("url"))
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	cx := s.active()
	if cx == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	var keys []ranobelib.ChapterKey
	for _, raw := range r.PostForm["chapters"] {
		parts := strings.SplitN(raw, "|", 2)
		if len(parts) != 2 {
			continue
		}
		keys = append(keys, ranobelib.ChapterKey{Volume: parts[0], Number: parts[1]})
	}
	if len(keys) == 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "select at least one chapter"})
		return
	}
	scope, err := parseDownloadScopeForm(r)
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	branchID, _ := strconv.ParseInt(strings.TrimSpace(r.FormValue("branch_id")), 10, 64)
	batchID, batchURL := batchFromForm(r)
	req := downloadRequest{
		Source: "ranobelib", Slug: slug, Lang: lang, Title: strings.TrimSpace(r.FormValue("title")),
		BatchID: batchID, BatchURL: batchURL,
		BranchID: branchID, Chapters: keys,
		ChapterStart: scope.Start, ChapterEnd: scope.End, SplitEvery: scope.SplitEvery,
		Gallery: s.activeGallery(), GalleryDir: cx.GalleryPath,
	}
	s.ranobeQueueMu.Lock()
	s.queueSeq++
	req.ID = s.queueSeq
	if st := s.jobs.Get(); st != nil && st.Running {
		if st.JobType == models.JobTypeDownload {
			s.ranobeQueue = append(s.ranobeQueue, req)
			pos := len(s.ranobeQueue)
			s.ranobeQueueMu.Unlock()
			writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "queued": true, "position": pos})
			return
		}
		s.ranobeQueueMu.Unlock()
		writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "another job is already running"})
		return
	}
	if len(s.ranobeQueue) > 0 {
		s.ranobeQueue = append(s.ranobeQueue, req)
		req = s.ranobeQueue[0]
		s.ranobeQueue = s.ranobeQueue[1:]
	}
	if err := s.launchDownloadLocked(req); err != nil {
		s.ranobeQueueMu.Unlock()
		writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "another job is already running"})
		return
	}
	s.ranobeQueueMu.Unlock()
	writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true})
}

func ranobeChapterKey(vol, num string) string { return vol + "|" + num }

func parseRanobeNum(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v
}

func sortRanobeChapters(chs []ranobelib.Chapter) {
	sort.SliceStable(chs, func(i, j int) bool {
		vi, vj := parseRanobeNum(chs[i].Volume), parseRanobeNum(chs[j].Volume)
		if vi != vj {
			return vi < vj
		}
		ni, nj := parseRanobeNum(chs[i].Number), parseRanobeNum(chs[j].Number)
		if ni != nj {
			return ni < nj
		}
		return chs[i].Index < chs[j].Index
	})
}

func ranobeTeams(b ranobelib.Branch) string {
	var names []string
	seen := map[string]bool{}
	for _, t := range b.Teams {
		n := strings.TrimSpace(t.Name)
		if n != "" && !seen[strings.ToLower(n)] {
			seen[strings.ToLower(n)] = true
			names = append(names, n)
		}
	}
	return strings.Join(names, ", ")
}

func pickRanobeBranch(ch ranobelib.Chapter, want int64) ranobelib.Branch {
	bs := ch.ValidBranches()
	if want != 0 {
		for _, b := range bs {
			if b.BranchID == want {
				return b
			}
		}
	}
	if len(bs) > 0 {
		return bs[0]
	}
	return ranobelib.Branch{}
}

func ranobeResolveImage(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "/") {
		return strings.TrimRight(ranobelib.SiteURL, "/") + raw
	}
	return raw
}

func ranobeChapterTitle(ch ranobelib.Chapter) string {
	name := strings.TrimSpace(ch.Name)
	num := strings.TrimSpace(ch.Number)
	if num == "" {
		if name == "" {
			return "Chapter"
		}
		return name
	}
	if name == "" {
		return "Chapter " + num
	}
	if strings.HasPrefix(name, num) {
		return name
	}
	return num + ". " + name
}

func ranobeStatus(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case strings.Contains(s, "заверш") || strings.Contains(s, "complete"):
		return "completed"
	case strings.Contains(s, "продолж") || strings.Contains(s, "в процессе") || strings.Contains(s, "ongoing"):
		return "in_progress"
	case strings.Contains(s, "заморож") || strings.Contains(s, "frozen"):
		return "on_hold"
	case strings.Contains(s, "брошен") || strings.Contains(s, "dropped"):
		return "dropped"
	}
	return raw
}

func randomUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

var safeNameRe = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]+`)

func safeDownloadName(s string) string {
	s = safeNameRe.ReplaceAllString(s, " ")
	s = strings.Join(strings.Fields(s), " ")
	s = strings.Trim(s, " .")
	for _, reserved := range []string{"CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9"} {
		if strings.EqualFold(s, reserved) {
			s += "_"
		}
	}
	runes := []rune(s)
	if len(runes) > 120 {
		s = string(runes[:120])
	}
	if s == "" {
		s = "book"
	}
	return s
}

func (s *Server) runRanobeDownload(ctx context.Context, req downloadRequest) error {
	c := s.newRanobeClient(ctx)
	novel, err := c.GetNovel(ctx, req.Slug)
	if err != nil && ranobelib.IsUnauthorized(err) && s.refreshRanobe(ctx, c) {
		novel, err = c.GetNovel(ctx, req.Slug)
	}
	if err != nil {
		return err
	}
	chapters, err := c.GetChapters(ctx, req.Slug)
	if err != nil && ranobelib.IsUnauthorized(err) && s.refreshRanobe(ctx, c) {
		chapters, err = c.GetChapters(ctx, req.Slug)
	}
	if err != nil {
		return err
	}
	byKey := map[string]ranobelib.Chapter{}
	for _, ch := range chapters {
		byKey[ranobeChapterKey(ch.Volume, ch.Number)] = ch
	}
	var selected []ranobelib.Chapter
	seen := map[string]bool{}
	if req.Force && strings.TrimSpace(req.Volume) != "" {
		volume := strings.TrimSpace(req.Volume)
		for _, ch := range chapters {
			v := strings.TrimSpace(ch.Volume)
			if v == "" {
				v = "1"
			}
			if v == volume {
				selected = append(selected, ch)
			}
		}
	} else {
		for _, k := range req.Chapters {
			key := ranobeChapterKey(k.Volume, k.Number)
			if seen[key] {
				continue
			}
			seen[key] = true
			if ch, ok := byKey[key]; ok {
				selected = append(selected, ch)
			}
		}
	}
	if len(selected) == 0 {
		return fmt.Errorf("none of the selected chapters exist on RanobeLIB")
	}
	sortRanobeChapters(selected)
	scope := req.scope()
	scopeRuns, err := scope.runs(len(selected))
	if err != nil {
		return err
	}
	if scope.active() {
		return s.runRanobeScopedDownload(ctx, req, c, novel, selected, scopeRuns)
	}

	groups := map[string][]ranobelib.Chapter{}
	var volumeOrder []string
	for _, ch := range selected {
		vol := strings.TrimSpace(ch.Volume)
		if vol == "" {
			vol = "1"
		}
		if _, ok := groups[vol]; !ok {
			volumeOrder = append(volumeOrder, vol)
		}
		groups[vol] = append(groups[vol], ch)
	}
	sort.SliceStable(volumeOrder, func(i, j int) bool {
		return parseRanobeNum(volumeOrder[i]) < parseRanobeNum(volumeOrder[j])
	})
	multi := len(volumeOrder) > 1
	totalChapters := len(selected)
	s.jobs.Update(0, totalChapters, "Loading RanobeLIB chapters…")

	lang := req.Lang
	if lang == "" {
		lang = "ru"
	}
	novelTitle := novel.Title()
	novelURL := ranobelib.NovelURL(novel.SlugURL)
	summary := ranobelib.SummaryPlain(novel.Summary)
	sourceTags := novel.TagNames()
	author := novel.Author()
	processed := 0
	written := 0

	for _, vol := range volumeOrder {
		volChapters := groups[vol]
		var forced ranobeExisting
		forceTarget := false
		branchID := req.BranchID
		if req.Force {
			forced, forceTarget = s.findRanobeExisting(novel.ID, vol)
			if forceTarget && branchID == 0 {
				branchID = forced.BranchID
			}
		}
		title := novelTitle
		if multi {
			title = novelTitle + " — Том " + vol
		}
		if req.Force && forceTarget {
			if forced.Title != "" {
				title = forced.Title
			} else if old, ok := book.ReadSidecar(forced.Path); ok && old.Title != "" {
				title = old.Title
			}
		} else if req.Force && strings.TrimSpace(req.Title) != "" {
			title = req.Title
		}
		if !req.Force && s.hasRanobeDownload(novel.ID, vol) {
			processed += len(volChapters)
			s.jobs.Update(processed, totalChapters, fmt.Sprintf("Volume %s already in library; skipping…", vol))
			logx.Infof("RanobeLIB download skipped (already in library): %s volume %s", novel.SlugURL, vol)
			continue
		}
		volumeCheckpointDir := ranobeCheckpointVolumeDir(s.dataPath(), novel.ID, vol)
		if req.Force {
			_ = os.RemoveAll(volumeCheckpointDir)
		}
		var ebookChapters []ranobelib.EbookChapter
		var teamNames []string
		teamSeen := map[string]bool{}
		var usedBranch int64
		firstBranch := true
		for _, ch := range volChapters {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			branch := pickRanobeBranch(ch, branchID)
			if firstBranch {
				usedBranch = branch.BranchID
				firstBranch = false
			}
			if teams := ranobeTeams(branch); teams != "" {
				for _, part := range strings.Split(teams, ", ") {
					if k := strings.ToLower(strings.TrimSpace(part)); k != "" && !teamSeen[k] {
						teamSeen[k] = true
						teamNames = append(teamNames, strings.TrimSpace(part))
					}
				}
			}
			chapterTitle := ranobeChapterTitle(ch)
			branchDir := ranobeCheckpointBranchDir(volumeCheckpointDir, branch.BranchID)
			chapterKey, cacheable := ranobeCheckpointChapterKey(ch.ID)
			var htmlBody string
			cached := false
			if cacheable {
				cachedHTML, checkpointErr := readChapterCheckpoint(branchDir, chapterKey)
				if checkpointErr == nil && cachedHTML != "" {
					htmlBody = cachedHTML
					cached = true
				} else if !isChapterCheckpointMissing(checkpointErr) {
					return fmt.Errorf("read RanobeLIB chapter %s.%s checkpoint: %w", ch.Volume, ch.Number, checkpointErr)
				}
			}
			if !cached {
				content, err := c.GetChapterContent(ctx, req.Slug, ch.Volume, ch.Number, branch.BranchID)
				if err != nil && ranobelib.IsUnauthorized(err) && s.refreshRanobe(ctx, c) {
					content, err = c.GetChapterContent(ctx, req.Slug, ch.Volume, ch.Number, branch.BranchID)
				}
				if err != nil {
					return fmt.Errorf("chapter %s.%s: %w", ch.Volume, ch.Number, err)
				}
				htmlBody = ranobelib.RenderDoc(content.Content, content.Attachments, ranobeResolveImage)
				if cacheable {
					if err := writeChapterCheckpoint(branchDir, chapterKey, htmlBody); err != nil {
						return fmt.Errorf("save RanobeLIB chapter %s.%s checkpoint: %w", ch.Volume, ch.Number, err)
					}
				}
			}
			ebookChapters = append(ebookChapters, ranobelib.EbookChapter{Title: chapterTitle, HTML: htmlBody})
			processed++
			if cached {
				s.jobs.Update(processed, totalChapters, fmt.Sprintf("Volume %s: cached chapter %s (%d/%d)", vol, ch.Number, processed, totalChapters))
			} else {
				s.jobs.Update(processed, totalChapters, fmt.Sprintf("Volume %s: chapter %s (%d/%d)", vol, ch.Number, processed, totalChapters))
			}
		}
		translator := strings.Join(teamNames, ", ")
		ebook := ranobelib.Ebook{
			Title: title, Author: author, Series: novelTitle, SeriesIndex: vol,
			Language: lang, Description: summary, SourceURL: novelURL,
			SourceID: strconv.FormatInt(novel.ID, 10), Volume: vol,
			Publisher: novel.PublisherName(), Translator: translator, Year: novel.Year(),
			Tags: sourceTags, CoverURL: novel.CoverURL(), Chapters: ebookChapters,
		}
		if len(ebook.Chapters) == 0 {
			continue
		}
		var epub bytes.Buffer
		if err := ranobelib.BuildEPUB(ctx, c, ebook, &epub); err != nil {
			return fmt.Errorf("build EPUB for volume %s: %w", vol, err)
		}
		if !req.Force && s.hasRanobeDownload(novel.ID, vol) {
			logx.Infof("RanobeLIB download skipped (already in library): %s volume %s", novel.SlugURL, vol)
			continue
		}
		workUID, editionUID := randomUID(), randomUID()
		var epubPath string
		if req.Force && forceTarget && forced.Path != "" {
			epubPath = forced.Path
			if forced.WorkUID != "" {
				workUID = forced.WorkUID
			}
			if forced.EditionUID != "" {
				editionUID = forced.EditionUID
			}
			if old, ok := book.ReadSidecar(epubPath); ok {
				if forced.WorkUID == "" && old.WorkUID != "" {
					workUID = old.WorkUID
				}
				if forced.EditionUID == "" && old.EditionUID != "" {
					editionUID = old.EditionUID
				}
			}
		} else {
			base := fmt.Sprintf("ranobelib_%d", novel.ID)
			if multi {
				base += "_v" + vol
			}
			base += " - " + safeDownloadName(title) + " - " + safeDownloadName(firstNonEmpty(author, "Unknown"))
			epubPath, _ = uniqueDownloadTarget(downloadDestinationDir(req), base+".epub")
		}
		tags := make([]book.Tag, 0, len(sourceTags))
		for _, name := range sourceTags {
			tags = append(tags, book.Tag{Name: name, Category: "general"})
		}
		meta := book.Metadata{
			WorkUID: workUID, EditionUID: editionUID, IsOriginal: true,
			Translator: translator, Publisher: novel.PublisherName(),
			Title: title, Author: author, Type: book.TypeLightNovel,
			Series: novelTitle, SeriesIndex: vol, Language: lang,
			Summary: summary, Status: ranobeStatus(novel.StatusLabel()),
			Chapters: strconv.Itoa(len(ebookChapters)), Year: novel.Year(),
			Source: novelURL, Tags: tags,
			Extra: map[string]any{
				"ranobelib_id":        novel.ID,
				"ranobelib_volume":    vol,
				"ranobelib_slug":      novel.SlugURL,
				"ranobelib_branch_id": usedBranch,
				"ranobelib_branch":    translator,
				"downloaded_at":       time.Now().UTC().Format(time.RFC3339Nano),
			},
		}
		setDownloadBatchMeta(meta.Extra, req)
		if err := s.commitDownloadedBook(req, epubPath, epub.Bytes(), meta); err != nil {
			return fmt.Errorf("save RanobeLIB EPUB: %w", err)
		}
		if err := os.RemoveAll(volumeCheckpointDir); err != nil {
			logx.Warnf("RanobeLIB checkpoint cleanup %d volume %s: %v", novel.ID, vol, err)
		}
		written++
		logx.Infof("RanobeLIB downloaded %s volume %s: %s", novel.SlugURL, vol, filepath.Base(epubPath))
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	doneSummary := "No new volumes: already in the library or nothing selected."
	if written > 0 {
		doneSummary = fmt.Sprintf("Saved %d EPUB%s into %s.", written, plural(written), req.Gallery)
	}
	s.recordRanobeResult("completed", doneSummary, "", req, totalChapters, processed)
	s.jobs.Complete(doneSummary)
	return nil
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

// hasRanobeDownload checks the metadata ledger for the same source id+volume.
func (s *Server) hasRanobeDownload(id int64, volume string) bool {
	if s.set == nil {
		return false
	}
	cx := s.active()
	if cx == nil {
		return false
	}
	rows, err := cx.DB.Read.Query(`SELECT bm.extra FROM book_metadata bm
		JOIN files f ON f.id = bm.file_id WHERE f.is_missing = 0 AND bm.extra LIKE '%ranobelib_id%'`)
	if err != nil {
		return false
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var raw string
		if rows.Scan(&raw) != nil {
			continue
		}
		var extra map[string]any
		if json.Unmarshal([]byte(raw), &extra) != nil {
			continue
		}
		rid, _ := extra["ranobelib_id"].(float64)
		vol, _ := extra["ranobelib_volume"].(string)
		if int64(rid) == id && (volume == "" || vol == volume) {
			return true
		}
	}
	return false
}

func uniqueDownloadTarget(dir, filename string) (epubPath, sidecarPath string) {
	epubPath = filepath.Join(dir, filename)
	sidecarPath = book.SidecarPath(epubPath)
	if !fileExists(epubPath) && !fileExists(sidecarPath) {
		return epubPath, sidecarPath
	}
	ext := filepath.Ext(filename)
	stem := strings.TrimSuffix(filename, ext)
	for i := 2; i < 1000; i++ {
		p := filepath.Join(dir, fmt.Sprintf("%s (%d)%s", stem, i, ext))
		sp := book.SidecarPath(p)
		if !fileExists(p) && !fileExists(sp) {
			return p, sp
		}
	}
	return epubPath, sidecarPath
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
