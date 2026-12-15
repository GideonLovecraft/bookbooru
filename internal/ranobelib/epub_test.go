package ranobelib

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bookbooru/internal/book"
)

func TestBuildEPUBMetadataTagsAndImages(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n0000000000000000")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(png)
	}))
	defer srv.Close()
	c := NewClient()
	c.BaseURL = srv.URL
	c.Limits = nil
	bookData := Ebook{
		Title: "Volume Title", Author: "An Author", Series: "Series Name", SeriesIndex: "2",
		Language: "ru", Description: "Summary text", SourceURL: "https://ranobelib.me/ru/book/1--x",
		SourceID: "1", Volume: "2", Publisher: "A Publisher", Translator: "A Team", Year: "2020",
		Tags: []string{"Фэнтези", "Магия"}, CoverURL: srv.URL + "/cover.jpg",
		Chapters: []EbookChapter{{Title: "Chapter One", HTML: `<p>Hello</p><img src="` + srv.URL + `/pic.jpg" alt=""/>`}},
	}
	var buf bytes.Buffer
	if err := BuildEPUB(context.Background(), c, bookData, &buf); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "book.epub")
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	meta, err := book.Read(path, "epub")
	if err != nil {
		t.Fatal(err)
	}
	m := meta.Meta
	if m.Title != "Volume Title" || m.Author != "An Author" || m.Language != "ru" ||
		m.Year != "2020" || m.Series != "Series Name" || m.SeriesIndex != "2" ||
		m.Publisher != "A Publisher" || m.Translator != "A Team" ||
		m.Source != "https://ranobelib.me/ru/book/1--x" || len(m.Tags) != 2 {
		t.Fatalf("embedded metadata = %+v", m)
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = z.Close() }()
	names := map[string]bool{}
	for _, f := range z.File {
		names[f.Name] = true
		if strings.HasSuffix(f.Name, ".xhtml") {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			raw, _ := io.ReadAll(rc)
			_ = rc.Close()
			var v struct{}
			if err := xml.Unmarshal(raw, &v); err != nil {
				t.Errorf("%s is not valid XML: %v", f.Name, err)
			}
		}
	}
	if !names["OEBPS/cover.png"] || !names["OEBPS/images/img-001.jpg"] {
		t.Fatalf("missing embedded images in %v", names)
	}
}
