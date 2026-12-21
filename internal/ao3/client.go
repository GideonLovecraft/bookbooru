package ao3

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	browserUA      = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"
	requestTimeout = 60 * time.Second
	maxBodyBytes   = 128 << 20
	maxRetries     = 3
	// AO3's checked-in Rack::Attack default is 300 requests per 300 seconds
	// per IP (config/config.yml). Stay far below it, and use an hourly cap so
	// long tag crawls cannot turn into a sustained scrape.
	DefaultMaxPerHour = 240
)

// WaitInfo is the current pacer delay, if any, exposed to the UI.
type WaitInfo struct {
	Until  time.Time
	Kind   string
	Reason string
}

type Client struct {
	BaseURL string
	HTTP    *http.Client
	// Delay is the minimum gap between any two AO3 requests. The reference
	// allows zero by default. A random extra gap makes requests less regular
	// than a fixed interval, which avoids provoking bot checks.
	Delay time.Duration
	// MaxDelay is the other end of the inclusive random request gap.
	MaxDelay time.Duration
	// MaxPerHour caps request starts in a rolling hour. Zero disables the cap.
	MaxPerHour int
	// RateLimitDelay is the fallback wait on a 429 without Retry-After.
	RateLimitDelay time.Duration
	// Cookie is an optional AO3 browser session cookie for restricted works.
	Cookie string
	// UserAgent is the browser user agent captured with that session.
	UserAgent string
	// CooldownPath is where a 429 until-time is kept across restarts.
	CooldownPath string

	mu           sync.Mutex
	lastRequest  time.Time
	blockedUntil time.Time

	paceMu       sync.Mutex
	timerMu      sync.RWMutex
	requestTimes []time.Time
	wait         WaitInfo
}

func NewClient() *Client {
	jar, _ := cookiejar.New(nil)
	return &Client{
		BaseURL:        BaseURL,
		HTTP:           &http.Client{Timeout: requestTimeout, Jar: jar},
		Delay:          5 * time.Second,
		MaxDelay:       15 * time.Second,
		RateLimitDelay: 5 * time.Minute,
		MaxPerHour:     DefaultMaxPerHour,
	}
}

func (c *Client) SetTimers(delay, maxDelay, rateLimit time.Duration, maxPerHour int) {
	c.timerMu.Lock()
	c.Delay = delay
	c.MaxDelay = maxDelay
	c.RateLimitDelay = rateLimit
	c.MaxPerHour = maxPerHour
	c.timerMu.Unlock()
}

// SetCooldownPath installs a persistent 429 deadline and loads any still-live
// deadline from a previous process.
func (c *Client) SetCooldownPath(path string) {
	c.mu.Lock()
	c.CooldownPath = strings.TrimSpace(path)
	c.mu.Unlock()
	c.loadCooldown()
}

func (c *Client) loadCooldown() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.CooldownPath == "" {
		return
	}
	raw, err := os.ReadFile(c.CooldownPath)
	if err != nil {
		return
	}
	var state struct {
		Until time.Time `json:"until"`
	}
	if json.Unmarshal(raw, &state) != nil || !time.Now().Before(state.Until) {
		return
	}
	c.blockedUntil = state.Until
}

func (c *Client) saveCooldownLocked() {
	if c.CooldownPath == "" || c.blockedUntil.IsZero() {
		return
	}
	raw, err := json.Marshal(struct {
		Until time.Time `json:"until"`
	}{Until: c.blockedUntil})
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(c.CooldownPath), 0o700); err != nil {
		return
	}
	_ = os.WriteFile(c.CooldownPath, append(raw, '\n'), 0o600)
}

// SetSession installs the browser cookies/user agent captured from a real
// browser. An empty cookie clears the session.
func (c *Client) SetSession(cookie, userAgent string) {
	c.mu.Lock()
	c.Cookie = strings.TrimSpace(cookie)
	c.UserAgent = strings.TrimSpace(userAgent)
	c.mu.Unlock()
}

