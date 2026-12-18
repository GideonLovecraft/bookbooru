package web

import (
	"fmt"
	"html"
	"strconv"
	"strings"

	"bookbooru/internal/ffn"
	"bookbooru/internal/ranobelib"
)

const ffnHTMLStyle = `
    p.message { text-align: center; }
    .meta h1 { font-size: 1.5em; text-align: center; }
    .meta h2 { font-size: 1.25em; text-align: center; }
    .meta h2 { page-break-before: always; }
    .meta .byline { text-align: center; }
    .meta dl.tags { border: 1px solid; padding: 1em; }
    .meta dd { margin: -1em 0 0 10em; }
    .meta .endnote-link { font-size: .8em; }
    #afterword .meta dd { margin: 1em 0 0 1em; }
    #chapters { font-family: "Nimbus Roman No9 L", "Times New Roman", serif; padding: 1em; }
    .userstuff { font-family: "Nimbus Roman No9 L", "Times New Roman", serif; padding: 1em; }
    .toc-heading { display: none; }
`

// buildFFNHTML mirrors AO3's downloaded HTML layout, with FFN metadata in the
// same preface/meta, heading-group and userstuff chapter structure.
func buildFFNHTML(story *ffn.Story, ebook ranobelib.Ebook) []byte {
	var b strings.Builder
	esc := html.EscapeString
	lang := strings.TrimSpace(ebook.Language)
	if lang == "" {
		lang = "en"
	}
	sourceURL := firstNonEmpty(story.URL, ebook.SourceURL)
	pageTitle := ebook.Title
	if ebook.Author != "" {
		pageTitle += " - " + ebook.Author
	}
	if len(story.Fandoms) > 0 {
		pageTitle += " - " + strings.Join(story.Fandoms, ", ")
	}
	b.WriteString("<!DOCTYPE html PUBLIC \"-//W3C//DTD XHTML 1.0 Strict//EN\" \"http://www.w3.org/TR/xhtml1/DTD/xhtml1-strict.dtd\">\n")
	fmt.Fprintf(&b, "<html xmlns=\"http://www.w3.org/1999/xhtml\" xml:lang=\"%s\" lang=\"%s\">\n<head>\n", esc(lang), esc(lang))
	b.WriteString("  <meta charset=\"utf-8\" />\n  <meta http-equiv=\"x-ua-compatible\" content=\"ie=edge\" />\n  <title>")
	b.WriteString(esc(pageTitle))
	b.WriteString("</title>\n  <style type=\"text/css\">")
	b.WriteString(ffnHTMLStyle)
	b.WriteString("  </style>\n</head>\n<body>\n\n")
	b.WriteString("<div id=\"preface\">\n  <h2 class=\"toc-heading\">Preface</h2>\n  <p class=\"message\"><b>")
	b.WriteString(esc(ebook.Title))
	b.WriteString("</b><br />Posted originally on <a href=\"")
	b.WriteString(esc(ffn.BaseURL + "/"))
	b.WriteString("\">FanFiction.net</a> at <a href=\"")
	b.WriteString(esc(sourceURL))
	b.WriteString("\">")
	b.WriteString(esc(sourceURL))
	b.WriteString("</a>.</p>\n\n  <div class=\"meta\">\n    <dl class=\"tags\">\n")
	metaRow(&b, "Rating", story.Rating)
	metaRow(&b, "Fandom", strings.Join(story.Fandoms, ", "))
	metaRow(&b, "Genre", strings.Join(story.Genres, ", "))
	metaRow(&b, "Relationships", strings.Join(story.Relationships, ", "))
	metaRow(&b, "Characters", strings.Join(story.Characters, ", "))
	if story.Status != "" {
		status := story.Status
		if status == "complete" {
			status = "Complete"
		} else if status == "in_progress" {
			status = "In Progress"
		}
		metaRow(&b, "Status", status)
	}
	metaRow(&b, "Language", story.Language)
	var stats []string
	if story.Published != "" {
		stats = append(stats, "Published: "+story.Published)
	}
	if story.Updated != "" {
		stats = append(stats, "Updated: "+story.Updated)
	}
	if story.Words > 0 {
		stats = append(stats, "Words: "+strconv.Itoa(story.Words))
	}
	stats = append(stats, "Chapters: "+strconv.Itoa(len(ebook.Chapters)))
	if story.Reviews > 0 {
		stats = append(stats, "Reviews: "+strconv.Itoa(story.Reviews))
	}
	if story.Favs > 0 {
		stats = append(stats, "Favs: "+strconv.Itoa(story.Favs))
	}
	if story.Follows > 0 {
		stats = append(stats, "Follows: "+strconv.Itoa(story.Follows))
	}
	metaRow(&b, "Stats", strings.Join(stats, "\n          "))
	b.WriteString("    </dl>\n    <h1>")
	b.WriteString(esc(ebook.Title))
	b.WriteString("</h1>\n    <div class=\"byline\">by ")
	if story.AuthorURL != "" {
		b.WriteString("<a rel=\"author\" href=\"")
		b.WriteString(esc(story.AuthorURL))
		b.WriteString("\">")
		b.WriteString(esc(ebook.Author))
		b.WriteString("</a>")
	} else {
		b.WriteString(esc(ebook.Author))
	}
	b.WriteString("</div>\n")
	if strings.TrimSpace(ebook.Description) != "" {
		b.WriteString("    <p>Summary</p>\n    <blockquote class=\"userstuff\"><p>")
		b.WriteString(esc(ebook.Description))
		b.WriteString("</p></blockquote>\n")
	}
	b.WriteString("  </div>\n</div>\n\n<div id=\"chapters\" class=\"userstuff\">\n")
	for _, chapter := range ebook.Chapters {
		b.WriteString("\n  <div class=\"meta group\">\n    <h2 class=\"heading\">")
		b.WriteString(esc(chapter.Title))
		b.WriteString("</h2>\n  </div>\n  <div class=\"userstuff\">\n")
		b.WriteString(chapter.HTML)
		b.WriteString("\n  </div>\n")
	}
	b.WriteString("\n</div>\n")
	if sourceURL != "" {
		b.WriteString("<div id=\"afterword\">\n  <h2 class=\"toc-heading\">Afterword</h2>\n  <p class=\"message\">Source: <a href=\"")
		b.WriteString(esc(sourceURL))
		b.WriteString("\">")
		b.WriteString(esc(sourceURL))
		b.WriteString("</a></p>\n</div>\n")
	}
	b.WriteString("\n</body>\n</html>\n")
	return []byte(b.String())
}

func metaRow(b *strings.Builder, label, value string) {
	if strings.TrimSpace(value) == "" {
		return
	}
	b.WriteString("      <dt>")
	b.WriteString(html.EscapeString(label))
	b.WriteString(":</dt><dd>")
	b.WriteString(html.EscapeString(value))
	b.WriteString("</dd>\n")
}
