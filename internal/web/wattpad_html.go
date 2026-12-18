package web

import (
	"fmt"
	"html"
	"strconv"
	"strings"

	"bookbooru/internal/ranobelib"
	"bookbooru/internal/wattpad"
)

// buildWattpadHTML mirrors AO3's downloaded HTML layout for Wattpad stories.
func buildWattpadHTML(story *wattpad.Story, ebook ranobelib.Ebook) []byte {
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
	if pageTitle != "" {
		pageTitle += " - Wattpad"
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
	b.WriteString(esc(strings.TrimRight(wattpad.BaseURL, "/") + "/"))
	b.WriteString("\">Wattpad</a> at <a href=\"")
	b.WriteString(esc(sourceURL))
	b.WriteString("\">")
	b.WriteString(esc(sourceURL))
	b.WriteString("</a>.</p>\n\n  <div class=\"meta\">\n    <dl class=\"tags\">\n")
	rating := story.Rating
	if strings.EqualFold(rating, "mature") {
		rating = "Mature"
	}
	metaRow(&b, "Rating", rating)
	metaRow(&b, "Category", strings.Join(story.Categories, ", "))
	metaRow(&b, "Additional Tags", strings.Join(story.Tags, ", "))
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
	if story.Length > 0 {
		stats = append(stats, "Characters: "+strconv.Itoa(story.Length))
	}
	stats = append(stats, "Parts: "+strconv.Itoa(len(ebook.Chapters)))
	if story.Reads > 0 {
		stats = append(stats, "Reads: "+strconv.Itoa(story.Reads))
	}
	if story.Votes > 0 {
		stats = append(stats, "Votes: "+strconv.Itoa(story.Votes))
	}
	if story.Comments > 0 {
		stats = append(stats, "Comments: "+strconv.Itoa(story.Comments))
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
