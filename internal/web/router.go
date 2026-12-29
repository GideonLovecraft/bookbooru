// Package web is the HTTP transport (routes, handlers, templates) and the
// process's composition root: NewServer opens the set and starts every loop.
package web

import (
	"bytes"
	"cmp"
	"context"
	"database/sql"
	"errors"
	"html/template"
	"io/fs"
	"maps"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"bookbooru/internal/ao3"
	"bookbooru/internal/api"
	"bookbooru/internal/config"
	"bookbooru/internal/db"
	"bookbooru/internal/ffn"
	"bookbooru/internal/ficbook"
	"bookbooru/internal/gallery"
	"bookbooru/internal/globaltags"
	"bookbooru/internal/i18n"
	"bookbooru/internal/jobs"
	"bookbooru/internal/library"
	"bookbooru/internal/metadata"
	"bookbooru/internal/models"
	"bookbooru/internal/monloader"
	"bookbooru/internal/peer"
	"bookbooru/internal/plugins"
	"bookbooru/internal/ranobelib"
	"bookbooru/internal/registry"
	"bookbooru/internal/schedule"
	"bookbooru/internal/search"
	"bookbooru/internal/shared/contract"
	"bookbooru/internal/shared/desktop"
	"bookbooru/internal/shared/logx"
	"bookbooru/internal/shared/session"
	"bookbooru/internal/shared/webui"
	"bookbooru/internal/tagger"
	"bookbooru/internal/tags"
	"bookbooru/internal/wattpad"
	webFS "bookbooru/web"
)

func groupOrdered[T, G any](items []T, skip func(T) bool, key func(T) string, newGroup func(T) *G, add func(*G, T)) []G {
	order := []string{}
	groups := map[string]*G{}
	for _, t := range items {
		if skip != nil && skip(t) {
			continue
		}
		k := key(t)
		if _, ok := groups[k]; !ok {
			order = append(order, k)
			groups[k] = newGroup(t)
		}
		add(groups[k], t)
	}
	out := make([]G, 0, len(order))
	for _, k := range order {
		out = append(out, *groups[k])
	}
	return out
}

type tagGroup struct {
	Name  string
	Color string
	Tags  []models.Tag
}

type Server struct {
	cfg        *config.Config
	configPath string
	cfgMu      sync.RWMutex // guards cfg reads/writes and config.Save calls
	jobs       *jobs.Manager
	global     globalTagState
	pairs      *peer.Store
	pool       *tagger.Pool
	local      *localWorker
	syncMu     sync.Mutex // held by syncWorkers, so the last config written is the last applied
	sessions   *session.Store
	loginRL    *session.Backoff
	tmpl       *template.Template
	staticFS   fs.FS
	lightFS    fs.FS
	done       chan struct{}

	desktop bool
	// A field so a test can run the handler without an opener popping a window.
	folderOpener func(string) error
	logDir       string
	quit         chan struct{}
	quitOnce     sync.Once
	restart      atomic.Bool
	// A field so a test drives the menu and start-at-login entries under its
	// own name: the HKCU Run value cannot be redirected like HOME.
	desktopApp string

	set *library.Set

	sched *schedule.Scheduler

	ml *monloader.Link

	themes *webui.Themes

	peers *plugins.Peers

	win pairWindow

	downloads              downloadList
	ranobeAuth             *ranobelib.Auth
	ranobeClientOverride   *ranobelib.Client
	ao3                    *ao3.Client
	ffn                    *ffn.Client
	ao3Auth                *ao3.Auth
	ffnAuth                *ao3.Auth
	wattpad                *wattpad.Client
	ficbook                *ficbook.Client
	ficbookAuth            *ao3.Auth
	fanficfare             *fanficFareManager
	ranobeQueueMu          sync.Mutex
	crawlsMu               sync.Mutex
	crawls                 map[string]*backgroundScan
	crawlSeq               int64
	ao3PagesMu             sync.Mutex
	ao3PageJob             *ao3PageLoadJob
	ao3PageSeq             int64
	ranobeQueue            []downloadRequest
	ranobeCurrent          *downloadRequest
	queueSeq               int64
	ranobeLast             *downloadLastResult
	downloadFailuresMu     sync.Mutex
	downloadHistoryMu      sync.Mutex
	retryWaitMu            sync.Mutex
	retryWaitSource        string
	retryWaitUntil         time.Time
	retryWaitReason        string
	jobNoticeMu            sync.Mutex
	jobNotices             []jobNotice
	jobNoticeSeq           int64
	ao3TagMu               sync.Mutex
	ao3LogMu               sync.Mutex
	fanficFareSitesMu      sync.Mutex
	fanficFareSitesVersion string
	fanficFareSites        []fanficFareSite
}

// Desktop.LogDir is not derived from the config: the command opens the
// log before the config loads, and data_path may point elsewhere.
type Desktop struct {
	Active bool
	LogDir string
}

func NewServer(cfg *config.Config, configPath string, jobManager *jobs.Manager, dk Desktop) (*Server, error) {
	i18n.SetLanguage(cfg.Server.Language)
	sessions := session.New()
	if configPath != "" {
		metadata.SetNodeOverlay(filepath.Join(filepath.Dir(configPath), "comfyui_nodes.json"))
	}

	funcs := templateFuncs()
	maps.Copy(funcs, webui.Funcs(assetVersion))
	tmpl, err := template.New("").Funcs(funcs).ParseFS(webFS.FS, "templates/*.html", "templates/partials/*.html")
	if err == nil {
		tmpl, err = tmpl.ParseFS(webui.Templates, "*.html")
	}
	if err != nil {
		return nil, err
	}

	staticFS, err := fs.Sub(webFS.FS, "static")
	if err != nil {
		return nil, err
	}
	lightFS, err := fs.Sub(registry.FS, builtinLightDir)
	if err != nil {
		return nil, err
	}

	s := &Server{
		cfg:          cfg,
		configPath:   configPath,
		jobs:         jobManager,
		pairs:        peer.NewStore(),
		sessions:     sessions,
		loginRL:      session.NewBackoff(),
		tmpl:         tmpl,
		staticFS:     staticFS,
		lightFS:      lightFS,
		done:         make(chan struct{}),
		desktop:      dk.Active,
		folderOpener: desktop.OpenFolder,
		desktopApp:   "bookbooru",
		logDir:       dk.LogDir,
		quit:         make(chan struct{}),
		ranobeAuth:   ranobelib.NewAuth(ranobelib.NewClient(), cfg.Paths.DataPath),
		fanficfare:   &fanficFareManager{},
	}
	if err := s.ensureCoverDefaults(); err != nil {
		logx.Warnf("cover defaults: %v", err)
	}
	s.peers = plugins.NewPeers(s.pluginCallbackURL, s.done)
	s.ao3 = ao3.NewClient()
	if base := strings.TrimSpace(os.Getenv("BOOKBOORU_AO3_BASE_URL")); base != "" {
		s.ao3.BaseURL = base
	}
	s.ao3.SetCooldownPath(filepath.Join(cfg.Paths.DataPath, "ao3", "cooldown.json"))
	s.ao3Auth = ao3.NewAuth(s.ao3, cfg.Paths.DataPath)
	s.ffn = ffn.NewClient()
	s.ffnAuth = ao3.NewSiteAuth(s.ffn,
		filepath.Join(cfg.Paths.DataPath, "ffn", "session.json"),
		ffn.BaseURL+"/", ffn.BaseURL+"/", "FFN",
		[]string{"fanfiction.net", "www.fanfiction.net", "m.fanfiction.net"})
	s.ffnAuth.KeepOpen = true
	s.ffn.Browser = s.ffnAuth
	s.ffnAuth.Minimize = true
	s.ffnAuth.Verify = func(ctx context.Context) error {
		body, err := s.ffn.FetchHTML(ctx, ffn.BaseURL+"/")
		if err != nil {
			return err
		}
		if !bytes.Contains(body, []byte("FanFiction")) {
			return errors.New("FFN did not load a real page")
		}
		return nil
	}
	s.wattpad = wattpad.NewClient()
	s.ficbook = ficbook.NewClient()
	s.ficbookAuth = ao3.NewSiteAuth(s.ficbook,
		filepath.Join(cfg.Paths.DataPath, "ficbook", "session.json"),
		ficbook.BaseURL+"/", ficbook.BaseURL+"/login", "Ficbook",
		[]string{"ficbook.net", "www.ficbook.net"})
	s.applyLoaderTimers(cfg.Loaders)
	s.ml = monloader.NewLink(s.monloaderLink, jobManager)
	jobManager.OnEnd(func() {
		s.captureJobNotice(jobManager.Get())
		s.applyGlobalChanges(true)
		s.startNextQueuedDownload()
	})

	gallery.MetaTagsEnabled.Store(cfg.Gallery.AutoMetaTags)

	if s.set, err = library.OpenSet(setHost{s}, jobManager, cfg.Galleries, cfg.DefaultGallery); err != nil {
		return nil, err
	}
	s.migrateLegacyWebState()
	s.sched = schedule.New(s.set, jobManager, schedHost{s}, s.ml, filepath.Join(filepath.Dir(configPath), "state.toml"), s.done)

	if cfg.Server.ThemeColor != "" && !tags.IsValidCategoryColor(cfg.Server.ThemeColor) {
		logx.Warnf("server.theme_color %q is not a #rgb / #rrggbb colour; the bundled palette is used", cfg.Server.ThemeColor)
		s.cfg.Server.ThemeColor = ""
	}

	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				sessions.SweepExpired()
				s.loginRL.Sweep()
			case <-s.done:
				return
			}
		}
	}()

	go s.runMemoryReclaim()

	go s.sched.Run()

	go s.runPluginProbes()
	tagger.MoveDispatchOverlays(cfg.Paths.ModelPath, cfg.Paths.DataPath)
	s.pool = tagger.NewPool(filepath.Join(cfg.Paths.DataPath, "workers"))
	s.local = newLocalWorker()
	s.syncWorkers()
	tagger.SetPool(s.pool)
	poolCtx, stopPool := context.WithCancel(context.Background())
	go func() {
		<-s.done
		stopPool()
	}()
	go s.pool.Run(poolCtx, workerRefresh)
	s.themes = s.newThemes()
	plugins.EnsureDir(s.pluginsDir())
	s.ensureImportDir()
	s.peers.StartManaged(s.effectivePlugins())
	s.openWindowOnNewInstall()

	return s, nil
}

