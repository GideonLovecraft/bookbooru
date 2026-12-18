package ffn

import (
	"bytes"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	nethtml "golang.org/x/net/html"
)

var (
	ffnIDRE   = regexp.MustCompile(`/s/(\d+)`)
	intRE     = regexp.MustCompile(`[\d,]+`)
	ffnGenres = map[string]bool{"Adventure": true, "Angst": true, "Crime": true, "Drama": true, "Family": true, "Fantasy": true, "Friendship": true, "General": true, "Horror": true, "Humor": true, "Hurt/Comfort": true, "Mystery": true, "Parody": true, "Poetry": true, "Romance": true, "Sci-Fi": true, "Spiritual": true, "Supernatural": true, "Suspense": true, "Tragedy": true, "Western": true}
	metaKeyRE = regexp.MustCompile(`(?i)^(chapters|words|reviews|favs|follows|updated|published|id|status|rated):`)
)

func attr(n *nethtml.Node, key string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			return a.Val
		}
	}
	return ""
}

func hasClass(n *nethtml.Node, names ...string) bool {
	if n == nil || n.Type != nethtml.ElementNode {
		return false
	}
	for _, have := range strings.Fields(attr(n, "class")) {
		for _, want := range names {
			if have == want {
				return true
			}
		}
	}
	return false
}

func walk(n *nethtml.Node, fn func(*nethtml.Node) bool) {
	if n == nil {
		return
	}
	if !fn(n) {
		return
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c, fn)
	}
}

func findAll(root *nethtml.Node, pred func(*nethtml.Node) bool) []*nethtml.Node {
	var out []*nethtml.Node
	walk(root, func(n *nethtml.Node) bool {
		if pred(n) {
			out = append(out, n)
		}
		return true
	})
	return out
}

func findFirst(root *nethtml.Node, pred func(*nethtml.Node) bool) *nethtml.Node {
	var out *nethtml.Node
	walk(root, func(n *nethtml.Node) bool {
		if out != nil {
			return false
		}
		if pred(n) {
			out = n
			return false
		}
		return true
	})
	return out
}

func isElem(n *nethtml.Node) bool   { return n != nil && n.Type == nethtml.ElementNode }
func isAnchor(n *nethtml.Node) bool { return isElem(n) && n.Data == "a" }

func textOf(n *nethtml.Node) string {
	if n == nil {
		return ""
	}
	var b strings.Builder
	walk(n, func(c *nethtml.Node) bool {
		switch c.Type {
		case nethtml.TextNode:
			b.WriteString(c.Data)
		case nethtml.ElementNode:
			switch c.Data {
			case "script", "style", "noscript":
				return false
			}
		}
		return true
	})
	return strings.Join(strings.Fields(b.String()), " ")
}

func innerHTML(n *nethtml.Node) string {
	if n == nil {
		return ""
	}
	var b bytes.Buffer
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		_ = nethtml.Render(&b, c)
	}
	return b.String()
}

func resolve(baseURL, href string) string {
	href = strings.TrimSpace(href)
	if href == "" {
		return ""
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return href
	}
	ref, err := url.Parse(href)
	if err != nil {
		return href
	}
	return base.ResolveReference(ref).String()
}

func byID(root *nethtml.Node, id string) *nethtml.Node {
	return findFirst(root, func(n *nethtml.Node) bool {
		return isElem(n) && attr(n, "id") == id
	})
}

func byClass(root *nethtml.Node, class string) *nethtml.Node {
	return findFirst(root, func(n *nethtml.Node) bool { return hasClass(n, class) })
}

func parseNumber(raw string) int {
	m := intRE.FindString(raw)
	if m == "" {
		return 0
	}
	n, _ := strconv.Atoi(strings.ReplaceAll(m, ",", ""))
	return n
}

