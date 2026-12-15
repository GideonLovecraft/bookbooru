package ranobelib

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	browserUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"
	siteID    = "3"
)

type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("RanobeLIB HTTP %d: %s", e.Status, e.Message)
	}
	return fmt.Sprintf("RanobeLIB HTTP %d", e.Status)
}

func IsUnauthorized(err error) bool {
	var ae *APIError
	return errors.As(err, &ae) && (ae.Status == http.StatusUnauthorized || ae.Status == http.StatusForbidden)
}

type Client struct {
	BaseURL string
	SiteURL string
	HTTP    *http.Client

	// Limits is shared by all clients; nil disables throttling (tests only).
	Limits *Limiters

	mu    sync.Mutex
	token string
}

func NewClient() *Client {
	return &Client{
		BaseURL: DefaultAPI,
		SiteURL: SiteURL,
		HTTP:    &http.Client{Timeout: 20 * time.Second},
		Limits:  DefaultLimiters(),
	}
}

func (c *Client) SetToken(token string) {
	c.mu.Lock()
	c.token = strings.TrimSpace(token)
	c.mu.Unlock()
}

func (c *Client) Token() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.token
}

func (c *Client) tokenURL() string {
	return strings.TrimRight(c.BaseURL, "/") + "/auth/oauth/token"
}

func (c *Client) apiURL(path string) string {
	return strings.TrimRight(c.BaseURL, "/") + path
}

func (c *Client) setHeaders(req *http.Request, token string) {
	req.Header.Set("User-Agent", browserUA)
	req.Header.Set("Origin", c.SiteURL)
	req.Header.Set("Referer", c.SiteURL+"/")
	req.Header.Set("Site-Id", siteID)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
}

func (c *Client) request(ctx context.Context, method, rawURL string, body []byte, token string) ([]byte, int, error) {
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		if c.Limits != nil {
			if err := c.Limits.wait(ctx, "api"); err != nil {
				return nil, 0, err
			}
		}
		var rdr io.Reader
		if body != nil {
			rdr = bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(ctx, method, rawURL, rdr)
		if err != nil {
			return nil, 0, err
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		c.setHeaders(req, token)
		resp, err := c.HTTP.Do(req)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return nil, 0, ctx.Err()
			}
			if attempt == 4 {
				return nil, 0, err
			}
			if err := sleepCtx(ctx, retryDelay(attempt, 0)); err != nil {
				return nil, 0, err
			}
			continue
		}
		data, readErr := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		_ = resp.Body.Close()
		status := resp.StatusCode
		if c.Limits != nil {
			c.Limits.observe("api", status, resp.Header)
		}
		if readErr != nil {
			lastErr = readErr
			if attempt == 4 {
				return nil, status, readErr
			}
			if err := sleepCtx(ctx, retryDelay(attempt, 0)); err != nil {
				return nil, 0, err
			}
			continue
		}
		if status == http.StatusTooManyRequests || status >= 500 || status == http.StatusRequestTimeout {
			lastErr = &APIError{Status: status, Message: apiErrorMessage(data)}
			if attempt == 4 {
				return data, status, lastErr
			}
			if err := sleepCtx(ctx, retryDelay(attempt, status)); err != nil {
				return nil, status, err
			}
			continue
		}
		if status < 200 || status >= 300 {
			return data, status, &APIError{Status: status, Message: apiErrorMessage(data)}
		}
		return data, status, nil
	}
	if lastErr == nil {
		lastErr = errors.New("request failed")
	}
	return nil, 0, lastErr
}

func apiErrorMessage(data []byte) string {
	var parsed struct {
		Data struct {
			Toast struct {
				Message string `json:"message"`
			} `json:"toast"`
			Message string `json:"message"`
		} `json:"data"`
		Message string `json:"message"`
	}
	if json.Unmarshal(data, &parsed) == nil {
		for _, m := range []string{parsed.Data.Toast.Message, parsed.Data.Message, parsed.Message} {
			if m != "" {
				return m
			}
		}
	}
	return ""
}