const workerRefresh = 30 * time.Second

// Long enough that a paused browse skips the rebuild, short enough that a
// finished one frees the memory.
const idleIndexReleaseAfter = 30 * time.Minute

// The short tick hands a job's peak working set back when the job ends,
// not at the next interval.
const (
	reclaimTick     = 30 * time.Second
	reclaimInterval = 5 * time.Minute
)

func reclaimDue(jobEnded bool, since time.Duration) bool { return jobEnded || since >= reclaimInterval }

func (s *Server) runMemoryReclaim() {
	ticker := time.NewTicker(reclaimTick)
	defer ticker.Stop()
	last := time.Now()
	seen := s.jobs.Finished()
	for {
		select {
		case <-ticker.C:
			if s.jobs.IsRunning() {
				continue
			}
			ended := s.jobs.Finished()
			if !reclaimDue(ended != seen, time.Since(last)) {
				continue
			}
			seen, last = ended, time.Now()
			ctxs := s.allContexts()
			for _, cx := range ctxs {
				dropped, err := cx.ReleaseIdle(idleIndexReleaseAfter)
				if dropped {
					logx.Debugf("memory reclaim %q: dropped idle indexes", cx.Name)
				}
				switch {
				case errors.Is(err, db.ErrPoolBusy):
					logx.Debugf("memory reclaim %q: %v", cx.Name, err)
				case err != nil:
					logx.Warnf("memory reclaim %q: %v", cx.Name, err)
				}
			}
			s.ml.Fetches.Prune()
			s.ml.ReconcileAll(s.allContexts())
			debug.FreeOSMemory()
		case <-s.done:
			return
		}
	}
}

func (s *Server) activeGallery() string { return s.set.ActiveName() }

func (s *Server) active() *library.Gallery {
	if s.set == nil {
		return nil
	}
	return s.set.Active()
}

// get answers a member an import or a refused rename closed and could not
// reopen as it does an unknown name.
func (s *Server) get(name string) *library.Gallery {
	if s.set == nil {
		return nil
	}
	if cx := s.set.Get(name); cx != nil && !cx.Closed() {
		return cx
	}
	return nil
}

type routeMode int

const (
	modeRead routeMode = iota
	// The handler takes the set's write lock itself; a read lock taken at
	// registration would deadlock it.
	modeWrite
	// No lock: the handler must not keep a gallery context across a
	// window a mutation could close it in. For routes that read no
	// gallery, wait on a peer, or stream after a locked start.
	modeFree
)

// registerRoutes must not reach rt.mux directly: every route picks a mode
// through add.
type routes struct {
	s     *Server
	mux   *http.ServeMux
	modes map[string]routeMode
}

func (s *Server) newRoutes() *routes {
	return &routes{s: s, mux: http.NewServeMux(), modes: map[string]routeMode{}}
}

func (rt *routes) add(pattern string, mode routeMode, h http.HandlerFunc) {
	rt.modes[pattern] = mode
	rt.mux.HandleFunc(pattern, h)
}

func (rt *routes) read(pattern string, h http.HandlerFunc) {
	s := rt.s
	rt.add(pattern, modeRead, func(w http.ResponseWriter, r *http.Request) {
		s.set.RLock()
		defer s.set.RUnlock()
		if pageGalleryStale(w, r, s.activeGallery()) {
			return
		}
		h(w, r)
	})
}

func (rt *routes) write(pattern string, h http.HandlerFunc) { rt.add(pattern, modeWrite, h) }

func (rt *routes) free(pattern string, h http.HandlerFunc) { rt.add(pattern, modeFree, h) }

func (s *Server) StartWatchers() {
	s.set.StartBackground()
	s.turnUpgradedThumbs()
	sides := s.globalSides()
	globaltags.Reset(sides)
	if globaltags.Any(sides) {
		for _, side := range sides {
			if !globaltags.Any([]globaltags.Side{side}) {
				s.queueGlobalPull(side.Name)
			}
		}
	}
	s.applyGlobalChanges(false)
	go func() {
		s.startupSync()
		s.backfillMetadataTags()
	}()
}

// startupSync catches files added while the process was down: the watcher
// only reports events after it starts, so an existing library would wait
// for a manual sync otherwise.
func (s *Server) startupSync() {
	for _, cx := range s.set.All() {
		if cx == nil || cx.Degraded {
			continue
		}
		result, err := cx.Sync(context.Background(), s.maxFileSizeMB(), s.ingestNaming(cx.Name),
			func(int, int, string) {}, func() {})
		if err != nil {
			logx.Warnf("startup sync %q: %v", cx.Name, err)
			continue
		}
		logx.Infof("startup sync %q: %s", cx.Name, result.Summary())
		gallery.BackfillCreatedTimes(cx.DB)
	}
}

func (s *Server) background(name string) library.Background {
	watch, maxMB := s.watcherSettings()
	return library.Background{Watch: watch, MaxFileSizeMB: maxMB, Naming: s.ingestNaming(name)}
}

func (s *Server) Handler() http.Handler {
	rt := s.newRoutes()
	s.registerRoutes(rt)

	h := s.globalTagsMiddleware(rt.mux)
	h = s.sessions.Guard(pluginMountOrigin(h), isPluginMount)
	h = s.setupMiddleware(h)
	h = s.sessions.Gate(h, sessionCookie, s.authEnabled, isOpenPath)
	h = s.hostMiddleware(h)
	h = loggingMiddleware(h)

	return h
}

