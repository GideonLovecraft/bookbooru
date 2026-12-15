// Package ranobelib is the in-app RanobeLIB source adapter: API client,
// browser OAuth, chapter rendering and EPUB generation.
package ranobelib

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

const (
	SiteURL    = "https://ranobelib.me"
	DefaultAPI = "https://api.cdnlibs.org/api"
)

type Named struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Person struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	RusName string `json:"rus_name"`
	AltName string `json:"alt_name"`
}

type Team struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Label struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
}

type Age struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
}

type Cover struct {
	Default   string `json:"default"`
	MD        string `json:"md"`
	Thumbnail string `json:"thumbnail"`
}

type Novel struct {
	ID                int64           `json:"id"`
	Name              string          `json:"name"`
	RusName           string          `json:"rus_name"`
	EngName           string          `json:"eng_name"`
	Slug              string          `json:"slug"`
	SlugURL           string          `json:"slug_url"`
	Cover             Cover           `json:"cover"`
	AgeRestriction    *Age            `json:"ageRestriction"`
	Summary           json.RawMessage `json:"summary"`
	IsLicensed        bool            `json:"is_licensed"`
	Teams             []Team          `json:"teams"`
	Genres            []Named         `json:"genres"`
	Tags              []Named         `json:"tags"`
	Publisher         []Named         `json:"publisher"`
	Authors           []Person        `json:"authors"`
	Artists           []Person        `json:"artists"`
	Format            []Named         `json:"format"`
	Status            *Label          `json:"status"`
	ReleaseDateString string          `json:"releaseDateString"`
	Language          string          `json:"language"`
}

func (n *Novel) Title() string {
	for _, v := range []string{n.RusName, n.EngName, n.Name} {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return "RanobeLIB " + n.SlugURL
}

func (n *Novel) Author() string {
	var names []string
	seen := map[string]bool{}
	for _, a := range n.Authors {
		name := strings.TrimSpace(a.RusName)
		if name == "" {
			name = strings.TrimSpace(a.Name)
		}
		if name == "" {
			name = strings.TrimSpace(a.AltName)
		}
		k := strings.ToLower(name)
		if name != "" && !seen[k] {
			seen[k] = true
			names = append(names, name)
		}
	}
	return strings.Join(names, " & ")
}

func (n *Novel) CoverURL() string {
	for _, v := range []string{n.Cover.MD, n.Cover.Default, n.Cover.Thumbnail} {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}

// Tags lists every tag-like value the novel response carries (genres first,
// then user tags), deduplicated by lower-case name.
func (n *Novel) TagNames() []string {
	var out []string
	seen := map[string]bool{}
	add := func(name string) {
		name = strings.TrimSpace(name)
		if k := strings.ToLower(name); name != "" && !seen[k] {
			seen[k] = true
			out = append(out, name)
		}
	}
	for _, g := range n.Genres {
		add(g.Name)
	}
	for _, t := range n.Tags {
		add(t.Name)
	}
	return out
}

func (n *Novel) PublisherName() string {
	var names []string
	for _, p := range n.Publisher {
		if name := strings.TrimSpace(p.Name); name != "" {
			names = append(names, name)
		}
	}
	return strings.Join(names, ", ")
}

func (n *Novel) StatusLabel() string {
	if n.Status == nil {
		return ""
	}
	return strings.TrimSpace(n.Status.Label)
}

func (n *Novel) Year() string {
	return firstYear(n.ReleaseDateString)
}

var yearRe = regexp.MustCompile(`\b(1[5-9]\d{2}|20\d{2})\b`)

func firstYear(s string) string {
	if m := yearRe.FindString(s); m != "" {
		return m
	}
	return ""
}

func NovelURL(slugURL string) string {
	return SiteURL + "/ru/book/" + strings.TrimSpace(slugURL)
}

type Chapter struct {
	ID              int64    `json:"id"`
	Index           int      `json:"index"`
	Volume          string   `json:"volume"`
	Number          string   `json:"number"`
	NumberSecondary string   `json:"number_secondary"`
	Name            string   `json:"name"`
	Branches        []Branch `json:"branches"`
}

type Branch struct {
	BranchID       int64       `json:"branch_id"`
	Teams          []Team      `json:"teams"`
	Moderation     *Label      `json:"moderation"`
	RestrictedView *Restricted `json:"restricted_view"`
}

type Restricted struct {
	IsOpen bool `json:"is_open"`
}

// ValidBranches drops moderator-rejected and restricted branches, matching
// the reference client's chapter filter.
func (c *Chapter) ValidBranches() []Branch {
	var out []Branch
	for _, b := range c.Branches {
		if b.Moderation != nil && b.Moderation.ID == 0 {
			continue
		}
		if b.RestrictedView != nil && !b.RestrictedView.IsOpen {
			continue
		}
		out = append(out, b)
	}
	return out
}

type BranchOption struct {
	ID    int64
	Teams string
	Count int
}

type ChapterContent struct {
	ID          int64           `json:"id"`
	Volume      string          `json:"volume"`
	Number      string          `json:"number"`
	Name        string          `json:"name"`
	BranchID    int64           `json:"branch_id"`
	Teams       []Team          `json:"teams"`
	Content     json.RawMessage `json:"content"`
	Attachments []Attachment    `json:"attachments"`
}

type Attachment struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	OriginalURL string `json:"originalUrl"`
	Extension   string `json:"extension"`
}

type ChapterKey struct {
	Volume string `json:"volume"`
	Number string `json:"number"`
}

// BranchOptions aggregates translation branches across chapters.
func BranchOptions(chapters []Chapter) []BranchOption {
	type acc struct {
		id    int64
		teams []string
		seen  map[string]bool
		count int
	}
	byID := map[int64]*acc{}
	var order []int64
	for _, ch := range chapters {
		for _, b := range ch.ValidBranches() {
			a := byID[b.BranchID]
			if a == nil {
				a = &acc{id: b.BranchID, seen: map[string]bool{}}
				byID[b.BranchID] = a
				order = append(order, b.BranchID)
			}
			a.count++
			for _, t := range b.Teams {
				name := strings.TrimSpace(t.Name)
				if name != "" && !a.seen[strings.ToLower(name)] {
					a.seen[strings.ToLower(name)] = true
					a.teams = append(a.teams, name)
				}
			}
		}
	}
	out := make([]BranchOption, 0, len(order))
	for _, id := range order {
		a := byID[id]
		teams := strings.Join(a.teams, ", ")
		if teams == "" {
			teams = "Branch " + strconvI64(id)
		}
		out = append(out, BranchOption{ID: id, Teams: teams, Count: a.count})
	}
	return out
}

func strconvI64(v int64) string {
	return strconv.FormatInt(v, 10)
}
