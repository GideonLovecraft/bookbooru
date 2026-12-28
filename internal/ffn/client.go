package ffn

import (
	"context"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const defaultUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36"

const timerRecheck = 250 * time.Millisecond

// Client is the first-party FFN HTTP client. Cookies come from the small
// Chrome/Edge session window; normal search and download then use those
// Cloudflare-cleared cookies.
type Client struct {
	BaseURL   string
	HTTP      *http.Client
	UserAgent string
	// Browser, when set, fetches pages through the authenticated Chrome
	// window instead of Go's HTTP stack. FFN Cloudflare requires this after
	// the browser session has been captured.
	Browser interface {
		BrowserHTML(context.Context, string) ([]byte, error)
	}
	Delay      time.Duration
	MaxDelay   time.Duration
	MaxPerHour int
	fetchMu    sync.Mutex
	timerMu    sync.RWMutex
	lastFetch  time.Time
	fetches    []time.Time
	mu         sync.Mutex
	cookie     string
}

func (c *Client) SetTimers(delay, maxDelay time.Duration, maxPerHour int) {
	c.timerMu.Lock()
	c.Delay = delay
	c.MaxDelay = maxDelay
	c.MaxPerHour = maxPerHour
	c.timerMu.Unlock()
}

func NewClient() *Client {
	return &Client{
		BaseURL:    BaseURL,
		HTTP:       &http.Client{Timeout: 60 * time.Second},
		UserAgent:  defaultUA,
		Delay:      2 * time.Second,
		MaxDelay:   6 * time.Second,
		MaxPerHour: 240,
	}
}

func (c *Client) SetSession(cookie, userAgent string) {
	c.mu.Lock()
	c.cookie = strings.TrimSpace(cookie)
	if strings.TrimSpace(userAgent) != "" {
		c.UserAgent = strings.TrimSpace(userAgent)
	}
	c.mu.Unlock()
}

func (c *Client) normalize(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("FFN URL is empty")
	}
	if strings.HasPrefix(raw, "/") {
		raw = strings.TrimRight(c.BaseURL, "/") + raw
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	host := strings.ToLower(u.Hostname())
	if host != "fanfiction.net" && host != "www.fanfiction.net" && host != "m.fanfiction.net" {
		return "", fmt.Errorf("only fanfiction.net links are supported")
	}
	u.Host = "www.fanfiction.net"
	u.Scheme = "https"
	return u.String(), nil
}

func (c *Client) request(ctx context.Context, raw string) ([]byte, error) {
	u, err := c.normalize(raw)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	cookie := c.cookie
	c.mu.Unlock()
	// Keep the UA/header profile matched to the Chrome ClientHello used by
	// browserLikeClient().
	ua := defaultUA
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("sec-ch-ua", `"Chromium";v="133", "Not:A-Brand";v="24"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"Windows"`)
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	if isChallenge(body) || (resp.StatusCode == http.StatusForbidden && len(body) == 0) {
		return nil, &FetchError{Status: resp.StatusCode, Challenge: true}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &FetchError{Status: resp.StatusCode}
	}
	return body, nil
}

func isChallenge(body []byte) bool {
	low := strings.ToLower(string(body))
	for _, marker := range []string{"just a moment", "cf-chl", "attention required", "cf-browser-verification", "challenge-error-text"} {
		if strings.Contains(low, marker) {
			return true
		}
	}
	return false
}

func (c *Client) FetchListing(ctx context.Context, rawURL string) (*Listing, error) {
	u, err := c.normalize(rawURL)
	if err != nil {
		return nil, err
	}
	body, err := c.FetchHTML(ctx, u)
	if err != nil {
		return nil, err
	}
	return ParseListing(u, body)
}

func (c *Client) FetchStory(ctx context.Context, rawURL string) (*Story, error) {
	u, err := c.normalize(rawURL)
	if err != nil {
		return nil, err
	}
	body, err := c.FetchHTML(ctx, u)
	if err != nil {
		return nil, err
	}
	return ParseStory(u, body)
}

func (c *Client) FetchChapter(ctx context.Context, rawURL string) (string, error) {
	body, err := c.FetchHTML(ctx, rawURL)
	if err != nil {
		return "", err
	}
	return ParseChapter(body)
}

// FetchHTML uses the live Chrome window when available. A cookie header is
// not enough for FFN: Cloudflare also fingerprints the Go HTTP stack.
func (c *Client) FetchHTML(ctx context.Context, rawURL string) ([]byte, error) {
	u, err := c.normalize(rawURL)
	if err != nil {
		return nil, err
	}
	c.fetchMu.Lock()
	defer c.fetchMu.Unlock()
	if err := c.waitTurn(ctx); err != nil {
		return nil, err
	}
	if c.Browser != nil {
		return c.Browser.BrowserHTML(ctx, u)
	}
	return c.request(ctx, u)
}

func (c *Client) waitTurn(ctx context.Context) error {
	var gap time.Duration
	var gapDelay, gapMax time.Duration
	for {
		c.timerMu.RLock()
		delay, maxDelay, maxPerHour := c.Delay, c.MaxDelay, c.MaxPerHour
		c.timerMu.RUnlock()
		if gapDelay != delay || gapMax != maxDelay || gap == 0 {
			gap, gapDelay, gapMax = ffnRequestGapRange(delay, maxDelay), delay, maxDelay
		}
		now := time.Now()
		var wait time.Duration
		if delay > 0 && !c.lastFetch.IsZero() {
			if d := gap - now.Sub(c.lastFetch); d > wait {
				wait = d
			}
		}
		cutoff := now.Add(-time.Hour)
		for len(c.fetches) > 0 && !c.fetches[0].After(cutoff) {
			c.fetches = c.fetches[1:]
		}
		if maxPerHour > 0 && len(c.fetches) >= maxPerHour {
			index := len(c.fetches) - maxPerHour
			if index < 0 {
				index = 0
			}
			if d := c.fetches[index].Add(time.Hour).Sub(now); d > wait {
				wait = d
			}
		}
		if wait <= 0 {
			c.lastFetch = now
			c.fetches = append(c.fetches, now)
			return nil
		}
		step := wait
		if step > timerRecheck {
			step = timerRecheck
		}
		t := time.NewTimer(step)
		select {
		case <-ctx.Done():
			t.Stop()
			return ctx.Err()
		case <-t.C:
		}
	}
}

// ffnRequestGap returns a randomized gap in [base, 3*base) so request timing
// is not a fixed robotic interval.
func ffnRequestGap(base time.Duration) time.Duration {
	return ffnRequestGapRange(base, 3*base)
}

func ffnRequestGapRange(minDelay, maxDelay time.Duration) time.Duration {
	if maxDelay < minDelay {
		maxDelay = minDelay
	}
	if maxDelay <= 0 {
		return 0
	}
	return minDelay + time.Duration(rand.Int63n(int64(maxDelay-minDelay)+1))
}

func (c *Client) GetImage(ctx context.Context, rawURL string) ([]byte, string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return nil, "", fmt.Errorf("empty FFN image URL")
	}
	if strings.HasPrefix(rawURL, "//") {
		rawURL = "https:" + rawURL
	}
	if strings.HasPrefix(rawURL, "/") {
		rawURL = strings.TrimRight(c.BaseURL, "/") + rawURL
	}
	if !strings.HasPrefix(rawURL, "https://") && !strings.HasPrefix(rawURL, "http://") {
		return nil, "", fmt.Errorf("unsupported FFN image URL")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", err
	}
	c.mu.Lock()
	ua := c.UserAgent
	c.mu.Unlock()
	if ua == "" {
		ua = defaultUA
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Referer", strings.TrimRight(c.BaseURL, "/")+"/")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", &FetchError{Status: resp.StatusCode}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, "", err
	}
	return body, http.DetectContentType(body), nil
}
