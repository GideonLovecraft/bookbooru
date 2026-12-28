package ficbook

import (
	"context"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const defaultUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"

type Client struct {
	BaseURL          string
	HTTP             *http.Client
	UA               string
	mu               sync.Mutex
	cookie           string
	blockedUntil     time.Time
	blockedAt        time.Time
	blockedBySetting bool
	rateLimitHits    uint64
	Delay            time.Duration
	MaxDelay         time.Duration
	RateLimitDelay   time.Duration
	MaxPerHour       int
	RetryAttempts    int
	RetryDelay       time.Duration
	MaxRetryDelay    time.Duration
	paceMu           sync.Mutex
	timerMu          sync.RWMutex
	lastRequest      time.Time
	requestTimes     []time.Time
}

func NewClient() *Client {
	return &Client{
		BaseURL: BaseURL, HTTP: &http.Client{Timeout: 90 * time.Second}, UA: defaultUA,
		RateLimitDelay: ficbookRateLimitBase, RetryAttempts: ficbookMaxFetchAttempts,
		RetryDelay: 2 * time.Second, MaxRetryDelay: ficbookMaxRetryWait,
	}
}

func (c *Client) SetRetryPolicy(attempts int, delay, maxDelay time.Duration) {
	c.timerMu.Lock()
	c.RetryAttempts = attempts
	c.RetryDelay = delay
	c.MaxRetryDelay = maxDelay
	c.timerMu.Unlock()
}

func (c *Client) retryPolicy() (attempts int, delay, maxDelay time.Duration) {
	c.timerMu.RLock()
	attempts, delay, maxDelay = c.RetryAttempts, c.RetryDelay, c.MaxRetryDelay
	c.timerMu.RUnlock()
	if attempts <= 0 {
		attempts = ficbookMaxFetchAttempts
	}
	if delay <= 0 {
		delay = 2 * time.Second
	}
	if maxDelay <= 0 {
		maxDelay = ficbookMaxRetryWait
	}
	if maxDelay < delay {
		maxDelay = delay
	}
	return
}

func (c *Client) SetTimers(delay, maxDelay, rateLimit time.Duration, maxPerHour int) {
	c.timerMu.Lock()
	c.Delay = delay
	c.MaxDelay = maxDelay
	c.RateLimitDelay = rateLimit
	c.MaxPerHour = maxPerHour
	c.timerMu.Unlock()
	c.mu.Lock()
	if c.blockedBySetting && !c.blockedAt.IsZero() {
		c.blockedUntil = c.blockedAt.Add(rateLimit)
		if !c.blockedUntil.After(time.Now()) {
			c.blockedUntil = time.Time{}
			c.blockedAt = time.Time{}
			c.blockedBySetting = false
		}
	}
	c.mu.Unlock()
}

func (c *Client) SetSession(cookie, userAgent string) {
	c.mu.Lock()
	c.cookie = strings.TrimSpace(cookie)
	if strings.TrimSpace(userAgent) != "" {
		c.UA = strings.TrimSpace(userAgent)
	}
	c.mu.Unlock()
}

func (c *Client) normalize(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("ficbook URL is empty")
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
	if host != "ficbook.net" && host != "www.ficbook.net" {
		return "", fmt.Errorf("only ficbook.net links are supported")
	}
	u.Host = "ficbook.net"
	u.Scheme = "https"
	return u.String(), nil
}

func (c *Client) fetch(ctx context.Context, raw string) ([]byte, string, *http.Response, error) {
	u, err := c.normalize(raw)
	if err != nil {
		return nil, "", nil, err
	}
	return c.fetchAbsolute(ctx, u)
}

const (
	ficbookMaxFetchAttempts = 5
	ficbookMaxRetryWait     = 2 * time.Minute
	ficbookRateLimitBase    = 30 * time.Second
	timerRecheck            = 250 * time.Millisecond
)

func (c *Client) fetchAbsolute(ctx context.Context, raw string) ([]byte, string, *http.Response, error) {
	for attempt := 0; ; attempt++ {
		attempts, _, _ := c.retryPolicy()
		if err := c.waitForFicbookCooldown(ctx); err != nil {
			return nil, "", nil, err
		}
		body, final, resp, err := c.fetchAbsoluteOnce(ctx, raw)
		if err == nil {
			return body, final, resp, nil
		}
		if ctx.Err() != nil {
			return nil, final, resp, ctx.Err()
		}
		retryable := resp != nil && (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusRequestTimeout || resp.StatusCode >= 500)
		if resp != nil && resp.StatusCode == http.StatusTooManyRequests {
			c.mu.Lock()
			c.rateLimitHits++
			c.mu.Unlock()
			_, hasRetryAfter := ficbookRetryAfter(resp.Header.Get("Retry-After"))
			c.noteFicbookCooldown(c.retryDelay(attempt, resp), !hasRetryAfter)
		}
		if !retryable || attempt >= attempts-1 {
			return body, final, resp, err
		}
		// A 429 wait happens at the top of the loop after the shared cooldown
		// is set, so every request waits even if this job has already failed.
		if resp.StatusCode == http.StatusTooManyRequests {
			continue
		}
		if wait, ok := ficbookRetryAfter(resp.Header.Get("Retry-After")); ok {
			_, _, maxDelay := c.retryPolicy()
			if wait > maxDelay {
				wait = maxDelay
			}
			if sleepErr := ficbookSleepCtx(ctx, wait); sleepErr != nil {
				return nil, final, resp, sleepErr
			}
		} else if sleepErr := c.waitRetryBackoff(ctx, attempt); sleepErr != nil {
			return nil, final, resp, sleepErr
		}
	}
}

func (c *Client) waitRetryBackoff(ctx context.Context, attempt int) error {
	started := time.Now()
	for {
		_, base, maxDelay := c.retryPolicy()
		wait := base * time.Duration(1<<attempt)
		if wait > maxDelay {
			wait = maxDelay
		}
		remaining := started.Add(wait).Sub(time.Now())
		if remaining <= 0 {
			return nil
		}
		if remaining > timerRecheck {
			remaining = timerRecheck
		}
		if err := ficbookSleepCtx(ctx, remaining); err != nil {
			return err
		}
	}
}

func (c *Client) retryDelay(attempt int, resp *http.Response) time.Duration {
	_, retryBase, maxDelay := c.retryPolicy()
	if resp != nil {
		if wait, ok := ficbookRetryAfter(resp.Header.Get("Retry-After")); ok {
			if wait > maxDelay {
				wait = maxDelay
			}
			return wait
		}
	}
	base := retryBase
	if resp != nil && resp.StatusCode == http.StatusTooManyRequests {
		c.timerMu.RLock()
		base = c.RateLimitDelay
		c.timerMu.RUnlock()
		if base <= 0 {
			base = ficbookRateLimitBase
		}
		return base
	}
	wait := base * time.Duration(1<<attempt)
	if wait > maxDelay {
		wait = maxDelay
	}
	return wait
}

func (c *Client) noteFicbookCooldown(wait time.Duration, bySetting bool) {
	if wait <= 0 {
		return
	}
	c.mu.Lock()
	if until := time.Now().Add(wait); until.After(c.blockedUntil) {
		c.blockedUntil = until
		c.blockedAt = time.Now()
		c.blockedBySetting = bySetting
	}
	c.mu.Unlock()
}

func (c *Client) waitForFicbookCooldown(ctx context.Context) error {
	for {
		c.mu.Lock()
		until := c.blockedUntil
		c.mu.Unlock()
		wait := time.Until(until)
		if wait <= 0 {
			return nil
		}
		if wait > timerRecheck {
			wait = timerRecheck
		}
		if err := ficbookSleepCtx(ctx, wait); err != nil {
			return err
		}
	}
}

func (c *Client) RateLimitHits() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.rateLimitHits
}

