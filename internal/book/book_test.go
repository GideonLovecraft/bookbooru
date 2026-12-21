package book

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 3))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestWriteGhostCover(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "ghost.jpg")
	if err := WriteGhostCover(dst); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	img, format, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if format != "jpeg" || img.Bounds().Dx() != thumbW || img.Bounds().Dy() != thumbH {
		t.Fatalf("ghost cover = %s %dx%d", format, img.Bounds().Dx(), img.Bounds().Dy())
	}
}

func writeEPUB(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "[123456] Test Book - Jane Doe.epub")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	zw := zip.NewWriter(f)
	add := func(name string, data []byte) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	add("mimetype", []byte("application/epub+zip"))
	add("META-INF/container.xml", []byte(`<?xml version="1.0"?>
<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles>
</container>`))
	add("OEBPS/content.opf", []byte(`<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:title>Test Book</dc:title>
    <dc:creator>Jane Doe</dc:creator>
    <dc:subject>Fantasy</dc:subject>
    <dc:description>&lt;p&gt;A &lt;b&gt;test&lt;/b&gt; summary.&lt;/p&gt;</dc:description>
    <dc:language>en</dc:language>
    <dc:date>2024</dc:date>
    <dc:identifier>https://example.org/works/123456</dc:identifier>
    <meta name="cover" content="cover-img"/>
  </metadata>
  <manifest>
    <item id="cover-img" href="cover.png" media-type="image/png" properties="cover-image"/>
  </manifest>
</package>`))
	add("OEBPS/cover.png", testPNG(t))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadEPUB(t *testing.T) {
	res, err := Read(writeEPUB(t), "epub")
	if err != nil {
		t.Fatal(err)
	}
	if res.Meta.Title != "Test Book" {
		t.Fatalf("title = %q", res.Meta.Title)
	}
	if res.Meta.Author != "Jane Doe" {
		t.Fatalf("author = %q", res.Meta.Author)
	}
	if res.Meta.Summary != "A test summary." {
		t.Fatalf("summary = %q", res.Meta.Summary)
	}
	if res.Meta.Source != "https://example.org/works/123456" {
		t.Fatalf("source = %q", res.Meta.Source)
	}
	if len(res.Meta.Tags) != 1 || res.Meta.Tags[0].Name != "Fantasy" {
		t.Fatalf("tags = %#v", res.Meta.Tags)
	}
	if len(res.Cover) == 0 || res.CoverMIME != "image/png" {
		t.Fatalf("cover len=%d mime=%q", len(res.Cover), res.CoverMIME)
	}
}

func TestReadFB2(t *testing.T) {
	cover := base64.StdEncoding.EncodeToString(testPNG(t))
	path := filepath.Join(t.TempDir(), "book.fb2")
	xmlDoc := `<?xml version="1.0" encoding="utf-8"?>
<FictionBook xmlns="http://www.gribuser.ru/xml/fictionbook/2.0" xmlns:l="http://www.w3.org/1999/xlink">
  <description><title-info>
    <book-title>FB2 Book</book-title>
    <author><first-name>Ivan</first-name><last-name>Petrov</last-name></author>
    <genre>sf</genre>
    <annotation><p>An <emphasis>annotation</emphasis>.</p></annotation>
    <lang>ru</lang><date>2023</date>
    <coverpage><image l:href="#cover.png"/></coverpage>
    <sequence name="Series" number="2"/>
  </title-info></description>
  <body><section><p>Text</p></section></body>
  <binary id="cover.png" content-type="image/png">` + cover + `</binary>
</FictionBook>`
	if err := os.WriteFile(path, []byte(xmlDoc), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Read(path, "fb2")
	if err != nil {
		t.Fatal(err)
	}
	if res.Meta.Title != "FB2 Book" || res.Meta.Author != "Ivan Petrov" {
		t.Fatalf("title/author = %q / %q", res.Meta.Title, res.Meta.Author)
	}
	if res.Meta.Summary != "An annotation." {
		t.Fatalf("summary = %q", res.Meta.Summary)
	}
	if res.Meta.Series != "Series" || res.Meta.SeriesIndex != "2" {
		t.Fatalf("series = %q / %q", res.Meta.Series, res.Meta.SeriesIndex)
	}
	if len(res.Cover) == 0 || res.CoverMIME != "image/png" {
		t.Fatalf("cover len=%d mime=%q", len(res.Cover), res.CoverMIME)
	}
}

func TestReadFB2Windows1251(t *testing.T) {
	head := []byte(`<?xml version="1.0" encoding="windows-1251"?><FictionBook><description><title-info><book-title>`)
	title := make([]byte, 0, 8)
	for _, r := range "Тест" {
		if r >= 'А' && r <= 'я' {
			title = append(title, byte(0xC0+(r-'А')))
		} else {
			title = append(title, byte(r))
		}
	}
	tail := []byte(`</book-title></title-info></description><body/></FictionBook>`)
	path := filepath.Join(t.TempDir(), "cp1251.fb2")
	if err := os.WriteFile(path, append(append(head, title...), tail...), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Read(path, "fb2")
	if err != nil {
		t.Fatal(err)
	}
	if res.Meta.Title != "Тест" {
		t.Fatalf("title = %q", res.Meta.Title)
	}
}

func TestReadHTML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "book.html")
	doc := `<html><head><title>HTML Book</title>
<meta name="author" content="A. Writer">
<meta name="description" content="A &amp; B">
<meta name="keywords" content="fantasy, adventure">
</head><body><h1>HTML Book</h1></body></html>`
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Read(path, "html")
	if err != nil {
		t.Fatal(err)
	}
	if res.Meta.Title != "HTML Book" || res.Meta.Author != "A. Writer" {
		t.Fatalf("title/author = %q / %q", res.Meta.Title, res.Meta.Author)
	}
	if res.Meta.Summary != "A & B" {
		t.Fatalf("summary = %q", res.Meta.Summary)
	}
	if len(res.Meta.Tags) != 2 {
		t.Fatalf("tags = %#v", res.Meta.Tags)
	}
}

