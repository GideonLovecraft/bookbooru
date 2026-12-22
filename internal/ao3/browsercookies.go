package ao3

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// SetBrowserCookies seeds a cookie header into the current live browser page
// through CDP. It is used only as transport for the optional FanFicFare
// provider; native loader code paths do not call it.
func (a *Auth) SetBrowserCookies(domain, cookieHeader string) error {
	a.windowMu.Lock()
	w := a.window
	a.windowMu.Unlock()
	if w == nil || w.port == 0 {
		return fmt.Errorf("%s browser window is not open", a.name())
	}
	targets, err := browserTargets(w.port)
	if err != nil {
		return err
	}
	target := pageTarget(targets)
	if target == nil {
		return fmt.Errorf("%s browser window has no page", a.name())
	}
	conn, _, err := websocket.DefaultDialer.Dial(target.WebSocketDebugger, nil)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	domain = strings.TrimSpace(domain)
	if domain == "" {
		return fmt.Errorf("cookie domain is empty")
	}
	if !strings.HasPrefix(domain, ".") {
		domain = "." + domain
	}
	id := 0
	for _, item := range strings.Split(cookieHeader, ";") {
		name, value, ok := strings.Cut(strings.TrimSpace(item), "=")
		if !ok || strings.TrimSpace(name) == "" {
			continue
		}
		id++
		_ = conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
		if err := conn.WriteJSON(map[string]any{
			"id": id, "method": "Network.setCookie",
			"params": map[string]any{
				"name": strings.TrimSpace(name), "value": strings.TrimSpace(value),
				"domain": domain, "path": "/", "secure": true,
			},
		}); err != nil {
			return err
		}
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				return err
			}
			var msg struct {
				ID    int             `json:"id"`
				Error json.RawMessage `json:"error"`
			}
			if json.Unmarshal(raw, &msg) == nil && msg.ID == id {
				if len(msg.Error) > 0 && string(msg.Error) != "null" {
					return fmt.Errorf("set cookie %q: %s", name, msg.Error)
				}
				break
			}
		}
	}
	return nil
}
