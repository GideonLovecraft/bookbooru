package ao3

import (
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

var (
	workIDClass = regexp.MustCompile(`\bwork-(\d+)\b`)
	workIDID    = regexp.MustCompile(`\bwork_(\d+)\b`)
	foundRE     = regexp.MustCompile(`(?i)\b([\d,]+)\s+Found\b`)
	ofWorksRE   = regexp.MustCompile(`(?i)\bof\s+([\d,]+)\s+(?:Works|Bookmarks|Series)\b`)
	seriesRE    = regexp.MustCompile(`(?i)Part\s+([0-9.]+)\s+of\s+(.+)`)
)

var (
	ErrLoginRequired = errors.New("this AO3 work requires login")
	ErrDeleted       = errors.New("this AO3 work was deleted")
	ErrHidden        = errors.New("this AO3 work is hidden in a collection")
)

func isElement(n *html.Node) bool { return n != nil && n.Type == html.ElementNode }

func classList(n *html.Node) []string {
	if !isElement(n) {
		return nil
	}
	return strings.Fields(attr(n, "class"))
}

func hasClass(n *html.Node, names ...string) bool {
	for _, c := range classList(n) {
		for _, want := range names {
			if c == want {
				return true
			}
		}
	}
	return false
}

func attr(n *html.Node, key string) string {
	if n == nil {
		return ""
	}
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func walk(n *html.Node, fn func(*html.Node)) {
	if n == nil {
		return
	}
	fn(n)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c, fn)
	}
}

func findAll(root *html.Node, pred func(*html.Node) bool) []*html.Node {
	var out []*html.Node
	walk(root, func(n *html.Node) {
		if isElement(n) && pred(n) {
			out = append(out, n)
		}
	})
	return out
}

func findFirst(root *html.Node, pred func(*html.Node) bool) *html.Node {
	var found *html.Node
	walk(root, func(n *html.Node) {
		if found == nil && isElement(n) && pred(n) {
			found = n
		}
	})
	return found
}

func textOf(n *html.Node) string {
	if n == nil {
		return ""
	}
	var b strings.Builder
	var visit func(*html.Node)
	visit = func(x *html.Node) {
		switch x.Type {
		case html.TextNode:
			b.WriteString(x.Data)
		case html.ElementNode:
			if x.Data == "script" || x.Data == "style" {
				return
			}
			for c := x.FirstChild; c != nil; c = c.NextSibling {
				visit(c)
			}
		default:
			for c := x.FirstChild; c != nil; c = c.NextSibling {
				visit(c)
			}
		}
	}
	visit(n)
	return strings.Join(strings.Fields(b.String()), " ")
}

func isAnchor(n *html.Node) bool { return isElement(n) && n.Data == "a" }

func resolveLink(base *url.URL, href string) string {
	if base == nil || href == "" {
		return ""
	}
	u, err := url.Parse(href)
	if err != nil {
		return ""
	}
	return base.ResolveReference(u).String()
}

func addUnique(dst *[]string, values ...string) {
	seen := make(map[string]bool, len(*dst))
	for _, v := range *dst {
		seen[strings.ToLower(v)] = true
	}
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v == "" || seen[strings.ToLower(v)] {
			continue
		}
		seen[strings.ToLower(v)] = true
		*dst = append(*dst, v)
	}
}

// collectClassTexts returns the text of anchors inside elements with one of
// the classes (or the element text when it has no anchors).
func collectClassTexts(root *html.Node, classes ...string) []string {
	var out []string
	for _, n := range findAll(root, func(n *html.Node) bool { return hasClass(n, classes...) }) {
		if n.Data == "dt" {
			continue
		}
		anchors := findAll(n, isAnchor)
		if len(anchors) > 0 {
			for _, a := range anchors {
				addUnique(&out, textOf(a))
			}
		} else {
			addUnique(&out, textOf(n))
		}
	}
	return out
}

func singleClassText(root *html.Node, classes ...string) string {
	values := collectClassTexts(root, classes...)
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func parseIntStat(raw string) int {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimSuffix(raw, "?")
	raw = strings.ReplaceAll(raw, ",", "")
	n, _ := strconv.Atoi(raw)
	return n
}

func parseStats(root *html.Node, w *Work) {
	for _, dl := range findAll(root, func(n *html.Node) bool {
		return isElement(n) && n.Data == "dl" && hasClass(n, "stats")
	}) {
		var key string
		for child := dl.FirstChild; child != nil; child = child.NextSibling {
			if !isElement(child) {
				continue
			}
			switch child.Data {
			case "dt":
				key = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(textOf(child)), ":"))
				for _, c := range classList(child) {
					if c != "stats" {
						key = c
						break
					}
				}
			case "dd":
				if key == "" {
					continue
				}
				val := textOf(child)
				switch key {
				case "words":
					w.Words = parseIntStat(val)
				case "chapters":
					w.Chapters = strings.TrimSpace(val)
				case "comments":
					w.Comments = parseIntStat(val)
				case "kudos":
					w.Kudos = parseIntStat(val)
				case "bookmarks":
					w.Bookmarks = parseIntStat(val)
				case "hits":
					w.Hits = parseIntStat(val)
				case "language":
					w.Language = strings.TrimSpace(val)
				case "published":
					w.Published = strings.TrimSpace(val)
				case "updated", "status":
					if w.Updated == "" {
						w.Updated = strings.TrimSpace(val)
					}
				}
				key = ""
			}
		}
	}
}

