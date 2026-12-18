package ao3

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

func browserTargets(port int) ([]browserTarget, error) {
	hc := &http.Client{Timeout: 3 * time.Second}
	resp, err := hc.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/json/list")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	var targets []browserTarget
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&targets); err != nil {
		return nil, err
	}
	return targets, nil
}

func pageTarget(targets []browserTarget) *browserTarget {
	for i := range targets {
		if targets[i].Type == "page" && targets[i].WebSocketDebugger != "" {
			return &targets[i]
		}
	}
	return nil
}

func cdpNavigate(wsURL, rawURL string) error {
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if err := conn.WriteJSON(map[string]any{
		"id": 1, "method": "Page.navigate", "params": map[string]any{"url": rawURL},
	}); err != nil {
		return err
	}
	_ = conn.SetReadDeadline(time.Now().Add(20 * time.Second))
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		var msg struct {
			ID    int             `json:"id"`
			Error json.RawMessage `json:"error"`
		}
		if json.Unmarshal(raw, &msg) == nil && msg.ID == 1 {
			if len(msg.Error) > 0 && string(msg.Error) != "null" {
				return fmt.Errorf("browser navigation failed: %s", msg.Error)
			}
			return nil
		}
	}
}

func cdpOuterHTML(wsURL string) (string, error) {
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if err := conn.WriteJSON(map[string]any{
		"id": 1, "method": "Runtime.evaluate",
		"params": map[string]any{"expression": "document.documentElement.outerHTML", "returnByValue": true},
	}); err != nil {
		return "", err
	}
	_ = conn.SetReadDeadline(time.Now().Add(20 * time.Second))
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			return "", err
		}
		var msg struct {
			ID     int `json:"id"`
			Result struct {
				Result struct {
					Value string `json:"value"`
				} `json:"result"`
			} `json:"result"`
		}
		if json.Unmarshal(raw, &msg) == nil && msg.ID == 1 {
			return msg.Result.Result.Value, nil
		}
	}
}

// BrowserHTML navigates the authenticated Chrome window to rawURL and returns
// its post-JavaScript document. This is the Cloudflare-safe page path for
// FFN; cookies alone are not enough for Go's TLS/HTTP fingerprint.
func (a *Auth) BrowserHTML(ctx context.Context, rawURL string) ([]byte, error) {
	a.windowMu.Lock()
	w := a.window
	a.windowMu.Unlock()
	if w == nil || w.port == 0 {
		return nil, errors.New(a.name() + " browser window is not open; connect the browser session again")
	}
	// Pick a page target. The FFN app window normally has exactly one.
	targets, err := browserTargets(w.port)
	if err != nil {
		return nil, fmt.Errorf("%s browser window is closed or not responding; click Connect %s browser and keep the window open", a.name(), a.name())
	}
	target := pageTarget(targets)
	if target == nil {
		return nil, errors.New(a.name() + " browser window has no page")
	}
	if err := cdpNavigate(target.WebSocketDebugger, rawURL); err != nil {
		return nil, fmt.Errorf("navigate %s browser: %w", a.name(), err)
	}
	deadline := time.Now().Add(90 * time.Second)
	want, _ := url.Parse(rawURL)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		targets, err := browserTargets(w.port)
		if err == nil {
			if target = pageTarget(targets); target != nil {
				have, parseErr := url.Parse(target.URL)
				rightPage := parseErr == nil && want != nil && have.Hostname() == want.Hostname() && have.Path == want.Path
				if rightPage {
					if snap, _, err := cdpSnapshot(target.WebSocketDebugger); err == nil && snap != nil && snap.Ready {
						html, err := cdpOuterHTML(target.WebSocketDebugger)
						if err != nil {
							return nil, err
						}
						if strings.TrimSpace(html) == "" {
							return nil, errors.New(a.name() + " browser returned an empty page")
						}
						return []byte(html), nil
					}
				}
			}
		}
		if time.Now().After(deadline) {
			return nil, errors.New(a.name() + " browser page timed out")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(400 * time.Millisecond):
		}
	}
}
