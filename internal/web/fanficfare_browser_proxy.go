package web

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

type fanficFareBrowserProxy struct {
	server *http.Server
	url    string
	mu     sync.Mutex
}

func fanficFareURLHost(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func (p *fanficFareBrowserProxy) close() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = p.server.Shutdown(ctx)
}

// startFanficFareBrowserProxy exposes one random loopback URL that lets the
// FanFicFare bridge fetch pages through Bookbooru's verified Chrome tab. The
// token path is the capability; any HTTP(S) page may be requested.
func (s *Server) startFanficFareBrowserProxy(ctx context.Context) (*fanficFareBrowserProxy, error) {
	if s.ffnAuth == nil {
		return nil, fmt.Errorf("FFN browser session is unavailable")
	}
	tokenBytes := make([]byte, 24)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(tokenBytes)
	proxy := &fanficFareBrowserProxy{}
	mux := http.NewServeMux()
	mux.HandleFunc("/"+token+"/fetch", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		raw := strings.TrimSpace(r.URL.Query().Get("url"))
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
			http.Error(w, "only HTTP(S) URLs are allowed", http.StatusForbidden)
			return
		}
		proxy.mu.Lock()
		body, err := s.ffnAuth.BrowserHTML(ctx, raw)
		proxy.mu.Unlock()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	proxy.server = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	proxy.url = "http://" + ln.Addr().String() + "/" + token + "/fetch"
	go func() { _ = proxy.server.Serve(ln) }()
	return proxy, nil
}

func (s *Server) importFanficFareCookiesToBrowser(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	byDomain := make(map[string][]string)
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#HttpOnly_") {
			line = strings.TrimPrefix(line, "#HttpOnly_")
		} else if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 7 {
			continue
		}
		domain, name, value := strings.TrimSpace(fields[0]), strings.TrimSpace(fields[5]), strings.TrimSpace(fields[6])
		if domain == "" || name == "" {
			continue
		}
		byDomain[domain] = append(byDomain[domain], name+"="+value)
	}
	for domain, cookies := range byDomain {
		if err := s.ffnAuth.SetBrowserCookies(domain, strings.Join(cookies, "; ")); err != nil {
			return fmt.Errorf("seed cookies for %s: %w", domain, err)
		}
	}
	return nil
}