func TestSidecarMerge(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "[42] Title - Author.epub")
	if err := os.WriteFile(file, []byte("not a real epub"), 0o644); err != nil {
		t.Fatal(err)
	}
	sidecar := `{
	  "title": "Sidecar Title",
	  "author": "Sidecar Author",
	  "tags": ["manual", {"name": "Fantasy", "category": "genre"}],
	  "words": 50000,
	  "kudos": 120,
	  "source": "https://archiveofourown.org/works/42"
	}`
	if err := os.WriteFile(SidecarPath(file), []byte(sidecar), 0o644); err != nil {
		t.Fatal(err)
	}
	sc, ok := ReadSidecar(file)
	if !ok {
		t.Fatal("sidecar not read")
	}
	base := Metadata{Tags: []Tag{{Name: "embedded"}, {Name: "Fantasy"}}}
	merged := Merge(base, sc)
	if merged.Title != "Sidecar Title" || merged.Words != 50000 || merged.Kudos != 120 {
		t.Fatalf("merged = %#v", merged)
	}
	if len(merged.Tags) != 3 {
		t.Fatalf("tags = %#v", merged.Tags)
	}
	if merged.Tags[1].Category != "genre" {
		t.Fatalf("sidecar category lost: %#v", merged.Tags[1])
	}
}

func TestNormalizeType(t *testing.T) {
	cases := map[string]string{
		"short story":                  TypeShortStory,
		"Short Story":                  TypeShortStory,
		"short_story":                  TypeShortStory,
		"light novel":                  TypeLightNovel,
		"Light-Novel":                  TypeLightNovel,
		"fanfiction":                   TypeFanfiction,
		"Fan Fiction":                  TypeFanfiction,
		"fanfic":                       TypeFanfiction,
		"article":                      TypeArticle,
		"textbook":                     TypeTextbook,
		"text book":                    TypeTextbook,
		"non-fiction":                  TypeNonfiction,
		"Nonfiction":                   TypeNonfiction,
		"academic work":                TypeAcademicWork,
		"academic_work":                TypeAcademicWork,
		"compilation of short stories": TypeCompilation,
		"anthology":                    TypeCompilation,
		"novel":                        TypeNovel,
		"something else":               "",
	}
	for in, want := range cases {
		if got := NormalizeType(in); got != want {
			t.Errorf("NormalizeType(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseFilename(t *testing.T) {
	id, title, author := ParseFilename("[123456] A Title - An Author")
	if id != 123456 || title != "A Title" || author != "An Author" {
		t.Fatalf("got %d %q %q", id, title, author)
	}
	id, title, author = ParseFilename("Plain Book")
	if id != 0 || title != "Plain Book" || author != "" {
		t.Fatalf("got %d %q %q", id, title, author)
	}
}

func TestPlaceholderSVG(t *testing.T) {
	svg := string(PlaceholderSVG(Metadata{Title: "A <Book>", Author: "Jane & John"}))
	if !strings.Contains(svg, "A &lt;Book&gt;") || !strings.Contains(svg, "Jane &amp; John") {
		t.Fatalf("svg not escaped: %s", svg)
	}
	if !strings.Contains(svg, "<svg") {
		t.Fatal("not svg")
	}
}
