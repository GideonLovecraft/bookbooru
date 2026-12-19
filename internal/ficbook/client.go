package ficbook

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

const defaultUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"

type Client struct {
	BaseURL string
	HTTP    *http.Client
	UA      string
	mu      sync.Mutex
	cookie  string
}

func NewClient() *Client {
	return &Client{BaseURL: BaseURL, HTTP: &http.Client{Timeout: 90 * time.Second}, UA: defaultUA}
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
		return "", fmt.Errorf("Ficbook URL is empty")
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

func (c *Client) fetchAbsolute(ctx context.Context, raw string) ([]byte, string, *http.Response, error) {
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
		return nil, final, resp, fmt.Errorf("Ficbook returned HTTP %d", resp.StatusCode)
	}
	return body, final, resp, nil
}

func (c *Client) FetchListing(ctx context.Context, raw string) (*Listing, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("paste a Ficbook search URL or story URL")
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
	return nil, fmt.Errorf("not a Ficbook search or story URL")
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
		return nil, final, fmt.Errorf("Ficbook login is required for this download")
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
		return nil, "", fmt.Errorf("Ficbook image returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, "", err
	}
	return body, http.DetectContentType(body), nil
}