func sleepCtx(ctx context.Context, d time.Duration) error {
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

func (c *Client) getData(ctx context.Context, path string, query url.Values, out any) error {
	u := c.apiURL(path)
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	data, status, err := c.request(ctx, http.MethodGet, u, nil, c.Token())
	if err != nil {
		if IsUnauthorized(err) && c.Token() != "" {
			// A caller with a token store can retry after refresh; surface the
			// typed error rather than looping here.
			return err
		}
		return err
	}
	if len(data) == 0 {
		return &APIError{Status: status, Message: "empty response"}
	}
	wrapped := struct {
		Data json.RawMessage `json:"data"`
	}{}
	if err := json.Unmarshal(data, &wrapped); err != nil {
		return fmt.Errorf("decode RanobeLIB response: %w", err)
	}
	if len(wrapped.Data) == 0 || string(wrapped.Data) == "null" {
		return &APIError{Status: status, Message: "no data in response"}
	}
	if err := json.Unmarshal(wrapped.Data, out); err != nil {
		return fmt.Errorf("decode RanobeLIB data: %w", err)
	}
	return nil
}

func (c *Client) GetNovel(ctx context.Context, slug string) (*Novel, error) {
	q := url.Values{}
	for _, f := range []string{"summary", "genres", "tags", "teams", "authors", "status_id", "artists", "format", "publisher"} {
		q.Add("fields[]", f)
	}
	var n Novel
	if err := c.getData(ctx, "/manga/"+url.PathEscape(strings.TrimSpace(slug)), q, &n); err != nil {
		return nil, err
	}
	if n.ID == 0 || n.SlugURL == "" {
		return nil, errors.New("RanobeLIB returned no novel")
	}
	return &n, nil
}

func (c *Client) GetChapters(ctx context.Context, slug string) ([]Chapter, error) {
	var raw []Chapter
	if err := c.getData(ctx, "/manga/"+url.PathEscape(strings.TrimSpace(slug))+"/chapters", nil, &raw); err != nil {
		return nil, err
	}
	// Keep the chapter when it still has valid branches; drop branches the
	// reference client drops (rejected / closed restricted views).
	out := make([]Chapter, 0, len(raw))
	for _, ch := range raw {
		if strings.TrimSpace(ch.Number) == "" && strings.TrimSpace(ch.NumberSecondary) != "" {
			ch.Number = ch.NumberSecondary
		}
		if branches := ch.ValidBranches(); len(branches) > 0 {
			ch.Branches = branches
			out = append(out, ch)
		}
	}
	return out, nil
}

func (c *Client) GetChapterContent(ctx context.Context, slug, volume, number string, branchID int64) (*ChapterContent, error) {
	q := url.Values{}
	q.Set("volume", volume)
	q.Set("number", number)
	if branchID > 0 {
		q.Set("branch_id", strconv.FormatInt(branchID, 10))
	}
	var content ChapterContent
	if err := c.getData(ctx, "/manga/"+url.PathEscape(strings.TrimSpace(slug))+"/chapter", q, &content); err != nil {
		return nil, err
	}
	return &content, nil
}

// GetImage fetches a cover or chapter image. Relative URLs are resolved
// against the site, not the API host.
func (c *Client) GetImage(ctx context.Context, rawURL string) ([]byte, string, error) {
	u := strings.TrimSpace(rawURL)
	if u == "" {
		return nil, "", errors.New("empty image URL")
	}
	if strings.HasPrefix(u, "/") {
		u = strings.TrimRight(c.SiteURL, "/") + u
	}
	if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
		return nil, "", fmt.Errorf("unsupported image URL")
	}
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		if c.Limits != nil {
			if err := c.Limits.wait(ctx, "images"); err != nil {
				return nil, "", err
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return nil, "", err
		}
		req.Header.Set("User-Agent", browserUA)
		req.Header.Set("Referer", c.SiteURL+"/")
		if token := c.Token(); token != "" {
			if pu, err := url.Parse(u); err == nil && pu.Hostname() != "" {
				apiHost := ""
				if au, err := url.Parse(c.BaseURL); err == nil {
					apiHost = au.Hostname()
				}
				if pu.Hostname() == apiHost || strings.HasSuffix(pu.Hostname(), ".ranobelib.me") ||
					pu.Hostname() == "ranobelib.me" {
					req.Header.Set("Authorization", "Bearer "+token)
				}
			}
		}
		resp, err := c.HTTP.Do(req)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return nil, "", ctx.Err()
			}
			if attempt == 4 {
				return nil, "", err
			}
			if err := sleepCtx(ctx, retryDelay(attempt, 0)); err != nil {
				return nil, "", err
			}
			continue
		}
		if c.Limits != nil {
			c.Limits.observe("images", resp.StatusCode, resp.Header)
		}
		data, readErr := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		ctype := resp.Header.Get("Content-Type")
		_ = resp.Body.Close()
		status := resp.StatusCode
		if status == http.StatusTooManyRequests || status >= 500 || status == http.StatusRequestTimeout {
			lastErr = &APIError{Status: status, Message: "image download failed"}
			if attempt == 4 {
				return nil, ctype, lastErr
			}
			if err := sleepCtx(ctx, retryDelay(attempt, status)); err != nil {
				return nil, ctype, err
			}
			continue
		}
		if readErr != nil {
			lastErr = readErr
			if attempt == 4 {
				return nil, ctype, readErr
			}
			if err := sleepCtx(ctx, retryDelay(attempt, 0)); err != nil {
				return nil, ctype, err
			}
			continue
		}
		if status < 200 || status >= 300 {
			return nil, ctype, &APIError{Status: status, Message: "image download failed"}
		}
		return data, ctype, nil
	}
	if lastErr == nil {
		lastErr = errors.New("image download failed")
	}
	return nil, "", lastErr
}

