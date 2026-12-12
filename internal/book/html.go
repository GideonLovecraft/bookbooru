package book

import (
	"io"
	"os"
	"regexp"
	"strings"
)

var (
	htmlTitleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	htmlMetaRe  = regexp.MustCompile(`(?is)<meta\s+[^>]*>`)
	htmlAttrRe  = regexp.MustCompile(`(?is)([a-z_:][-a-z0-9_:.]*)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
)

func readHTML(file string) (Result, error) {
	f, err := os.Open(file)
	if err != nil {
		return Result{}, err
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(io.LimitReader(f, 4<<20))
	if err != nil {
		return Result{}, err
	}
	doc := string(raw)

	var m Metadata
	if t := htmlTitleRe.FindStringSubmatch(doc); t != nil {
		m.Title = plain(t[1])
	}

	meta := map[string]string{}
	for _, tag := range htmlMetaRe.FindAllString(doc, -1) {
		attrs := map[string]string{}
		for _, a := range htmlAttrRe.FindAllStringSubmatch(tag, -1) {
			val := a[2]
			if val == "" {
				val = a[3]
			}
			if val == "" {
				val = a[4]
			}
			attrs[strings.ToLower(a[1])] = val
		}
		name := attrs["name"]
		if name == "" {
			name = attrs["property"]
		}
		if name != "" && attrs["content"] != "" {
			meta[strings.ToLower(name)] = attrs["content"]
		}
	}

	if m.Title == "" {
		m.Title = plain(meta["og:title"])
	}
	m.Author = plain(meta["author"])
	if m.Author == "" {
		m.Author = plain(meta["dc.creator"])
	}
	m.Summary = plain(meta["description"])
	if m.Summary == "" {
		m.Summary = plain(meta["og:description"])
	}
	if kw := meta["keywords"]; kw != "" {
		for _, t := range strings.Split(kw, ",") {
			if t = strings.TrimSpace(t); t != "" {
				m.Tags = append(m.Tags, Tag{Name: t})
			}
		}
	}
	m.Source = strings.TrimSpace(meta["source"])
	return Result{Meta: m}, nil
}
