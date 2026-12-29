package ao3

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"bookbooru/internal/shared/logx"
	"github.com/gorilla/websocket"
)

const (
	homeURL  = BaseURL + "/"
	loginURL = BaseURL + "/users/login"
)

type Session struct {
	Cookie    string    `json:"cookie"`
	UserAgent string    `json:"user_agent,omitempty"`
	User      string    `json:"user,omitempty"`
	SavedAt   time.Time `json:"saved_at"`
}

type sessionClient interface {
	SetSession(cookie, userAgent string)
}

var ao3BrowserHosts = []string{"archiveofourown.org", "www.archiveofourown.org", "secure.ao3.org", "ao3.org"}

// Auth connects a real Chrome/Edge profile to AO3 and saves the browser's
// cookies. AO3's 429 page is a bot check; a browser that has already passed
// Cloudflare/login has the clearance and session cookies the Go client needs.
type Auth struct {
	Client    sessionClient
	StorePath string
	homeURL   string
	loginURL  string
	label     string
	hosts     []string
	KeepOpen  bool
	// Verify, when set, must succeed before a kept-open browser session is
	// marked verified. It also gates the session save for that source.
	Verify func(context.Context) error
	// Minimize turns a verified kept-open window into a background session.
	Minimize bool

	mu      sync.Mutex
	session Session

	windowMu sync.Mutex
	window   *browserWindow
}

type browserWindow struct {
	mu       sync.Mutex
	running  bool
	user     string
	err      string
	stop     chan struct{}
	cmd      *exec.Cmd
	logFile  *os.File
	port     int
	verified bool
}

func NewAuth(client *Client, dataPath string) *Auth {
	return newSiteAuth(client, filepath.Join(dataPath, "ao3", "session.json"), homeURL, loginURL, "AO3", ao3BrowserHosts)
}

// NewSiteAuth reuses the Chrome/Edge cookie capture for another fanfic source.
// storePath is the session file; hosts also gate which cookies are saved.
func NewSiteAuth(client sessionClient, storePath, home, login, label string, hosts []string) *Auth {
	return newSiteAuth(client, storePath, home, login, label, hosts)
}

func newSiteAuth(client sessionClient, storePath, home, login, label string, hosts []string) *Auth {
	a := &Auth{
		Client: client, StorePath: storePath, homeURL: home, loginURL: login,
		label: label, hosts: hosts,
	}
	if s, ok := readSession(a.StorePath); ok {
		a.session = s
		if client != nil {
			client.SetSession(s.Cookie, s.UserAgent)
		}
	}
	cleanupOrphanedBrowsers(filepath.Dir(a.StorePath))
	return a
}

func (a *Auth) name() string {
	if strings.TrimSpace(a.label) == "" {
		return "AO3"
	}
	return a.label
}

func readSession(path string) (Session, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Session{}, false
	}
	var s Session
	if json.Unmarshal(raw, &s) != nil || strings.TrimSpace(s.Cookie) == "" {
		return Session{}, false
	}
	return s, true
}

func (a *Auth) Status() (connected bool, user string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if strings.EqualFold(strings.TrimSpace(a.session.User), "Log In") {
		return a.session.Cookie != "", ""
	}
	return a.session.Cookie != "", a.session.User
}