// TokenData is what the OAuth token endpoint returns (plus the fields we keep).
type TokenData struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	TokenType    string `json:"token_type,omitempty"`
	ExpiresIn    int    `json:"expires_in,omitempty"`
}

func (c *Client) postOAuth(ctx context.Context, payload map[string]any) (*TokenData, error) {
	body, _ := json.Marshal(payload)
	data, _, err := c.request(ctx, http.MethodPost, c.tokenURL(), body, "")
	if err != nil {
		return nil, err
	}
	var tok TokenData
	if err := json.Unmarshal(data, &tok); err != nil {
		return nil, fmt.Errorf("decode OAuth token: %w", err)
	}
	if tok.AccessToken == "" {
		return nil, errors.New("OAuth response has no access token")
	}
	return &tok, nil
}

func (c *Client) ExchangeCode(ctx context.Context, code, verifier, redirectURI string) (*TokenData, error) {
	return c.postOAuth(ctx, map[string]any{
		"grant_type":    "authorization_code",
		"client_id":     1,
		"redirect_uri":  redirectURI,
		"code_verifier": verifier,
		"code":          code,
	})
}

func (c *Client) RefreshToken(ctx context.Context, refreshToken string) (*TokenData, error) {
	return c.postOAuth(ctx, map[string]any{
		"grant_type":    "refresh_token",
		"client_id":     1,
		"refresh_token": refreshToken,
	})
}

// CurrentUser validates a bearer token and returns the user object.
func (c *Client) CurrentUser(ctx context.Context, token string) (map[string]any, error) {
	data, _, err := c.request(ctx, http.MethodGet, c.apiURL("/auth/me"), nil, token)
	if err != nil {
		return nil, err
	}
	var wrapped struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(data, &wrapped); err != nil {
		return nil, err
	}
	if len(wrapped.Data) == 0 {
		return nil, errors.New("user response is empty")
	}
	// The public home payload is also returned for an unauthenticated/invalid
	// bearer token; a real user object has an id.
	if _, ok := wrapped.Data["id"]; !ok {
		return nil, errors.New("token is not signed in")
	}
	return wrapped.Data, nil
}
