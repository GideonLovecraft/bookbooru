package ranobelib

import (
	"encoding/json"
	"html"
	"net/url"
	"regexp"
	"strings"
)

type docNode struct {
	Type    string         `json:"type"`
	Attrs   map[string]any `json:"attrs"`
	Content []docNode      `json:"content"`
	Text    string         `json:"text"`
	Marks   []struct {
		Type  string         `json:"type"`
		Attrs map[string]any `json:"attrs"`
	} `json:"marks"`
}

var simpleTags = map[string]string{
	"paragraph": "p", "orderedList": "ol", "bulletList": "ul", "listItem": "li",
	"blockquote": "blockquote", "italic": "i", "bold": "b", "underline": "u",
	"heading": "h2", "codeBlock": "pre",
}

var markTags = map[string]string{
	"bold": "b", "italic": "i", "underline": "u", "strike": "s", "code": "code",
	"subscript": "sub", "superscript": "sup",
}

// RenderDoc turns a RanobeLIB ProseMirror-style doc (or an HTML string) into
// HTML. Image URLs are made absolute through resolveImage when supplied.
func RenderDoc(raw json.RawMessage, attachments []Attachment, resolveImage func(string) string) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return ""
	}
	if trimmed[0] == '"' {
		var s string
		if json.Unmarshal(raw, &s) == nil {
			return s
		}
	}
	var doc struct {
		Type    string    `json:"type"`
		Content []docNode `json:"content"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return ""
	}
	var b strings.Builder
	for _, n := range doc.Content {
		b.WriteString(renderNode(n, attachments, resolveImage))
	}
	return b.String()
}

func renderNode(n docNode, attachments []Attachment, resolveImage func(string) string) string {
	if tag, ok := simpleTags[n.Type]; ok {
		inner := renderChildren(n.Content, attachments, resolveImage)
		if inner == "" {
			inner = "<br/>"
		}
		return "<" + tag + ">" + inner + "</" + tag + ">"
	}
	switch n.Type {
	case "doc":
		return renderChildren(n.Content, attachments, resolveImage)
	case "hardBreak":
		return "<br/>"
	case "horizontalRule":
		return "<hr/>"
	case "text":
		return renderText(n)
	case "image":
		return renderImage(n, attachments, resolveImage)
	}
	// Unknown nodes: keep their children rather than dumping JSON.
	return renderChildren(n.Content, attachments, resolveImage)
}

func renderChildren(nodes []docNode, attachments []Attachment, resolveImage func(string) string) string {
	var b strings.Builder
	for _, n := range nodes {
		b.WriteString(renderNode(n, attachments, resolveImage))
	}
	return b.String()
}

func renderText(n docNode) string {
	text := strings.ReplaceAll(n.Text, "\n", "<br/>")
	text = strings.ReplaceAll(text, "  ", " ")
	text = html.EscapeString(text)
	byType := map[string]bool{}
	for _, m := range n.Marks {
		byType[m.Type] = true
		if m.Type == "link" {
			if href, _ := m.Attrs["href"].(string); safeURL(href) {
				text = `<a href="` + html.EscapeString(href) + `">` + text + `</a>`
			}
		}
	}
	for typ, tag := range markTags {
		if byType[typ] {
			text = "<" + tag + ">" + text + "</" + tag + ">"
		}
	}
	return text
}

func renderImage(n docNode, attachments []Attachment, resolveImage func(string) string) string {
	var imgs []string
	if raw, ok := n.Attrs["images"]; ok {
		if list, ok := raw.([]any); ok {
			for _, item := range list {
				obj, _ := item.(map[string]any)
				id := stringValue(obj["image"])
				for _, a := range attachments {
					if a.Name == id {
						if u := attachmentURL(a, resolveImage); u != "" {
							imgs = append(imgs, `<img src="`+html.EscapeString(u)+`" alt=""/>`)
						}
					}
				}
			}
		}
	}
	if len(imgs) == 0 {
		src := stringValue(n.Attrs["src"])
		if safeURL(src) {
			if resolveImage != nil {
				src = resolveImage(src)
			}
			attrs := `src="` + html.EscapeString(src) + `"`
			for _, k := range []string{"alt", "title", "width", "height"} {
				if v := stringValue(n.Attrs[k]); v != "" {
					attrs += ` ` + k + `="` + html.EscapeString(v) + `"`
				}
			}
			imgs = append(imgs, "<img "+attrs+"/>")
		}
	}
	htmlOut := strings.Join(imgs, "")
	if htmlOut == "" {
		return ""
	}
	if desc := strings.TrimSpace(stringValue(n.Attrs["description"])); desc != "" {
		htmlOut = "<figure>" + htmlOut + "<figcaption>" + html.EscapeString(desc) + "</figcaption></figure>"
	}
	return htmlOut
}

func attachmentURL(a Attachment, resolveImage func(string) string) string {
	u := strings.TrimSpace(a.URL)
	if u == "" {
		u = strings.TrimSpace(a.OriginalURL)
	}
	if u == "" || !safeURL(u) {
		return ""
	}
	if resolveImage != nil {
		u = resolveImage(u)
	}
	return u
}

func stringValue(v any) string {
	s, _ := v.(string)
	return s
}

func safeURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "", "http", "https", "mailto":
		return true
	}
	return false
}

// SummaryPlain extracts readable summary text.
func SummaryPlain(raw json.RawMessage) string {
	rendered := RenderDoc(raw, nil, nil)
	return StripHTML(rendered)
}

var tagRe = regexp.MustCompile(`(?s)<[^>]*>`)

func StripHTML(s string) string {
	s = tagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.Join(strings.Fields(s), " ")
}
