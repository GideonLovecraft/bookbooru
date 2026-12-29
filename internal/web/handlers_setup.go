package web

import (
	"fmt"
	"net"
	"net/http"
	"strings"

	"bookbooru/internal/config"
	"bookbooru/internal/i18n"
	"bookbooru/internal/shared/contract"
	"bookbooru/internal/shared/desktop"
	"bookbooru/internal/shared/logx"
	"bookbooru/internal/shared/session"
)

type setupData struct {
	BooruName string
	CSRFToken string
	// The rest of what partials/head.html reads.
	Title            string
	BooruFavicon     string
	BooruLogo        string
	Theme            bool
	ThemeName        string
	ColorScheme      string
	Lang             string
	Err              string
	GalleryPath      string
	LAN              bool
	Menu             bool
	Autostart        bool
	Port             string
	BindPinned       string
	Integration      desktop.Integration
	Languages        []i18n.Locale
	ThemeNames       []string
	ActiveTheme      string
	CurrentGalleries []oldGalleryCandidate
	SelectedCurrent  map[string]bool
	OldGalleries     []oldGalleryCandidate
	SelectedOld      map[string]bool
}

func (s *Server) setupPending() bool {
	if !s.desktop {
		return false
	}
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return !s.cfg.SetupDone
}

func (s *Server) setupMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.setupPending() || setupExempt(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		if isHTMXRequest(r) {
			w.Header().Set("HX-Redirect", "/setup")
			w.WriteHeader(http.StatusOK)
			return
		}
		// An API client would take the wizard's HTML 200 for an answer,
		// so it gets a JSON refusal.
		if strings.HasPrefix(r.URL.Path, "/api/") {
			contract.WriteError(w, http.StatusConflict, contract.CodeSetupRequired, "bookbooru has not been set up yet")
			return
		}
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
	})
}

func setupExempt(path string) bool {
	switch path {
	case "/health", "/setup", "/setup/language", "/setup/theme", "/internal/browse":
		return true
	}
	if strings.HasPrefix(path, "/theme.mascot/") {
		return true
	}
	// With auth on, the session gate sends /setup to /login, so gating
	// the login here would loop.
	return isOpenPath(path)
}

func (s *Server) setupPage(w http.ResponseWriter, r *http.Request) {
	if !s.setupPending() {
		s.notFoundHandler(w, r)
		return
	}
	s.cfgMu.RLock()
	galleryPath := ""
	if g := s.cfg.FindGallery(s.cfg.DefaultGallery); g != nil {
		galleryPath = g.GalleryPath
	}
	bind := s.cfg.Server.BindAddress
	s.cfgMu.RUnlock()
	current, old := s.setupGalleries()
	selectedCurrent := map[string]bool{}
	for _, candidate := range current {
		selectedCurrent[candidate.DBPath] = true
	}
	s.renderSetup(w, r, setupData{
		GalleryPath:      galleryPath,
		LAN:              !desktop.IsLoopbackAddr(bind),
		Menu:             true,
		Autostart:        true,
		CurrentGalleries: current,
		SelectedCurrent:  selectedCurrent,
		OldGalleries:     old,
	})
}

func (s *Server) renderSetup(w http.ResponseWriter, r *http.Request, d setupData) {
	s.cfgMu.RLock()
	bind := s.cfg.Server.BindAddress
	s.cfgMu.RUnlock()
	_, port, err := net.SplitHostPort(bind)
	if err != nil {
		port = contract.PortBookbooru
	}
	d.BooruName = s.booruName()
	d.Title = d.BooruName + " setup"
	d.CSRFToken = s.sessions.CSRFToken(session.FromContext(r.Context()))
	theme := s.themes.Active()
	d.BooruFavicon = s.themes.FaviconURL(theme)
	d.BooruLogo = s.themes.LogoURL(theme)
	d.Theme = theme.Path != ""
	d.ThemeName = theme.Name
	d.ColorScheme = s.themes.Scheme(theme)
	d.Lang = i18n.Current()
	d.Port = port
	d.BindPinned = s.envPinned("server.bind_address")
	d.Integration = s.desktopIntegration()
	d.Languages = i18n.Locales
	cluster := s.themes.Cluster()
	d.ThemeNames = cluster.Names
	d.ActiveTheme = cluster.Active
	s.renderTemplate(w, "setup.html", d)
}

