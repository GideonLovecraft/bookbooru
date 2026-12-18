package ranobelib

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"path"
	"regexp"
	"strings"
	"time"
)

type EbookChapter struct {
	Title string
	HTML  string
}

// ImageFetcher fetches a cover or chapter image for an EPUB build. RanobeLIB's
// client and the other download adapters both implement it.
type ImageFetcher interface {
	GetImage(context.Context, string) ([]byte, string, error)
}

type Ebook struct {
	Title       string
	Author      string
	Series      string
	SeriesIndex string
	Language    string
	Description string
	SourceURL   string
	SourceID    string
	Volume      string
	Publisher   string
	Translator  string
	Year        string
	Tags        []string
	CoverURL    string
	Cover       []byte
	Chapters    []EbookChapter
}

var imgSrcRe = regexp.MustCompile(`(?is)<img\b[^>]*\bsrc="([^"]*)"[^>]*>`)

type epubImage struct {
	name    string
	media   string
	content []byte
}

// BuildEPUB writes an EPUB3 that carries its own metadata and tags, and
// embeds the cover and every chapter image it can fetch.
func BuildEPUB(ctx context.Context, c ImageFetcher, book Ebook, w io.Writer) error {
	if strings.TrimSpace(book.Language) == "" {
		book.Language = "ru"
	}
	images := map[string]epubImage{}
	imgIndex := 0
	for i := range book.Chapters {
		htmlBody := book.Chapters[i].HTML
		matches := imgSrcRe.FindAllStringSubmatch(htmlBody, -1)
		for _, m := range matches {
			raw := html.UnescapeString(m[1])
			if raw == "" {
				continue
			}
			if existing, ok := images[raw]; ok && existing.name != "" {
				htmlBody = strings.ReplaceAll(htmlBody, m[1], "../images/"+existing.name)
				continue
			}
			data, ctype, err := c.GetImage(ctx, raw)
			if err != nil || len(data) == 0 {
				htmlBody = strings.ReplaceAll(htmlBody, m[0], "")
				continue
			}
			ext := imageExt(raw, ctype, data)
			imgIndex++
			name := fmt.Sprintf("img-%03d%s", imgIndex, ext)
			images[raw] = epubImage{name: name, media: imageMedia(ext), content: data}
			// Image paths are relative to OEBPS/chapter files; this build
			// keeps chapters at OEBPS/ so "images/" is enough.
			htmlBody = strings.ReplaceAll(htmlBody, m[1], "images/"+name)
		}
		book.Chapters[i].HTML = htmlBody
	}
	if len(book.Cover) == 0 && book.CoverURL != "" {
		if data, _, err := c.GetImage(ctx, book.CoverURL); err == nil {
			book.Cover = data
		}
	}

	zw := zip.NewWriter(w)
	defer func() { _ = zw.Close() }()
	write := func(name string, data []byte, store bool) error {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		if store {
			h.Method = zip.Store
		}
		f, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		_, err = f.Write(data)
		return err
	}

	if err := write("mimetype", []byte("application/epub+zip"), true); err != nil {
		return err
	}
	container := `<?xml version="1.0" encoding="UTF-8"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles>
</container>`
	if err := write("META-INF/container.xml", []byte(container), false); err != nil {
		return err
	}

	var manifest, spine strings.Builder
	manifest.WriteString(`<item id="css" href="style.css" media-type="text/css"/>` + "\n")
	manifest.WriteString(`<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>` + "\n")
	manifest.WriteString(`<item id="ncx" href="toc.ncx" media-type="application/x-dtbncx+xml"/>` + "\n")
	coverName := ""
	if len(book.Cover) > 0 {
		ext := imageExt("cover", "", book.Cover)
		coverName = "cover" + ext
		manifest.WriteString(fmt.Sprintf(`<item id="cover-image" href="%s" media-type="%s" properties="cover-image"/>`, coverName, imageMedia(ext)) + "\n")
		manifest.WriteString(`<item id="cover" href="cover.xhtml" media-type="application/xhtml+xml"/>` + "\n")
	}
	for _, im := range images {
		manifest.WriteString(fmt.Sprintf(`<item id="%s" href="images/%s" media-type="%s"/>`, strings.TrimSuffix(im.name, path.Ext(im.name)), im.name, im.media) + "\n")
	}
	for i := range book.Chapters {
		chID := fmt.Sprintf("chapter-%d", i+1)
		manifest.WriteString(fmt.Sprintf(`<item id="%s" href="%s.xhtml" media-type="application/xhtml+xml"/>`, chID, chID) + "\n")
		spine.WriteString(fmt.Sprintf(`<itemref idref="%s"/>`+"\n", chID))
	}

	css := `body { font-family: serif; line-height: 1.5; margin: 1em; }
h1, h2 { line-height: 1.2; }
figure { margin: 1em 0; text-align: center; }
img { max-width: 100%; height: auto; }
figcaption { font-size: 0.9em; color: #555; }
blockquote { margin-left: 1em; border-left: 2px solid #ccc; padding-left: 1em; }
`
	if err := write("OEBPS/style.css", []byte(css), false); err != nil {
		return err
	}

	lang := xmlAttr(book.Language)
	idents := ""
	if coverName != "" {
		idents += `<itemref idref="cover"/>` + "\n"
	}
	idents += spine.String()
	meta := &strings.Builder{}
	meta.WriteString(`<dc:identifier id="bookid">` + xmlText(firstNonEmpty(book.SourceURL, book.Title)) + `</dc:identifier>` + "\n")
	meta.WriteString(`<dc:title>` + xmlText(book.Title) + `</dc:title>` + "\n")
	if book.Author != "" {
		meta.WriteString(`<dc:creator>` + xmlText(book.Author) + `</dc:creator>` + "\n")
	}
	meta.WriteString(`<dc:language>` + xmlText(book.Language) + `</dc:language>` + "\n")
	if book.Description != "" {
		meta.WriteString(`<dc:description>` + xmlText(book.Description) + `</dc:description>` + "\n")
	}
	if book.Publisher != "" {
		meta.WriteString(`<dc:publisher>` + xmlText(book.Publisher) + `</dc:publisher>` + "\n")
	}
	if book.Translator != "" {
		meta.WriteString(`<dc:contributor>` + xmlText(book.Translator) + `</dc:contributor>` + "\n")
	}
	if book.Year != "" {
		meta.WriteString(`<dc:date>` + xmlText(book.Year) + `</dc:date>` + "\n")
	}
	if book.SourceURL != "" {
		meta.WriteString(`<dc:source>` + xmlText(book.SourceURL) + `</dc:source>` + "\n")
	}
	for _, tag := range book.Tags {
		if strings.TrimSpace(tag) != "" {
			meta.WriteString(`<dc:subject>` + xmlText(tag) + `</dc:subject>` + "\n")
		}
	}
	meta.WriteString(`<meta property="dcterms:modified">` + time.Now().UTC().Format("2006-01-02T15:04:05Z") + `</meta>` + "\n")
	if book.Series != "" {
		meta.WriteString(`<meta property="belongs-to-collection" id="series">` + xmlText(book.Series) + `</meta>` + "\n")
		meta.WriteString(`<meta refines="#series" property="collection-type">series</meta>` + "\n")
		if book.SeriesIndex != "" {
			meta.WriteString(`<meta refines="#series" property="group-position">` + xmlText(book.SeriesIndex) + `</meta>` + "\n")
		}
		meta.WriteString(`<meta name="calibre:series" content="` + xmlAttr(book.Series) + `"/>` + "\n")
		if book.SeriesIndex != "" {
			meta.WriteString(`<meta name="calibre:series_index" content="` + xmlAttr(book.SeriesIndex) + `"/>` + "\n")
		}
	}
	if book.SourceID != "" {
		meta.WriteString(`<meta name="ranobelib:id" content="` + xmlAttr(book.SourceID) + `"/>` + "\n")
	}
	if book.Volume != "" {
		meta.WriteString(`<meta name="ranobelib:volume" content="` + xmlAttr(book.Volume) + `"/>` + "\n")
	}
	if coverName != "" {
		meta.WriteString(`<meta name="cover" content="cover-image"/>` + "\n")
	}

	opf := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="bookid" xml:lang="%s">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
%s  </metadata>
  <manifest>
%s  </manifest>
  <spine toc="ncx">
%s  </spine>
  <guide><reference type="cover" title="Cover" href="%s"/></guide>
</package>`, lang, meta.String(), manifest.String(), idents, firstNonEmpty(coverName, "nav.xhtml"))
	if err := write("OEBPS/content.opf", []byte(opf), false); err != nil {
		return err
	}

	var nav strings.Builder
	nav.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops" xml:lang="` + lang + `">
<head><title>` + xmlText(book.Title) + `</title><link rel="stylesheet" href="style.css"/></head><body>
<nav epub:type="toc" id="toc"><h1>Contents</h1><ol>
`)
	for i, ch := range book.Chapters {
		nav.WriteString(fmt.Sprintf(`<li><a href="chapter-%d.xhtml">%s</a></li>`+"\n", i+1, xmlText(ch.Title)))
	}
	nav.WriteString("</ol></nav></body></html>\n")
	if err := write("OEBPS/nav.xhtml", []byte(nav.String()), false); err != nil {
		return err
	}
	var ncx strings.Builder
	ncx.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<ncx xmlns="http://www.daisy.org/z3986/2005/ncx/" version="2005-1"><head>
