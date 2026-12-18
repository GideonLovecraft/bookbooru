package ao3

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/gorilla/websocket"
)

// minimizeBrowserWindow keeps the verified FFN browser process alive without
// leaving its window on screen. The same Chrome network context continues to
// serve the loader, so Cloudflare does not have to be passed again for every
// request.
func minimizeBrowserWindow(port int) error {
	targets, err := browserTargets(port)
	if err != nil {
		return err
	}
	target := pageTarget(targets)
	if target == nil {
		return errors.New("browser has no page to minimize")
	}
	conn, _, err := websocket.DefaultDialer.Dial(target.WebSocketDebugger, nil)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	_ = conn.SetWriteDeadline(time.Now().Add(15 * time.Second))
	if err := conn.WriteJSON(map[string]any{
		"id": 1, "method": "Browser.getWindowForTarget",
		"params": map[string]any{"targetId": target.ID},
	}); err != nil {
		return err
	}
	windowID := 0
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		var msg struct {
			ID     int `json:"id"`
			Result struct {
				WindowID int `json:"windowId"`
			} `json:"result"`
			Error json.RawMessage `json:"error"`
		}
		if json.Unmarshal(raw, &msg) != nil || msg.ID != 1 {
			continue
		}
		if len(msg.Error) > 0 && string(msg.Error) != "null" {
			return fmt.Errorf("browser get window: %s", msg.Error)
		}
		windowID = msg.Result.WindowID
		break
	}
	if windowID == 0 {
		return errors.New("browser get window returned no id")
	}
	if err := conn.WriteJSON(map[string]any{
		"id": 2, "method": "Browser.setWindowBounds",
		"params": map[string]any{"windowId": windowID, "bounds": map[string]any{"windowState": "minimized"}},
	}); err != nil {
		return err
	}
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		var msg struct {
			ID    int             `json:"id"`
			Error json.RawMessage `json:"error"`
		}
		if json.Unmarshal(raw, &msg) != nil || msg.ID != 2 {
			continue
		}
		if len(msg.Error) > 0 && string(msg.Error) != "null" {
			return fmt.Errorf("browser minimize: %s", msg.Error)
		}
		return nil
	}
}
