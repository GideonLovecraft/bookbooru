package wattpad

type Story struct {
	ID          string   `json:"id"`
	URL         string   `json:"url"`
	Title       string   `json:"title"`
	Author      string   `json:"author,omitempty"`
	AuthorURL   string   `json:"author_url,omitempty"`
	Summary     string   `json:"description,omitempty"`
	CoverURL    string   `json:"cover,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Categories  []string `json:"categories,omitempty"`
	CategoryIDs []int    `json:"-"`
	Language    string   `json:"language,omitempty"`
	Length      int      `json:"length,omitempty"`
	Parts       []Part   `json:"parts,omitempty"`
	PartCount   int      `json:"numParts,omitempty"`
	Completed   bool     `json:"completed,omitempty"`
	Mature      bool     `json:"mature,omitempty"`
	Reads       int      `json:"readCount,omitempty"`
	Votes       int      `json:"voteCount,omitempty"`
	Comments    int      `json:"commentCount,omitempty"`
	Published   string   `json:"createDate,omitempty"`
	Updated     string   `json:"modifyDate,omitempty"`
	Rating      string   `json:"rating,omitempty"`
	Status      string   `json:"status,omitempty"`
}

type Part struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

type Listing struct {
	URL     string  `json:"url"`
	Total   int     `json:"total"`
	Page    int     `json:"page,omitempty"`
	PrevURL string  `json:"prev_url,omitempty"`
	NextURL string  `json:"next_url,omitempty"`
	Works   []Story `json:"works"`
}

type apiUser struct {
	Name string `json:"name"`
}

type apiLanguage struct {
	Name string `json:"name"`
}

type apiStory struct {
	ID           string      `json:"id"`
	URL          string      `json:"url"`
	Title        string      `json:"title"`
	User         apiUser     `json:"user"`
	Description  string      `json:"description"`
	Cover        string      `json:"cover"`
	Tags         []string    `json:"tags"`
	Categories   []int       `json:"categories"`
	Language     apiLanguage `json:"language"`
	Length       int         `json:"length"`
	Parts        []Part      `json:"parts"`
	NumParts     int         `json:"numParts"`
	Completed    bool        `json:"completed"`
	Mature       bool        `json:"mature"`
	ReadCount    int         `json:"readCount"`
	VoteCount    int         `json:"voteCount"`
	CommentCount int         `json:"commentCount"`
	CreateDate   string      `json:"createDate"`
	ModifyDate   string      `json:"modifyDate"`
}

type searchResponse struct {
	Stories []apiStory `json:"stories"`
	Total   int        `json:"total"`
	NextURL string     `json:"nextUrl"`
}

var categoryNames = map[int]string{
	1: "Teen Fiction", 2: "Poetry", 3: "Fantasy", 4: "Romance", 5: "Science Fiction",
	6: "Fanfiction", 7: "Humor", 8: "Mystery Thriller", 9: "Horror", 10: "Classics",
	11: "Adventure", 12: "Paranormal", 13: "Spiritual", 14: "Action", 16: "Non-Fiction",
	17: "Short Story", 18: "Vampire", 19: "Random", 21: "General Fiction",
	22: "Werewolf", 23: "Historical Fiction", 24: "ChickLit",
}
