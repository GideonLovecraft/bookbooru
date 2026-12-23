package web

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	fanficFarePyPIURL     = "https://pypi.org/pypi/FanFicFare/json"
	fanficFareAutoCheck   = 24 * time.Hour
	fanficFareInstallWait = 15 * time.Minute
	fanficFareLogLimit    = 128 << 10
)

type fanficFareRuntimeState struct {
	Version     string    `json:"version,omitempty"`
	Python      string    `json:"python,omitempty"`
	InstalledAt time.Time `json:"installed_at,omitempty"`
	CheckedAt   time.Time `json:"checked_at,omitempty"`
}

type fanficFareRuntimeInfo struct {
	Ready       bool   `json:"ready"`
	Version     string `json:"version,omitempty"`
	Python      string `json:"python,omitempty"`
	Installing  bool   `json:"installing"`
	Error       string `json:"error,omitempty"`
	Log         string `json:"log,omitempty"`
	AutoUpdate  bool   `json:"auto_update"`
	NeedsCheck  bool   `json:"needs_check"`
	InstalledAt string `json:"installed_at,omitempty"`
	CheckedAt   string `json:"checked_at,omitempty"`
}

type fanficFareLastRun struct {
	Status    string    `json:"status"`
	Title     string    `json:"title,omitempty"`
	Log       string    `json:"log,omitempty"`
	Error     string    `json:"error,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

type fanficFareManager struct {
	mu           sync.Mutex
	installing   bool
	installError string
	last         *fanficFareLastRun
	currentLog   string
}

func (s *Server) fanficFareRunStarted(logRel, title string) {
	if s.fanficfare == nil {
		return
	}
	s.fanficfare.mu.Lock()
	s.fanficfare.currentLog = logRel
	s.fanficfare.last = nil
	s.fanficfare.mu.Unlock()
}

func (s *Server) fanficFareRunFinished(logRel, title, status string, err error) {
	if s.fanficfare == nil {
		return
	}
	last := &fanficFareLastRun{Status: status, Title: title, Log: logRel, UpdatedAt: time.Now().UTC()}
	if err != nil {
		last.Error = err.Error()
	}
	s.fanficfare.mu.Lock()
	s.fanficfare.currentLog = ""
	s.fanficfare.last = last
	s.fanficfare.mu.Unlock()
}

func (s *Server) fanficFareDir(parts ...string) string {
	base := filepath.Join(s.dataPath(), "fanficfare")
	if len(parts) == 0 {
		return base
	}
	return filepath.Join(append([]string{base}, parts...)...)
}

func (s *Server) fanficFareRuntimeRoot() string    { return s.fanficFareDir("runtime") }
func (s *Server) fanficFareRuntimeLogPath() string { return s.fanficFareDir("runtime-install.log") }

func (s *Server) loadFanficFareRuntimeState() fanficFareRuntimeState {
	var st fanficFareRuntimeState
	raw, err := os.ReadFile(s.fanficFareDir("runtime.json"))
	if err == nil {
		_ = json.Unmarshal(raw, &st)
	}
	return st
}

func (s *Server) saveFanficFareRuntimeState(st fanficFareRuntimeState) error {
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	dir := s.fanficFareDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "runtime-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer func() { _ = os.Remove(name) }()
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
	return os.Rename(name, s.fanficFareDir("runtime.json"))
}

func (s *Server) fanficFareRuntimeDir(st fanficFareRuntimeState) string {
	if st.Version == "" {
		return ""
	}
	return filepath.Join(s.fanficFareRuntimeRoot(), st.Version)
}

func (s *Server) fanficFareRuntimeReady(st fanficFareRuntimeState) bool {
	dir := s.fanficFareRuntimeDir(st)
	if dir == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(dir, "fanficfare", "cli.py"))
	return err == nil
}

func (s *Server) fanficFarePython() string {
	cfg := s.cfgSnapshot().FanFicFare
	for _, candidate := range []string{cfg.Python, os.Getenv("BOOKBOORU_FANFICFARE_PYTHON")} {
		if strings.TrimSpace(candidate) != "" {
			return strings.TrimSpace(candidate)
		}
	}
	for _, name := range []string{"python", "python3", "py"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

func (s *Server) fanficFareRuntimeInfo() fanficFareRuntimeInfo {
	st := s.loadFanficFareRuntimeState()
	cfg := s.cfgSnapshot().FanFicFare
	info := fanficFareRuntimeInfo{
		Ready: s.fanficFareRuntimeReady(st), Version: st.Version, Python: st.Python,
		AutoUpdate: cfg.AutoUpdate, Log: readTail(s.fanficFareRuntimeLogPath(), fanficFareLogLimit),
	}
	if !st.InstalledAt.IsZero() {
		info.InstalledAt = st.InstalledAt.Format(time.RFC3339)
	}
	if !st.CheckedAt.IsZero() {
		info.CheckedAt = st.CheckedAt.Format(time.RFC3339)
	}
	if s.fanficfare != nil {
		s.fanficfare.mu.Lock()
		info.Installing, info.Error = s.fanficfare.installing, s.fanficfare.installError
		s.fanficfare.mu.Unlock()
	}
	info.NeedsCheck = cfg.AutoUpdate && (!info.Ready || st.CheckedAt.IsZero() || time.Since(st.CheckedAt) >= fanficFareAutoCheck)
	return info
}

func readTail(path string, limit int) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	if info, err := f.Stat(); err == nil && info.Size() > int64(limit) {
		_, _ = f.Seek(-int64(limit), io.SeekEnd)
	}
	raw, _ := io.ReadAll(io.LimitReader(f, int64(limit)))
	return strings.TrimSpace(string(raw))
}

type fanficFareRelease struct {
	Version string
	Wheel   string
	SHA256  string
}

func latestFanFicFareRelease(ctx context.Context) (fanficFareRelease, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fanficFarePyPIURL, nil)
	if err != nil {
		return fanficFareRelease{}, err
	}
	req.Header.Set("User-Agent", "Bookbooru/FanFicFare-installer")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fanficFareRelease{}, fmt.Errorf("check FanFicFare release: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fanficFareRelease{}, fmt.Errorf("check FanFicFare release: PyPI HTTP %d", resp.StatusCode)
	}
	var payload struct {
		Info struct {
			Version string `json:"version"`
		} `json:"info"`
		URLs []struct {
			Filename string `json:"filename"`
			Package  string `json:"packagetype"`
			URL      string `json:"url"`
			Digests  struct {
				SHA256 string `json:"sha256"`
			} `json:"digests"`
		} `json:"urls"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&payload); err != nil {
		return fanficFareRelease{}, fmt.Errorf("read FanFicFare release: %w", err)
	}
	if !regexp.MustCompile(`^[0-9]+(\.[0-9]+)+$`).MatchString(payload.Info.Version) {
		return fanficFareRelease{}, errors.New("FanFicFare release has an invalid version")
	}
	release := fanficFareRelease{Version: payload.Info.Version}
	for _, file := range payload.URLs {
		if file.Package == "bdist_wheel" && strings.HasSuffix(file.Filename, ".whl") {
			release.Wheel, release.SHA256 = file.URL, file.Digests.SHA256
			break
		}
	}
	return release, nil
}