func (a *Auth) Clear() error {
	a.mu.Lock()
	a.session = Session{}
	a.mu.Unlock()
	if a.Client != nil {
		a.Client.SetSession("", "")
	}
	a.windowMu.Lock()
	w := a.window
	a.window = nil
	a.windowMu.Unlock()
	if w != nil {
		w.mu.Lock()
		w.running = false
		w.user = ""
		w.err = ""
		w.verified = false
		w.mu.Unlock()
		killBrowser(w.cmd)
	}
	err := os.Remove(a.StorePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (a *Auth) saveSession(cookie, ua, user string) error {
	if strings.TrimSpace(cookie) == "" {
		return fmt.Errorf("browser session has no %s cookies", a.name())
	}
	s := Session{Cookie: cookie, UserAgent: ua, User: user, SavedAt: time.Now().UTC()}
	if err := os.MkdirAll(filepath.Dir(a.StorePath), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(a.StorePath), "session-*.tmp")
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
	_ = os.Remove(a.StorePath)
	if err := os.Rename(tmpName, a.StorePath); err != nil {
		return err
	}
	a.mu.Lock()
	a.session = s
	a.mu.Unlock()
	if a.Client != nil {
		a.Client.SetSession(cookie, ua)
	}
	return nil
}

func (a *Auth) BrowserWindowStatus() (running bool, user, errMsg string) {
	a.windowMu.Lock()
	w := a.window
	a.windowMu.Unlock()
	if w == nil {
		return false, "", ""
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.running, w.user, w.err
}

// BrowserVerified reports a usable kept-open background browser session. It is
// deliberately not derived from the saved cookie file.
func (a *Auth) BrowserVerified() bool {
	a.windowMu.Lock()
	w := a.window
	a.windowMu.Unlock()
	if w == nil || w.port == 0 {
		return false
	}
	w.mu.Lock()
	ok, port := w.running && w.verified, w.port
	w.mu.Unlock()
	if !ok {
		return false
	}
	_, err := browserTargets(port)
	return err == nil
}

// BrowserBackgroundClosed distinguishes a dead background session from a
// window that is still opening or waiting for the user to pass a challenge.
func (a *Auth) BrowserBackgroundClosed() bool {
	a.windowMu.Lock()
	w := a.window
	a.windowMu.Unlock()
	if w == nil || w.port == 0 {
		return false
	}
	w.mu.Lock()
	verified, port := w.verified, w.port
	w.mu.Unlock()
	if !verified {
		return false
	}
	_, err := browserTargets(port)
	return err != nil
}

// StartWindowLogin opens a small Chrome/Edge window with a persistent AO3
// profile. The user passes Cloudflare and optionally signs in; the app captures
// the browser's cookies and closes the window.
func (a *Auth) StartWindowLogin(login bool) error {
	a.windowMu.Lock()
	if a.window != nil {
		w := a.window
		w.mu.Lock()
		running, verified, port := w.running, w.verified, w.port
		w.mu.Unlock()
		if running {
			if !verified {
				// A window is already opening/awaiting Cloudflare. Do not
				// launch a second Chrome process on the same profile.
				a.windowMu.Unlock()
				return nil
			}
			if _, err := browserTargets(port); err == nil {
				a.windowMu.Unlock()
				return nil
			}
			w.mu.Lock()
			w.running, w.verified = false, false
			w.mu.Unlock()
		}
		// A guest session (FFN) is left open so the importer can fetch pages
		// through Chrome's document context. Clicking Connect again must
		// reuse that window: launching a second process with the same profile
		// just hands off to the first and leaves a dead debugging port.
		if port != 0 {
			if _, err := browserTargets(port); err == nil {
				a.windowMu.Unlock()
				return nil
			}
		}
	}
	cleanupOrphanedBrowsers(filepath.Dir(a.StorePath))
	exe, err := findBrowser()
	if err != nil {
		a.windowMu.Unlock()
		return err
	}
	port, err := freeLoopbackPort()
	if err != nil {
		a.windowMu.Unlock()
		return err
	}
	dir := filepath.Dir(a.StorePath)
	profile := filepath.Join(dir, "browser-profile")
	if err := os.MkdirAll(profile, 0o700); err != nil {
		a.windowMu.Unlock()
		return err
	}
	args := []string{
		"--user-data-dir=" + profile,
		"--remote-debugging-port=" + strconv.Itoa(port),
		"--remote-allow-origins=*",
		// Chrome's Windows sandbox broker can fail when the app starts it
		// from a desktop process; this dedicated login profile needs to stay
		// up long enough to pass Cloudflare.
		"--no-sandbox",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-breakpad",
		"--disable-crash-reporter",
		"--disable-background-timer-throttling",
		"--disable-renderer-backgrounding",
		"--disable-backgrounding-occluded-windows",
		"--window-size=560,800",
		"--app=" + map[bool]string{true: firstAuthURL(a.loginURL, loginURL), false: firstAuthURL(a.homeURL, homeURL)}[login],
	}
	cmd := exec.Command(exe, args...)
	var browserLog *os.File
	if f, err := os.OpenFile(filepath.Join(dir, "browser.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
		browserLog = f
		cmd.Stdout = f
		cmd.Stderr = f
	}
	if err := cmd.Start(); err != nil {
		if browserLog != nil {
			_ = browserLog.Close()
		}
		a.windowMu.Unlock()
		logx.Warnf("%s browser window: start %q: %v", a.name(), exe, err)
		return fmt.Errorf("start %s browser window: %w", a.name(), err)
	}
	w := &browserWindow{running: true, stop: make(chan struct{}), cmd: cmd, logFile: browserLog, port: port}
	logx.Infof("%s browser window: opened %s pid=%d port=%d profile=%s", a.name(), exe, cmd.Process.Pid, port, profile)
	a.window = w
	a.windowMu.Unlock()
	go a.runWindowLogin(w, cmd, port, login)
	return nil
}

func (a *Auth) runWindowLogin(w *browserWindow, cmd *exec.Cmd, port int, login bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	defer func() {
		if w.logFile != nil {
			_ = w.logFile.Close()
		}
	}()
	finish := func(errMsg, user string, keepOpen bool) {
		w.mu.Lock()
		w.running = false
		w.err = errMsg
		w.user = user
		w.mu.Unlock()
		if !keepOpen {
			killBrowser(cmd)
		}
	}
	capture := func(guest bool) bool {
		snap, cookie, ua, err := readBrowserSession(port, guest, a.hosts)
		if err != nil || snap == nil || cookie == "" {
			return false
		}
		if err := a.saveSession(cookie, ua, snap.User); err != nil {
			logx.Warnf("%s browser session save: %v", a.name(), err)
			return false
		}
		user := snap.User
		if user == "" {
			user = a.name() + " browser session"
		}
		logx.Infof("%s browser session captured for %s", a.name(), user)
		finish("", user, false)
		return true
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			if !capture(!login) {
				finish(a.name()+" browser connection timed out", "", false)
			}
			return
		case <-w.stop:
			finish(a.name()+" browser connection cancelled", "", false)
			return
		case err := <-done:
			if capture(!login) {
				return
			}
			msg := a.name() + " browser window closed before the session was saved"
			if err != nil {
				msg += ": " + err.Error()
			}
			finish(msg, "", false)
			return
		case <-ticker.C:
			snap, cookie, ua, err := readBrowserSession(port, !login, a.hosts)
			if err != nil || snap == nil || !snap.Ready || cookie == "" {
				continue
			}
			if login && !snap.LoggedIn {
				continue
			}
			if a.Verify != nil {
				if err := a.Verify(ctx); err != nil {
					logx.Warnf("%s browser verification: %v", a.name(), err)
					continue
				}
			}
			if err := a.saveSession(cookie, ua, snap.User); err != nil {
				logx.Warnf("%s browser session save: %v", a.name(), err)
				continue
			}
			user := snap.User
			if user == "" {
				user = a.name() + " browser session"
			}
			logx.Infof("%s browser session captured for %s", a.name(), user)
			if a.KeepOpen {
				w.mu.Lock()
				w.running = true
				w.verified = true
				w.user = user
				w.err = ""
				w.mu.Unlock()
				if a.Minimize {
					pid := 0
					if cmd.Process != nil {
						pid = cmd.Process.Pid
					}
					if err := hideBrowserWindow(port, pid); err != nil {
						logx.Warnf("%s browser hide: %v", a.name(), err)
						if err := minimizeBrowserWindow(port); err != nil {
							logx.Warnf("%s browser minimize fallback: %v", a.name(), err)
						}
					}
				}
				logx.Infof("%s browser background session verified", a.name())
				return
			}
			finish("", user, false)
			return
		}
	}
}

type browserSnapshot struct {
	LoggedIn bool   `json:"logged"`
	Ready    bool   `json:"ready"`
	User     string `json:"user"`
	Title    string `json:"title"`
	UA       string `json:"ua"`
}

type browserTarget struct {
	ID                string `json:"id"`
	Type              string `json:"type"`
	URL               string `json:"url"`
	WebSocketDebugger string `json:"webSocketDebuggerUrl"`
}

// readBrowserSession finds the AO3 page in the small browser window. When the
// page has passed Cloudflare (and either is logged in or the window is closing),
// it returns the cookie header the browser would send.
func readBrowserSession(port int, guest bool, hosts []string) (*browserSnapshot, string, string, error) {
	hc := &http.Client{Timeout: 2 * time.Second}
	resp, err := hc.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/json/list")
	if err != nil {
		return nil, "", "", err
	}
	defer func() { _ = resp.Body.Close() }()
	var targets []browserTarget
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&targets); err != nil {
		return nil, "", "", err
	}
	for _, target := range targets {
		if target.Type != "page" || target.WebSocketDebugger == "" {
			continue
		}
		u, err := url.Parse(target.URL)
		if err != nil {
			continue
		}
		host := strings.ToLower(u.Hostname())
		if !hostInList(host, hosts) {
			continue
		}
		snap, cookies, err := cdpSnapshot(target.WebSocketDebugger)
		if err != nil || snap == nil {
			continue
		}
		if !snap.Ready || (!snap.LoggedIn && !guest) {
			return snap, "", "", nil
		}
		header := browserCookieHeaderFor(cookies, hosts)
		if header == "" {
			return snap, "", "", nil
		}
		return snap, header, snap.UA, nil
	}
	return nil, "", "", nil
}

func cdpSnapshot(wsURL string) (*browserSnapshot, []cdpCookie, error) {
	dialer := *websocket.DefaultDialer
	dialer.HandshakeTimeout = 2 * time.Second
	conn, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	const expr = `(function(){
var b=document.body;
if(!b) return '';
var title=document.title||'';
var text=b.innerText||'';
var lower=title.toLowerCase();
var challenge=lower.indexOf('shields are up')>=0 || lower.indexOf('just a moment')>=0 || lower.indexOf('attention required')>=0 || lower.indexOf('access denied')>=0 || text.toLowerCase().indexOf('bot servers are currently overloaded')>=0 || text.toLowerCase().indexOf('cf-browser-verification')>=0 || text.toLowerCase().indexOf('challenge-error-text')>=0;
var ready=document.readyState==='complete' && !challenge;
var loginForm=!!document.querySelector('form[action*="login"], input[type="password"], input[name="password"]');
var logged=b.classList.contains('logged-in') || !!document.querySelector('a[href*="logout"], form[action*="logout"], a[href*="/logout"]') || (!loginForm && location.pathname.indexOf('/login')<0 && location.pathname.indexOf('/users/login')<0);
var user='';
var u=document.querySelector('#header .user a, #header a[href^="/users/"][href*="/pseuds/"], .user a[href^="/users/"]');
if(logged && u) user=(u.textContent||'').trim();
return JSON.stringify({logged:logged,ready:ready,user:user,title:title,ua:navigator.userAgent||''});
})()`
	if err := conn.WriteJSON(map[string]any{
		"id": 1, "method": "Runtime.evaluate",
		"params": map[string]any{"expression": expr, "returnByValue": true},
	}); err != nil {
		return nil, nil, err
	}
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	var snap *browserSnapshot
	for snap == nil {
		var msg struct {
			ID     int `json:"id"`
			Result struct {
				Result struct {
					Value string `json:"value"`
				} `json:"result"`
			} `json:"result"`
		}
		_, raw, err := conn.ReadMessage()
		if err != nil {
			return nil, nil, err
		}
		if json.Unmarshal(raw, &msg) != nil || msg.ID != 1 {
			continue
		}
		if msg.Result.Result.Value == "" {
			return nil, nil, errors.New("AO3 page returned no state")
		}
		var s browserSnapshot
		if err := json.Unmarshal([]byte(msg.Result.Result.Value), &s); err != nil {
			return nil, nil, err
		}
		snap = &s
	}
	if snap.Ready && (snap.LoggedIn || snap.Title != "") {
		// getCookies is cheap enough to run with the state snapshot; the
		// caller decides whether the cookies are usable.
		if err := conn.WriteJSON(map[string]any{"id": 2, "method": "Network.getAllCookies"}); err == nil {
			_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			for {
				var msg struct {
					ID     int `json:"id"`
					Result struct {
						Cookies []cdpCookie `json:"cookies"`
					} `json:"result"`
				}
				_, raw, err := conn.ReadMessage()
				if err != nil {
					break
				}
				if json.Unmarshal(raw, &msg) != nil || msg.ID != 2 {
					continue
				}
				return snap, msg.Result.Cookies, nil
			}
		}
	}
	return snap, nil, nil
}

type cdpCookie struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Domain string `json:"domain"`
	Path   string `json:"path"`
	Secure bool   `json:"secure"`
}

func browserCookieHeader(cookies []cdpCookie) string {
	return browserCookieHeaderFor(cookies, ao3BrowserHosts)
}

func browserCookieHeaderFor(cookies []cdpCookie, hosts []string) string {
	values := make(map[string]string)
	order := make([]string, 0, len(cookies))
	for _, c := range cookies {
		if c.Name == "" {
			continue
		}
		domain := strings.TrimPrefix(strings.ToLower(c.Domain), ".")
		if !hostInList(domain, hosts) {
			continue
		}
		if _, ok := values[c.Name]; !ok {
			order = append(order, c.Name)
		}
		values[c.Name] = c.Value
	}
	parts := make([]string, 0, len(order))
	for _, name := range order {
		value := strings.ReplaceAll(strings.ReplaceAll(values[name], "\r", ""), "\n", "")
		parts = append(parts, name+"="+value)
	}
	return strings.Join(parts, "; ")
}

func hostInList(host string, hosts []string) bool {
	host = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(host)), ".")
	for _, allowed := range hosts {
		allowed = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(allowed)), ".")
		if allowed != "" && (host == allowed || strings.HasSuffix(host, "."+allowed)) {
			return true
		}
	}
	return false
}

func firstAuthURL(value, fallback string) string {
	if strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}

func freeLoopbackPort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	port := l.Addr().(*net.TCPAddr).Port
	_ = l.Close()
	return port, nil
}

func findBrowser() (string, error) {
	var candidates []string
	if runtime.GOOS == "windows" {
		for _, base := range []string{
			os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LocalAppData"),
		} {
			if base == "" {
				continue
			}
			candidates = append(candidates,
				filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
				filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
			)
		}
	}
	if runtime.GOOS == "darwin" {
		candidates = append(candidates,
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		)
	}
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "msedge", "microsoft-edge"} {
		if p, err := exec.LookPath(name); err == nil {
			candidates = append(candidates, p)
		}
	}
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, nil
		}
	}
	return "", errors.New("could not find Chrome or Edge")
}

func killBrowser(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	if runtime.GOOS == "windows" {
		_ = exec.Command("taskkill", "/PID", strconv.Itoa(cmd.Process.Pid), "/T", "/F").Run()
		return
	}
	_ = cmd.Process.Kill()
}
