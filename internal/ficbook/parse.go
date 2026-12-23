package ficbook

import (
	"bytes"
	"fmt"
	stdhtml "html"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	nethtml "golang.org/x/net/html"
)

var storyPathRE = regexp.MustCompile(`/readfic/([0-9a-zA-Z-]+)`)
var chineseNumberRE = regexp.MustCompile(`([\d\s\x{00a0}]+)\s*(?:слов|слова|слово|страниц|страницы|страница|част|частей|часть|част[а-я]*)`)
var downloadLinkRE = regexp.MustCompile(`(?i)/fanfic_download/[^"'\s]+\.(epub|fb2|pdf|txt)`)

func attr(n *nethtml.Node, key string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			return a.Val
		}
	}
	return ""
}

func hasClass(n *nethtml.Node, class string) bool {
	if n == nil || n.Type != nethtml.ElementNode {
		return false
	}
	for _, c := range strings.Fields(attr(n, "class")) {
		if c == class {
			return true
		}
	}
	return false
}

func classContains(n *nethtml.Node, part string) bool {
	return n != nil && strings.Contains(attr(n, "class"), part)
}

func walk(n *nethtml.Node, fn func(*nethtml.Node) bool) {
	if n == nil || !fn(n) {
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

func isAnchor(n *nethtml.Node) bool {
	return n != nil && n.Type == nethtml.ElementNode && n.Data == "a"
}
func isElem(n *nethtml.Node) bool { return n != nil && n.Type == nethtml.ElementNode }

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
			if c.Data == "script" || c.Data == "style" {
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
	return findFirst(root, func(n *nethtml.Node) bool { return isElem(n) && attr(n, "id") == id })
}

func nextElement(n *nethtml.Node) *nethtml.Node {
	for c := n.NextSibling; c != nil; c = c.NextSibling {
		if c.Type == nethtml.ElementNode {
			return c
		}
	}
	return nil
}

func parseID(href string) string {
	m := storyPathRE.FindStringSubmatch(href)
	if len(m) == 2 {
		return m[1]
	}
	return ""
}

// ParseListing reads search result cards by their /readfic/ links. Ficbook's
// current markup uses whole-card anchors; older list pages still work.
func ParseListing(pageURL string, body []byte) (*Listing, error) {
	doc, err := nethtml.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	page := &Listing{URL: pageURL, Works: []Story{}}
	seen := map[string]bool{}
	for _, a := range findAll(doc, isAnchor) {
		href := resolve(pageURL, attr(a, "href"))
		id := parseID(href)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		title := ""
		if h := findFirst(a, func(n *nethtml.Node) bool {
			return isElem(n) && (n.Data == "h1" || n.Data == "h2" || n.Data == "h3" || n.Data == "h4")
		}); h != nil {
			title = textOf(h)
		}
		if title == "" {
			title = textOf(a)
		}
		if title == "" {
			title = "Ficbook work " + id
		}
		w := Story{ID: id, URL: strings.TrimRight(BaseURL, "/") + "/readfic/" + id, Title: title}
		parseListingCard(&w, listingCard(a), pageURL)
		page.Works = append(page.Works, w)
	}
	page.Total = len(page.Works)
	current := 1
	if raw := queryValue(pageURL, "p"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			current = n
		}
	}
	pagePath := ""
	if u, err := url.Parse(pageURL); err == nil {
		pagePath = strings.TrimRight(u.Path, "/")
	}
	for _, a := range findAll(doc, isAnchor) {
		href := resolve(pageURL, attr(a, "href"))
		u, err := url.Parse(href)
		if err != nil || strings.TrimRight(u.Path, "/") != pagePath || queryValue(href, "p") != strconv.Itoa(current+1) {
			continue
		}
		u.Fragment = ""
		page.NextURL = u.String()
		break
	}
	return page, nil
}

func listingCard(a *nethtml.Node) *nethtml.Node {
	for n := a.Parent; n != nil; n = n.Parent {
		if isElem(n) && (n.Data == "article" || hasClass(n, "fanfic-inline")) {
			return n
		}
	}
	return a
}

func listingInfo(root *nethtml.Node, label string) *nethtml.Node {
	label = strings.ToLower(label)
	for _, dt := range findAll(root, func(n *nethtml.Node) bool { return isElem(n) && n.Data == "dt" }) {
		if strings.Contains(strings.ToLower(textOf(dt)), label) {
			return nextElement(dt)
		}
	}
	return nil
}

func parseListingCard(w *Story, card *nethtml.Node, pageURL string) {
	if a := findFirst(card, func(n *nethtml.Node) bool {
		return isAnchor(n) && strings.Contains(attr(n, "href"), "/authors/")
	}); a != nil {
		w.Author = textOf(a)
		w.AuthorURL = resolve(pageURL, attr(a, "href"))
	}
	if dd := listingInfo(card, "фэндом"); dd != nil {
		for _, a := range findAll(dd, func(n *nethtml.Node) bool {
			return isAnchor(n) && strings.Contains(attr(n, "href"), "/fanfiction/")
		}) {
			addUnique(&w.Fandoms, textOf(a))
		}
	}
	if dd := listingInfo(card, "размер"); dd != nil {
		parseSize(w, textOf(dd))
	}
	if dd := listingInfo(card, "дата обновления"); dd != nil {
		w.Updated = textOf(dd)
	}
	if rating := findFirst(card, func(n *nethtml.Node) bool { return classContains(n, "ds-label-rating") }); rating != nil {
		w.Rating = textOf(rating)
	}
	if status := findFirst(card, func(n *nethtml.Node) bool { return classContains(n, "ds-label-status") }); status != nil {
		if classContains(status, "finished") {
			w.Status = "complete"
		} else {
			w.Status = "in_progress"
		}
	}
	if summary := findFirst(card, func(n *nethtml.Node) bool { return classContains(n, "fanfic-description-text") }); summary != nil {
		w.Summary = textOf(summary)
	}
	if likes := findFirst(card, func(n *nethtml.Node) bool { return classContains(n, "js-like-count") }); likes != nil {
		w.Likes, _ = strconv.Atoi(strings.TrimSpace(textOf(likes)))
	}
	for _, a := range findAll(card, func(n *nethtml.Node) bool {
		return isAnchor(n) && hasClass(n, "tag") && strings.Contains(attr(n, "href"), "/tags/")
	}) {
		addUnique(&w.Tags, textOf(a))
	}
	w.Language = "Russian"
}

func queryValue(raw, key string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Query().Get(key)
}

func stringAt(root *nethtml.Node, tag string) string {
	if n := findFirst(root, func(n *nethtml.Node) bool { return isElem(n) && n.Data == tag }); n != nil {
		return textOf(n)
	}
	return ""
}

// ParseStory reads the current Ficbook work page: labels are Russian, but
// tag names are kept in their original language.
func ParseStory(pageURL string, body []byte) (*Story, error) {
	doc, err := nethtml.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	w := Story{URL: pageURL, Title: stringAt(doc, "h1")}
	w.ID = parseID(pageURL)
	if w.ID == "" {
		w.ID = parseID(attr(findFirst(doc, func(n *nethtml.Node) bool {
			return isAnchor(n) && strings.Contains(attr(n, "href"), "/readfic/")
		}), "href"))
	}
	if w.Title == "" {
		w.Title = stringAt(doc, "h1")
	}
	if w.Title == "" {
		return nil, fmt.Errorf("ficbook work title not found")
	}
	if w.ID != "" {
		w.URL = strings.TrimRight(BaseURL, "/") + "/readfic/" + w.ID
	}
	if a := findFirst(doc, func(n *nethtml.Node) bool {
		return isAnchor(n) && attr(n, "itemprop") == "author"
	}); a != nil {
		w.Author = textOf(a)
		w.AuthorURL = resolve(pageURL, attr(a, "href"))
	}
	if d := findFirst(doc, func(n *nethtml.Node) bool {
		return isElem(n) && attr(n, "itemprop") == "description"
	}); d != nil {
		w.Summary = textOf(d)
	}
	if c := findFirst(doc, func(n *nethtml.Node) bool {
		return isElem(n) && n.Data == "fanfic-cover"
	}); c != nil {
		w.CoverURL = attr(c, "src-original")
	}
	if w.CoverURL == "" {
		if meta := findFirst(doc, func(n *nethtml.Node) bool {
			return isElem(n) && n.Data == "meta" && attr(n, "property") == "og:image"
		}); meta != nil {
			w.CoverURL = attr(meta, "content")
		}
	}
	info := findFirst(doc, func(n *nethtml.Node) bool { return isElem(n) && n.Data == "section" && hasClass(n, "chapter-info") })
	if info != nil {
		for _, a := range findAll(info, isAnchor) {
			if strings.Contains(attr(a, "href"), "/fanfiction/") {
				addUnique(&w.Fandoms, textOf(a))
			}
			if strings.Contains(attr(a, "href"), "/tags/") {
				addUnique(&w.Tags, textOf(a))
			}
		}
	}
	if rating := findFirst(doc, func(n *nethtml.Node) bool { return classContains(n, "ds-label-rating") }); rating != nil {
		w.Rating = textOf(rating)
	}
	if status := findFirst(doc, func(n *nethtml.Node) bool { return classContains(n, "ds-label-status") }); status != nil {
		if classContains(status, "finished") {
			w.Status = "complete"
		} else {
			w.Status = "in_progress"
		}
	}
	if direction := findFirst(doc, func(n *nethtml.Node) bool {
		return classContains(n, "direction")
	}); direction != nil {
		if text := textOf(direction); text != "" {
			w.Directions = append(w.Directions, text)
		}
	}
	if pairLabel := findFirst(doc, func(n *nethtml.Node) bool {
		return isElem(n) && n.Data == "strong" && strings.Contains(textOf(n), "Пэйринг и персонажи")
	}); pairLabel != nil {
		if container := nextElement(pairLabel); container != nil {
			for _, a := range findAll(container, func(n *nethtml.Node) bool {
				return isAnchor(n) && strings.Contains(attr(n, "href"), "/pairings/")
			}) {
				name := textOf(a)
				if name == "" {
					continue
				}
				if classContains(a, "pairing-highlight") {
					addUnique(&w.Relationships, name)
					for _, char := range strings.Split(name, "/") {
						addUnique(&w.Characters, strings.TrimSpace(char))
					}
				} else {
					addUnique(&w.Characters, name)
				}
			}
		}
	}
	if seriesLabel := findFirst(doc, func(n *nethtml.Node) bool {
		return isElem(n) && n.Data == "strong" && strings.Contains(textOf(n), "Серия:")
	}); seriesLabel != nil {
		if container := nextElement(seriesLabel); container != nil {
			if a := findFirst(container, isAnchor); a != nil {
				w.Series = textOf(a)
			}
		}
	}
	if sizeLabel := findFirst(doc, func(n *nethtml.Node) bool {
		return isElem(n) && n.Data == "strong" && strings.Contains(textOf(n), "Размер:")
	}); sizeLabel != nil {
		if container := nextElement(sizeLabel); container != nil {
			parseSize(&w, textOf(container))
		}
	}
	if chapters := findFirst(doc, func(n *nethtml.Node) bool {
		return isElem(n) && n.Data == "ul" && hasClass(n, "list-of-fanfic-parts")
	}); chapters != nil {
		for i, li := range findAll(chapters, func(n *nethtml.Node) bool {
			return isElem(n) && n.Data == "li" && hasClass(n, "part")
		}) {
			a := findFirst(li, func(n *nethtml.Node) bool {
				return isAnchor(n) && strings.Contains(attr(n, "href"), "/readfic/")
			})
			if a == nil {
				continue
			}
			chapterURL := resolve(pageURL, attr(a, "href"))
			title := textOf(findFirst(li, func(n *nethtml.Node) bool {
				return isElem(n) && (n.Data == "h2" || n.Data == "h3" || n.Data == "h4")
			}))
			if title == "" {
				title = textOf(a)
			}
			date := ""
			if span := findFirst(li, func(n *nethtml.Node) bool {
				return isElem(n) && n.Data == "span" && attr(n, "title") != ""
			}); span != nil {
				date = attr(span, "title")
			}
			w.Chapters = append(w.Chapters, Chapter{Number: i + 1, Title: title, URL: chapterURL, Date: date})
		}
	}
	if len(w.Chapters) == 0 {
		w.Chapters = []Chapter{{Number: 1, URL: pageURL}}
	}
	w.ChapterCount = len(w.Chapters)
	w.Language = "Russian"
	if w.Status == "" {
		w.Status = "in_progress"
	}
	if w.Published == "" {
		for _, c := range w.Chapters {
			if c.Date != "" {
				w.Published = c.Date
				break
			}
		}
	}
	for _, c := range w.Chapters {
		if c.Date != "" {
			w.Updated = c.Date
		}
	}
	return &w, nil
}

func addUnique(dst *[]string, value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}
	for _, have := range *dst {
		if strings.EqualFold(have, value) {
			return
		}
	}
	*dst = append(*dst, value)
}

