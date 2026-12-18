package wattpad

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	nethtml "golang.org/x/net/html"
)

const (
	BaseURL     = "https://www.wattpad.com"
	defaultUA   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131 Safari/537.36"
	searchLimit = 20
)

type Client struct {
	BaseURL string
	HTTP    *http.Client
	UA      string
}

func NewClient() *Client {
	return &Client{BaseURL: BaseURL, HTTP: &http.Client{Timeout: 60 * time.Second}, UA: defaultUA}
}

func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.UA)
	req.Header.Set("Accept", "application/json,text/html,*/*")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Wattpad returned HTTP %d", resp.StatusCode)
	}
	return body, nil
}

func (c *Client) FetchListing(ctx context.Context, raw string) (*Listing, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("paste a Wattpad search query or story URL")
	}
	if strings.Contains(raw, "://") || strings.HasPrefix(raw, "/") {
		if strings.HasPrefix(raw, "/") {
			raw = strings.TrimRight(c.BaseURL, "/") + raw
		}
		u, err := url.Parse(raw)
		if err != nil {
			return nil, err
		}
		if !strings.HasSuffix(strings.ToLower(u.Hostname()), "wattpad.com") {
			return nil, fmt.Errorf("only wattpad.com links are supported")
		}
		path := strings.Trim(u.Path, "/")
		if strings.HasPrefix(path, "api/v3/stories") {
			return c.fetchSearchURL(ctx, raw)
		}
		if id := storyID(u); id != "" {
			story, err := c.FetchStory(ctx, id)
			if err != nil {
				return nil, err
			}
			return &Listing{URL: story.URL, Total: 1, Works: []Story{*story}}, nil
		}
		parts := strings.Split(path, "/")
		if len(parts) >= 2 && parts[0] == "search" {
			query := parts[1]
			if query == "stories" {
				query = ""
			}
			return c.fetchQuery(ctx, query)
		}
		return nil, fmt.Errorf("not a Wattpad search or story URL")
	}
	return c.fetchQuery(ctx, raw)
}

func (c *Client) fetchQuery(ctx context.Context, query string) (*Listing, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("Wattpad search query is empty")
	}
	u := strings.TrimRight(c.BaseURL, "/") + "/api/v3/stories?query=" + url.QueryEscape(query) + "&limit=" + fmt.Sprint(searchLimit) + "&offset=0"
	return c.fetchSearchURL(ctx, u)
}

func (c *Client) fetchSearchURL(ctx context.Context, raw string) (*Listing, error) {
	body, err := c.get(ctx, raw)
	if err != nil {
		return nil, err
	}
	var response searchResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("decode Wattpad search: %w", err)
	}
	out := &Listing{URL: raw, Total: response.Total, NextURL: response.NextURL, Works: make([]Story, 0, len(response.Stories))}
	for _, story := range response.Stories {
		out.Works = append(out.Works, convertStory(story))
	}
	if out.Total == 0 {
		out.Total = len(out.Works)
	}
	return out, nil
}

func (c *Client) FetchStory(ctx context.Context, raw string) (*Story, error) {
	id := storyIDFromRaw(raw)
	if id == "" {
		return nil, fmt.Errorf("not a Wattpad story URL")
	}
	body, err := c.get(ctx, strings.TrimRight(c.BaseURL, "/")+"/api/v3/stories/"+url.PathEscape(id))
	if err != nil {
		return nil, err
	}
	var api apiStory
	if err := json.Unmarshal(body, &api); err != nil {
		return nil, fmt.Errorf("decode Wattpad story: %w", err)
	}
	story := convertStory(api)
	return &story, nil
}

func storyIDFromRaw(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if allDigits(raw) {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return storyID(u)
}

func storyID(u *url.URL) string {
	if u == nil {
		return ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	for _, part := range parts {
		id := strings.SplitN(part, "-", 2)[0]
		if allDigits(id) {
			return id
		}
	}
	return ""
}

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

func convertStory(api apiStory) Story {
	story := Story{
		ID: api.ID, URL: api.URL, Title: api.Title, Author: api.User.Name,
		AuthorURL: strings.TrimRight(BaseURL, "/") + "/user/" + url.PathEscape(api.User.Name),
		Summary:   api.Description, CoverURL: api.Cover, Tags: api.Tags, CategoryIDs: api.Categories,
		Language: api.Language.Name, Length: api.Length, Parts: api.Parts, PartCount: api.NumParts,
		Completed: api.Completed, Mature: api.Mature, Reads: api.ReadCount, Votes: api.VoteCount,
		Comments: api.CommentCount, Published: api.CreateDate, Updated: api.ModifyDate,
	}
	if story.URL == "" && story.ID != "" {
		story.URL = strings.TrimRight(BaseURL, "/") + "/story/" + story.ID
	}
	for _, id := range api.Categories {
		if name, ok := categoryNames[id]; ok {
			story.Categories = append(story.Categories, name)
		}
	}
	if story.Mature {
		story.Rating = "mature"
	}
	story.Status = "in_progress"
	if story.Completed {
		story.Status = "complete"
	}
	return story
}

func (c *Client) FetchChapter(ctx context.Context, partID int64) (string, error) {
	body, err := c.get(ctx, strings.TrimRight(c.BaseURL, "/")+"/apiv2/storytext?id="+fmt.Sprintf("%d", partID))
	if err != nil {
		return "", err
	}
	return sanitizeChapter(string(body)), nil
}

func sanitizeChapter(raw string) string {
	doc, err := nethtml.Parse(bytes.NewReader([]byte("<div id=\"__wattpad_root\">" + raw + "</div>")))
	if err != nil {
		return raw
	}
	root := findHTMLID(doc, "__wattpad_root")
	if root == nil {
		return raw
	}
	var clean func(*nethtml.Node)
	clean = func(n *nethtml.Node) {
		for c := n.FirstChild; c != nil; {
			next := c.NextSibling
			if c.Type == nethtml.ElementNode && (c.Data == "script" || c.Data == "style" || c.Data == "iframe" || c.Data == "object" || c.Data == "embed") {
				n.RemoveChild(c)
			} else {
				clean(c)
			}
			c = next
		}
	}
	clean(root)
	var b bytes.Buffer
	for c := root.FirstChild; c != nil; c = c.NextSibling {
		_ = nethtml.Render(&b, c)
	}
	return b.String()
}

func findHTMLID(root *nethtml.Node, id string) *nethtml.Node {
	if root == nil {
		return nil
	}
	if root.Type == nethtml.ElementNode {
		for _, a := range root.Attr {
			if a.Key == "id" && a.Val == id {
				return root
			}
		}
	}
	for c := root.FirstChild; c != nil; c = c.NextSibling {
		if found := findHTMLID(c, id); found != nil {
			return found
		}
	}
	return nil
}

func (c *Client) GetImage(ctx context.Context, rawURL string) ([]byte, string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return nil, "", fmt.Errorf("empty Wattpad image URL")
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
	req.Header.Set("User-Agent", c.UA)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("Wattpad image returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, "", err
	}
	return body, http.DetectContentType(body), nil
}