func latestFanFicFareVersion(ctx context.Context) (string, error) {
	release, err := latestFanFicFareRelease(ctx)
	return release.Version, err
}

func downloadFanFicFareWheel(ctx context.Context, release fanficFareRelease, dir string) error {
	if release.Wheel == "" || release.SHA256 == "" {
		return errors.New("FanFicFare release has no wheel checksum")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, release.Wheel, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Bookbooru/FanFicFare-installer")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download FanFicFare wheel: HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 20<<20))
	if err != nil {
		return err
	}
	sum := sha256.Sum256(raw)
	if !strings.EqualFold(fmt.Sprintf("%x", sum[:]), release.SHA256) {
		return errors.New("FanFicFare wheel checksum mismatch")
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return err
	}
	for _, entry := range zr.File {
		name := strings.ReplaceAll(entry.Name, "\\", "/")
		clean := strings.TrimPrefix(name, "./")
		if clean == "" || clean == "." {
			continue
		}
		if strings.HasPrefix(clean, "/") || clean == ".." || strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") {
			return fmt.Errorf("unsafe FanFicFare wheel entry %q", entry.Name)
		}
		target := filepath.Join(dir, filepath.FromSlash(clean))
		if entry.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := entry.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, io.LimitReader(rc, 32<<20))
		closeErr := out.Close()
		_ = rc.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func fanficFareVersion(ctx context.Context, python, runtimeDir string) (string, error) {
	cmd := exec.CommandContext(ctx, python, "-s", "-m", "fanficfare.cli", "--version")
	env := setFanficFareEnv(os.Environ(), "PYTHONPATH", runtimeDir)
	env = setFanficFareEnv(env, "PYTHONIOENCODING", "utf-8")
	env = setFanficFareEnv(env, "PYTHONUTF8", "1")
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("start FanFicFare: %v: %s", err, strings.TrimSpace(string(out)))
	}
	m := regexp.MustCompile(`Version:\s*([^\s]+)`).FindSubmatch(out)
	if len(m) != 2 {
		return "", fmt.Errorf("FanFicFare did not report its version: %s", strings.TrimSpace(string(out)))
	}
	return string(m[1]), nil
}