<meta name="dtb:uid" content="` + xmlAttr(firstNonEmpty(book.SourceURL, book.Title)) + `"/></head>
<docTitle><text>` + xmlText(book.Title) + `</text></docTitle><navMap>
`)
	for i, ch := range book.Chapters {
		ncx.WriteString(fmt.Sprintf(`<navPoint id="np-%d" playOrder="%d"><navLabel><text>%s</text></navLabel><content src="chapter-%d.xhtml"/></navPoint>`+"\n",
			i+1, i+1, xmlText(ch.Title), i+1))
	}
	ncx.WriteString("</navMap></ncx>\n")
	if err := write("OEBPS/toc.ncx", []byte(ncx.String()), false); err != nil {
		return err
	}
	if coverName != "" {
		cover := `<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml" xml:lang="` + lang + `"><head><title>Cover</title><link rel="stylesheet" href="style.css"/></head>
<body><div style="text-align:center"><img src="` + coverName + `" alt="Cover"/></div></body></html>`
		if err := write("OEBPS/cover.xhtml", []byte(cover), false); err != nil {
			return err
		}
		if err := write("OEBPS/"+coverName, book.Cover, false); err != nil {
			return err
		}
	}
	for _, im := range images {
		if err := write("OEBPS/images/"+im.name, im.content, false); err != nil {
			return err
		}
	}
	for i, ch := range book.Chapters {
		body := `<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml" xml:lang="` + lang + `"><head><title>` + xmlText(ch.Title) + `</title><link rel="stylesheet" href="style.css"/></head>