func parseSeriesValues(root *html.Node) []Series {
	var out []Series
	seen := map[string]bool{}
	add := func(text, href string) {
		text = strings.TrimSpace(text)
		if text == "" {
			return
		}
		s := Series{URL: absoluteSeriesURL(href)}
		if m := seriesRE.FindStringSubmatch(text); len(m) == 3 {
			s.Index = strings.TrimSpace(m[1])
			s.Title = strings.TrimSpace(m[2])
		} else {
			s.Title = text
		}
		key := s.Title + "\x00" + s.Index
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, s)
	}
	for _, n := range findAll(root, func(n *html.Node) bool {
		return isElement(n) && ((n.Data == "ul" && hasClass(n, "series")) || (n.Data == "span" && hasClass(n, "position")))
	}) {
		if n.Data == "ul" {
			for _, li := range findAll(n, func(n *html.Node) bool { return isElement(n) && n.Data == "li" }) {
				href := ""
				if a := findFirst(li, func(a *html.Node) bool {
					return isAnchor(a) && strings.Contains(attr(a, "href"), "/series/")
				}); a != nil {
					href = attr(a, "href")
				}
				add(textOf(li), href)
			}
		} else {
			href := ""
			if a := findFirst(n, func(a *html.Node) bool {
				return isAnchor(a) && strings.Contains(attr(a, "href"), "/series/")
			}); a != nil {
				href = attr(a, "href")
			}
			add(textOf(n), href)
		}
	}
	return out
}

func absoluteSeriesURL(href string) string {
	href = strings.TrimSpace(href)
	if href == "" || !strings.Contains(href, "/series/") {
		return ""
	}
	if strings.HasPrefix(href, "//") {
		return "https:" + href
	}
	if strings.HasPrefix(href, "/") {
		return BaseURL + href
	}
	if strings.HasPrefix(href, "https://") || strings.HasPrefix(href, "http://") {
		return href
	}
	return ""
}

func parseWorkCard(li *html.Node, pageURL *url.URL) (Work, bool) {
	var id int64
	if m := workIDClass.FindStringSubmatch(attr(li, "class")); len(m) == 2 {
		id, _ = strconv.ParseInt(m[1], 10, 64)
	}
	if id == 0 {
		if m := workIDID.FindStringSubmatch(attr(li, "id")); len(m) == 2 {
			id, _ = strconv.ParseInt(m[1], 10, 64)
		}
	}
	if id == 0 {
		return Work{}, false
	}
	w := Work{ID: id, URL: BaseURL + "/works/" + strconv.FormatInt(id, 10)}

	if heading := findFirst(li, func(n *html.Node) bool {
		return isElement(n) && n.Data == "h4" && hasClass(n, "heading")
	}); heading != nil {
		anchor := findFirst(heading, func(n *html.Node) bool {
			return isAnchor(n) && strings.Contains(attr(n, "href"), "/works/")
		})
		if anchor != nil {
			w.Title = strings.TrimSpace(textOf(anchor))
			if href := resolveLink(pageURL, attr(anchor, "href")); href != "" {
				w.URL = href
			}
		}
		for _, a := range findAll(heading, func(n *html.Node) bool {
			return isAnchor(n) && hasRel(n, "author")
		}) {
			addUnique(&w.Authors, textOf(a))
		}
	}
	if w.Title == "" {
		w.Title = "Untitled AO3 work"
	}
	if len(w.Authors) == 0 {
		addUnique(&w.Authors, "Anonymous")
	}
	w.Fandoms = collectClassTexts(li, "fandom", "fandoms")
	w.Rating = singleClassText(li, "rating")
	w.Warnings = collectClassTexts(li, "warning", "warnings")
	w.Categories = collectClassTexts(li, "category", "categories")
	w.Relationships = collectClassTexts(li, "relationship", "relationships")
	w.Characters = collectClassTexts(li, "character", "characters")
	w.Tags = collectClassTexts(li, "freeform", "freeforms")
	if summary := findFirst(li, func(n *html.Node) bool {
		return isElement(n) && n.Data == "blockquote" && hasClass(n, "summary")
	}); summary != nil {
		w.Summary = textOf(summary)
	}
	w.Series = parseSeriesValues(li)
	parseStats(li, &w)
	if date := findFirst(li, func(n *html.Node) bool {
		return isElement(n) && n.Data == "p" && hasClass(n, "datetime")
	}); date != nil {
		w.Updated = textOf(date)
	}
	if isComplete := findFirst(li, func(n *html.Node) bool {
		return isElement(n) && hasClass(n, "iswip")
	}); isComplete != nil {
		w.Complete = strings.EqualFold(strings.TrimSpace(textOf(isComplete)), "Complete Work")
	}
	if w.Complete && w.Chapters == "" {
		w.Complete = true
	}
	return w, true
}