func (s *Server) registerRoutes(rt *routes) {
	// The thumbnail route needs no lock: it takes only the directory from
	// its context.
	rt.free("GET /static/", http.StripPrefix("/static/", webui.StaticHandler(s.staticFS, assetVersion)).ServeHTTP)
	rt.free("GET /static/shared/", http.StripPrefix("/static/shared/", webui.StaticHandler(webui.Static, assetVersion)).ServeHTTP)
	rt.free("GET /static/light/", http.StripPrefix("/static/light/", webui.StaticHandler(s.lightFS, assetVersion)).ServeHTTP)
	rt.free("GET /theme.css", s.themes.ServeCSS)
	rt.free("GET /theme.logo", s.themes.ServeLogo)
	rt.free("GET /theme.favicon", s.themes.ServeFavicon)
	rt.free("GET /theme.mascot/{face}", s.themes.ServeMascot)
	rt.free("GET /manifest.json", s.manifestHandler)
	rt.free("GET /thumbnails/{gallery}/{file}", s.serveThumbnail)
	// Found, not permanent: the target follows the active theme.
	rt.free("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, s.themes.FaviconURL(s.themes.Active()), http.StatusFound)
	})

	rt.free("GET /health", func(w http.ResponseWriter, r *http.Request) {
		// Not refused over its Origin: the browser blocks a cross-origin
		// read itself, and a monitor sending one still gets an answer.
		api.SetCORS(w, r, s.cfgSnapshot())
		// A second launch reads "app" to tell this instance from another
		// program on the port.
		contract.WriteJSON(w, http.StatusOK, contract.Health{App: contract.AppBookbooru, Status: "ok", Version: Version,
			API: peer.APIVersion, MinPeerAPI: peer.MinPeerAPI})
	})

	rt.free("GET /login", s.loginPage)
	rt.free("POST /login", s.loginPost)
	rt.free("POST /logout", s.logoutPost)

	rt.free("POST /upload", s.uploadPost)
	rt.write("POST /internal/cleanup/nonbooks", s.removeNonBookRows)

	rt.read("GET /{$}", s.galleryHandler)
	rt.read("GET /history", s.historyHandler)
	rt.read("GET /downloads", s.downloadsIndex)
	rt.read("GET /downloads/ranobelib", s.downloadsRanobePage)
	rt.read("GET /downloads/ao3", s.downloadsAO3Page)
	rt.read("GET /downloads/ffn", s.downloadsFFNPage)
	rt.read("GET /downloads/ffn/history", s.downloadsFFNHistoryPage)
	rt.read("GET /downloads/wattpad", s.downloadsWattpadPage)
	rt.read("GET /downloads/wattpad/history", s.downloadsWattpadHistoryPage)
	rt.read("GET /downloads/ficbook", s.downloadsFicbookPage)
	rt.read("GET /downloads/ficbook/history", s.downloadsFicbookHistoryPage)
	rt.read("GET /downloads/fanficfare", s.downloadsFanFicFarePage)
	rt.read("GET /downloads/fanficfare/history", s.downloadsFanFicFareHistoryPage)
	rt.read("GET /downloads/fanficfare/status", s.downloadsFanFicFareStatus)
	rt.read("GET /downloads/queue", s.downloadsQueuePage)
	rt.write("POST /downloads/novel", s.downloadsNovel)
	rt.write("POST /downloads/start", s.downloadsStart)
	rt.read("GET /downloads/status", s.downloadsStatus)
	rt.write("POST /downloads/cancel", s.downloadsCancel)
	rt.write("POST /downloads/queue/clear", s.downloadsQueueClear)
	rt.write("POST /downloads/queue/remove", s.downloadsQueueRemove)
	rt.write("POST /downloads/failures/retry", s.downloadsFailureRetry)
	rt.write("POST /downloads/failures/retry-all", s.downloadsFailureRetryAll)
	rt.write("POST /downloads/failures/remove", s.downloadsFailureRemove)
	rt.write("POST /downloads/failures/clear", s.downloadsFailureClear)
	rt.write("POST /downloads/auth/start", s.downloadsAuthStart)
	rt.write("POST /downloads/auth/complete", s.downloadsAuthComplete)
	rt.write("POST /downloads/auth/logout", s.downloadsAuthLogout)
	rt.write("POST /downloads/auth/window/start", s.downloadsAuthWindowStart)
	rt.read("GET /downloads/auth/window/status", s.downloadsAuthWindowStatus)
	rt.write("POST /downloads/auth/window/cancel", s.downloadsAuthWindowCancel)
	rt.write("POST /downloads/ao3/search", s.downloadsAO3Search)
	rt.write("POST /downloads/ao3/pages/start", s.downloadsAO3PagesStart)
	rt.write("POST /downloads/ao3/pages/cancel", s.downloadsAO3PagesCancel)
	rt.read("GET /downloads/ao3/pages/status", s.downloadsAO3PagesStatus)
	rt.read("GET /downloads/ao3/pages/result", s.downloadsAO3PagesResult)
	rt.read("GET /downloads/scans", s.downloadsScansStatus)
	rt.write("POST /downloads/scans/cancel", s.downloadsScanCancel)
	rt.write("POST /downloads/queue-all", s.downloadsQueueAll)
	rt.write("POST /downloads/ao3/queue", s.downloadsAO3Queue)
	rt.write("POST /downloads/ffn/search", s.downloadsFFNSearch)
	rt.write("POST /downloads/ffn/queue", s.downloadsFFNQueue)
	rt.write("POST /downloads/wattpad/search", s.downloadsWattpadSearch)
	rt.write("POST /downloads/wattpad/queue", s.downloadsWattpadQueue)
	rt.write("POST /downloads/ficbook/search", s.downloadsFicbookSearch)
	rt.write("POST /downloads/ficbook/queue", s.downloadsFicbookQueue)
	rt.write("POST /downloads/fanficfare/queue", s.downloadsFanFicFareQueue)
	rt.write("POST /downloads/fanficfare/preview", s.downloadsFanFicFarePreview)
	rt.write("POST /downloads/fanficfare/list", s.downloadsFanFicFareList)
	rt.write("POST /downloads/fanficfare/install", s.downloadsFanFicFareInstall)
	rt.write("POST /downloads/fanficfare/settings", s.downloadsFanFicFareSettings)
	rt.write("POST /downloads/ficbook/auth/window/start", s.downloadsFicbookAuthStart)
	rt.read("GET /downloads/ficbook/auth/window/status", s.downloadsFicbookAuthStatus)
	rt.write("POST /downloads/ficbook/auth/clear", s.downloadsFicbookAuthClear)
	rt.write("POST /downloads/ffn/auth/window/start", s.downloadsFFNAuthStart)
	rt.read("GET /downloads/ffn/auth/window/status", s.downloadsFFNAuthStatus)
	rt.write("POST /downloads/ffn/auth/clear", s.downloadsFFNAuthClear)
	rt.write("POST /downloads/ao3/auth/window/start", s.downloadsAO3AuthStart)
	rt.read("GET /downloads/ao3/auth/window/status", s.downloadsAO3AuthStatus)
	rt.write("POST /downloads/ao3/auth/clear", s.downloadsAO3AuthClear)
	rt.write("POST /downloads/ao3/tags/start", s.downloadsAO3TagsStart)
	rt.read("GET /downloads/ao3/tags/status", s.downloadsAO3TagsStatus)
	rt.write("POST /downloads/ao3/tags/cancel", s.downloadsAO3TagsCancel)
	rt.read("GET /downloads/ao3/history", s.downloadsAO3HistoryPage)
	rt.write("POST /downloads/ao3/history/retry", s.downloadsAO3HistoryRetry)
	rt.write("POST /downloads/ao3/tags/resume", s.downloadsAO3TagsResume)
	rt.read("GET /downloads/ao3/history/progress", s.downloadsAO3HistoryProgress)
	rt.read("GET /downloads/ranobelib/history", s.downloadsRanobeHistoryPage)
	rt.write("POST /downloads/ao3/history/redownload", s.downloadsAO3HistoryRedownload)
	rt.write("POST /downloads/ao3/history/update", s.downloadsAO3HistoryUpdate)
	rt.write("POST /downloads/ranobelib/history/redownload", s.downloadsRanobeHistoryRedownload)
	rt.write("POST /downloads/history/delete", s.downloadsHistoryDelete)
	rt.write("POST /downloads/history/delete-group", s.downloadsHistoryDeleteGroup)
	rt.write("POST /downloads/history/clear", s.downloadsHistoryClear)
	rt.read("GET /logs", s.logsPage)
	rt.read("GET /logs/data", s.logsData)
	rt.write("POST /logs/level", s.logsLevelPost)
	rt.read("GET /", s.notFoundHandler)

	// Switches the active gallery when the image lives in another one.
	rt.write("GET /i/{sha}", s.imageByHashHandler)
	rt.read("GET /books/new", s.bookNewForm)
	rt.read("POST /books", s.bookCreatePost)
	rt.read("GET /books/{id}/edit", s.bookEditForm)
	rt.read("POST /books/{id}/edit", s.bookEditPost)
	rt.read("GET /books/{id}/attach", s.bookAttachForm)
	rt.read("POST /books/{id}/attach", s.bookAttachPost)
	rt.read("GET /books/{id}", s.detailHandler)
	rt.read("GET /works/{id}", s.workHandler)
	rt.read("POST /works/{id}/delete", s.deleteWork)
	rt.read("POST /works/{id}/files/{fileID}/primary", s.setWorkPrimary)
	rt.read("POST /works/{id}/files/{fileID}/format-main", s.setWorkFormatMain)
	rt.read("POST /works/{id}/files/{fileID}/remove", s.removeWorkFile)
	rt.read("POST /works/{id}/files/{fileID}/delete", s.deleteWorkFile)
	rt.read("POST /works/{id}/editions/{editionID}/remove", s.removeWorkEdition)
	rt.read("POST /works/{id}/add", s.addToWork)
	rt.read("GET /authors", s.authorsHandler)
	rt.read("GET /authors/{name}", s.authorBooksHandler)
	rt.read("GET /series", s.seriesListHandler)
	rt.read("GET /series/{name}", s.seriesBooksHandler)
	rt.read("GET /images/{id}", s.legacyBookRedirect)
	rt.read("POST /books/{id}/tags", s.addTagToImage)
	rt.read("POST /books/{id}/generate-tags", s.bookGenerateTags)
	rt.write("POST /books/{id}/redownload", s.bookRedownload)
	rt.read("POST /books/{id}/cover", s.bookCoverPost)
	rt.read("POST /books/{id}/cover/delete", s.bookCoverDelete)
	rt.read("POST /books/{id}/convert", s.bookConvertPost)
	rt.read("POST /books/{id}/delete", s.bookDelete)
	rt.read("POST /books/{id}/delete-ghost", s.bookDeleteGhost)
	rt.read("POST /books/{id}/inbox", s.toggleInbox)
	rt.read("POST /books/{id}/reviews", s.workReviewPost)
	rt.read("POST /books/{id}/reviews/{reviewID}/delete", s.workReviewDelete)
	rt.read("POST /books/{id}/export-obsidian", s.bookExportObsidian)
	rt.free("GET /images/{id}/file", s.serveImageFile)
	rt.free("GET /images/{id}/view", s.serveImageView)
	rt.read("GET /read/{id}", s.bookReaderHandler)
	rt.free("GET /read/{id}/file", s.bookFileHandler)
	rt.free("GET /read/{id}/book.epub", s.bookFileHandler)
	rt.free("GET /read/{id}/book.pdf", s.bookFileHandler)
	rt.free("GET /read/{id}/book.fb2", s.bookFileHandler)
	rt.free("GET /read/{id}/book.html", s.bookFileHandler)
	rt.free("GET /read/{id}/book.mobi", s.bookFileHandler)
	rt.free("GET /read/{id}/book.azw3", s.bookFileHandler)
	rt.read("POST /read/{id}/progress", s.bookProgressPost)
	rt.read("GET /read/{id}/bookmarks", s.bookBookmarksGet)
	rt.read("POST /read/{id}/bookmarks", s.bookBookmarksPost)
	rt.read("GET /read/{id}/ocr", s.pdfOCRGet)
	rt.read("POST /read/{id}/ocr", s.pdfOCRPost)
	rt.read("GET /read/{id}/annotations", s.bookAnnotationsGet)
	rt.read("POST /read/{id}/annotations", s.bookAnnotationsPost)
	rt.read("DELETE /read/{id}/annotations/{annotationID}", s.bookAnnotationDelete)
	rt.read("DELETE /read/{id}/bookmarks/{bookmarkID}", s.bookBookmarkDelete)
	rt.read("POST /images/{id}/tags", s.addTagToImage)
	rt.read("DELETE /images/{id}/tags", s.removeAllTagsFromImageHandler)
	rt.read("DELETE /images/{id}/user-tags", s.removeUserTagsFromImageHandler)
	rt.read("DELETE /images/{id}/auto-tags", s.removeAutoTagsFromImageHandler)
	rt.read("DELETE /images/{id}/source-tags", s.removeSourceTagsFromImageHandler)
	rt.read("DELETE /images/{id}/stale-tags", s.removeStaleTagsFromImageHandler)
	rt.read("DELETE /images/{id}/category-tags", s.removeCategoryTagsFromImageHandler)
	rt.read("DELETE /images/{id}/tags/{tagID}", s.removeTagFromImage)
	rt.read("POST /images/{id}/inbox", s.toggleInbox)
	rt.read("DELETE /images/{id}", s.deleteImage)
	rt.read("POST /images/{id}/canonical-path", s.promoteCanonical)
	rt.read("POST /images/{id}/sources/set", s.setSource)
	rt.read("POST /images/{id}/sources/remove", s.removeSource)
	rt.read("POST /images/{id}/sources/primary", s.makeSourcePrimary)
	rt.read("POST /images/{id}/markup/preview", s.previewMarkup)
	rt.read("POST /images/{id}/note", s.setNote)
	rt.read("POST /images/{id}/collections/set", s.setCollection)
	rt.read("POST /images/{id}/collections/remove", s.removeCollection)
	rt.read("POST /images/{id}/place", s.placeImage)
	rt.read("POST /images/{id}/transfer", s.transferImage)
	rt.read("DELETE /images/{id}/aliases/{pathID}", s.deleteAlias)

	rt.read("GET /tags", s.tagsHandler)
	rt.read("GET /tag-cloud", s.tagCloudHandler)
	rt.read("GET /tags/{id}", s.tagDetailHandler)
	rt.read("GET /tags/{id}/usage", s.tagUsagePanelHandler)
	rt.free("GET /tags/{id}/rules", s.tagRulesPanel)
	rt.read("POST /tags/batch-category", s.batchTagCategoryPost)
	rt.read("POST /tags/batch-alias", s.batchTagAliasPost)
	rt.read("POST /tags/merge-folded", s.batchMergeFoldedPost)
	rt.read("POST /tags/batch-imply", s.batchTagImplyPost)
	rt.read("POST /tags/batch-clean", s.batchTagCleanPost)
	rt.read("POST /tags/batch-distinct", s.batchTagDistinctPost)
	rt.read("POST /tags/new", s.createTagPost)
	rt.read("POST /tags/reject", s.rejectTagsPost)
	rt.read("POST /tags/reject-search", s.rejectTagsSearchPost)
	rt.read("POST /tags/aliases", s.createAliasPost)
	rt.read("POST /tags/{id}/rename", s.renameTagPost)
	rt.read("DELETE /tags/{id}", s.deleteTagHandler)
	rt.read("POST /tags/{id}/reject", s.rejectTagPost)
	rt.read("POST /tags/{id}/unreject", s.unrejectTagPost)
	rt.read("PATCH /tags/{id}/category", s.changeTagCategory)
	rt.read("GET /tags/{id}/implications", s.implicationsDialogHandler)
	rt.read("POST /tags/{id}/implications", s.addImplicationPost)
	rt.read("POST /tags/{id}/implied-by", s.addImpliedByPost)
	rt.read("POST /tags/{id}/aliases", s.addTagAliasPost)
	rt.read("POST /tags/{id}/note", s.setTagNote)
	rt.read("POST /tags/{id}/markup/preview", s.previewMarkup)
	// The /group suffix: a bare DELETE /tags/{id}/aliases would conflict
	// with DELETE /tags/categories/{id} in the mux.
	rt.read("DELETE /tags/{id}/implications/group", s.removeImplicationsDelete)
	rt.read("DELETE /tags/{id}/implied-by/group", s.removeImpliedByDelete)
	rt.read("DELETE /tags/{id}/aliases/group", s.removeTagAliasesDelete)
	rt.read("DELETE /tags/{id}/implications/{impliedID}", s.removeImplicationDelete)
	rt.read("DELETE /tags/{id}/distinct/{otherID}", s.unmarkTagDistinctDelete)
	rt.read("POST /tags/categories", s.createCategoryPost)
	rt.read("POST /tags/categories/{id}/rename", s.renameCategoryPost)
	rt.read("DELETE /tags/categories/{id}", s.deleteCategoryDelete)
	rt.read("GET /tags/categories/{id}/count", s.categoryCountHandler)
	rt.read("POST /tags/categories/{id}/remove-implications", s.removeCategoryImplicationsPost)
	rt.read("POST /tags/categories/order", s.reorderCategoriesPost)

	rt.read("GET /collections", s.collectionsHandler)
	rt.read("GET /shelves/{name}", s.shelfHandler)
	rt.read("GET /shelves/{name}/manage", s.shelfManageList)
	rt.read("POST /shelves/{name}/consolidate-tags", s.consolidateShelfTags)
	rt.read("POST /shelves/{name}/books/{id}/add", s.shelfAddBook)
	rt.read("POST /shelves/{name}/books/{id}/remove", s.shelfRemoveBook)
	rt.read("POST /collections/create", s.createShelfPost)
	rt.read("POST /collections/delete", s.deleteShelfPost)
	rt.read("POST /collections/rename", s.renameCollectionPost)
	rt.read("POST /collections/dissolve", s.dissolveCollectionPost)
	rt.read("GET /collections/order", s.collectionOrderDialog)
	rt.read("POST /collections/order", s.reorderCollectionPost)

	rt.read("GET /categories", s.categoriesHandler)

	rt.read("GET /settings", s.settingsHandler)
	rt.read("GET /settings/loaders", s.loaderTimersLegacy)
	rt.read("POST /settings/loaders", s.loaderTimersSave)
	rt.read("POST /settings/loaders/reset", s.loaderTimersReset)
	rt.read("GET /downloads/timers", s.loaderTimersPage)
	rt.read("POST /downloads/timers", s.loaderTimersSave)
	rt.read("POST /downloads/timers/reset", s.loaderTimersReset)
	rt.read("GET /settings/models", s.modelStatus)
	rt.read("POST /settings/models/download", s.modelDownload)
	rt.read("POST /settings/models/remove", s.modelRemove)
	rt.read("POST /settings/general", s.settingsGeneralPost)
	rt.read("POST /settings/general/ignore", s.settingsIgnorePost)
	rt.read("GET /cover-assets/{file}", s.serveCoverAsset)
	rt.read("POST /settings/covers/assign", s.settingsCoverAssignPost)
	rt.read("POST /settings/covers/delete", s.settingsCoverDeletePost)
	rt.free("POST /settings/auth/password", s.settingsPasswordPost)
	rt.free("POST /settings/auth/remove-password", s.settingsRemovePasswordPost)
	rt.free("POST /settings/auth/tokens", s.settingsTokenCreate)
	rt.free("DELETE /settings/auth/tokens/{id}", s.settingsTokenRevoke)
	rt.free("GET /settings/auth/tokens/{id}/privileges", s.settingsTokenPrivilegesGet)
	rt.free("POST /settings/auth/tokens/{id}/privileges", s.settingsTokenPrivilegesPost)
	rt.read("PATCH /settings/categories/{id}", s.updateCategoryPatch)
	rt.free("POST /settings/schedule", s.settingsSchedulePost)
	rt.free("POST /settings/schedule/run", s.settingsScheduleRunPost)
	rt.read("GET /setup", s.setupPage)
	// The wizard's submit repoints the default gallery.
	rt.write("POST /setup", s.localOnly(s.setupPost))
	rt.write("POST /setup/language", s.localOnly(s.setupLanguagePost))
	rt.write("POST /setup/theme", s.localOnly(s.setupThemePost))
	rt.free("GET /internal/browse", s.localOnly(s.browseDirs))
	rt.free("POST /internal/open-folder", s.localOnly(s.openFolder))
	rt.free("POST /settings/desktop", s.localOnly(s.settingsDesktopPost))
	rt.free("POST /settings/quit", s.localOnly(s.settingsQuit))
	rt.free("POST /settings/restart", s.localOnly(s.settingsRestart))
	rt.free("GET /internal/desktop-power", s.localOnly(s.desktopPowerFragment))
	rt.read("POST /settings/maintenance/prune-missing", s.pruneMissingImagesPost)
	rt.read("POST /settings/maintenance/prune-orphaned-thumbnails", s.pruneOrphanedThumbnailsPost)
	rt.read("POST /settings/maintenance/empty-folders", s.emptyFoldersScanPost)
	rt.read("POST /settings/maintenance/empty-folders/remove", s.emptyFoldersRemovePost)
	rt.read("GET /settings/maintenance/apply-destination", s.applyDestinationGet)
	rt.read("POST /settings/maintenance/apply-destination", s.applyDestinationPost)
	rt.read("POST /settings/maintenance/recalc-tags", s.recalcTagsPost)
	rt.read("GET /settings/maintenance/unused-tags", s.unusedTagsGet)
	rt.read("POST /settings/maintenance/unused-tags", s.unusedTagsPost)
	rt.read("GET /settings/maintenance/reset-tags", s.resetTagsGet)
	rt.read("POST /settings/maintenance/reset-tags", s.resetTagsPost)
	rt.read("POST /settings/maintenance/drop-ao3-tag-cache", s.dropAO3TagCachePost)
	rt.read("POST /settings/maintenance/clear-ao3-tag-history", s.clearAO3TagHistoryPost)
	rt.read("POST /settings/maintenance/tag-conflicts", s.tagCategoryConflictsPost)
	rt.read("POST /settings/maintenance/find-folded-duplicates", s.findFoldedDuplicatesPost)
	rt.read("POST /settings/maintenance/rebuild-thumbnails", s.rebuildThumbnailsPost)
	rt.read("POST /settings/maintenance/compute-hashes", s.computeHashesPost)
	rt.read("POST /settings/maintenance/vacuum-db", s.vacuumDBPost)
	rt.read("POST /settings/maintenance/free-memory", s.freeMemoryPost)

	rt.read("POST /search/saved", s.createSavedSearch)
	rt.read("DELETE /search/saved/{id}", s.deleteSavedSearch)

	rt.read("GET /internal/job/status", s.jobStatusHandler)
	rt.read("GET /internal/footer-counts", s.footerCountsHandler)
	rt.read("POST /internal/job/dismiss", s.jobDismissPost)
	rt.read("POST /internal/job/cancel", s.jobCancelPost)
	rt.read("POST /internal/sync", s.syncTrigger)
	rt.read("POST /internal/batch-delete", s.batchDelete)
	rt.read("POST /internal/batch-place", s.batchPlace)
	rt.read("POST /internal/batch-transfer", s.batchTransfer)
	rt.read("POST /internal/batch-tag", s.batchTag)
	rt.read("POST /internal/batch-strip", s.batchStrip)
	rt.read("POST /internal/batch-inbox", s.batchInbox)
	rt.read("POST /internal/batch-collection", s.batchCollection)
	rt.read("POST /internal/batch-book-tags", s.batchBookGenerateTags)
	rt.read("POST /internal/batch-merge-works", s.batchMergeWorks)
	rt.read("GET /internal/merge-candidates", s.mergeCandidates)
	rt.read("GET /internal/merge-preview", s.mergePreview)
	rt.read("POST /internal/delete-search", s.deleteSearchPost)
	rt.read("POST /tags/delete-search", s.deleteTagsSearchPost)
	rt.read("GET "+tagSuggestRoute, s.tagSuggest)
	rt.read("GET /internal/search/suggest", s.searchSuggest)
	rt.read("GET /internal/search/ids", s.searchIDs)
	rt.read("POST /internal/search/ids", s.searchIDs)
	rt.read("GET /internal/search/count", s.galleryCount)
	rt.read("GET /internal/folders/children", s.folderChildren)
	rt.read("GET "+folderPickerRoute+"/level", s.folderPickerLevel)
	rt.read("GET "+folderPickerRoute+"/suggest", s.folderPickerSuggest)
	rt.read("GET /internal/collection/suggest", s.collectionSuggest)
	rt.read("GET /internal/source/suggest", s.sourceSuggest)
	rt.read("GET /internal/name/preview", s.namePreview)
	rt.read("GET /internal/sidebar", s.gallerySidebar)
	rt.read("GET /internal/sidebar-browse", s.sidebarBrowse)
	rt.read("POST /internal/rating-ceiling", s.ratingCeilingPost)
	rt.read("POST /internal/view-prefs", s.viewPrefsPost)
	rt.read("GET /images/{id}/tags", s.getWorkTagsHandler)

	rt.write("POST /internal/gallery/switch", s.gallerySwitchHandler)
	rt.write("POST /settings/galleries", s.settingsGalleriesPost)
	rt.write("POST /settings/galleries/{name}/rename", s.settingsGalleryRenamePost)
	rt.write("POST /settings/galleries/{name}/delete", s.settingsGalleryDeletePost)
	rt.write("POST /settings/galleries/{name}/default", s.settingsGalleryDefaultPost)
	rt.free("GET /models/", s.modelsFileHandler)
	rt.free("GET /settings/galleries/{name}/export", s.settingsGalleryExport)
	rt.write("POST /settings/galleries/{name}/import", s.settingsGalleryImport)

	rt.free("POST /api/v1/pair/request", s.pairRequest)
	rt.free("GET /api/v1/pair/status", s.pairStatus)
	rt.free("POST /api/v1/pair/remove", s.pairTeardown)
	rt.free("POST /api/v1/pair/check", s.pairCheck)
	rt.free("GET /internal/plugins/pairing", s.pluginPairingFragment)
	rt.free("POST /settings/plugins/pair/{id}/approve", s.pluginPairApprove)
	rt.free("POST /settings/plugins/pair/{id}/deny", s.pluginPairDeny)
	rt.free("POST /settings/plugins/pair/window", s.pairWindowPost)
	rt.free("POST /settings/plugins/{name}/remove", s.pluginPairRemove)
	rt.free("POST /settings/plugins/{name}/pause", s.pluginPause)
	rt.free("POST /settings/plugins/{name}/start", s.pluginStart)
	rt.free("POST /settings/plugins/{name}/stop", s.pluginStop)
	rt.free("POST /settings/plugins/theme", s.settingsThemePost)
	rt.free("POST /settings/language", s.settingsLanguagePost)
	rt.free("POST /internal/monloader/disconnect", s.monloaderLightDisconnect)
	rt.free("POST /internal/monloader/reconnect", s.monloaderLightReconnect)
	rt.free("POST /internal/plugin/relay", s.pluginRelay)
	rt.free("GET "+pluginMountPrefix+"{name}/", s.pluginMount)
	rt.free("POST "+pluginMountPrefix+"{name}/", s.pluginMount)

	// A mux of its own so the API subtree takes the read mode. The
	// methods are spelled out: a bare "/api/v1/" conflicts with "GET /".
	apiMux := http.NewServeMux()
	api.New(s.cfgSnapshot, s.jobs, s.apiResolver, Version).WithGalleryLock(func() func() {
		s.set.RLock()
		return s.set.RUnlock
	}).WithFetchStatus(s.ml.Fetches.Record).WithMemoryMark(autotagMemoryMark).WithDone(s.done).WithFavicon(func() string {
		return s.themes.FaviconURL(s.themes.Active())
	}).Mount(apiMux)
	// The exact pairing routes above answer ahead of this subtree, so
	// they skip notePeerAddress: none of them may move a peer.
	// `/api/v1/files*` is the file-vocabulary alias of the historical
	// `/api/v1/images*` API; both hit the same handlers.
	aliasHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rest, ok := strings.CutPrefix(r.URL.Path, "/api/v1/files"); ok {
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/api/v1/images" + rest
			r2.URL.RawPath = ""
			apiMux.ServeHTTP(w, r2)
			return
		}
		apiMux.ServeHTTP(w, r)
	})
	apiHandler := s.notePeerAddress(aliasHandler.ServeHTTP)
	// The uploads take the gallery lock themselves, once their body is in.
	rt.free("POST /api/v1/images", apiHandler)
	rt.free("POST /api/v1/images/{id}/file", apiHandler)
	rt.free("POST /api/v1/files", apiHandler)
	rt.free("POST /api/v1/files/{id}/file", apiHandler)
	for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"} {
		rt.read(method+" /api/v1/", apiHandler)
	}
	// Read-only and keyed by its path, so no peer to note. Free: the layer
	// takes the gallery lock itself.
	rt.free("GET "+api.BooruPrefix, apiMux.ServeHTTP)
}

