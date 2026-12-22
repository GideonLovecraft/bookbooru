package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"

	"bookbooru/internal/book"
)

type fanficFarePreviewView struct {
	Title          string     `json:"title"`
	Author         string     `json:"author,omitempty"`
	Summary        string     `json:"summary,omitempty"`
	Language       string     `json:"language,omitempty"`
	Status         string     `json:"status,omitempty"`
	Rating         string     `json:"rating,omitempty"`
	Warnings       string     `json:"warnings,omitempty"`
	Series         string     `json:"series,omitempty"`
	SeriesIndex    string     `json:"series_index,omitempty"`
	Words          int        `json:"words,omitempty"`
	Chapters       string     `json:"chapters,omitempty"`
	Published      string     `json:"published,omitempty"`
	Updated        string     `json:"updated,omitempty"`
	Source         string     `json:"source,omitempty"`
	StoryID        string     `json:"story_id"`
	Site           string     `json:"site"`
	SiteAbbrev     string     `json:"site_abbrev,omitempty"`
	Tags           []book.Tag `json:"tags"`
	ExistingFileID int64      `json:"existing_file_id,omitempty"`
	ExistingFormat string     `json:"existing_format,omitempty"`
}

func fanficFareReadOnlyArgs(kind string) []string {
	args := []string{"--non-interactive"}
	switch kind {
	case "list":
		args = append(args, "--list", "--json-meta")
	case "normalize":
		args = append(args, "--normalize-list")
	default:
		args = append(args, "--meta-only", "--json-meta", "--no-output")
	}
	args = append(args, "--option", "include_subject_tags="+strings.Join(fanficFareSubjectFields, ","))
	for _, field := range fanficFareListFields {
		args = append(args, "--option", "join_string_"+field+"="+fanficFareListSep)
	}
	return args
}

func (s *Server) runFanficFareProbe(ctx context.Context, kind, rawURL, cookies string, debug bool) ([]byte, error) {
	state := s.loadFanficFareRuntimeState()
	runtimeDir := s.fanficFareRuntimeDir(state)
	if !s.fanficFareRuntimeReady(state) {
		return nil, errors.New("FanFicFare runtime is not installed")
	}
	python := s.fanficFarePython()
	if python == "" {
		return nil, errors.New("Python 3 was not found")
	}
	if err := os.MkdirAll(s.fanficFareDir("jobs"), 0o700); err != nil {
		return nil, err
	}
	staging, err := os.MkdirTemp(s.fanficFareDir("jobs"), "probe-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(staging) }()
	bridgePath, err := writeFanficFareBridge(staging)
	if err != nil {
		return nil, err
	}
	var browserProxy *fanficFareBrowserProxy
	if err := s.ensureNativeFFNBrowser(); err != nil {
		return nil, fmt.Errorf("FanFicFare browser session: %w", err)
	}
	browserProxy, err = s.startFanficFareBrowserProxy(ctx)
	if err != nil {
		return nil, fmt.Errorf("start FanFicFare browser relay: %w", err)
	}
	defer browserProxy.close()
	userAgent := ""
	if cookies == "" {
		generated, ua, label, sessionErr := s.materializeFanficFareSessionCookies(staging, rawURL)
		if sessionErr != nil {
			return nil, fmt.Errorf("read saved %s browser session: %w", label, sessionErr)
		}
		if generated != "" {
			cookies, userAgent = generated, ua
		}
	}
	if cookies != "" {
		if err := s.importFanficFareCookiesToBrowser(cookies); err != nil {
			return nil, fmt.Errorf("seed FanFicFare cookies: %w", err)
		}
	}
	args := fanficFareReadOnlyArgs(kind)
	if debug {
		args = append(args, "--debug")
	}
	if cookies != "" {
		args = append(args, "--mozilla-cookies", cookies)
	}
	if userAgent != "" {
		args = append(args, "--option", "user_agent="+userAgent)
	}
	args = append([]string{"-s", bridgePath}, args...)
	args = append(args, rawURL)
	cmd := exec.CommandContext(ctx, python, args...)
	cmd.Dir = staging
	env, err := fanficFareIsolatedEnv(staging, runtimeDir)
	if err != nil {
		return nil, err
	}
	if browserProxy != nil {
		env = setFanficFareEnv(env, "BOOKBOORU_FFF_BROWSER_PROXY", browserProxy.url)
	}
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		tail := strings.TrimSpace(stderr.String())
		if tail == "" {
			tail = strings.TrimSpace(stdout.String())
		}
		if len(tail) > 1600 {
			tail = tail[len(tail)-1600:]
		}
		if hint := fanficFareFailureHint(tail, rawURL); hint != "" {
			return nil, errors.New(hint)
		}
		return nil, fmt.Errorf("FanFicFare failed: %s", tail)
	}
	return stdout.Bytes(), nil
}