func hasRel(n *html.Node, rel string) bool {
	for _, r := range strings.Fields(attr(n, "rel")) {
		if strings.EqualFold(r, rel) {
			return true
		}
	}
	return false
}

// ParseSearch parses an AO3 search/list page. pageURL is used to resolve
// relative links and to determine the current page number.
func ParseSearch(pageURL string, body []byte) (*SearchPage, error) {
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}
	base, err := url.Parse(pageURL)
	if err != nil {
		return nil, err
	}
	out := &SearchPage{URL: pageURL, Page: 1}
	if v := base.Query().Get("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			out.Page = n
		}
	}
	for _, li := range findAll(doc, func(n *html.Node) bool {
		return isElement(n) && n.Data == "li" && hasClass(n, "blurb")
	}) {
		if w, ok := parseWorkCard(li, base); ok {
			out.Works = append(out.Works, w)
		}
	}
	if len(out.Works) == 0 {
		// Series, subscription and some bookmark/list pages are just link
		// lists with no blurb. Keep those links usable; the work page fills
		// in the metadata before download.
		seen := map[int64]bool{}
		for _, a := range findAll(doc, isAnchor) {
			id := workFromURL(resolveLink(base, attr(a, "href")))
			if id == 0 || seen[id] {
				continue
			}
			title := strings.TrimSpace(textOf(a))
			if title == "" || isAO3LinkNoise(title) {
				continue
			}
			seen[id] = true
			out.Works = append(out.Works, Work{
				ID: id, URL: BaseURL + "/works/" + strconv.FormatInt(id, 10), Title: title,
			})
		}
	}
	pageText := textOf(doc)
	if m := foundRE.FindStringSubmatch(pageText); len(m) == 2 {
		out.Total = parseIntStat(m[1])
	} else if m := ofWorksRE.FindStringSubmatch(pageText); len(m) == 2 {
		out.Total = parseIntStat(m[1])
	}
	if out.Total == 0 {
		out.Total = len(out.Works)
	}
	for _, pag := range findAll(doc, func(n *html.Node) bool {
		return isElement(n) && hasClass(n, "pagination")
	}) {
		for _, a := range findAll(pag, isAnchor) {
			label := strings.ToLower(strings.TrimSpace(textOf(a)))
			href := resolveLink(base, attr(a, "href"))
			if href == "" {
				continue
			}
			switch {
			case strings.Contains(label, "next"):
				out.NextURL = href
			case strings.Contains(label, "previous") || label == "prev":
				out.PrevURL = href
			}
		}
	}
	return out, nil
}

func isAO3LinkNoise(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	switch lower {
	case "comments", "kudos", "bookmarks", "hits", "entire work", "previous chapter", "next chapter":
		return true
	}
	_, err := strconv.Atoi(strings.ReplaceAll(lower, ",", ""))
	return err == nil
}

func workFromURL(raw string) int64 {
	u, err := url.Parse(raw)
	if err != nil {
		return 0
	}
	re := regexp.MustCompile(`/works/(\d+)`)
	m := re.FindStringSubmatch(u.Path)
	if len(m) != 2 {
		return 0
	}
	id, _ := strconv.ParseInt(m[1], 10, 64)
	return id
}

// WorkIDFromURL returns the numeric AO3 work id in a /works/<id> link.
func WorkIDFromURL(raw string) int64 { return workFromURL(raw) }