func (s *Server) allContexts() []*library.Gallery {
	return slices.DeleteFunc(s.set.All(), (*library.Gallery).Closed)
}

func (s *Server) apiResolver(name string) (*library.Gallery, bool) {
	if name == "" {
		cx := s.active()
		return cx, cx != nil
	}
	cx := s.get(name)
	return cx, cx != nil
}

func isNoisyPath(path string) bool {
	switch path {
	case "/internal/job/status", "/internal/monloader-status", "/health",
		"/internal/workers", "/internal/tagger-stats", "/internal/plugins/pairing", "/api/v1/pair/status",
		"/logs/data", "/downloads/status", "/downloads/ao3/tags/status",
		"/downloads/ao3/pages/status", "/downloads/ao3/pages/result",
		"/downloads/ao3/history/progress", "/downloads/ao3/auth/window/status":
		return true
	}
	return strings.HasPrefix(path, "/static/") || strings.HasPrefix(path, "/thumbnails/") || api.IsBooruFile(path)
}

// Stamped by the outermost middleware so the footer's load time covers
// the whole chain.
type requestStartKey struct{}

func requestStartFromContext(ctx context.Context) time.Time {
	if t, ok := ctx.Value(requestStartKey{}).(time.Time); ok {
		return t
	}
	return time.Time{}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = r.WithContext(context.WithValue(r.Context(), requestStartKey{}, time.Now()))
		path := api.RedactBooruPath(r.URL.Path)
		if isNoisyPath(r.URL.Path) {
			logx.Debugf("%s %s", r.Method, path)
		} else {
			logx.Infof("%s %s", r.Method, path)
		}
		next.ServeHTTP(w, r)
	})
}