// ParseListing reads search/category/author result cards. FFN uses z-list cards
// on both search and listing pages.
func ParseListing(pageURL string, body []byte) (*Listing, error) {
	doc, err := nethtml.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	page := &Listing{URL: pageURL, Page: 1, Works: []Story{}}
	if u, err := url.Parse(pageURL); err == nil {
		if n, _ := strconv.Atoi(u.Query().Get("p")); n > 0 {
			page.Page = n
		}
	}
	seen := map[int64]bool{}
	for _, card := range findAll(doc, func(n *nethtml.Node) bool { return hasClass(n, "z-list") }) {
		titleLink := findFirst(card, func(n *nethtml.Node) bool { return isAnchor(n) && hasClass(n, "stitle") })
		if titleLink == nil {
			continue
		}
		href := resolve(pageURL, attr(titleLink, "href"))
		m := ffnIDRE.FindStringSubmatch(href)
		if len(m) != 2 {
			continue
		}
		id, _ := strconv.ParseInt(m[1], 10, 64)
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		w := Story{ID: id, URL: strings.TrimRight(BaseURL, "/") + "/s/" + strconv.FormatInt(id, 10) + "/1/", Title: textOf(titleLink)}
		if w.Title == "" {
			w.Title = "Untitled FFN story"
		}
		if author := findFirst(card, func(n *nethtml.Node) bool {
			return isAnchor(n) && strings.Contains(attr(n, "href"), "/u/")
		}); author != nil {
			w.Author = textOf(author)
			w.AuthorURL = resolve(pageURL, attr(author, "href"))
		}
		info := ""
		if gray := byClass(card, "xgray"); gray != nil {
			info = textOf(gray)
		}
		w.ChapterCount = parseStat(info, `(?i)Chapters:\s*([\d,]+)`)
		w.Words = parseStat(info, `(?i)Words:\s*([\d,]+)`)
		w.Updated = parseMetaValue(info, "Updated")
		page.Works = append(page.Works, w)
	}
	for _, a := range findAll(doc, isAnchor) {
		href := resolve(pageURL, attr(a, "href"))
		if href == "" {
			continue
		}
		label := strings.ToLower(textOf(a))
		switch {
		case strings.Contains(label, "next") && page.NextURL == "":
			page.NextURL = href
		case strings.Contains(label, "prev") && page.PrevURL == "":
			page.PrevURL = href
		}
	}
	if plain := textOf(doc); page.Total == 0 {
		if m := regexp.MustCompile(`(?i)([\d,]+)\s+(?:stories|results|works)\b`).FindStringSubmatch(plain); len(m) == 2 {
			page.Total = parseNumber(m[1])
		}
	}
	if page.Total == 0 {
		page.Total = len(page.Works)
	}
	return page, nil
}

// StoryIDFromURL extracts the FFN story number from /s/<id>/... links.
func StoryIDFromURL(raw string) int64 {
	m := ffnIDRE.FindStringSubmatch(raw)
	if len(m) != 2 {
		return 0
	}
	id, _ := strconv.ParseInt(m[1], 10, 64)
	return id
}

func parseStat(raw, pattern string) int {
	m := regexp.MustCompile(pattern).FindStringSubmatch(raw)
	if len(m) != 2 {
		return 0
	}
	return parseNumber(m[1])
}

func parseMetaValue(meta, key string) string {
	for _, part := range strings.Split(meta, " - ") {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(part)), strings.ToLower(key)+":") {
			return strings.TrimSpace(part[len(key)+1:])
		}
	}
	return ""
}