func (c *Client) WaitInfo() (time.Time, string) {
	c.mu.Lock()
	until := c.blockedUntil
	c.mu.Unlock()
	if until.After(time.Now()) {
		return until, "Ficbook rate limit"
	}
	return time.Time{}, ""
}

func ficbookRetryAfter(raw string) (time.Duration, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	if seconds, err := strconv.Atoi(raw); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second, true
	}
	if at, err := http.ParseTime(raw); err == nil {
		if wait := time.Until(at); wait > 0 {
			return wait, true
		}
		return 0, true
	}
	return 0, false
}

func ficbookSleepCtx(ctx context.Context, wait time.Duration) error {
	if wait <= 0 {
		return nil
	}
	t := time.NewTimer(wait)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (c *Client) fetchAbsoluteOnce(ctx context.Context, raw string) ([]byte, string, *http.Response, error) {
	c.paceMu.Lock()
	defer c.paceMu.Unlock()
	if err := c.waitTurn(ctx); err != nil {
		return nil, "", nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, "", nil, err
	}
	c.mu.Lock()
	cookie, ua := c.cookie, c.UA
	c.mu.Unlock()
	if ua == "" {
		ua = defaultUA
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9,en;q=0.8")
	req.Header.Set("Referer", strings.TrimRight(c.BaseURL, "/")+"/")
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, "", nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 128<<20))
	if err != nil {
		return nil, "", nil, err
	}
	final := raw
	if resp.Request != nil && resp.Request.URL != nil {
		final = resp.Request.URL.String()
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, final, resp, fmt.Errorf("ficbook returned HTTP %d", resp.StatusCode)
	}
	return body, final, resp, nil
}