// Version is set at build time via -ldflags.
var Version = "dev"

// RepoURL is set at build time via -ldflags.
var RepoURL = "https://bookbooru"

// DocURL is set at build time via -ldflags.
var DocURL = "https://github.com/GideonLovecraft/bookbooru"

// Variant names the provider build, set via -ldflags; empty on the CPU build.
var Variant = ""

// Package names the artifact, set via -ldflags; "source" is a plain go build.
var Package = "source"

func BuildLabel() string {
	parts := make([]string, 0, 2)
	if Package != "" && Package != "source" {
		parts = append(parts, Package)
	}
	if Variant != "" {
		parts = append(parts, Variant)
	}
	return strings.Join(parts, ", ")
}

type baseData struct {
	Title       string
	Lang        string
	JSMessages  template.JS
	ActiveNav   string
	CSRFToken   string
	AuthEnabled bool
	Degraded    bool
	Version     string
	RepoURL     string
	DocURL      string
	Build       string
	Theme       bool
	ThemeName   string
	ColorScheme string
	// Server-rendered so a navigation does not flash the column before
	// main.js runs.
	SidebarCollapsed    bool
	BooksURL            string
	BackQuery           template.URL
	BackAmp             template.URL
	BooruName           string
	BooruLogo           string
	BooruFavicon        string
	Mascot              map[string]string
	ActiveGallery       string
	Galleries           []config.Gallery
	VisibleCount        int
	InboxCount          int
	TagCount            int
	CollectionsCount    int
	InboxNavActive      bool
	HiddenByCeiling     int
	RequestStart        time.Time
	MonloaderPaired     bool
	MonloaderUsable     bool
	MonloaderConn       string
	MonloaderLight      webui.PeerLight
	MonloaderPTR        bool
	MonloaderPTRSyncing bool
	// The render gate, where MonloaderPTR is the live one: a paused or
	// unreachable link reports no PTR, so it counts as present.
	MonloaderPTRPresent bool
	PairNotice          webui.PairNotice
	AutoPairNotice      autoPairNotice
}

