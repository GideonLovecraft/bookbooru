package web

import (
	"archive/zip"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bookbooru/internal/book"
	"bookbooru/internal/gallery"
	"bookbooru/internal/models"
)

func TestAO3ConvertedTagsFromWorkTags(t *testing.T) {
	got := ao3ConvertedTagsFromWorkTags([]models.WorkTag{
		{TagName: "Fluff", Category: "general"},
		{TagName: "fluff", Category: "general"},
		{TagName: "html", Category: "general"},
		{TagName: "epub", Category: "meta"},
		{TagName: "Author Name", Category: "author"},
		{TagName: "AO3 Source", Category: "meta"},
	})
	names := map[string]bool{}
	for _, tag := range got {
		names[strings.ToLower(tag.Name)] = true
	}
	if len(got) != 3 || !names["fluff"] || !names["ao3 source"] || !names["epub"] {
		t.Fatalf("converted tags = %#v", got)
	}
	if names["html"] || names["author name"] {
		t.Fatalf("format or metadata tags leaked into EPUB tags: %#v", got)
	}
}

func TestAO3HTMLConversionReplacesHTMLWithEPUB(t *testing.T) {
	root := t.TempDir()
	s, cx := openStateTestServer(t, root)
	rawHTML := []byte(`<html><head><title>Test AO3 Work</title></head><body>
	<div id="preface"><h2 class="toc-heading">Preface</h2>
		<p class="message"><b>Test AO3 Work</b><br>Posted originally on the Archive of Our Own.</p>
		<div class="meta"><dl class="tags">
			<dt>Rating:</dt><dd>Teen And Up Audiences</dd>
			<dt>Archive Warning:</dt><dd>No Archive Warnings Apply</dd>
			<dt>Category:</dt><dd>Gen</dd>
			<dt>Fandoms:</dt><dd>Test Fandom</dd>
			<dt>Relationships:</dt><dd>Alice/Bob</dd>
			<dt>Characters:</dt><dd>Alice, Bob</dd>
			<dt>Additional Tags:</dt><dd>Fluff</dd>
		</dl><dt>Summary:</dt><dd><p>Test AO3 summary.</p></dd><dt>Stats:</dt><dd>Words: 1,234</dd></div>
	</div>
	<div id="chapters" class="userstuff">
		<div class="meta group"><h2 class="heading">Chapter 1: One</h2>
			<p>Chapter Summary</p><blockquote class="userstuff"><p>First chapter summary.</p></blockquote>
			<p>Chapter Notes</p><div class="endnote-link">See the end of the chapter for <a href="#endnotes1">notes</a>.</div></div>
		<div class="userstuff"><p>First chapter body.<br>Line two.</p><hr><p>First chapter after rule with <a href="#endnotes1">a note link</a>.</p></div>
		<div class="meta" id="endnotes1"><p>Chapter End Notes</p><blockquote class="userstuff"><p>First chapter endnote.</p></blockquote></div>
		<div class="meta group"><h2 class="heading">Chapter 2: Two</h2></div>
		<div class="userstuff"><p>Second chapter body.</p></div>
	</div>
	<div id="afterword"><h2 class="toc-heading">Afterword</h2><p>Thanks for reading.</p></div>
	</body></html>`)
	htmlPath := filepath.Join(cx.GalleryPath, "Converter Test - Test AO3 Work - ao3_12345.html")
	if err := os.WriteFile(htmlPath, rawHTML, 0o644); err != nil {
		t.Fatal(err)
	}
	side := book.Metadata{
		Title: "Test AO3 Work", Author: "Test Author", Language: "en",
		Type: "fanfiction", Series: "Test Series", SeriesIndex: "2", Year: "2023",
		Source: "https://archiveofourown.org/works/12345",
		Rating: "explicit", Warnings: "Underage Sex", Category: "F/M",
		Status: "in_progress", Words: 1234, Chapters: "2/?",
		Kudos: 5, Hits: 10, Bookmarks: 2, Comments: 3,
		Published: "2023-01-01", Updated: "2023-02-01",
		Tags: []book.Tag{
			{Name: "Test Fandom", Category: "fandom"},
			{Name: "Fluff", Category: "general"},
			{Name: "AO3", Category: "general"},
			{Name: "html", Category: "general"},
			{Name: "html", Category: "meta"},
		},
		Extra: map[string]any{
			"ao3_id": 12345, "ao3_url": "https://archiveofourown.org/works/12345",
			"ao3_format": "html", "ao3_language": "English",
		},
	}
	sideRaw, err := json.MarshalIndent(side, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	sidecar := book.SidecarPath(htmlPath)
	if err := os.WriteFile(sidecar, sideRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	img, _, err := gallery.Ingest(cx.Handle, htmlPath, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(sidecar); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if _, err := cx.DB.Write.Exec(`UPDATE files SET meta_mtime = 0 WHERE id = ?`, img.ID); err != nil {
		t.Fatal(err)
	}
	bm, err := gallery.LoadBookMeta(cx.DB.Read, img.ID)
	if err != nil {
		t.Fatal(err)
	}
	extra, ok := s.ao3HTMLConversionExtra(img, bm)
	if !ok {
		t.Fatal("AO3 HTML book was not detected")
	}
	wantTags, err := s.ao3HTMLConvertTags(img.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, tag := range wantTags {
		if strings.EqualFold(tag.Name, "html") {
			t.Fatalf("format tag was not replaced: %#v", wantTags)
		}
	}
	var hasEPUBTag bool
	for _, tag := range wantTags {
		if strings.EqualFold(tag.Name, "epub") {
			hasEPUBTag = true
		}
	}
	if !hasEPUBTag {
		t.Fatalf("converted tags are missing epub: %#v", wantTags)
	}
	data, err := s.buildAO3HTMLEpub(context.Background(), img, bm, extra)
	if err != nil {
		t.Fatal(err)
	}
	stage := s.convertStagingPath(img.ID)
	if err := os.MkdirAll(filepath.Dir(stage), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeFileAtomic(stage, data); err != nil {
		t.Fatal(err)
	}
	workID := s.workIDForFile(img.ID)
	removed, err := s.finalizeAO3HTMLConversion(img, bm, extra, stage)
	if err != nil {
		t.Fatal(err)
	}
	if !removed {
		t.Fatal("original HTML was not moved to trash")
	}
	if s.workIDForFile(img.ID) != workID {
		t.Fatalf("converted file moved to another work %d, want %d", s.workIDForFile(img.ID), workID)
	}
	var fileType, newPath string
	if err := cx.DB.Read.QueryRow(`SELECT file_type, canonical_path FROM files WHERE id = ?`, img.ID).Scan(&fileType, &newPath); err != nil {
		t.Fatal(err)
	}
	if fileType != "epub" || !strings.HasSuffix(newPath, ".epub") {
		t.Fatalf("converted file row type=%q path=%q", fileType, newPath)
	}
	var primary int64
	if err := cx.DB.Read.QueryRow(`SELECT primary_file_id FROM works WHERE id = ?`, workID).Scan(&primary); err != nil {
		t.Fatal(err)
	}
	if primary != img.ID {
		t.Fatalf("work default = %d, want %d", primary, img.ID)
	}
	if _, err := os.Stat(htmlPath); !os.IsNotExist(err) {
		t.Fatalf("original HTML still exists in the gallery, err = %v", err)
	}
	trashPath := filepath.Join(root, "data", "trash", "converted", fmt.Sprint(img.ID), filepath.Base(htmlPath))
	if _, err := os.Stat(trashPath); err != nil {
		t.Fatalf("original HTML was not moved to trash: %v", err)
	}
	var epubExtra string
	if err := cx.DB.Read.QueryRow(`SELECT extra FROM book_metadata WHERE file_id = ?`, img.ID).Scan(&epubExtra); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(epubExtra, `"ao3_format":"epub"`) {
		t.Fatalf("EPUB metadata extra = %s", epubExtra)
	}
	if !strings.Contains(epubExtra, `"ao3_id":12345`) {
		t.Fatalf("EPUB metadata extra lost the AO3 origin: %s", epubExtra)
	}
	var rating, warnings, category, status, bookType, chaptersMeta, published, updated, series, seriesIndex, year string
	var words, kudos, hits, bookmarks, comments int64
	if err := cx.DB.Read.QueryRow(`SELECT rating, warnings, category, status, book_type, chapters,
		published, updated, series, series_index, year, words, kudos, hits, bookmarks, comments
		FROM book_metadata WHERE file_id = ?`, img.ID).Scan(&rating, &warnings, &category,
		&status, &bookType, &chaptersMeta, &published, &updated, &series, &seriesIndex, &year,
		&words, &kudos, &hits, &bookmarks, &comments); err != nil {
		t.Fatal(err)
	}
	if rating != "explicit" || warnings != "Underage Sex" || category != "F/M" ||
		status != "in_progress" || bookType != "fanfiction" || chaptersMeta != "2/?" ||
		published != "2023-01-01" || updated != "2023-02-01" || series != "Test Series" ||
		seriesIndex != "2" || year != "2023" || words != 1234 || kudos != 5 || hits != 10 ||
		bookmarks != 2 || comments != 3 {
		t.Fatalf("conversion changed the AO3 metadata: rating=%q warnings=%q category=%q status=%q "+
			"type=%q chapters=%q published=%q updated=%q series=%q index=%q year=%q words=%d "+
			"kudos=%d hits=%d bookmarks=%d comments=%d", rating, warnings, category, status, bookType,
			chaptersMeta, published, updated, series, seriesIndex, year, words, kudos, hits, bookmarks, comments)
	}
	res, err := book.Read(newPath, "epub")
	if err != nil {
		t.Fatal(err)
	}
	if res.Meta.Title != "Test AO3 Work" || res.Meta.Author != "Test Author" || res.Meta.Language != "en" {
		t.Fatalf("EPUB metadata = %+v", res.Meta)
	}
	if len(res.Meta.Tags) != len(wantTags) {
		t.Fatalf("EPUB tags = %+v, want %+v", res.Meta.Tags, wantTags)
	}
	gotTags := map[string]bool{}
	for _, tag := range res.Meta.Tags {
		gotTags[strings.ToLower(tag.Name)] = true
	}
	for _, tag := range wantTags {
		if !gotTags[strings.ToLower(tag.Name)] {
			t.Fatalf("EPUB is missing tag %q: %+v", tag.Name, res.Meta.Tags)
		}
	}
	if gotTags["html"] || !gotTags["epub"] {
		t.Fatalf("EPUB format tags = %+v", res.Meta.Tags)
	}
	zr, err := zip.OpenReader(newPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = zr.Close() }()
	chapters := 0
	chapterText := map[string]string{}
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, ".xhtml") {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			b, err := io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				t.Fatal(err)
			}
			var check struct{}
			if err := xml.Unmarshal(b, &check); err != nil {
				t.Fatalf("%s is not well-formed XML: %v", f.Name, err)
			}
		}
		if strings.HasPrefix(f.Name, "OEBPS/chapter-") && strings.HasSuffix(f.Name, ".xhtml") {
			chapters++
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			b, err := io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				t.Fatal(err)
			}
			chapterText[f.Name] = string(b)
		}
	}
	preface := chapterText["OEBPS/chapter-1.xhtml"]
	storyOne := chapterText["OEBPS/chapter-2.xhtml"]
	storyTwo := chapterText["OEBPS/chapter-3.xhtml"]
	afterword := chapterText["OEBPS/chapter-4.xhtml"]
	if chapters != 4 {
		t.Fatalf("chapter files = %d, want preface + 2 story chapters + afterword", chapters)
	}
	for _, want := range []string{"Rating:", "Teen And Up Audiences", "Archive Warning:", "No Archive Warnings Apply",
		"Category:", "Gen", "Fandoms:", "Test Fandom", "Relationships:", "Alice/Bob", "Characters:",
		"Alice, Bob", "Additional Tags:", "Fluff", "Summary:", "Test AO3 summary.", "Stats:", "Words: 1,234"} {
		if !strings.Contains(preface, want) {
			t.Fatalf("preface page is missing %q: %s", want, preface)
		}
	}
	for _, want := range []string{"Chapter 1: One", "Chapter Summary", "First chapter summary.",
		"Chapter Notes", `href="#endnotes1"`, "First chapter body.", "First chapter after rule",
		`id="endnotes1"`, "Chapter End Notes", "First chapter endnote."} {
		if !strings.Contains(storyOne, want) {
			t.Fatalf("chapter 1 page is missing %q: %s", want, storyOne)
		}
	}
	if !strings.Contains(storyTwo, "Chapter 2: Two") || !strings.Contains(storyTwo, "Second chapter body.") {
		t.Fatalf("chapter 2 page = %s", storyTwo)
	}
	if !strings.Contains(afterword, "Thanks for reading.") {
		t.Fatalf("afterword page = %s", afterword)
	}
	rows, err := cx.DB.Read.Query(`SELECT t.name, tc.name FROM work_tags wt
		JOIN tags t ON t.id = wt.tag_id JOIN tag_categories tc ON tc.id = t.category_id
		WHERE wt.file_id = ?`, img.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	workTags := map[string]bool{}
	for rows.Next() {
		var name, category string
		if err := rows.Scan(&name, &category); err != nil {
			t.Fatal(err)
		}
		workTags[category+":"+strings.ToLower(name)] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if workTags["general:html"] || workTags["meta:html"] {
		t.Fatalf("converted work still has an html format tag: %#v", workTags)
	}
	if !workTags["meta:epub"] {
		t.Fatalf("converted work is missing meta:epub: %#v", workTags)
	}
	if !workTags["general:ao3"] || !workTags["general:fluff"] || !workTags["fandom:test_fandom"] {
		t.Fatalf("converted work lost its ordinary tags: %#v", workTags)
	}
}