// ParseStory extracts metadata, tags, chapter list and cover from an FFN story
// page. The first chapter is usually the page that was fetched.
func ParseStory(pageURL string, body []byte) (*Story, error) {
	doc, err := nethtml.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	// The story page is replaced by an error page for missing works.
	if strings.Contains(textOf(doc), "Story Not Found") || strings.Contains(textOf(doc), "Unable to locate story") {
		return nil, fmt.Errorf("FanFiction.net story not found")
	}
	baseURL := pageURL
	if canonical := findFirst(doc, func(n *nethtml.Node) bool {
		return isElem(n) && n.Data == "link" && strings.EqualFold(attr(n, "rel"), "canonical")
	}); canonical != nil {
		if href := resolve(pageURL, attr(canonical, "href")); href != "" {
			baseURL = href
		}
	}
	m := ffnIDRE.FindStringSubmatch(baseURL)
	if len(m) != 2 {
		m = ffnIDRE.FindStringSubmatch(pageURL)
	}
	if len(m) != 2 {
		return nil, fmt.Errorf("not a FanFiction.net story URL")
	}
	id, _ := strconv.ParseInt(m[1], 10, 64)
	w := Story{ID: id, URL: strings.TrimRight(BaseURL, "/") + "/s/" + m[1] + "/1/"}

	profile := byID(doc, "profile_top")
	if profile == nil {
		profile = doc
	}
	if title := findFirst(profile, func(n *nethtml.Node) bool {
		return isElem(n) && n.Data == "b" && hasClass(n, "xcontrast_txt")
	}); title != nil {
		w.Title = textOf(title)
	}
	if w.Title == "" {
		if title := findFirst(doc, func(n *nethtml.Node) bool {
			return isElem(n) && n.Data == "b" && hasClass(n, "xcontrast_txt")
		}); title != nil {
			w.Title = textOf(title)
		}
	}
	if w.Title == "" {
		w.Title = "Untitled FFN story"
	}
	if author := findFirst(profile, func(n *nethtml.Node) bool {
		return isAnchor(n) && strings.Contains(attr(n, "href"), "/u/")
	}); author != nil {
		w.Author = textOf(author)
		w.AuthorURL = resolve(baseURL, attr(author, "href"))
	}
	if summary := findFirst(profile, func(n *nethtml.Node) bool {
		return isElem(n) && n.Data == "div" && strings.Contains(strings.ReplaceAll(strings.ToLower(attr(n, "style")), " ", ""), "margin-top:2px")
	}); summary != nil {
		w.Summary = textOf(summary)
	}
	if w.Summary == "" {
		if summary := findFirst(profile, func(n *nethtml.Node) bool {
			return isElem(n) && n.Data == "div" && hasClass(n, "xcontrast_txt")
		}); summary != nil {
			w.Summary = textOf(summary)
		}
	}
	if cover := findFirst(profile, func(n *nethtml.Node) bool {
		return isElem(n) && n.Data == "img" && hasClass(n, "cimage")
	}); cover != nil {
		w.CoverURL = resolve(baseURL, cmpAttr(cover, "data-original", "src"))
		if strings.Contains(w.CoverURL, "/static/images/d_60_90.jpg") {
			w.CoverURL = ""
		}
	}
	if rating := findFirst(doc, func(n *nethtml.Node) bool {
		return isAnchor(n) && strings.Contains(attr(n, "href"), "fictionratings.com")
	}); rating != nil {
		w.Rating = strings.TrimSpace(strings.TrimPrefix(textOf(rating), "Fiction "))
	}
	if links := byID(doc, "pre_story_links"); links != nil {
		if anchors := findAll(links, func(n *nethtml.Node) bool {
			return isAnchor(n) && hasClass(n, "xcontrast_txt")
		}); len(anchors) > 0 {
			category := textOf(anchors[len(anchors)-1])
			category = strings.TrimSuffix(category, " Crossover")
			for _, part := range strings.Split(category, " + ") {
				if part = strings.TrimSpace(part); part != "" {
					w.Fandoms = append(w.Fandoms, part)
				}
			}
		}
	}
	metaNode := findFirst(profile, func(n *nethtml.Node) bool {
		return isElem(n) && hasClass(n, "xgray")
	})
	meta := ""
	if metaNode != nil {
		meta = textOf(metaNode)
	}
	parseFFNMeta(&w, meta)
	if chapterSelect := findFirst(doc, func(n *nethtml.Node) bool {
		if !isElem(n) || n.Data != "select" {
			return false
		}
		return attr(n, "name") == "chapter" || attr(n, "id") == "chap_select" || attr(n, "id") == "jump"
	}); chapterSelect != nil {
		for _, option := range findAll(chapterSelect, func(n *nethtml.Node) bool {
			return isElem(n) && n.Data == "option"
		}) {
			number, _ := strconv.Atoi(strings.TrimSpace(attr(option, "value")))
			if number <= 0 {
				continue
			}
			w.Chapters = append(w.Chapters, Chapter{
				Number: number,
				Title:  textOf(option),
				URL:    strings.TrimRight(BaseURL, "/") + "/s/" + m[1] + "/" + strconv.Itoa(number) + "/",
			})
		}
	}
	w.ChapterCount = len(w.Chapters)
	if w.ChapterCount == 0 {
		w.Chapters = []Chapter{{Number: 1, URL: w.URL}}
		w.ChapterCount = 1
	}
	return &w, nil
}

func cmpAttr(n *nethtml.Node, keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(attr(n, key)); value != "" {
			return value
		}
	}
	return ""
}