// main.js writes it; the name and the "collapsed" value must match.
const sidebarCookieName = "bookbooru_sidebar"

func sidebarCollapsed(r *http.Request) bool {
	return session.FromCookie(r, sidebarCookieName) == "collapsed"
}

// main.js writes it: each key encoded once and comma-joined behind a
// leading comma. A value with no comma of its own was encoded twice and
// reads once more.
const folderCookieName = "bookbooru_folders"

func folderCookieKeys(r *http.Request) map[string]bool {
	raw := session.FromCookie(r, folderCookieName)
	if lower := strings.ToLower(raw); !strings.Contains(raw, ",") && (strings.Contains(lower, "%2c") || strings.Contains(lower, "%25")) {
		var err error
		if raw, err = url.PathUnescape(raw); err != nil {
			return nil
		}
	}
	keys := map[string]bool{}
	for _, k := range strings.Split(raw, ",") {
		key, err := url.PathUnescape(k)
		if err != nil {
			return nil
		}
		if key != "" {
			keys[key] = true
		}
	}
	return keys
}

func (s *Server) base(r *http.Request, nav, title string) baseData {
	sessID := session.FromContext(r.Context())
	cx := s.active()
	degraded := false
	visible, inbox, tagCount, collectionsCount := 0, 0, 0, 0
	if cx != nil {
		degraded = cx.Degraded
		visible, _ = cx.VisibleCount()
		// Ceiling-aware: every surface showing it promises the count a
		// click will match.
		inbox, _ = cx.InboxCountUnder(resolveCeiling(r, cx))
		tagCount, _ = cx.TagCount()
		collectionsCount, _ = cx.CollectionsCount()
		_ = cx.DB.Read.QueryRow(`SELECT COUNT(*) FROM shelves`).Scan(&collectionsCount)
	}
	inboxNavActive := inboxFilterActive(search.Parse(r.URL.Query().Get("q")))
	galleries := s.galleries()
	ml := s.ml.Status()
	if s.ml.Paused() {
		ml = monloader.Status{Conn: peer.ConnPaused}
	}
	paired := s.pairedWith(monloader.App)
	monloaderUsable := s.ml.Usable()
	theme := s.themes.Active()
	back := parseBackContext(r)
	return baseData{
		Title:               title,
		Lang:                i18n.Current(),
		JSMessages:          template.JS(i18n.CatalogJSON(i18n.Current())),
		ActiveNav:           nav,
		CSRFToken:           s.sessions.CSRFToken(sessID),
		AuthEnabled:         s.authEnabled(),
		Degraded:            degraded,
		Version:             Version,
		RepoURL:             RepoURL,
		DocURL:              DocURL,
		Build:               BuildLabel(),
		Theme:               theme.Path != "",
		ThemeName:           theme.Name,
		ColorScheme:         s.themes.Scheme(theme),
		SidebarCollapsed:    sidebarCollapsed(r),
		BooksURL:            back.GalleryURL(),
		BackQuery:           back.QueryString("?"),
		BackAmp:             back.QueryString("&"),
		BooruName:           s.booruName(),
		BooruLogo:           s.themes.LogoURL(theme),
		BooruFavicon:        s.themes.FaviconURL(theme),
		Mascot:              s.themes.Mascots(theme),
		MonloaderPaired:     paired,
		MonloaderUsable:     monloaderUsable,
		MonloaderConn:       ml.Conn,
		MonloaderLight:      s.monloaderLight(ml.Conn, ml.Version, ml.APIMismatch, ml.Panels()),
		MonloaderPTR:        ml.PTR,
		MonloaderPTRSyncing: ml.PTRSyncing,
		MonloaderPTRPresent: paired && (ml.PTR || ml.PTRSyncing || !monloaderUsable),
		ActiveGallery:       s.activeGallery(),
		Galleries:           galleries,
		VisibleCount:        visible,
		InboxCount:          inbox,
		TagCount:            tagCount,
		CollectionsCount:    collectionsCount,
		InboxNavActive:      inboxNavActive,
		RequestStart:        requestStartFromContext(r.Context()),
		PairNotice:          s.pairNotice(),
		AutoPairNotice:      s.autoPairNotice(),
	}
}

