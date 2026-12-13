// Package fb2convert wraps the embedded fb2cng converter.
package fb2convert

import (
	"archive/zip"
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

//go:embed fbc.exe
var fbcExe []byte

var (
	toolMu   sync.Mutex
	toolPath string
	toolDir  string
)

func ensureTool(baseDir string) (string, error) {
	toolMu.Lock()
	defer toolMu.Unlock()
	if toolPath != "" && toolDir == baseDir {
		return toolPath, nil
	}
	dir := filepath.Join(baseDir, "fbc-2.1.2")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	exe := filepath.Join(dir, "fbc.exe")
	if info, err := os.Stat(exe); err == nil && info.Size() == int64(len(fbcExe)) {
		toolPath, toolDir = exe, baseDir
		return exe, nil
	}
	tmp := exe + ".tmp"
	if err := os.WriteFile(tmp, fbcExe, 0o755); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, exe); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	toolPath, toolDir = exe, baseDir
	return exe, nil
}

// Convert writes an EPUB3 file at dst from the FB2 file at src. toolDir is a
// writable application data directory where the embedded converter is unpacked.
func Convert(ctx context.Context, src, dst, toolDir string) error {
	exe, err := ensureTool(toolDir)
	if err != nil {
		return fmt.Errorf("unpack converter: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	_ = os.Remove(dst)
	cmd := exec.CommandContext(ctx, exe,
		"convert", "--to", "epub3", "--output-file", dst, "--overwrite", src)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		tail := output.String()
		if len(tail) > 1600 {
			tail = tail[len(tail)-1600:]
		}
		return fmt.Errorf("fbc: %w: %s", err, strings.TrimSpace(tail))
	}
	zr, err := zip.OpenReader(dst)
	if err != nil {
		return fmt.Errorf("converter produced an invalid EPUB: %w", err)
	}
	_ = zr.Close()
	return nil
}