func parseFFNMeta(w *Story, meta string) {
	if meta == "" {
		return
	}
	parts := strings.Split(meta, " - ")
	if len(parts) > 0 && strings.HasPrefix(parts[0], "Rated:") {
		parts = parts[1:]
	}
	if len(parts) == 0 {
		return
	}
	w.Language = strings.TrimSpace(parts[0])
	parts = parts[1:]
	if len(parts) > 0 {
		genres := strings.Split(strings.ReplaceAll(parts[0], "Hurt/Comfort", "Hurt-Comfort"), "/")
		ok := true
		for i, genre := range genres {
			genre = strings.TrimSpace(genre)
			if genre == "Hurt-Comfort" {
				genre = "Hurt/Comfort"
			}
			if !ffnGenres[genre] {
				ok = false
				break
			}
			genres[i] = genre
		}
		if ok {
			w.Genres = genres
			parts = parts[1:]
		}
	}
	var characterParts []string
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		lower := strings.ToLower(part)
		if strings.HasPrefix(lower, "status:") {
			if strings.Contains(lower, "complete") {
				w.Status = "complete"
			} else {
				w.Status = "in_progress"
			}
			continue
		}
		if metaKeyRE.MatchString(part) {
			key, value, _ := strings.Cut(part, ":")
			value = strings.TrimSpace(value)
			switch strings.ToLower(key) {
			case "words":
				w.Words = parseNumber(value)
			case "reviews":
				w.Reviews = parseNumber(value)
			case "favs":
				w.Favs = parseNumber(value)
			case "follows":
				w.Follows = parseNumber(value)
			case "updated":
				w.Updated = value
			case "published":
				w.Published = value
			case "chapters":
				w.ChapterCount = parseNumber(value)
			case "rated":
				if w.Rating == "" {
					w.Rating = strings.TrimSpace(strings.TrimPrefix(value, "Fiction "))
				}
			}
			continue
		}
		characterParts = append(characterParts, part)
	}
	// Pairings are written [A, B] in the character list. The prose after the
	// brackets (if any) is the remaining cast.
	rawChars := strings.Join(characterParts, " - ")
	for {
		start := strings.IndexByte(rawChars, '[')
		end := strings.IndexByte(rawChars, ']')
		if start < 0 || end < start {
			break
		}
		var names []string
		for _, name := range strings.Split(rawChars[start+1:end], ",") {
			if name = strings.TrimSpace(name); name != "" {
				names = append(names, name)
			}
		}
		if len(names) > 0 {
			w.Relationships = append(w.Relationships, strings.Join(names, "/"))
		}
		rawChars = rawChars[:start] + rawChars[end+1:]
	}
	for _, name := range strings.Split(rawChars, ",") {
		if name = strings.TrimSpace(strings.Trim(name, "[]")); name != "" {
			w.Characters = append(w.Characters, name)
		}
	}
	if w.Status == "" {
		w.Status = "in_progress"
	}
}

func ParseChapter(body []byte) (string, error) {
	doc, err := nethtml.Parse(bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	content := byID(doc, "storytext")
	if content == nil {
		content = byID(doc, "storycontent")
	}
	if content == nil {
		return "", fmt.Errorf("FFN chapter content not found")
	}
	// Remove ads and active content. Keep the chapter markup for EPUB.
	var remove func(*nethtml.Node)
	remove = func(n *nethtml.Node) {
		for c := n.FirstChild; c != nil; {
			next := c.NextSibling
			if isElem(c) && (hasClass(c, "google-auto-placed") || c.Data == "script" || c.Data == "style" || c.Data == "iframe" || c.Data == "object" || c.Data == "embed") {
				n.RemoveChild(c)
			} else {
				remove(c)
			}
			c = next
		}
	}
	remove(content)
	for _, n := range findAll(content, isElem) {
		for i := len(n.Attr) - 1; i >= 0; i-- {
			key := strings.ToLower(n.Attr[i].Key)
			value := strings.ToLower(strings.TrimSpace(n.Attr[i].Val))
			if strings.HasPrefix(key, "on") || ((key == "href" || key == "src") && strings.HasPrefix(value, "javascript:")) {
				n.Attr = append(n.Attr[:i], n.Attr[i+1:]...)
			}
		}
	}
	return innerHTML(content), nil
}
