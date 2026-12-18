package ffn

const BaseURL = "https://www.fanfiction.net"

// Story is an FFN search card or a full story page.
type Story struct {
	ID            int64     `json:"id"`
	URL           string    `json:"url"`
	Title         string    `json:"title"`
	Author        string    `json:"author,omitempty"`
	AuthorURL     string    `json:"author_url,omitempty"`
	Summary       string    `json:"summary,omitempty"`
	Fandoms       []string  `json:"fandoms,omitempty"`
	Genres        []string  `json:"genres,omitempty"`
	Characters    []string  `json:"characters,omitempty"`
	Relationships []string  `json:"relationships,omitempty"`
	Language      string    `json:"language,omitempty"`
	Rating        string    `json:"rating,omitempty"`
	Status        string    `json:"status,omitempty"`
	Words         int       `json:"words,omitempty"`
	ChapterCount  int       `json:"chapter_count,omitempty"`
	Chapters      []Chapter `json:"chapter_list,omitempty"`
	Reviews       int       `json:"reviews,omitempty"`
	Favs          int       `json:"favs,omitempty"`
	Follows       int       `json:"follows,omitempty"`
	Published     string    `json:"published,omitempty"`
	Updated       string    `json:"updated,omitempty"`
	CoverURL      string    `json:"cover_url,omitempty"`
}

type Chapter struct {
	Number int    `json:"number"`
	Title  string `json:"title,omitempty"`
	URL    string `json:"url"`
}

type Listing struct {
	URL     string  `json:"url"`
	Total   int     `json:"total"`
	Page    int     `json:"page"`
	PrevURL string  `json:"prev_url,omitempty"`
	NextURL string  `json:"next_url,omitempty"`
	Works   []Story `json:"works"`
}

// FetchError is a response FFN would not serve to the normal client. The web
// layer uses it to tell the user to connect a real browser session.
type FetchError struct {
	Status    int
	Challenge bool
	Message   string
}

func (e *FetchError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Challenge {
		return "FanFiction.net asked for a browser/Cloudflare check. Connect the FFN browser session and retry."
	}
	return "FanFiction.net returned HTTP " + itoa(e.Status)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
