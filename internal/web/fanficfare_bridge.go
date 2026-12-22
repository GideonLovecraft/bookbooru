package web

import (
	_ "embed"
	"os"
	"path/filepath"
)

//go:embed fanficfare_bridge.py
var fanficFareBridge []byte

func writeFanficFareBridge(staging string) (string, error) {
	path := filepath.Join(staging, "fanficfare_bridge.py")
	if err := os.WriteFile(path, fanficFareBridge, 0o600); err != nil {
		return "", err
	}
	return path, nil
}
