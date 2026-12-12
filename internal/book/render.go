package book

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"mime"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strings"
)

type epubSpine struct {
	Itemrefs []struct {
		IDRef  string `xml:"idref,attr"`
		Linear string `xml:"linear,attr"`
	} `xml:"itemref"`
}

// RenderEPUB flattens the spine into one sanitized HTML body. Assets are
// rewritten to assetBase + their zip path, served by the reader's asset route.
func RenderEPUB(file, assetBase string) (string, error) {
	z, err := zip.OpenReader(file)
	if err != nil {
		return "", err
	}
	defer func() { _ = z.Close() }()

	byName := make(map[string]*zip.File, len(z.File))
	for _, f := range z.File {
		byName[f.Name] = f
	}
	read := func(name string) ([]byte, error) {
		f, ok := byName[name]
		if !ok {
			return nil, fmt.Errorf("book: epub entry %q not found", name)
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer func() { _ = rc.Close() }()
		return io.ReadAll(io.LimitReader(rc, 8<<20))
	}

	opfPath := ""
	if raw, err := read("META-INF/container.xml"); err == nil {
		var c epubContainer
		if xml.Unmarshal(raw, &c) == nil && len(c.Rootfiles) > 0 {
			opfPath = c.Rootfiles[0].FullPath
		}
	}
	if opfPath == "" {
		for name := range byName {
			if strings.HasSuffix(strings.ToLower(name), ".opf") {
				opfPath = name
				break
			}
		}
	}
	if opfPath == "" {
		return "", fmt.Errorf("book: no OPF in %s", file)
	}
	raw, err := read(opfPath)
	if err != nil {
		return "", err
	}
	var opf struct {
		Manifest struct {
			Items []struct {
				ID        string `xml:"id,attr"`
				Href      string `xml:"href,attr"`
				MediaType string `xml:"media-type,attr"`
			} `xml:"item"`
		} `xml:"manifest"`
		Spine epubSpine `xml:"spine"`
	}
	if err := xml.Unmarshal(raw, &opf); err != nil {
		return "", err
	}
	byID := make(map[string]string, len(opf.Manifest.Items))
	for _, it := range opf.Manifest.Items {
		if it.ID != "" && it.Href != "" {
			byID[it.ID] = it.Href
		}
	}

	var names []string
	for _, ref := range opf.Spine.Itemrefs {
		if strings.EqualFold(ref.Linear, "no") {
			continue
		}
		if href := byID[ref.IDRef]; href != "" {
			names = append(names, path.Join(path.Dir(opfPath), href))
		}
	}
	if len(names) == 0 {
		for name := range byName {
			lower := strings.ToLower(name)
			if strings.HasSuffix(lower, ".xhtml") || strings.HasSuffix(lower, ".html") || strings.HasSuffix(lower, ".htm") {
				names = append(names, name)
			}
		}
		sort.Strings(names)
	}

	assetBase = strings.TrimSuffix(assetBase, "/") + "/"
	var out strings.Builder
	for i, name := range names {
		raw, err := read(name)
		if err != nil {
			continue
		}
		body := bodyOf(string(raw))
		body = rewriteAssetURLs(body, path.Dir(name), assetBase, byName)
		body = SanitizeHTML(body)
		fmt.Fprintf(&out, `<section class="epub-chapter" id="chapter-%d">%s</section>`, i+1, body)
	}
	if out.Len() == 0 {
		return "", fmt.Errorf("book: no readable chapters in %s", file)
	}
	return out.String(), nil
}

// SanitizeHTML removes executable content from untrusted book HTML.
func SanitizeHTML(s string) string {
	for _, re := range []*regexp.Regexp{
		regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`),
		regexp.MustCompile(`(?is)<script\b[^>]*/>`),
		regexp.MustCompile(`(?is)<iframe\b[^>]*>.*?</iframe>`),
		regexp.MustCompile(`(?is)<object\b[^>]*>.*?</object>`),
		regexp.MustCompile(`(?is)<embed\b[^>]*>`),
		regexp.MustCompile(`(?is)<link\b[^>]*>`),
		regexp.MustCompile(`(?is)\son[a-z]+\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)`),
	} {
		s = re.ReplaceAllString(s, "")
	}
	return s
}

var bodyRe = regexp.MustCompile(`(?is)<body[^>]*>(.*?)</body>`)

func bodyOf(s string) string {
	if m := bodyRe.FindStringSubmatch(s); m != nil {
		return m[1]
	}
	return s
}

var assetAttrRe = regexp.MustCompile(`(?is)(src|poster|xlink:href)\s*=\s*("([^"]*)"|'([^']*)')`)

func rewriteAssetURLs(body, chapterDir, assetBase string, byName map[string]*zip.File) string {
	return assetAttrRe.ReplaceAllStringFunc(body, func(match string) string {
		sub := assetAttrRe.FindStringSubmatch(match)
		if sub == nil {
			return match
		}
		attr, quote := sub[1], sub[2][:1]
		ref := sub[3]
		if ref == "" {
			ref = sub[4]
		}
		low := strings.ToLower(ref)
		if strings.HasPrefix(low, "http") || strings.HasPrefix(low, "data:") ||
			strings.HasPrefix(low, "#") || strings.HasPrefix(low, "mailto:") || strings.HasPrefix(low, "/") {
			return match
		}
		if i := strings.IndexAny(ref, "?#"); i >= 0 {
			ref = ref[:i]
		}
		resolved := path.Join(chapterDir, ref)
		if _, ok := byName[resolved]; !ok {
			return match
		}
		return attr + "=" + quote + assetBase + escapeZipPath(resolved) + quote
	})
}

func escapeZipPath(p string) string {
	parts := strings.Split(p, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return strings.Join(parts, "/")
}

// ReadAsset returns one zip entry and its content type.
func ReadAsset(file, name string) ([]byte, string, error) {
	clean := strings.TrimPrefix(path.Clean("/"+name), "/")
	if clean == "" || strings.Contains(clean, "..") {
		return nil, "", fmt.Errorf("book: bad asset path")
	}
	z, err := zip.OpenReader(file)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = z.Close() }()
	for _, f := range z.File {
		if f.Name != clean {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, "", err
		}
		defer func() { _ = rc.Close() }()
		data, err := io.ReadAll(io.LimitReader(rc, 16<<20))
		if err != nil {
			return nil, "", err
		}
		ctype := mime.TypeByExtension(path.Ext(clean))
		if ctype == "" {
			ctype = "application/octet-stream"
		}
		return data, ctype, nil
	}
	return nil, "", fmt.Errorf("book: asset %q not found", name)
}