func (s *Server) startFanFicFareInstall() bool {
	if s.fanficfare == nil {
		return false
	}
	s.fanficfare.mu.Lock()
	if s.fanficfare.installing {
		s.fanficfare.mu.Unlock()
		return false
	}
	s.fanficfare.installing = true
	s.fanficfare.installError = ""
	s.fanficfare.mu.Unlock()
	go s.installFanFicFare()
	return true
}

// ponytail: one pip target per version; no lockfile/provider daemon. If runtime
// isolation needs stronger guarantees, install wheels by checksum instead.
func (s *Server) installFanFicFare() {
	ctx, cancel := context.WithTimeout(context.Background(), fanficFareInstallWait)
	defer cancel()
	m := s.fanficfare
	fail := func(err error) {
		m.mu.Lock()
		m.installing, m.installError = false, err.Error()
		m.mu.Unlock()
	}
	if err := os.MkdirAll(s.fanficFareDir(), 0o700); err != nil {
		fail(err)
		return
	}
	log, err := os.Create(s.fanficFareRuntimeLogPath())
	if err != nil {
		fail(err)
		return
	}
	defer func() { _ = log.Close() }()
	logf := func(format string, args ...any) { _, _ = fmt.Fprintf(log, format+"\n", args...) }
	python := s.fanficFarePython()
	if python == "" {
		logf("Python was not found. Install Python 3 with pip or set fanficfare.python in bookbooru.toml.")
		fail(errors.New("python 3 was not found"))
		return
	}
	logf("Python: %s", python)
	logf("Checking official FanFicFare release…")
	release, err := latestFanFicFareRelease(ctx)
	latest := release.Version
	if err != nil {
		logf("%v", err)
		fail(err)
		return
	}
	state := s.loadFanficFareRuntimeState()
	logf("Latest FanFicFare release: %s", latest)
	if state.Version == latest && s.fanficFareRuntimeReady(state) {
		state.CheckedAt = time.Now().UTC()
		state.Python = python
		if err := s.saveFanficFareRuntimeState(state); err != nil {
			fail(err)
			return
		}
		logf("FanFicFare %s is already up to date.", latest)
		m.mu.Lock()
		m.installing = false
		m.mu.Unlock()
		return
	}
	if err := os.MkdirAll(s.fanficFareRuntimeRoot(), 0o700); err != nil {
		fail(err)
		return
	}
	stage := filepath.Join(s.fanficFareRuntimeRoot(), fmt.Sprintf(".install-%s-%d", latest, time.Now().UnixNano()))
	defer func() { _ = os.RemoveAll(stage) }()
	logf("Installing FanFicFare %s into %s", latest, stage)
	cmd := exec.CommandContext(ctx, python, "-m", "pip", "install", "--disable-pip-version-check", "--no-input", "--upgrade", "--target", stage, "FanFicFare=="+latest)
	cmd.Stdout, cmd.Stderr = log, log
	cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8", "PYTHONUTF8=1", "PIP_NO_INPUT=1")
	if err := cmd.Run(); err != nil {
		logf("pip install failed: %v; trying the checksum-verified wheel directly", err)
		if err := os.RemoveAll(stage); err != nil {
			fail(err)
			return
		}
		if err := os.MkdirAll(stage, 0o755); err != nil {
			fail(err)
			return
		}
		if err := downloadFanFicFareWheel(ctx, release, stage); err != nil {
			logf("Direct wheel install failed: %v", err)
			fail(fmt.Errorf("FanFicFare install failed: %w", err))
			return
		}
		logf("Extracted the verified FanFicFare wheel directly")
	}
	got, err := fanficFareVersion(ctx, python, stage)
	if err != nil {
		logf("%v", err)
		fail(err)
		return
	}
	if got != latest {
		err := fmt.Errorf("installed FanFicFare reports %s, expected %s", got, latest)
		logf("%v", err)
		fail(err)
		return
	}
	final := filepath.Join(s.fanficFareRuntimeRoot(), latest)
	if err := os.RemoveAll(final); err != nil {
		fail(err)
		return
	}
	if err := os.Rename(stage, final); err != nil {
		fail(err)
		return
	}
	now := time.Now().UTC()
	state = fanficFareRuntimeState{Version: latest, Python: python, InstalledAt: now, CheckedAt: now}
	if err := s.saveFanficFareRuntimeState(state); err != nil {
		fail(err)
		return
	}
	logf("FanFicFare %s is ready.", latest)
	m.mu.Lock()
	m.installing = false
	m.mu.Unlock()
}
