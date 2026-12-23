package ranobelib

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

const loginPageURL = SiteURL + "/ru/front/auth"

type windowLogin struct {
	mu      sync.Mutex
	running bool
	user    string
	err     string
	stop    chan struct{}
	cmd     *exec.Cmd
	logFile *os.File
}

func (w *windowLogin) logf(format string, args ...any) {
	line := fmt.Sprintf(format, args...)
	logx.Infof("RanobeLIB login: %s", line)
	if w.logFile != nil {
		_, _ = fmt.Fprintf(w.logFile, "%s %s\n", time.Now().UTC().Format(time.RFC3339), line)
	}
}

// BrowserWindowStatus reports the current/last small-window login attempt.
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

// StartWindowLogin opens a small Chrome/Edge window with its own persistent
// profile. The user signs in on RanobeLIB there; the site stores its token in
// localStorage, which is captured over the local DevTools port and the window
// is closed. This is the normal popup-login experience without an embedded
// webview; it works even though RanobeLIB rejects localhost OAuth callbacks.
func (a *Auth) StartWindowLogin() error {
	a.windowMu.Lock()
	if a.window != nil {
		a.window.mu.Lock()
		if a.window.running {
			a.window.mu.Unlock()
			a.windowMu.Unlock()
			return errors.New("login window is already open")
		}
		a.window.mu.Unlock()
	}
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
	profile := filepath.Join(filepath.Dir(a.StorePath), "browser-profile")
	if err := os.MkdirAll(profile, 0o700); err != nil {
		a.windowMu.Unlock()
		return err
	}
	args := []string{
		"--user-data-dir=" + profile,
		"--remote-debugging-port=" + strconv.Itoa(port),
		"--remote-allow-origins=*",
		// See AO3's helper window: Chrome cannot start its sandbox broker
		// when launched from the app process here.
		"--no-sandbox",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-breakpad",
		"--disable-crash-reporter",
		"--window-size=520,760",
		"--app=" + loginPageURL,
	}
	cmd := exec.Command(exe, args...)
	var browserLog *os.File
	logPath := filepath.Join(filepath.Dir(a.StorePath), "browser.log")
	if f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
		browserLog = f
		cmd.Stdout = f
		cmd.Stderr = f
	}
	if err := cmd.Start(); err != nil {
		if browserLog != nil {
			_ = browserLog.Close()
		}
		a.windowMu.Unlock()
		logx.Warnf("RanobeLIB login window: start %q: %v", exe, err)
		return fmt.Errorf("start login window: %w", err)
	}
	w := &windowLogin{running: true, stop: make(chan struct{}), cmd: cmd, logFile: browserLog}
	w.logf("opened %s pid=%d port=%d url=%s profile=%s", exe, cmd.Process.Pid, port, loginPageURL, profile)
	a.window = w
	a.windowMu.Unlock()
	go a.runWindowLogin(w, cmd, port)
	return nil
}

// CancelWindowLogin closes a pending small login window.
func (a *Auth) CancelWindowLogin() {
	a.windowMu.Lock()
	w := a.window
	a.windowMu.Unlock()
	if w == nil {
		return
	}
	w.mu.Lock()
	running := w.running
	if running {
		select {
		case <-w.stop:
		default:
			close(w.stop)
		}
	}
	w.mu.Unlock()
}

func (a *Auth) runWindowLogin(w *windowLogin, cmd *exec.Cmd, port int) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()
	defer func() {
		if w.logFile != nil {
			_ = w.logFile.Close()
		}
	}()
	finish := func(errMsg, user string) {
		w.logf("finished: user=%q error=%q", user, errMsg)
		w.mu.Lock()
		w.running = false
		w.err = errMsg
		w.user = user
		w.mu.Unlock()
		killBrowser(cmd)
	}
	ticker := time.NewTicker(700 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			finish("login timed out", "")
			return
		case <-w.stop:
			finish("login cancelled", "")
			return
		case err := <-done:
			if err != nil {
				w.logf("browser process exited: %v", err)
			} else {
				w.logf("browser process exited cleanly")
			}
			// If the browser closed by itself, check once for a token first.
			if token, terr := readBrowserToken(port); terr == nil && token != nil {
				user, derr := a.DirectTokenData(context.Background(), token.AccessToken, token.RefreshToken)
				if derr != nil {
					finish("token was refused: "+derr.Error(), "")
				} else {
					finish("", user)
				}
				return
			}
			msg := "login window closed"
			if err != nil {
				msg += ": " + err.Error()
			}
			finish(msg, "")
			return
		case <-ticker.C:
			token, err := readBrowserToken(port)
			if err != nil || token == nil || token.AccessToken == "" {
				continue
			}
			user, err := a.DirectTokenData(context.Background(), token.AccessToken, token.RefreshToken)
			if err != nil {
				w.logf("token refusal: %v", err)
				finish("token was refused: "+err.Error(), "")
				return
			}
			w.logf("token captured for %s", user)
			finish("", user)
			return
		}
	}
}

func readBrowserToken(port int) (*TokenData, error) {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/json/list")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	var targets []struct {
		Type              string `json:"type"`
		URL               string `json:"url"`
		WebSocketDebugger string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&targets); err != nil {
		return nil, err
	}
	for _, target := range targets {
		if target.Type != "page" || target.WebSocketDebugger == "" {
			continue
		}
		u, err := url.Parse(target.URL)
		if err != nil || (u.Hostname() != "ranobelib.me" && u.Hostname() != "www.ranobelib.me") {
			continue
		}
		token, err := evaluateAuthToken(target.WebSocketDebugger)
		if err != nil {
			continue
		}
		if token != nil {
			return token, nil
		}
	}
	return nil, nil
}

func evaluateAuthToken(wsURL string) (*TokenData, error) {
	dialer := *websocket.DefaultDialer
	dialer.HandshakeTimeout = 2 * time.Second
	conn, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	req := map[string]any{
		"id":     1,
		"method": "Runtime.evaluate",
		"params": map[string]any{
			"expression":    `JSON.stringify((JSON.parse(localStorage.getItem("auth")||"null")||{}).token||null)`,
			"returnByValue": true,
		},
	}
	if err := conn.WriteJSON(req); err != nil {
		return nil, err
	}
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			return nil, err
		}
		var msg struct {
			ID     int `json:"id"`
			Result struct {
				Result struct {
					Value string `json:"value"`
				} `json:"result"`
				ExceptionDetails any `json:"exceptionDetails"`
			} `json:"result"`
		}
		if json.Unmarshal(raw, &msg) != nil || msg.ID != 1 {
			continue
		}
		if strings.TrimSpace(msg.Result.Result.Value) == "" || msg.Result.Result.Value == "null" {
			return nil, nil
		}
		var token TokenData
		if err := json.Unmarshal([]byte(msg.Result.Result.Value), &token); err != nil {
			return nil, err
		}
		if token.AccessToken == "" {
			return nil, nil
		}
		return &token, nil
	}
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
	return "", errors.New("could not find Chrome or Edge; use the bookmarklet or paste a token")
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