// ParseWorkPage parses a work page's metadata and official download links.
func ParseWorkPage(pageURL string, body []byte) (*WorkPage, error) {
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}
	if findFirst(doc, func(n *html.Node) bool {
		return isElement(n) && hasClass(n, "sessions-new")
	}) != nil {
		return nil, ErrLoginRequired
	}
	if findFirst(doc, func(n *html.Node) bool {
		return isElement(n) && n.Data == "div" && hasClass(n, "error-404")
	}) != nil {
		return nil, ErrDeleted
	}
	if findFirst(doc, func(n *html.Node) bool {
		if !isElement(n) || !hasClass(n, "notice") {
			return false
		}
		return findFirst(n, func(a *html.Node) bool {
			return isAnchor(a) && strings.HasPrefix(attr(a, "href"), "/collections/")
		}) != nil
	}) != nil {
		return nil, ErrHidden
	}
	base, err := url.Parse(pageURL)
	if err != nil {
		return nil, err
	}
	w := Work{URL: pageURL}
	w.ID = workFromURL(pageURL)
	if w.ID == 0 {
		if title := findFirst(doc, func(n *html.Node) bool {
			return isElement(n) && n.Data == "a" && strings.HasPrefix(attr(n, "href"), "/works/")
		}); title != nil {
			w.ID = workFromURL(attr(title, "href"))
		}
	}
	if w.ID > 0 {
		w.URL = BaseURL + "/works/" + strconv.FormatInt(w.ID, 10)
	}
	if title := findFirst(doc, func(n *html.Node) bool {
		return isElement(n) && n.Data == "h2" && hasClass(n, "title")
	}); title != nil {
		w.Title = strings.TrimSpace(textOf(title))
	}
	if w.Title == "" {
		w.Title = "Untitled AO3 work"
	}
	for _, a := range findAll(doc, func(n *html.Node) bool {
		return isAnchor(n) && hasRel(n, "author")
	}) {
		addUnique(&w.Authors, textOf(a))
	}
	if len(w.Authors) == 0 {
		addUnique(&w.Authors, "Anonymous")
	}
	if summary := findFirst(doc, func(n *html.Node) bool {
		return isElement(n) && n.Data == "blockquote" && hasClass(n, "summary")
	}); summary != nil {
		w.Summary = textOf(summary)
	} else if module := findFirst(doc, func(n *html.Node) bool {
		return isElement(n) && hasClass(n, "summary")
	}); module != nil {
		if q := findFirst(module, func(n *html.Node) bool { return isElement(n) && n.Data == "blockquote" }); q != nil {
			w.Summary = textOf(q)
		}
	}
	w.Rating = singleClassText(doc, "rating")
	w.Warnings = collectClassTexts(doc, "warning", "warnings")
	w.Categories = collectClassTexts(doc, "category", "categories")
	w.Fandoms = collectClassTexts(doc, "fandom", "fandoms")
	w.Relationships = collectClassTexts(doc, "relationship", "relationships")
	w.Characters = collectClassTexts(doc, "character", "characters")
	w.Tags = collectClassTexts(doc, "freeform", "freeforms")
	w.Series = parseSeriesValues(doc)
	parseStats(doc, &w)
	if w.Language == "" {
		w.Language = singleClassText(doc, "language")
	}
	if w.Updated == "" && w.Published != "" {
		w.Updated = w.Published
	}
	if w.Chapters != "" {
		parts := strings.SplitN(w.Chapters, "/", 2)
		if len(parts) == 2 && parts[1] != "?" && strings.TrimSpace(parts[0]) == strings.TrimSpace(parts[1]) {
			w.Complete = true
		}
	}
	links := map[string]string{}
	for _, li := range findAll(doc, func(n *html.Node) bool {
		return isElement(n) && n.Data == "li" && hasClass(n, "download")
	}) {
		for _, a := range findAll(li, isAnchor) {
			ext := strings.ToLower(strings.TrimSpace(textOf(a)))
			href := resolveLink(base, attr(a, "href"))
			if ext != "" && href != "" {
				links[ext] = href
			}
		}
	}
	for format := range links {
		w.Formats = append(w.Formats, format)
	}
	return &WorkPage{Work: w, Links: links}, nil
}

// adultProceedURL returns the continuation URL for AO3's adult-content
// interstitial, or empty when the page is already the work.
func adultProceedURL(body []byte, baseURL string) string {
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return ""
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return ""
	}
	caution := findFirst(doc, func(n *html.Node) bool {
		return isElement(n) && hasClass(n, "caution")
	})
	if caution == nil &&
		!strings.Contains(strings.ToLower(textOf(doc)), "this work could have adult content") {
		return ""
	}
	for _, a := range findAll(doc, isAnchor) {
		href := attr(a, "href")
		if strings.Contains(strings.ToLower(href), "view_adult=true") {
			if resolved := resolveLink(base, href); resolved != "" {
				return resolved
			}
		}
		label := strings.ToLower(strings.TrimSpace(textOf(a)))
		if strings.Contains(label, "continue") || strings.Contains(label, "proceed") {
			if resolved := resolveLink(base, href); resolved != "" {
				return resolved
			}
		}
	}
	fallback := *base
	query := fallback.Query()
	query.Set("view_adult", "true")
	fallback.RawQuery = query.Encode()
	return fallback.String()
}