func (c *Client) base() string {
	if strings.TrimSpace(c.BaseURL) != "" {
		return strings.TrimRight(c.BaseURL, "/")
	}
	return BaseURL
}

func (c *Client) normalize(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("AO3 search URL is empty")
	}
	if strings.HasPrefix(raw, "/") {
		raw = c.base() + raw
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https") {
		return "", errors.New("AO3 search URL must be http or https")
	}
	host := strings.ToLower(u.Hostname())
	allowed := host == "archiveofourown.org" || host == "www.archiveofourown.org" || host == "secure.ao3.org"
	if bu, err := url.Parse(c.base()); err == nil {
		allowed = allowed || host == strings.ToLower(bu.Hostname())
	}
	if !allowed {
		return "", errors.New("only archiveofourown.org URLs are supported")
	}
	u.Scheme = "https"
	if baseURL, err := url.Parse(c.base()); err == nil && strings.EqualFold(baseURL.Scheme, "http") &&
		strings.EqualFold(baseURL.Hostname(), host) {
		u.Scheme = "http"
	}
	return u.String(), nil
}

func (c *Client) request(ctx context.Context, rawURL string) ([]byte, error) {
	u, err := c.normalize(rawURL)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.blockedUntil.IsZero() && time.Now().Before(c.blockedUntil) {
		return nil, &RateLimitError{RetryAfter: time.Until(c.blockedUntil), Cached: true}
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: requestTimeout}
	}
	for attempt := 0; attempt < maxRetries; attempt++ {
		if err := c.pace(ctx); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return nil, err
		}
		ua := c.UserAgent
		if ua == "" {
			ua = browserUA
		}
		req.Header.Set("User-Agent", ua)
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		req.Header.Set("Accept-Language", "en-US,en;q=0.9")
		req.Header.Set("Sec-Fetch-Dest", "document")
		req.Header.Set("Sec-Fetch-Mode", "navigate")
		req.Header.Set("Sec-Fetch-Site", "none")
		req.Header.Set("Upgrade-Insecure-Requests", "1")
		if c.Cookie != "" {
			req.Header.Set("Cookie", c.Cookie)
		}
		c.lastRequest = time.Now()
		c.recordRequest(c.lastRequest)
		resp, err := hc.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if attempt < maxRetries-1 {
				if err := sleepContext(ctx, time.Duration(attempt+1)*time.Second); err != nil {
					return nil, err
				}
				continue
			}
			return nil, err
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
		_ = resp.Body.Close()
		if readErr != nil {
			if attempt < maxRetries-1 {
				if err := sleepContext(ctx, time.Duration(attempt+1)*time.Second); err != nil {
					return nil, err
				}
				continue
			}
			return nil, readErr
		}
		status := resp.StatusCode
		if status == http.StatusTooManyRequests {
			pause := retryAfter(resp.Header.Get("Retry-After"))
			if pause <= 0 {
				c.timerMu.RLock()
				pause = c.RateLimitDelay
				c.timerMu.RUnlock()
				if pause <= 0 {
					pause = 5 * time.Minute
				}
			}
			c.blockedUntil = time.Now().Add(pause)
			c.saveCooldownLocked()
			return nil, &RateLimitError{RetryAfter: pause}
		}
		if isBotChallenge(string(body)) {
			return nil, errors.New("AO3 returned its bot-protection page; wait or use a browser session")
		}
		if status >= 500 && status != http.StatusNotImplemented && attempt < maxRetries-1 {
			if err := sleepContext(ctx, time.Duration(attempt+1)*2*time.Second); err != nil {
				return nil, err
			}
			continue
		}
		if status < 200 || status >= 300 {
			return nil, fmt.Errorf("AO3 returned HTTP %d", status)
		}
		return body, nil
	}
	return nil, errors.New("AO3 request failed")
}

