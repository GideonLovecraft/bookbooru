package web

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html"
	"strings"
	"time"

	"bookbooru/internal/ao3"
	"bookbooru/internal/book"
	"bookbooru/internal/ranobelib"
	"bookbooru/internal/shared/logx"
	xhtml "golang.org/x/net/html"
)

type noDownloadImages struct{}

func (noDownloadImages) GetImage(context.Context, string) ([]byte, string, error) {
	return nil, "", errors.New("image download is unavailable")
}

func ao3HTMLInner(n *xhtml.Node) string {
	var b strings.Builder
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		_ = xhtml.Render(&b, child)
	}
	return b.String()
}

func ao3HasClass(n *xhtml.Node, want string) bool {
	for _, c := range strings.Fields(ao3HTMLAttr(n, "class")) {
		if c == want {
			return true
		}
	}
	return false
}

func ao3HTMLAttr(n *xhtml.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return html.UnescapeString(a.Val)
		}
	}
	return ""
}

func ao3Text(n *xhtml.Node) string {
	var b strings.Builder
	var walk func(*xhtml.Node)
	walk = func(node *xhtml.Node) {
		if node.Type == xhtml.TextNode {
			b.WriteString(node.Data)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(n)
	return strings.TrimSpace(strings.Join(strings.Fields(b.String()), " "))
}

func ao3Find(n *xhtml.Node, match func(*xhtml.Node) bool) *xhtml.Node {
	if match(n) {
		return n
	}
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if found := ao3Find(child, match); found != nil {
			return found
		}
	}
	return nil
}

type ao3HTMLDocument struct {
	Preface   *ranobelib.EbookChapter
	Chapters  []ranobelib.EbookChapter
	Afterword *ranobelib.EbookChapter
}

func ao3HTMLInnerExcept(n *xhtml.Node, skip func(*xhtml.Node) bool) string {
	var b strings.Builder
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if skip != nil && skip(child) {
			continue
		}
		_ = xhtml.Render(&b, child)
	}
	return b.String()
}

func ao3HTMLOuter(n *xhtml.Node) string {
	var b strings.Builder
	_ = xhtml.Render(&b, n)
	return b.String()
}

func ao3HTMLMatterPage(n *xhtml.Node, fallback string) *ranobelib.EbookChapter {
	if n == nil {
		return nil
	}
	title := fallback
	var titleNode *xhtml.Node
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == xhtml.ElementNode && child.Data == "h2" && ao3HasClass(child, "toc-heading") {
			titleNode = child
			if text := ao3Text(child); text != "" {
				title = text
			}
			break
		}
	}
	body := ao3HTMLInnerExcept(n, func(child *xhtml.Node) bool { return child == titleNode })
	if strings.TrimSpace(ao3Text(n)) == "" {
		return nil
	}
	return &ranobelib.EbookChapter{Title: title, HTML: body}
}

