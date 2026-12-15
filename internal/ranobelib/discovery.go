package ranobelib

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	scriptSrcRe = regexp.MustCompile(`(?i)<script[^>]+src=["']([^"']+)["']`)
	baseURLRe   = regexp.MustCompile(`(?i)(?:["']baseUrl["']\s*,\s*|(?:\bbaseUrl|["']baseUrl["'])\s*[:=]\s*)["'](https://[^"'<>\s]+)["']`)
	apiPathRe   = regexp.MustCompile(`^/api(?:/[A-Za-z0-9_-]+)*$`)
)

// ResolveAPIBase returns a cached, discovered API base, falling back to the
// known public default. Discovery reads only the site's own HTTPS scripts.
func ResolveAPIBase(ctx context.Context, dataPath string) string {
	cachePath := filepath.Join(dataPath, "ranobelib", "api.json")
	type cache struct {
		BaseURL   string `json:"base_url"`
		CheckedAt int64  `json:"checked_at"`
	}
	if raw, err := os.ReadFile(cachePath); err == nil {
		var c cache
		if json.Unmarshal(raw, &c) == nil && c.BaseURL != "" &&
			time.Since(time.Unix(c.CheckedAt, 0)) < 72*time.Hour && validAPIBase(c.BaseURL) {
			return c.BaseURL
		}
	}
	if base, err := discoverAPIBase(ctx); err == nil {
		_ = os.MkdirAll(filepath.Dir(cachePath), 0o700)
		raw, _ := json.Marshal(cache{BaseURL: base, CheckedAt: time.Now().Unix()})
		_ = os.WriteFile(cachePath, raw, 0o600)
		return base
	}
	return DefaultAPI
}

func validAPIBase(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return false
	}
	if u.Hostname() == "localhost" || strings.HasSuffix(u.Hostname(), ".local") {
		return false
	}
	return apiPathRe.MatchString(strings.TrimRight(u.Path, "/"))
}

func discoverAPIBase(ctx context.Context) (string, error) {
	client := &http.Client{Timeout: 12 * time.Second}
	get := func(raw string, limit int64) ([]byte, string, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
		if err != nil {
			return nil, "", err
		}
		req.Header.Set("User-Agent", browserUA)
		resp, err := client.Do(req)
		if err != nil {
			return nil, "", err
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			return nil, "", &APIError{Status: resp.StatusCode}
		}
		b, err := io.ReadAll(io.LimitReader(resp.Body, limit))
		return b, resp.Request.URL.String(), err
	}
	html, pageURL, err := get(SiteURL, 512<<10)
	if err != nil {
		return "", err
	}
	base, _ := url.Parse(pageURL)
	var scripts []string
	seen := map[string]bool{}
	for _, m := range scriptSrcRe.FindAllStringSubmatch(string(html), -1) {
		u, err := base.Parse(m[1])
		if err != nil || u.Hostname() != base.Hostname() || !strings.HasSuffix(strings.ToLower(u.Path), ".js") {
			continue
		}
		s := u.String()
		if !seen[s] {
			seen[s] = true
			scripts = append(scripts, s)
		}
		if len(scripts) >= 8 {
			break
		}
	}
	for _, script := range scripts {
		body, _, err := get(script, 4<<20)
		if err != nil {
			continue
		}
		for _, m := range baseURLRe.FindAllStringSubmatch(string(body), -1) {
			candidate := strings.ReplaceAll(m[1], `\/`, "/")
			if validAPIBase(candidate) {
				return strings.TrimRight(candidate, "/"), nil
			}
		}
	}
	return "", &APIError{Message: "no API base found in site scripts"}
}