func parseIntText(s string) int {
	s = strings.Map(func(r rune) rune {
		if r == ' ' || r == '\u00a0' || r == '\t' {
			return -1
		}
		return r
	}, s)
	s = strings.TrimRight(s, ",")
	n, _ := strconv.Atoi(s)
	return n
}

func parseSize(w *Story, text string) {
	for _, m := range chineseNumberRE.FindAllStringSubmatch(text, -1) {
		num := parseIntText(m[1])
		if num == 0 {
			continue
		}
		full := strings.ToLower(m[0])
		switch {
		case strings.Contains(full, "слов"):
			w.Words = num
		case strings.Contains(full, "страниц"):
			w.Pages = num
		case strings.Contains(full, "част"):
			w.ChapterCount = num
		}
	}
}

func ParseChapter(body []byte) (string, error) {
	doc, err := nethtml.Parse(bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	content := byID(doc, "content")
	if content == nil {
		content = findFirst(doc, func(n *nethtml.Node) bool { return classContains(n, "public_beta_disabled") })
	}
	if content == nil {
		return "", fmt.Errorf("ficbook chapter content not found")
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
	clean(content)
	return innerHTML(content), nil
}

func downloadLinks(body []byte) map[string]string {
	if strings.Contains(string(body), `:can-download="false"`) {
		return map[string]string{}
	}
	text := strings.ReplaceAll(stdhtml.UnescapeString(string(body)), `\/`, "/")
	links := map[string]string{}
	for _, m := range downloadLinkRE.FindAllStringSubmatch(text, -1) {
		if len(m) == 2 {
			links[strings.ToLower(m[1])] = strings.TrimRight(BaseURL, "/") + m[0]
		}
	}
	return links
}