func (c *Client) waitTurn(ctx context.Context) error {
	var gap time.Duration
	var gapDelay, gapMax time.Duration
	for {
		c.timerMu.RLock()
		delay, maxDelay, maxPerHour := c.Delay, c.MaxDelay, c.MaxPerHour
		c.timerMu.RUnlock()
		if gapDelay != delay || gapMax != maxDelay || gap == 0 {
			gap, gapDelay, gapMax = ficbookRequestGapRange(delay, maxDelay), delay, maxDelay
		}
		now := time.Now()
		var wait time.Duration
		if maxDelay >= delay && maxDelay > 0 && !c.lastRequest.IsZero() {
			if d := gap - now.Sub(c.lastRequest); d > wait {
				wait = d
			}
		}
		cutoff := now.Add(-time.Hour)
		for len(c.requestTimes) > 0 && !c.requestTimes[0].After(cutoff) {
			c.requestTimes = c.requestTimes[1:]
		}
		if maxPerHour > 0 && len(c.requestTimes) >= maxPerHour {
			index := len(c.requestTimes) - maxPerHour
			if index < 0 {
				index = 0
			}
			if d := c.requestTimes[index].Add(time.Hour).Sub(now); d > wait {
				wait = d
			}
		}
		if wait <= 0 {
			c.lastRequest = now
			c.requestTimes = append(c.requestTimes, now)
			return nil
		}
		if wait > timerRecheck {
			wait = timerRecheck
		}
		if err := ficbookSleepCtx(ctx, wait); err != nil {
			return err
		}
	}
}

func ficbookRequestGapRange(minDelay, maxDelay time.Duration) time.Duration {
	if maxDelay < minDelay {
		maxDelay = minDelay
	}
	if maxDelay <= 0 {
		return 0
	}
	return minDelay + time.Duration(rand.Int63n(int64(maxDelay-minDelay)+1))
}

