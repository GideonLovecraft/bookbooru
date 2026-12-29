package web

import (
	"reflect"
	"strings"
	"testing"
)

func TestDownloadScopeRuns(t *testing.T) {
	cases := []struct {
		name  string
		scope downloadScope
		total int
		want  []chapterRun
	}{
		{"all", downloadScope{}, 7, []chapterRun{{1, 7}}},
		{"from only", downloadScope{Start: 4}, 7, []chapterRun{{4, 7}}},
		{"to only", downloadScope{End: 3}, 7, []chapterRun{{1, 3}}},
		{"range", downloadScope{Start: 3, End: 5}, 7, []chapterRun{{3, 5}}},
		{"split all", downloadScope{SplitEvery: 3}, 7, []chapterRun{{1, 3}, {4, 6}, {7, 7}}},
		{"range split", downloadScope{Start: 2, End: 8, SplitEvery: 3}, 10, []chapterRun{{2, 4}, {5, 7}, {8, 8}}},
		{"from split", downloadScope{Start: 6, SplitEvery: 2}, 9, []chapterRun{{6, 7}, {8, 9}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.scope.runs(tc.total)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
	if _, err := (downloadScope{Start: 9}).runs(7); err == nil {
		t.Fatal("expected start past end to fail")
	}
}

func TestChapterCountTotal(t *testing.T) {
	for raw, want := range map[string]int{"7": 7, "3/10": 10, "1,234": 1234, "2/1,000": 1000} {
		if got := chapterCountTotal(raw); got != want {
			t.Errorf("%q = %d, want %d", raw, got, want)
		}
	}
}

func TestParseAO3HTMLChapters(t *testing.T) {
	raw := []byte(`<html><body><div id="chapters" class="userstuff"><h2 class="toc-heading">One</h2><div class="userstuff"><p>First body</p></div></div><div id="chapters" class="userstuff"><div class="meta group"><h2 class="heading">Two</h2></div><div class="userstuff"><p>Second body</p></div></div></body></html>`)
	chapters, err := parseAO3HTMLChapters(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(chapters) != 2 || chapters[0].Title != "One" || chapters[1].Title != "Two" {
		t.Fatalf("unexpected chapters: %#v", chapters)
	}
	if chapters[0].HTML == "" || chapters[1].HTML == "" {
		t.Fatal("chapter bodies were not extracted")
	}
}

func TestParseAO3HTMLChaptersNativeMultiChapter(t *testing.T) {
	raw := []byte(`<html><body><div id="chapters" class="userstuff">
		<div class="meta group"><h2 class="heading">Chapter 1: Alice</h2><blockquote class="userstuff"><p>Summary one</p></blockquote></div>
		<div class="userstuff"><p>Body one</p></div>
		<div class="meta endnotes1"><h3>Chapter End Notes</h3><p>Note one</p></div>
		<div class="meta group"><h2 class="heading">Chapter 2: Bob</h2></div>
		<div class="userstuff"><p>Body two</p></div>
	</div></body></html>`)
	chapters, err := parseAO3HTMLChapters(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(chapters) != 2 || chapters[0].Title != "Chapter 1: Alice" || chapters[1].Title != "Chapter 2: Bob" {
		t.Fatalf("chapters = %#v", chapters)
	}
	if !strings.Contains(chapters[0].HTML, "Body one") || strings.Contains(chapters[0].HTML, "Body two") ||
		!strings.Contains(chapters[1].HTML, "Body two") {
		t.Fatalf("chapter bodies were split incorrectly: %#v", chapters)
	}
}

func TestParseAO3HTMLDocumentKeepsPrefaceNotesAndAfterword(t *testing.T) {
	raw := []byte(`<html><body>
		<div id="preface"><h2 class="toc-heading">Preface</h2><p>Rating: Teen And Up Audiences</p><p>Archive Warning: No Archive Warnings Apply</p><div class="meta"><dl class="tags"><dt>Additional Tags:</dt><dd>Fluff</dd></dl></div><p>Summary: A test summary.</p></div>
		<div id="chapters" class="userstuff">
			<div class="meta group"><h2 class="heading">Chapter 1: Alice</h2><p>Chapter Summary</p><blockquote class="userstuff"><p>Summary one</p></blockquote><p>Chapter Notes</p><div class="endnote-link">See the end of the chapter for <a href="#endnotes1">notes</a></div></div>
			<div class="userstuff"><p>Body one with <a href="#endnotes1">more notes</a>.</p></div>
			<div class="meta" id="endnotes1"><p>Chapter End Notes</p><blockquote class="userstuff"><p>Note one</p></blockquote></div>
			<div class="meta group"><h2 class="heading">Chapter 2: Bob</h2></div>
			<div class="userstuff"><p>Body two</p></div>
		</div>
		<div id="afterword"><h2 class="toc-heading">Afterword</h2><p>Please comment.</p></div>
	</body></html>`)
	doc, err := parseAO3HTMLDocument(raw)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Preface == nil || doc.Preface.Title != "Preface" ||
		!strings.Contains(doc.Preface.HTML, "Rating: Teen And Up Audiences") ||
		!strings.Contains(doc.Preface.HTML, "Additional Tags:") ||
		strings.Contains(doc.Preface.HTML, ">Preface<") {
		t.Fatalf("preface = %#v", doc.Preface)
	}
	if doc.Afterword == nil || doc.Afterword.Title != "Afterword" ||
		!strings.Contains(doc.Afterword.HTML, "Please comment.") {
		t.Fatalf("afterword = %#v", doc.Afterword)
	}
	if len(doc.Chapters) != 2 || doc.Chapters[0].Title != "Chapter 1: Alice" ||
		doc.Chapters[1].Title != "Chapter 2: Bob" {
		t.Fatalf("chapters = %#v", doc.Chapters)
	}
	first := doc.Chapters[0].HTML
	for _, want := range []string{
		"Chapter Summary", "Summary one", "Chapter Notes", `href="#endnotes1"`,
		`id="endnotes1"`, "Body one", "Chapter End Notes", "Note one",
	} {
		if !strings.Contains(first, want) {
			t.Fatalf("chapter 1 is missing %q: %s", want, first)
		}
	}
	if strings.Contains(first, "Chapter 1: Alice") || strings.Contains(first, "Body two") {
		t.Fatalf("chapter 1 has the heading or next chapter: %s", first)
	}
	if strings.Contains(doc.Chapters[1].HTML, "endnotes1") ||
		!strings.Contains(doc.Chapters[1].HTML, "Body two") {
		t.Fatalf("chapter 2 = %#v", doc.Chapters[1])
	}
	// Chapter-range downloads count story chapters only.
	chapters, err := parseAO3HTMLChapters(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(chapters) != 2 {
		t.Fatalf("parseAO3HTMLChapters returned %d chapters, want 2", len(chapters))
	}
}
