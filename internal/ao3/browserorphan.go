package ao3

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"github.com/gorilla/websocket"

	"bookbooru/internal/shared/logx"
)

var browserLogPortRE = regexp.MustCompile(`DevTools listening on ws://127\.0\.0\.1:(\d+)/`)

// cleanupOrphanedBrowsers closes a dedicated Chrome left behind by a hard app
// restart. The app loses its in-memory window handle but Chrome keeps the
// profile and CDP port, so a new Connect would just hand off to that old
// window. browser.log records the debug port even across restarts.
func cleanupOrphanedBrowsers(dir string) {
	raw, err := os.ReadFile(filepath.Join(dir, "browser.log"))
	if err != nil {
		return
	}
	matches := browserLogPortRE.FindAllSubmatch(raw, -1)
	seen := map[int]bool{}
	for i := len(matches) - 1; i >= 0; i-- {
		port, err := strconv.Atoi(string(matches[i][1]))
		if err != nil || seen[port] {
			continue
		}
		seen[port] = true
		if err := closeBrowserPort(port); err == nil {
			logx.Infof("closed orphaned browser on port %d", port)
			return
		}
	}
}

func closeBrowserPort(port int) error {
	hc := &http.Client{Timeout: 2 * time.Second}
	resp, err := hc.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/json/version")
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	var version struct {
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&version); err != nil {
		return err
	}
	if version.WebSocketDebuggerURL == "" {
		return errors.New("browser version has no websocket URL")
	}
	conn, _, err := websocket.DefaultDialer.Dial(version.WebSocketDebuggerURL, nil)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	return conn.WriteJSON(map[string]any{"id": 1, "method": "Browser.close"})
}