// parseAO3HTMLDocument reads an AO3 HTML download into its title/metadata
// preface, story chapters, and afterword. Chapter text keeps the chapter
// summary/notes that precede it and the endnote block that follows it, so
// links such as #endnotesN still resolve inside the same EPUB page.
func parseAO3HTMLDocument(raw []byte) (ao3HTMLDocument, error) {
	doc, err := xhtml.Parse(bytes.NewReader(raw))
	if err != nil {
		return ao3HTMLDocument{}, err
	}
	var containers []*xhtml.Node
	var walk func(*xhtml.Node)
	walk = func(n *xhtml.Node) {
		if n.Type == xhtml.ElementNode && n.Data == "div" && ao3HTMLAttr(n, "id") == "chapters" {
			containers = append(containers, n)
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	chapters := []ranobelib.EbookChapter{}
	for _, container := range containers {
		title := ""
		front := ""
		before := len(chapters)
		for child := container.FirstChild; child != nil; child = child.NextSibling {
			if child.Type != xhtml.ElementNode {
				continue
			}
			switch {
			case child.Data == "h2" && (ao3HasClass(child, "heading") || ao3HasClass(child, "toc-heading")):
				if text := ao3Text(child); text != "" {
					title = text
				}
			case child.Data == "div" && ao3HasClass(child, "meta") && ao3HasClass(child, "group"):
				var titleNode *xhtml.Node
				if h := ao3Find(child, func(n *xhtml.Node) bool {
					return n.Type == xhtml.ElementNode && n.Data == "h2" && (ao3HasClass(n, "heading") || ao3HasClass(n, "toc-heading"))
				}); h != nil {
					titleNode = h
					if text := ao3Text(h); text != "" {
						title = text
					}
				}
				front = ao3HTMLInnerExcept(child, func(n *xhtml.Node) bool { return n == titleNode })
			case child.Data == "div" && ao3HasClass(child, "userstuff"):
				chapterTitle := title
				if strings.TrimSpace(chapterTitle) == "" {
					chapterTitle = fmt.Sprintf("Chapter %d", len(chapters)+1)
				}
				chapters = append(chapters, ranobelib.EbookChapter{
					Title: chapterTitle,
					HTML:  front + ao3HTMLInner(child),
				})
				title = ""
				front = ""
			case child.Data == "div" && ao3HasClass(child, "meta"):
				// Chapter end notes follow the chapter body as a sibling. Keep
				// the whole block (including its id) so in-chapter footnote
				// links target it in the same XHTML page.
				if len(chapters) > before {
					chapters[len(chapters)-1].HTML += ao3HTMLOuter(child)
				}
			}
		}
		// Older or unusual AO3 downloads can put the chapter text directly in
		// #chapters without the inner userstuff block. Keep that content rather
		// than dropping the chapter.
		if len(chapters) == before && strings.TrimSpace(ao3Text(container)) != "" {
			chapters = append(chapters, ranobelib.EbookChapter{
				Title: firstNonEmpty(title, fmt.Sprintf("Chapter %d", len(chapters)+1)),
				HTML:  ao3HTMLInner(container),
			})
		}
	}
	if len(chapters) == 0 {
		return ao3HTMLDocument{}, errors.New("AO3's HTML download had no chapter blocks to split")
	}
	out := ao3HTMLDocument{Chapters: chapters}
	if n := ao3Find(doc, func(n *xhtml.Node) bool {
		return n.Type == xhtml.ElementNode && n.Data == "div" && ao3HTMLAttr(n, "id") == "preface"
	}); n != nil {
		out.Preface = ao3HTMLMatterPage(n, "Preface")
	}
	if n := ao3Find(doc, func(n *xhtml.Node) bool {
		return n.Type == xhtml.ElementNode && n.Data == "div" && ao3HTMLAttr(n, "id") == "afterword"
	}); n != nil {
		out.Afterword = ao3HTMLMatterPage(n, "Afterword")
	}
	return out, nil
}

func parseAO3HTMLChapters(raw []byte) ([]ranobelib.EbookChapter, error) {
	doc, err := parseAO3HTMLDocument(raw)
	if err != nil {
		return nil, err
	}
	return doc.Chapters, nil
}

func buildScopedAO3HTML(wp *ao3.WorkPage, ebook ranobelib.Ebook) []byte {
	var b strings.Builder
	esc := html.EscapeString
	lang := firstNonEmpty(ebook.Language, "en")
	fmt.Fprintf(&b, "<!DOCTYPE html>\n<html lang=\"%s\"><head><meta charset=\"utf-8\"><title>%s</title><style>%s</style></head><body>\n", esc(lang), esc(ebook.Title), ffnHTMLStyle)
	fmt.Fprintf(&b, "<div id=\"preface\"><h1>%s</h1><p>by %s</p><p>%s</p></div>\n", esc(ebook.Title), esc(ebook.Author), esc(ebook.Description))
	b.WriteString("<div id=\"chapters\" class=\"userstuff\">\n")
	for _, ch := range ebook.Chapters {
		fmt.Fprintf(&b, "<div class=\"meta group\"><h2 class=\"heading\">%s</h2></div><div class=\"userstuff\">%s</div>\n", esc(ch.Title), ch.HTML)
	}
	fmt.Fprintf(&b, "</div><p><a href=\"%s\">%s</a></p></body></html>\n", esc(firstNonEmpty(wp.URL, ebook.SourceURL)), esc(firstNonEmpty(wp.URL, ebook.SourceURL)))
	return []byte(b.String())
}

func (s *Server) runAO3ScopedDownload(ctx context.Context, req downloadRequest, wp *ao3.WorkPage, format string) error {
	if format != "epub" && format != "html" {
		return fmt.Errorf("AO3 chapter ranges and splitting support EPUB and HTML, not %s", strings.ToUpper(format))
	}
	link := wp.Links["html"]
	if link == "" {
		return errors.New("AO3 offers no HTML download to build the requested chapter range")
	}
	s.jobs.Update(0, 1, "Downloading AO3 HTML for chapter selection…")
	var body []byte
	var err error
	if err := s.ao3RetryWithTimers(ctx, func() error {
		body, err = s.ao3.Download(ctx, link)
		return err
	}, func(message string) {
		if message == "" {
			message = "Downloading AO3 HTML for chapter selection…"
		}
		s.jobs.Update(0, 1, message)
	}); err != nil {
		return err
	}
	chapters, err := parseAO3HTMLChapters(body)
	if err != nil {
		return err
	}
	scope := req.scope()
	runs, err := scope.runs(len(chapters))
	if err != nil {
		return err
	}
	title := firstNonEmpty(wp.Title, req.Title, "Untitled AO3 work")
	author := firstNonEmpty(strings.Join(wp.Authors, ", "), "Unknown")
	seriesTitle, seriesIndex := "", ""
	if len(wp.Series) > 0 {
		seriesTitle, seriesIndex = wp.Series[0].Title, wp.Series[0].Index
	}
	offset := 0
	for _, run := range runs {
		count := run.End - run.Start + 1
		runTitle := scope.partTitle(title, run)
		ebook := ranobelib.Ebook{
			Title: runTitle, Author: author, Language: ao3LanguageCode(wp.Language),
			Description: wp.Summary, SourceURL: wp.URL, SourceID: fmt.Sprintf("%d", wp.ID),
			Chapters: chapters[offset : offset+count],
		}
		offset += count
		var output []byte
		if format == "epub" {
			var buf bytes.Buffer
			if err := ranobelib.BuildEPUB(ctx, noDownloadImages{}, ebook, &buf); err != nil {
				return fmt.Errorf("build AO3 range EPUB: %w", err)
			}
			output = buf.Bytes()
		} else {
			output = buildScopedAO3HTML(wp, ebook)
		}
		status := "in_progress"
		if wp.Complete {
			status = "complete"
		}
		meta := book.Metadata{
			WorkUID: randomUID(), EditionUID: randomUID(), IsOriginal: true,
			Title: runTitle, Author: author, Type: book.TypeFanfiction,
			Series: seriesTitle, SeriesIndex: seriesIndex, Language: ao3LanguageCode(wp.Language),
			Summary: wp.Summary, Rating: ao3RatingValue(wp.Rating), Warnings: strings.Join(wp.Warnings, ", "),
			Category: strings.Join(wp.Categories, ", "), Status: status, Words: wp.Words,
			Chapters: fmt.Sprintf("%d", count), Kudos: wp.Kudos, Hits: wp.Hits, Bookmarks: wp.Bookmarks,
			Comments: wp.Comments, Published: wp.Published, Updated: wp.Updated,
			Year: ao3Year(wp.Published), Source: wp.URL, Tags: ao3WorkTags(wp.Work),
			Extra: map[string]any{
				"ao3_id": wp.ID, "ao3_format": format, "ao3_url": wp.URL,
				"ao3_language": wp.Language, "downloaded_at": time.Now().UTC().Format(time.RFC3339Nano),
			},
		}
		meta.Extra["ao3_tags"] = ao3SidecarTagNames(meta)
		setDownloadBatchMeta(meta.Extra, req)
		scope.applySplitSeries(&meta, title)
		base := ao3DownloadName(wp.ID, author, title) + " - " + run.rangeSuffix()
		path, _ := uniqueDownloadTarget(downloadDestinationDir(req), base+"."+format)
		if err := s.commitDownloadedBook(req, path, output, meta); err != nil {
			return fmt.Errorf("save AO3 range download: %w", err)
		}
	}
	message := fmt.Sprintf("Saved AO3 work %d in %d range file(s) into %s.", wp.ID, len(runs), req.Gallery)
	s.recordRanobeResult("completed", message, "", req, len(runs), len(runs))
	s.jobs.Complete(message)
	logx.Infof("AO3 downloaded scoped work %d in %d file(s)", wp.ID, len(runs))
	return nil
}