func (s *Server) renderHTML(name string, data any) template.HTML {
	var buf bytes.Buffer
	if err := s.tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		logx.Errorf("template %q: %v", name, err)
		return ""
	}
	return template.HTML(buf.String())
}

func (s *Server) renderTemplate(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Buffered so a failed execution can still send a clean 500.
	var buf bytes.Buffer
	if err := s.tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		logx.Errorf("template %q: %v", name, err)
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
	if _, err := buf.WriteTo(w); err != nil {
		logx.Warnf("template %q write: %v", name, err)
	}
}

var thumbnailNameRe = regexp.MustCompile(`^\d+(?:_hover\.webp|\.jpg)$`)

// The gallery is in the URL so a switch cannot show another gallery's
// cached preview.
func (s *Server) serveThumbnail(w http.ResponseWriter, r *http.Request) {
	file := filepath.Base(r.PathValue("file"))
	if !thumbnailNameRe.MatchString(file) {
		http.NotFound(w, r)
		return
	}
	cx := s.get(r.PathValue("gallery"))
	if cx == nil {
		http.NotFound(w, r)
		return
	}
	fullPath := filepath.Join(cx.ThumbnailsPath, file)
	if strings.HasSuffix(file, ".jpg") {
		base := strings.TrimSuffix(file, ".jpg")
		custom := filepath.Join(cx.ThumbnailsPath, base+"_custom.jpg")
		hidden := filepath.Join(cx.ThumbnailsPath, base+"_nocover.jpg")
		if _, err := os.Stat(custom); err == nil {
			fullPath = custom
		} else if _, err := os.Stat(hidden); err == nil {
			fullPath = hidden
		} else if id, err := strconv.ParseInt(base, 10, 64); err == nil {
			if assigned := s.coverAssignedPath(cx, id); assigned != "" {
				fullPath = assigned
			}
		}
	}
	// 204, not 404: the img onerror still fires, and the console logs no
	// error per card.
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	// SQLite reuses the highest id once its row is deleted, so a
	// thumbnail URL can come back with new bytes.
	api.SetGalleryScopedCache(w, r.PathValue("gallery"), file, fullPath)
	http.ServeFile(w, r, fullPath)
}

func (s *Server) booruName() string {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return cmp.Or(s.cfg.Server.BooruName, "Bookbooru")
}

func (s *Server) modelPath() string {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return s.cfg.Paths.ModelPath
}

func (s *Server) dataPath() string {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return s.cfg.Paths.DataPath
}

func (s *Server) authEnabled() bool {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return s.cfg.Auth.EnablePassword
}

func (s *Server) passwordHash() string {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return s.cfg.Auth.PasswordHash
}

func (s *Server) sessionLifetimeDays() int {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return s.cfg.Auth.SessionLifetimeDays
}

const thumbSizeCookieName = "bookbooru_thumb_size"

func thumbSize(r *http.Request) string {
	switch v := session.FromCookie(r, thumbSizeCookieName); v {
	case "s", "l":
		return v
	}
	return "m"
}

const pageSizeCookieName = "bookbooru_page_size"

var PageSizeOptions = []int{20, 40, 60, 100, 250, 500}

// The cookie is client-writable, and the query budgets cover only the
// offered sizes.
func pageSizeOverride(r *http.Request) int {
	n, err := strconv.Atoi(session.FromCookie(r, pageSizeCookieName))
	if err != nil || !slices.Contains(PageSizeOptions, n) {
		return 0
	}
	return n
}

func (s *Server) pageSize(r *http.Request) int {
	if n := pageSizeOverride(r); n > 0 {
		return n
	}
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return s.cfg.UI.PageSize
}

func (s *Server) thumbnailFit() string {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return s.cfg.UI.ThumbnailFit
}

func (s *Server) maxFileSizeMB() int {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return s.cfg.Gallery.MaxFileSizeMB
}

