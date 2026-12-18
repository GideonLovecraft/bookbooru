package ficbook

const BaseURL = "https://ficbook.net"

type Story struct {
	ID            string    `json:"id"`
	URL           string    `json:"url"`
	Title         string    `json:"title"`
	Author        string    `json:"author,omitempty"`
	AuthorURL     string    `json:"author_url,omitempty"`
	Summary       string    `json:"summary,omitempty"`
	CoverURL      string    `json:"cover_url,omitempty"`
	Fandoms       []string  `json:"fandoms,omitempty"`
	Tags          []string  `json:"tags,omitempty"`
	Relationships []string  `json:"relationships,omitempty"`
	Characters    []string  `json:"characters,omitempty"`
	Directions    []string  `json:"directions,omitempty"`
	Rating        string    `json:"rating,omitempty"`
	Status        string    `json:"status,omitempty"`
	Language      string    `json:"language,omitempty"`
	Series        string    `json:"series,omitempty"`
	SeriesIndex   string    `json:"series_index,omitempty"`
	Words         int       `json:"words,omitempty"`
	Pages         int       `json:"pages,omitempty"`
	ChapterCount  int       `json:"chapter_count,omitempty"`
	Chapters      []Chapter `json:"chapter_list,omitempty"`
	Likes         int       `json:"likes,omitempty"`
	Comments      int       `json:"comments,omitempty"`
	Bookmarks     int       `json:"bookmarks,omitempty"`
	Published     string    `json:"published,omitempty"`
	Updated       string    `json:"updated,omitempty"`
}

type Chapter struct {
	Number int    `json:"number"`
	Title  string `json:"title,omitempty"`
	URL    string `json:"url"`
	Date   string `json:"date,omitempty"`
}

type Listing struct {
	URL     string  `json:"url"`
	Total   int     `json:"total"`
	NextURL string  `json:"next_url,omitempty"`
	Works   []Story `json:"works"`
}