<body><h1>` + xmlText(ch.Title) + `</h1>` + ch.HTML + `</body></html>`
		if err := write(fmt.Sprintf("OEBPS/chapter-%d.xhtml", i+1), []byte(body), false); err != nil {
			return err
		}
	}
	return zw.Close()
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func xmlText(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func xmlAttr(s string) string { return xmlText(s) }

func imageExt(url, contentType string, data []byte) string {
	u := strings.ToLower(url)
	if i := strings.IndexAny(u, "?#"); i >= 0 {
		u = u[:i]
	}
	for _, ext := range []string{".jpg", ".jpeg", ".png", ".webp", ".gif", ".svg"} {
		if strings.HasSuffix(u, ext) {
			if ext == ".jpeg" {
				return ".jpg"
			}
			return ext
		}
	}
	if len(data) > 8 && string(data[:8]) == "\x89PNG\r\n\x1a\n" {
		return ".png"
	}
	if len(data) > 12 && string(data[:4]) == "RIFF" && strings.Contains(string(data[:12]), "WEBP") {
		return ".webp"
	}
	if len(data) > 6 && strings.HasPrefix(string(data), "GIF8") {
		return ".gif"
	}
	ct := strings.ToLower(contentType)
	switch {
	case strings.Contains(ct, "png"):
		return ".png"
	case strings.Contains(ct, "webp"):
		return ".webp"
	case strings.Contains(ct, "gif"):
		return ".gif"
	case strings.Contains(ct, "svg"):
		return ".svg"
	}
	return ".jpg"
}

func imageMedia(ext string) string {
	switch ext {
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	case ".svg":
		return "image/svg+xml"
	default:
		return "image/jpeg"
	}
}
