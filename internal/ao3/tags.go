package ao3

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var tagCategoryRE = regexp.MustCompile(`(?is)This tag belongs to the (.+?) Category\.`)

type TagPage struct {
	Name     string   `json:"name"`
	Category string   `json:"category"`
	Parents  []string `json:"parents,omitempty"`
	Synonyms []string `json:"synonyms,omitempty"`
	MetaTags []string `json:"meta_tags,omitempty"`
	Merger   string   `json:"merger,omitempty"`
}

// TagURL builds the AO3 tag page URL. AO3 reserves *s*, *a*, *d*, *q* and *h*
// for slash, ampersand, dot, question mark and hash in tag paths.
func TagURL(name string) string {
	return BaseURL + "/tags/" + tagPath(name)
}

func tagPath(name string) string {
	path := strings.NewReplacer(
		"/", "*s*",
		"&", "*a*",
		".", "*d*",
		"?", "*q*",
		"#", "*h*",
	).Replace(strings.TrimSpace(name))
	// Go escapes '*' as %2A in a path segment; AO3 keeps the star tokens.
	return strings.ReplaceAll(url.PathEscape(path), "%2A", "*")
}

func (c *Client) FetchTag(ctx context.Context, name string) (*TagPage, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("AO3 tag name is empty")
	}
	body, err := c.request(ctx, c.base()+"/tags/"+tagPath(name))
	if err != nil {
		return nil, err
	}
	return ParseTagPage(body)
}

func ParseTagPage(body []byte) (*TagPage, error) {
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}
	root := findFirst(doc, func(n *html.Node) bool {
		return isElement(n) && n.Data == "div" && hasClass(n, "tag") && hasClass(n, "home")
	})
	if root == nil {
		root = doc
	}
	out := &TagPage{}
	if h := findFirst(root, func(n *html.Node) bool {
		return isElement(n) && n.Data == "h2" && hasClass(n, "heading")
	}); h != nil {
		out.Name = strings.TrimSpace(textOf(h))
	}
	if m := tagCategoryRE.FindStringSubmatch(textOf(root)); len(m) == 2 {
		out.Category = strings.TrimSpace(m[1])
	}
	for _, n := range findAll(root, func(n *html.Node) bool {
		return isElement(n) && n.Data == "div" && hasClass(n, "parent")
	}) {
		for _, a := range findAll(n, isAnchor) {
			addUnique(&out.Parents, textOf(a))
		}
	}
	if merger := findFirst(root, func(n *html.Node) bool {
		return isElement(n) && n.Data == "div" && hasClass(n, "merger")
	}); merger != nil {
		for _, a := range findAll(merger, isAnchor) {
			if strings.Contains(attr(a, "href"), "/tags/") {
				if name := strings.TrimSpace(textOf(a)); name != "" {
					out.Merger = name
					break
				}
			}
		}
	}
	if syn := findFirst(root, func(n *html.Node) bool {
		return isElement(n) && n.Data == "div" && hasClass(n, "synonym")
	}); syn != nil {
		for _, a := range findAll(syn, isAnchor) {
			addUnique(&out.Synonyms, textOf(a))
		}
	}
	// The metatag tree's top-level <li> anchors are the direct metatags;
	// nested lists describe their descendants and are not imported.
	if meta := findFirst(root, func(n *html.Node) bool {
		return isElement(n) && n.Data == "div" && hasClass(n, "meta")
	}); meta != nil {
		if ul := findFirst(meta, func(n *html.Node) bool {
			return isElement(n) && n.Data == "ul"
		}); ul != nil {
			for li := ul.FirstChild; li != nil; li = li.NextSibling {
				if !isElement(li) || li.Data != "li" {
					continue
				}
				if a := findFirst(li, isAnchor); a != nil {
					addUnique(&out.MetaTags, textOf(a))
				}
			}
		}
	}
	if out.Name == "" {
		return nil, errors.New("AO3 tag page has no tag name")
	}
	return out, nil
}