// setupLanguagePost lets the greeting page switch language before setup is
// finished. It writes the same persisted setting as the Settings picker.
func (s *Server) setupLanguagePost(w http.ResponseWriter, r *http.Request) {
	if !s.setupPending() {
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	if !parseFormOK(w, r) {
		return
	}
	lang := strings.TrimSpace(r.FormValue("language"))
	if !i18n.Supported(lang) {
		http.Error(w, i18n.T("settings.language.refused", "unsupported language"), http.StatusBadRequest)
		return
	}
	if err := s.withConfig(func(c *config.Config) error {
		c.Server.Language = lang
		return nil
	}); err != nil {
		http.Error(w, i18n.T("settings.language.refused", err.Error()), http.StatusInternalServerError)
		return
	}
	i18n.SetLanguage(lang)
	logx.Infof("setup: interface language set to %q", lang)
	http.Redirect(w, r, "/setup", http.StatusSeeOther)
}

// setupThemePost lets the greeting page preview and choose a theme before
// setup is finished. It persists the same server.theme setting as Settings.
func (s *Server) setupThemePost(w http.ResponseWriter, r *http.Request) {
	if !s.setupPending() {
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	if !parseFormOK(w, r) {
		return
	}
	name := strings.TrimSpace(r.FormValue("theme"))
	found := false
	for _, available := range s.themes.Cluster().Names {
		if available == name {
			found = true
			break
		}
	}
	if !found {
		http.Error(w, "unknown theme", http.StatusBadRequest)
		return
	}
	if err := s.withConfig(func(c *config.Config) error {
		c.Server.Theme = name
		return nil
	}); err != nil {
		http.Error(w, "Could not save theme: "+err.Error(), http.StatusInternalServerError)
		return
	}
	logx.Infof("setup: theme set to %q", name)
	http.Redirect(w, r, "/setup", http.StatusSeeOther)
}

// The gallery goes first, the one input that can fail; SetupDone is saved
// with the address, so a submit that fails midway leaves the wizard up.
func (s *Server) setupPost(w http.ResponseWriter, r *http.Request) {
	if !s.setupPending() {
		http.NotFound(w, r)
		return
	}
	if !parseFormOK(w, r) {
		return
	}
	currentGalleries, oldGalleries := s.setupGalleries()
	form := setupData{
		GalleryPath:      strings.TrimSpace(r.FormValue("gallery_path")),
		LAN:              r.FormValue("reach") == "lan",
		Menu:             r.FormValue("menu_entry") == "on",
		Autostart:        r.FormValue("start_at_login") == "on",
		CurrentGalleries: currentGalleries,
		SelectedCurrent:  map[string]bool{},
		OldGalleries:     oldGalleries,
		SelectedOld:      map[string]bool{},
	}
	for _, path := range r.Form["current_gallery"] {
		form.SelectedCurrent[path] = true
	}
	for _, path := range r.Form["old_gallery"] {
		form.SelectedOld[path] = true
	}
	pickedCurrent := selectCurrentGalleries(r.Form["current_gallery"], currentGalleries)
	picked := selectOldGalleries(r.Form["old_gallery"], oldGalleries)
	for _, old := range append(append([]oldGalleryCandidate{}, pickedCurrent...), picked...) {
		if samePath(old.LibraryPath, form.GalleryPath) {
			form.Err = i18n.T("setup.sameLibrary", old.Name)
			s.renderSetup(w, r, form)
			return
		}
	}
	cfgNow := s.cfgSnapshot()
	bind := cfgNow.Server.BindAddress
	pinned := s.envPinned("server.bind_address") != ""
	if !pinned {
		_, port, splitErr := net.SplitHostPort(bind)
		if splitErr != nil {
			form.Err = fmt.Sprintf("server.bind_address %q is not a host:port", bind)
			s.renderSetup(w, r, form)
			return
		}
		host := "127.0.0.1"
		if form.LAN {
			host = "0.0.0.0"
		}
		bind = net.JoinHostPort(host, port)
	}
	imported := append(append([]oldGalleryCandidate{}, pickedCurrent...), picked...)
	importNames := make([]string, 0, len(imported))
	for _, candidate := range imported {
		importNames = append(importNames, candidate.Name)
	}
	if err := s.freeGalleryNamesForImport(importNames); err != nil {
		form.Err = "Could not prepare the library names: " + err.Error()
		s.renderSetup(w, r, form)
		return
	}
	if err := s.repointGallery(s.defaultGallery(), form.GalleryPath); err != nil {
		form.Err = err.Error()
		s.renderSetup(w, r, form)
		return
	}
	var added []config.Gallery
	rollback := func() {}
	if len(imported) > 0 {
		var adoptErr error
		ao3Root := ""
		if len(pickedCurrent) > 0 {
			ao3Root = pickedCurrent[0].DataRoot
		}
		added, rollback, adoptErr = s.adoptGalleries(imported, ao3Root)
		if adoptErr != nil {
			form.Err = "Could not copy the selected galleries: " + adoptErr.Error()
			s.renderSetup(w, r, form)
			return
		}
	}
	err := s.withConfig(func(c *config.Config) error {
		if !pinned {
			c.Server.BindAddress = bind
		}
		if len(added) > 0 {
			c.Galleries = append(c.Galleries, added...)
			c.DefaultGallery = added[0].Name
		}
		c.SetupDone = true
		return nil
	})
	if err != nil {
		if len(added) > 0 {
			rollback()
		}
		form.Err = "Could not save: " + err.Error()
		s.renderSetup(w, r, form)
		return
	}
	// Setup is now committed. Earlier databases the user left unchecked are
	// removed; current galleries and selected old copies stay readable.
	selectedOld := map[string]bool{}
	for _, candidate := range picked {
		selectedOld[strings.ToLower(candidate.DBPath)] = true
	}
	protected := append([]oldGalleryCandidate{}, currentGalleries...)
	protected = append(protected, pickedCurrent...)
	protected = append(protected, picked...)
	for _, candidate := range oldGalleries {
		if selectedOld[strings.ToLower(candidate.DBPath)] {
			continue
		}
		if err := removeUnselectedOldGallery(candidate, protected, s.dataPath(), form.GalleryPath); err != nil {
			logx.Warnf("setup: could not remove unselected old gallery %q: %v", candidate.Name, err)
		} else {
			logx.Infof("setup: removed unselected old gallery database %q", candidate.Name)
		}
	}
	for _, f := range s.desktopHook().Apply(form.Menu, form.Autostart) {
		logx.Warnf("setup: could not write %s", f)
	}
	if len(added) > 0 {
		names := make([]string, 0, len(added))
		for _, g := range added {
			names = append(names, g.Name)
		}
		logx.Infof("setup: galleries adopted as separate libraries: %s", strings.Join(names, ", "))
		s.stopAfterRender(w, r, map[string]any{
			"Heading": i18n.T("setup.restarting", s.booruName()),
			"Hint":    i18n.T("setup.oldGalleriesCopied"),
			"Poll":    true,
		}, "restart", s.requestRestart)
		return
	}
	logx.Infof("setup: done, reachable from %s", map[bool]string{true: "the network", false: "this computer"}[!desktop.IsLoopbackAddr(bind)])
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) setupGalleries() (current, old []oldGalleryCandidate) {
	return discoverSetupGalleries(s.dataPath())
}

// freeGalleryNamesForImport moves the new installation's empty placeholder
// aside when an imported gallery already uses that name (commonly "default").
// The imported database then keeps its real name and AO3 state target.
func (s *Server) freeGalleryNamesForImport(names []string) error {
	for _, name := range names {
		if s.set == nil || s.set.Get(name) == nil {
			continue
		}
		taken := map[string]bool{}
		for _, g := range s.galleries() {
			taken[strings.ToLower(g.Name)] = true
		}
		for _, imported := range names {
			taken[strings.ToLower(imported)] = true
		}
		newName := uniqueGalleryName("new_library", taken, s.dataPath())
		if err := s.renameGallery(name, newName); err != nil {
			return err
		}
	}
	return nil
}
