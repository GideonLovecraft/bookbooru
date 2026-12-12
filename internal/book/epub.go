package book

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
)

type epubContainer struct {
	Rootfiles []struct {
		FullPath string `xml:"full-path,attr"`
	} `xml:"rootfiles>rootfile"`
}

type epubOPF struct {
	Metadata struct {
		Title       string   `xml:"title"`
		Creators    []string `xml:"creator"`
		Subjects    []string `xml:"subject"`
		Description string   `xml:"description"`
		Language    string   `xml:"language"`
		Date        string   `xml:"date"`
		Identifiers []string `xml:"identifier"`
		Metas       []struct {
			Name    string `xml:"name,attr"`
			Content string `xml:"content,attr"`
		} `xml:"meta"`
	} `xml:"metadata"`
	Manifest struct {
		Items []struct {
			ID         string `xml:"id,attr"`
			Href       string `xml:"href,attr"`
			MediaType  string `xml:"media-type,attr"`
			Properties string `xml:"properties,attr"`
		} `xml:"item"`
	} `xml:"manifest"`
}

func readEPUB(file string) (Result, error) {
	z, err := zip.OpenReader(file)
	if err != nil {
		return Result{}, err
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
		return Result{}, fmt.Errorf("book: no OPF in %s", file)
	}
	raw, err := read(opfPath)
	if err != nil {
		return Result{}, err
	}
	var opf epubOPF
	if err := xml.Unmarshal(raw, &opf); err != nil {
		return Result{}, err
	}

	var m Metadata
	m.Title = strings.TrimSpace(opf.Metadata.Title)
	m.Author = strings.Join(nonEmpty(opf.Metadata.Creators), " & ")
	m.Summary = plain(opf.Metadata.Description)
	m.Language = strings.TrimSpace(opf.Metadata.Language)
	m.Published = strings.TrimSpace(opf.Metadata.Date)
	for _, ident := range opf.Metadata.Identifiers {
		if strings.HasPrefix(strings.TrimSpace(ident), "http") {
			m.Source = strings.TrimSpace(ident)
			break
		}
	}
	for _, s := range nonEmpty(opf.Metadata.Subjects) {
		m.Tags = append(m.Tags, Tag{Name: s})
	}

	coverID := ""
	for _, meta := range opf.Metadata.Metas {
		if strings.EqualFold(meta.Name, "cover") {
			coverID = meta.Content
			break
		}
	}
	coverIndex := -1
	for i, it := range opf.Manifest.Items {
		if coverID != "" && it.ID == coverID {
			coverIndex = i
			break
		}
		if strings.Contains(it.Properties, "cover-image") {
			coverIndex = i
			break
		}
	}
	if coverIndex < 0 {
		for i, it := range opf.Manifest.Items {
			if strings.HasPrefix(it.MediaType, "image/") {
				coverIndex = i
				break
			}
		}
	}

	var res Result
	res.Meta = m
	if coverIndex >= 0 {
		item := opf.Manifest.Items[coverIndex]
		href, unescapeErr := url.PathUnescape(item.Href)
		if unescapeErr != nil {
			href = item.Href
		}
		data, readErr := read(path.Join(path.Dir(opfPath), href))
		if readErr == nil && len(data) > 0 {
			res.Cover = data
			res.CoverMIME = item.MediaType
			if res.CoverMIME == "" {
				res.CoverMIME = http.DetectContentType(data)
			}
		}
	}
	return res, nil
}

func nonEmpty(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}