// One read lock for both, so a save cannot land between them.
func (s *Server) watcherSettings() (bool, int) {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return s.cfg.Gallery.WatchEnabled, s.cfg.Gallery.MaxFileSizeMB
}

func (s *Server) themeColor() string {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return s.cfg.Server.ThemeColor
}

func (s *Server) defaultGallery() string {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return s.cfg.DefaultGallery
}

func (s *Server) executionProvider() string {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return s.cfg.Tagger.ExecutionProvider
}

func (s *Server) envPinned(key string) string {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return s.cfg.EnvPinned(key)
}

// The password forms write both keys, so either one pinned locks them.
func (s *Server) passwordPinned() string {
	return cmp.Or(s.envPinned("auth.password_hash"), s.envPinned("auth.enable_password"))
}

// The slices settings writers edit in place are cloned; what their elements
// hold is replaced wholesale, never written through, so one level is enough.
func cloneConfig(cfg *config.Config) *config.Config {
	c := *cfg
	c.Galleries = slices.Clone(c.Galleries)
	c.Plugins = slices.Clone(c.Plugins)
	c.Auth.Tokens = slices.Clone(c.Auth.Tokens)
	c.Tagger.Taggers = slices.Clone(c.Tagger.Taggers)
	c.Workers = slices.Clone(c.Workers)
	c.Covers.Assignments = slices.Clone(c.Covers.Assignments)
	return &c
}

func (s *Server) cfgSnapshot() *config.Config {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return cloneConfig(s.cfg)
}

func (s *Server) galleries() []config.Gallery {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return slices.Clone(s.cfg.Galleries)
}

var assetVersion = webui.AssetVersion(webFS.FS, webui.Static, registry.FS)

func (s *Server) monloaderLink() monloader.LinkConfig {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	c := monloader.LinkConfig{APIURL: s.cfg.Monloader.APIURL, Token: s.cfg.Monloader.APIToken, Paused: s.cfg.Monloader.Paused}
	if t := s.cfg.Auth.Tokens.Paired(monloader.App); t != nil {
		c.PeerURL, c.Paired = t.PeerURL, true
	}
	return c
}

func (s *Server) monloaderWebBase() string {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return strings.TrimRight(s.cfg.Server.MonloaderURL, "/")
}

func (s *Server) resolveMangaImage(idStr string) (string, bool) {
	cx := s.active()
	if cx == nil {
		return "", false
	}
	var canonPath, fileType string
	if err := cx.DB.Read.QueryRow(
		`SELECT canonical_path, file_type FROM files WHERE id = ?`, idStr,
	).Scan(&canonPath, &fileType); err != nil {
		return "", false
	}
	if fileType != "cbz" {
		return "", false
	}
	if !gallery.NamedInside(cx.GalleryPath, canonPath) {
		return "", false
	}
	return canonPath, true
}

func (s *Server) serveAfterLockedStart(w http.ResponseWriter, r *http.Request, plan func() (string, bool)) {
	path, ok := func() (string, bool) {
		s.set.RLock()
		defer s.set.RUnlock()
		if pageGalleryStale(w, r, s.activeGallery()) {
			return "", false
		}
		return plan()
	}()
	if ok {
		http.ServeFile(w, r, path)
	}
}

func (s *Server) serveImageFile(w http.ResponseWriter, r *http.Request) {
	s.serveAfterLockedStart(w, r, func() (string, bool) { return s.planImageBytes(w, r, false) })
}

// The viewers' URL; downloads and <video> stay on /file. A still past the
// display ceiling, or an AVIF or JPEG XL the browser does not accept, is
// served as a JPEG rendition.
func (s *Server) serveImageView(w http.ResponseWriter, r *http.Request) {
	s.serveAfterLockedStart(w, r, func() (string, bool) { return s.planImageBytes(w, r, true) })
}

func (s *Server) planImageBytes(w http.ResponseWriter, r *http.Request, scaled bool) (string, bool) {
	idStr := r.PathValue("id")
	cx := s.active()
	if cx == nil {
		http.NotFound(w, r)
		return "", false
	}
	var id int64
	var canonPath, fileType string
	var width, height sql.NullInt64
	if err := cx.DB.Read.QueryRow(
		`SELECT id, canonical_path, file_type, width, height FROM files WHERE id = ?`, idStr,
	).Scan(&id, &canonPath, &fileType, &width, &height); err != nil {
		http.NotFound(w, r)
		return "", false
	}
	if !gallery.NamedInside(cx.GalleryPath, canonPath) {
		http.NotFound(w, r)
		return "", false
	}
	if scaled && !gallery.IsVideoType(fileType) && fileType != "cbz" {
		past := gallery.NeedsViewRendition(int(width.Int64), int(height.Int64))
		// Not every browser decodes AVIF or JPEG XL: one that does names
		// the type in Accept, and any other gets a full-size JPEG.
		negotiated := gallery.IsFFmpegStill(fileType)
		if negotiated {
			w.Header().Add("Vary", "Accept")
		}
		if past || (negotiated && !acceptsMediaType(r.Header.Get("Accept"), gallery.MIMEForFileType(fileType))) {
			rendition, err := gallery.ViewRenditionFor(r.Context(), canonPath, cx.ThumbnailsPath, id, fileType, int(width.Int64), int(height.Int64))
			switch {
			case r.Context().Err() != nil:
				return "", false
			case err != nil:
				logx.Warnf("view rendition for image %s: %v", idStr, err)
			default:
				api.SetGalleryScopedCache(w, s.activeGallery(), idStr+"-view", rendition)
				w.Header().Set("Content-Type", "image/jpeg")
				return rendition, true
			}
		}
	}
	api.SetGalleryScopedCache(w, s.activeGallery(), idStr, canonPath)
	if ct := gallery.MIMEForFileType(fileType); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("Content-Disposition", gallery.ContentDispositionFor(canonPath))
	return canonPath, true
}

// A wildcard does not count: every browser sends image/*, whether or not
// it decodes JPEG XL.
func acceptsMediaType(accept, mediaType string) bool {
	for _, part := range strings.Split(accept, ",") {
		t, params, err := mime.ParseMediaType(strings.TrimSpace(part))
		if err != nil || t != mediaType {
			continue
		}
		q, err := strconv.ParseFloat(cmp.Or(params["q"], "1"), 64)
		return err == nil && q > 0
	}
	return false
}

func (s *Server) RestartRequested() bool { return s.restart.Load() }

// QuitRequested closes on a Quit or a Restart; RestartRequested tells
// them apart.
func (s *Server) QuitRequested() <-chan struct{} { return s.quit }

func (s *Server) Close() {
	select {
	case <-s.done:
	default:
		close(s.done)
	}
	s.jobs.Cancel()
	const jobWait = 5 * time.Second
	if !s.jobs.WaitIdle(jobWait) {
		logx.Warnf("shutdown: a job was still running %s after its cancel", jobWait)
	}
	s.peers.StopAll()
	s.set.Close()
}

func (s *Server) withConfig(fn func(*config.Config) error) error {
	s.cfgMu.Lock()
	before := cloneConfig(s.cfg)
	if err := fn(s.cfg); err != nil {
		*s.cfg = *before
		s.cfgMu.Unlock()
		return err
	}
	if err := config.Save(s.cfg, s.configPath); err != nil {
		*s.cfg = *before
		s.cfgMu.Unlock()
		logx.Errorf("config save: %v", err)
		return err
	}
	s.cfgMu.Unlock()
	// Outside the lock: stopping the local worker waits for it to exit.
	s.syncWorkers()
	return nil
}

func (s *Server) syncWorkers() {
	if s.pool == nil {
		return
	}
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	cfg := s.cfgSnapshot()
	defs := make([]tagger.WorkerDef, 0, len(cfg.Workers)+1)
	if s.local != nil && s.local.apply(s.peers.Supervisor, cfg) {
		defs = append(defs, s.local.def())
	}
	for _, w := range cfg.Workers {
		defs = append(defs, tagger.WorkerDef{Name: w.Name, URL: w.URL, Token: w.Token, Gateway: w.GatewayToken, Paused: w.Paused, OnDemand: w.OnDemand})
	}
	s.pool.Set(defs)
}