func (c *Client) FetchListing(ctx context.Context, raw string) (*Listing, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("paste a Ficbook search, listing or story URL")
	}
	var u *url.URL
	if strings.Contains(raw, "://") || strings.HasPrefix(raw, "/") {
		u, _ = url.Parse(raw)
	} else {
		// A UUID or numeric work id opens the work directly; everything else
		// is a search query, including single-word queries.
		if id := storyIDFromText(raw); id != "" {
			story, err := c.FetchStory(ctx, id)
			if err != nil {
				return nil, err
			}
			return &Listing{URL: story.URL, Total: 1, Works: []Story{*story}}, nil
		}
		u = &url.URL{Path: "/search_fanfics", RawQuery: "query=" + url.QueryEscape(raw)}
	}
	if u == nil {
		return nil, fmt.Errorf("invalid Ficbook URL")
	}
	path := strings.Trim(u.Path, "/")
	if id := parseID("/" + path); id != "" && (strings.HasPrefix(path, "readfic/")) {
		story, err := c.FetchStory(ctx, id)
		if err != nil {
			return nil, err
		}
		return &Listing{URL: story.URL, Total: 1, Works: []Story{*story}}, nil
	}
	if strings.HasPrefix(path, "readfic/") {
		story, err := c.FetchStory(ctx, raw)
		if err != nil {
			return nil, err
		}
		return &Listing{URL: story.URL, Total: 1, Works: []Story{*story}}, nil
	}
	if path == "search_fanfics" || strings.HasPrefix(path, "find") || strings.Contains(path, "find-fanfics") {
		if path != "search_fanfics" {
			// Convert saved/pasted links from the retired /find search URL.
			q := u.Query().Get("q")
			if q == "" {
				q = u.Query().Get("query")
			}
			u = &url.URL{Path: "/search_fanfics"}
			if q != "" {
				u.RawQuery = "query=" + url.QueryEscape(q)
			}
		}
		u.Scheme = "https"
		u.Host = "ficbook.net"
		body, final, _, err := c.fetchAbsolute(ctx, u.String())
		if err != nil {
			return nil, err
		}
		return ParseListing(final, body)
	}
	if path == "fanfiction" || strings.HasPrefix(path, "fanfiction/") ||
		strings.HasPrefix(path, "authors/") || strings.HasPrefix(path, "tags/") ||
		strings.HasPrefix(path, "collections/") {
		normalized, err := c.normalize(u.String())
		if err != nil {
			return nil, err
		}
		body, final, _, err := c.fetchAbsolute(ctx, normalized)
		if err != nil {
			return nil, err
		}
		return ParseListing(final, body)
	}
	return nil, fmt.Errorf("not a Ficbook search, listing or story URL")
}

func storyIDFromText(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if bareStoryIDRE.MatchString(raw) || allDigits(raw) {
		return raw
	}
	return parseID(raw)
}

var bareStoryIDRE = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func allDigits(raw string) bool {
	if raw == "" {
		return false
	}
	for _, r := range raw {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func (c *Client) FetchStory(ctx context.Context, raw string) (*Story, error) {
	id := storyIDFromText(raw)
	if id == "" {
		return nil, fmt.Errorf("not a Ficbook story URL")
	}
	body, final, _, err := c.fetch(ctx, strings.TrimRight(c.BaseURL, "/")+"/readfic/"+id)
	if err != nil {
		return nil, err
	}
	return ParseStory(final, body)
}

func (c *Client) FetchChapter(ctx context.Context, rawURL string) (string, error) {
	body, _, _, err := c.fetch(ctx, rawURL)
	if err != nil {
		return "", err
	}
	return ParseChapter(body)
}

func (c *Client) FetchDownloadLinks(ctx context.Context, id string) (map[string]string, error) {
	body, _, _, err := c.fetch(ctx, strings.TrimRight(c.BaseURL, "/")+"/readfic/"+id+"/download")
	if err != nil {
		return nil, err
	}
	return downloadLinks(body), nil
}

func (c *Client) FetchDownload(ctx context.Context, rawURL string) ([]byte, string, error) {
	body, final, resp, err := c.fetchAbsolute(ctx, rawURL)
	if err != nil {
		return nil, final, err
	}
	if strings.Contains(strings.ToLower(final), "/login") || strings.HasPrefix(strings.ToLower(resp.Header.Get("Content-Type")), "text/html") {
		return nil, final, fmt.Errorf("ficbook login is required for this download")
	}
	return body, final, nil
}

func (c *Client) GetImage(ctx context.Context, rawURL string) ([]byte, string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return nil, "", fmt.Errorf("empty Ficbook image URL")
	}
	if strings.HasPrefix(rawURL, "//") {
		rawURL = "https:" + rawURL
	} else if strings.HasPrefix(rawURL, "/") {
		rawURL = strings.TrimRight(c.BaseURL, "/") + rawURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", err
	}
	c.mu.Lock()
	ua := c.UA
	c.mu.Unlock()
	if ua == "" {
		ua = defaultUA
	}
	req.Header.Set("User-Agent", ua)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("ficbook image returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, "", err
	}
	return body, http.DetectContentType(body), nil
}