func (c *Client) pace(ctx context.Context) error {
	c.timerMu.RLock()
	delay, maxDelay, maxPerHour := c.Delay, c.MaxDelay, c.MaxPerHour
	c.timerMu.RUnlock()
	now := time.Now()
	var wait time.Duration
	kind, reason := "", ""
	if delay > 0 && !c.lastRequest.IsZero() {
		if d := requestGapRange(delay, maxDelay) - now.Sub(c.lastRequest); d > wait {
			wait = d
			kind, reason = "spacing", "AO3 request spacing"
		}
	}
	c.paceMu.Lock()
	cutoff := now.Add(-time.Hour)
	for len(c.requestTimes) > 0 && !c.requestTimes[0].After(cutoff) {
		c.requestTimes = c.requestTimes[1:]
	}
	if maxPerHour > 0 && len(c.requestTimes) >= maxPerHour {
		if d := c.requestTimes[0].Add(time.Hour).Sub(now); d > wait {
			wait = d
			kind, reason = "hourly", "AO3 hourly request cap"
		}
	}
	c.paceMu.Unlock()
	if wait <= 0 {
		return nil
	}
	c.paceMu.Lock()
	c.wait = WaitInfo{Until: now.Add(wait), Kind: kind, Reason: reason}
	c.paceMu.Unlock()
	err := sleepContext(ctx, wait)
	c.paceMu.Lock()
	c.wait = WaitInfo{}
	c.paceMu.Unlock()
	return err
}

func (c *Client) recordRequest(at time.Time) {
	c.paceMu.Lock()
	c.requestTimes = append(c.requestTimes, at)
	c.paceMu.Unlock()
}

// WaitInfo reports the pacer delay the status UI should show, if any.
func (c *Client) WaitInfo() WaitInfo {
	c.paceMu.Lock()
	defer c.paceMu.Unlock()
	return c.wait
}

// HourUsage reports request starts in the rolling last hour.
func (c *Client) HourUsage() (int, int) {
	c.timerMu.RLock()
	maxPerHour := c.MaxPerHour
	c.timerMu.RUnlock()
	c.paceMu.Lock()
	defer c.paceMu.Unlock()
	cutoff := time.Now().Add(-time.Hour)
	count := 0
	for _, t := range c.requestTimes {
		if t.After(cutoff) {
			count++
		}
	}
	return count, maxPerHour
}

// requestGap returns a gap in [base, 3*base).
func requestGap(base time.Duration) time.Duration {
	return requestGapRange(base, 3*base)
}

// requestGapRange returns an inclusive random gap in [min, max].
func requestGapRange(minDelay, maxDelay time.Duration) time.Duration {
	if maxDelay < minDelay {
		maxDelay = minDelay
	}
	if maxDelay <= 0 {
		return 0
	}
	return minDelay + time.Duration(rand.Int63n(int64(maxDelay-minDelay)+1))
}

func retryAfter(raw string) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	if n, err := time.ParseDuration(raw + "s"); err == nil && n > 0 {
		return n
	}
	if t, err := http.ParseTime(raw); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

func sleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func isBotChallenge(body string) bool {
	lower := strings.ToLower(body)
	for _, marker := range []string{
		"shields are up!",
		"bot servers are currently overloaded",
		"cf-browser-verification",
		"id=\"challenge-error-text\"",
		"_cf_chl_opt",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func (c *Client) FetchSearch(ctx context.Context, rawURL string) (*SearchPage, error) {
	u, err := c.normalize(rawURL)
	if err != nil {
		return nil, err
	}
	body, err := c.request(ctx, u)
	if err != nil {
		return nil, err
	}
	return ParseSearch(u, body)
}

func (c *Client) FetchWork(ctx context.Context, rawURL string) (*WorkPage, error) {
	u, err := c.normalize(rawURL)
	if err != nil {
		return nil, err
	}
	body, err := c.request(ctx, u)
	if err != nil {
		return nil, err
	}
	if proceed := adultProceedURL(body, u); proceed != "" && proceed != u {
		body, err = c.request(ctx, proceed)
		if err != nil {
			return nil, err
		}
	}
	return ParseWorkPage(u, body)
}

func (c *Client) Download(ctx context.Context, rawURL string) ([]byte, error) {
	u, err := c.normalize(rawURL)
	if err != nil {
		return nil, err
	}
	return c.request(ctx, u)
}
