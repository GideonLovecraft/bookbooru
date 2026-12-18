package ao3

import "time"

const BaseURL = "https://archiveofourown.org"

// Work is one AO3 result card or a work page summary.
type Work struct {
	ID            int64    `json:"id"`
	URL           string   `json:"url"`
	Title         string   `json:"title"`
	Authors       []string `json:"authors,omitempty"`
	Fandoms       []string `json:"fandoms,omitempty"`
	Rating        string   `json:"rating,omitempty"`
	Warnings      []string `json:"warnings,omitempty"`
	Categories    []string `json:"categories,omitempty"`
	Relationships []string `json:"relationships,omitempty"`
	Characters    []string `json:"characters,omitempty"`
	Tags          []string `json:"tags,omitempty"`
	Summary       string   `json:"summary,omitempty"`
	Language      string   `json:"language,omitempty"`
	Words         int      `json:"words,omitempty"`
	Chapters      string   `json:"chapters,omitempty"`
	Comments      int      `json:"comments,omitempty"`
	Kudos         int      `json:"kudos,omitempty"`
	Bookmarks     int      `json:"bookmarks,omitempty"`
	Hits          int      `json:"hits,omitempty"`
	Published     string   `json:"published,omitempty"`
	Updated       string   `json:"updated,omitempty"`
	Complete      bool     `json:"complete"`
	Series        []Series `json:"series,omitempty"`
	Formats       []string `json:"formats,omitempty"`
}

type Series struct {
	Title string `json:"title"`
	Index string `json:"index,omitempty"`
	URL   string `json:"url,omitempty"`
}

type SearchPage struct {
	URL     string `json:"url"`
	Total   int    `json:"total"`
	Page    int    `json:"page"`
	PrevURL string `json:"prev_url,omitempty"`
	NextURL string `json:"next_url,omitempty"`
	Works   []Work `json:"works"`
}

type WorkPage struct {
	Work
	Links map[string]string // lowercase format -> absolute AO3 download URL
}

// RateLimitError means AO3 asked us to wait before another request. The
// process-wide client remembers the deadline and refuses early requests, so a
// search click cannot hammer the site.
type RateLimitError struct {
	RetryAfter time.Duration
	// Cached means no request was attempted; the cooldown from an earlier
	// 429 is still active.
	Cached bool
}

func (e *RateLimitError) Error() string {
	d := e.RetryAfter.Round(time.Second)
	if d <= 0 {
		d = 5 * time.Minute
	}
	return "AO3 rate-limited the request; retry in about " + d.String()
}
