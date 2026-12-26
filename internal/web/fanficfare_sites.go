package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"sort"
	"strings"
)

type fanficFareSite struct {
	Name     string   `json:"name"`
	Examples []string `json:"examples,omitempty"`
}

const fanficFareSitesScript = "import json\nfrom fanficfare import adapters\nprint(json.dumps([{'name': n, 'examples': e} for n, e in adapters.getSiteExamples()]))\n"

func (s *Server) fanficFareSupportedSites(ctx context.Context) ([]fanficFareSite, error) {
	state := s.loadFanficFareRuntimeState()
	if !s.fanficFareRuntimeReady(state) {
		return nil, nil
	}
	s.fanficFareSitesMu.Lock()
	defer s.fanficFareSitesMu.Unlock()
	if s.fanficFareSitesVersion == state.Version && len(s.fanficFareSites) > 0 {
		return append([]fanficFareSite(nil), s.fanficFareSites...), nil
	}
	python := s.fanficFarePython()
	if python == "" {
		return nil, fmt.Errorf("python 3 was not found")
	}
	if err := os.MkdirAll(s.fanficFareDir("jobs"), 0o700); err != nil {
		return nil, err
	}
	staging, err := os.MkdirTemp(s.fanficFareDir("jobs"), "sites-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(staging) }()
	env, err := fanficFareIsolatedEnv(staging, s.fanficFareRuntimeDir(state))
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, python, "-s", "-c", fanficFareSitesScript)
	cmd.Dir = staging
	cmd.Env = env
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("read FanFicFare supported sites: %w", err)
	}
	var sites []fanficFareSite
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(raw))), &sites); err != nil {
		return nil, fmt.Errorf("decode FanFicFare supported sites: %w", err)
	}
	sort.Slice(sites, func(i, j int) bool { return sites[i].Name < sites[j].Name })
	s.fanficFareSitesVersion = state.Version
	s.fanficFareSites = sites
	return append([]fanficFareSite(nil), sites...), nil
}

func fanficFareSiteMatches(rawURL string, sites []fanficFareSite) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	if host == "" {
		return false
	}
	for _, site := range sites {
		name := strings.ToLower(strings.TrimSpace(site.Name))
		if i := strings.IndexByte(name, '/'); i >= 0 {
			name = name[:i]
		}
		name = strings.TrimPrefix(name, "www.")
		if name != "" && (host == name || strings.HasSuffix(host, "."+name)) {
			return true
		}
	}
	return false
}

func fanficFareSiteNames(sites []fanficFareSite) []string {
	out := make([]string, 0, len(sites))
	for _, site := range sites {
		out = append(out, site.Name)
	}
	return out
}
