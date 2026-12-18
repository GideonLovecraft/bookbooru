package web

import (
	"html"
	"strings"

	"bookbooru/internal/ranobelib"
)

// buildFFNHTML writes the same fetched chapters as one portable HTML file.
// FFN has no native export, so this is an assembled output just like the EPUB.
func buildFFNHTML(ebook ranobelib.Ebook) []byte {
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html lang=\"")
	b.WriteString(html.EscapeString(ebook.Language))
	b.WriteString("\"><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><title>")
	b.WriteString(html.EscapeString(ebook.Title))
	b.WriteString("</title><style>body{max-width:48rem;margin:2rem auto;padding:0 1rem;line-height:1.6}h1,h2{line-height:1.25}.byline{opacity:.75}.summary{white-space:pre-wrap}</style></head><body>")
	b.WriteString("<h1>")
	b.WriteString(html.EscapeString(ebook.Title))
	b.WriteString("</h1>")
	if ebook.Author != "" {
		b.WriteString("<p class=\"byline\">by ")
		b.WriteString(html.EscapeString(ebook.Author))
		b.WriteString("</p>")
	}
	if strings.TrimSpace(ebook.Description) != "" {
		b.WriteString("<p class=\"summary\">")
		b.WriteString(html.EscapeString(ebook.Description))
		b.WriteString("</p>")
	}
	if len(ebook.Chapters) > 0 {
		b.WriteString("<div id=\"chapters\">")
	}
	for _, chapter := range ebook.Chapters {
		b.WriteString("\n<section><h2>")
		b.WriteString(html.EscapeString(chapter.Title))
		b.WriteString("</h2>")
		b.WriteString(chapter.HTML)
		b.WriteString("</section>")
	}
	if len(ebook.Chapters) > 0 {
		b.WriteString("</div>")
	}
	b.WriteString("\n</body></html>\n")
	return []byte(b.String())
}