func fanficFareInputURL(r *http.Request) (string, error) {
	raw := strings.TrimSpace(r.FormValue("url"))
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", errors.New("paste a complete http(s) URL")
	}
	return raw, nil
}

func (s *Server) downloadsFanFicFarePreview(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	rawURL, err := fanficFareInputURL(r)
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	cookies, err := normalizeFanficFareCookieFile(r.FormValue("cookies"))
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	raw, err := s.runFanficFareProbe(ctx, "preview", rawURL, cookies, fanficFareChecked(r, "debug"))
	if err != nil {
		writeDownloadJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var meta map[string]any
	if err := dec.Decode(&meta); err != nil {
		detail := strings.TrimSpace(string(raw))
		if len(detail) > 1200 {
			detail = detail[len(detail)-1200:]
		}
		writeDownloadJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": "FanFicFare preview did not return valid metadata JSON: " + detail})
		return
	}
	st := s.loadFanficFareRuntimeState()
	converted, err := mapFanficFareMetadata(meta, "preview", st.Version, "")
	if err != nil {
		writeDownloadJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	view := fanficFarePreviewView{
		Title: converted.Title, Author: converted.Author, Summary: converted.Summary,
		Language: converted.Language, Status: converted.Status, Rating: converted.Rating,
		Warnings: converted.Warnings, Series: converted.Series, SeriesIndex: converted.SeriesIndex,
		Words: converted.Words, Chapters: converted.Chapters, Published: converted.Published,
		Updated: converted.Updated, Source: converted.Source,
		StoryID:    extraStringValue(converted.Extra, "fanficfare_id"),
		Site:       extraStringValue(converted.Extra, "fanficfare_site"),
		SiteAbbrev: extraStringValue(converted.Extra, "fanficfare_siteabbrev"),
		Tags:       converted.Tags,
	}
	if found := s.findFanficFareExisting(s.active(), 0, rawURL, "", "", "", ""); found != nil {
		view.ExistingFileID, view.ExistingFormat = found.FileID, found.Format
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "preview": view})
}

func parseFanficFareListURLs(raw []byte) ([]string, string, string, error) {
	var payload struct {
		URLList []string `json:"urllist"`
		Name    string   `json:"name"`
		Desc    string   `json:"desc"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		detail := strings.TrimSpace(string(raw))
		if len(detail) > 1200 {
			detail = detail[len(detail)-1200:]
		}
		return nil, "", "", fmt.Errorf("FanFicFare list did not return valid JSON: %w: %s", err, detail)
	}
	seen := map[string]bool{}
	var urls []string
	for _, item := range payload.URLList {
		item = strings.TrimSpace(item)
		if item != "" && !seen[item] {
			seen[item] = true
			urls = append(urls, item)
		}
	}
	return urls, strings.TrimSpace(payload.Name), strings.TrimSpace(payload.Desc), nil
}

func (s *Server) downloadsFanFicFareList(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	rawURL, err := fanficFareInputURL(r)
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	cookies, err := normalizeFanficFareCookieFile(r.FormValue("cookies"))
	if err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	normalize := fanficFareChecked(r, "normalize")
	kind := "list"
	if normalize {
		kind = "normalize"
	}
	// probes can take a while on big list pages; do not tie them to a browser retry.
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	raw, err := s.runFanficFareProbe(ctx, kind, rawURL, cookies, fanficFareChecked(r, "debug"))
	if err != nil {
		writeDownloadJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	var urls []string
	var name, desc string
	if normalize {
		seen := map[string]bool{}
		for _, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if (strings.HasPrefix(line, "http://") || strings.HasPrefix(line, "https://")) && !seen[line] {
				seen[line] = true
				urls = append(urls, line)
			}
		}
	} else {
		urls, name, desc, err = parseFanficFareListURLs(raw)
		if err != nil {
			writeDownloadJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error()})
			return
		}
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "urls": urls, "name": name, "desc": desc})
}
