package web

import (
	"strings"
	"testing"

	"bookbooru/internal/ranobelib"
	"bookbooru/internal/wattpad"
)

func TestWattpadWorkTags(t *testing.T) {
	tags := wattpadWorkTags(&wattpad.Story{
		Categories: []string{"Fanfiction", "Romance"},
		Tags:       []string{"harry", "harrypotter"},
	})
	want := map[string]bool{
		"genre:Fanfiction": true, "genre:Romance": true,
		"general:harry": true, "general:harrypotter": true,
	}
	if len(tags) != len(want) {
		t.Fatalf("tags=%+v", tags)
	}
	for _, tag := range tags {
		if !want[tag.Category+":"+tag.Name] {
			t.Fatalf("unexpected tag=%+v", tag)
		}
	}
}

func TestWattpadYear(t *testing.T) {
	for raw, want := range map[string]string{
		"2013-06-17T18:35:46Z": "2013",
		"":                     "",
		"unknown":              "",
	} {
		if got := wattpadYear(raw); got != want {
			t.Errorf("wattpadYear(%q)=%q want %q", raw, got, want)
		}
	}
}

func TestWattpadFormats(t *testing.T) {
	if wattpadNormalizeFormat("") != "epub" || wattpadNormalizeFormat(" HTML ") != "html" {
		t.Fatal("format normalization")
	}
	if !wattpadValidFormat("epub") || !wattpadValidFormat("html") || wattpadValidFormat("pdf") {
		t.Fatal("format validation")
	}
}

func TestWattpadQueueMatches(t *testing.T) {
	req := downloadRequest{Source: "wattpad", Slug: "6315313"}
	if !wattpadQueueMatches(req, "6315313", "epub") {
		t.Fatal("same Wattpad story/format should match")
	}
	if wattpadQueueMatches(req, "6315314", "epub") ||
		wattpadQueueMatches(downloadRequest{Source: "ffn", Slug: "6315313"}, "6315313", "epub") ||
		wattpadQueueMatches(req, "6315313", "html") {
		t.Fatal("different story/source/format should not match")
	}
}

func TestWattpadShouldSkip(t *testing.T) {
	cases := []struct {
		existing []wattpadExisting
		chapters string
		want     bool
	}{
		{nil, "10", false},
		{[]wattpadExisting{{Chapters: "10"}}, "10", true},
		{[]wattpadExisting{{Chapters: "10"}}, "11", false},
		{[]wattpadExisting{{Chapters: "10"}}, "", true},
	}
	for _, tc := range cases {
		if got := wattpadShouldSkip(tc.existing, tc.chapters); got != tc.want {
			t.Errorf("wattpadShouldSkip(%v,%q)=%v want %v", tc.existing, tc.chapters, got, tc.want)
		}
	}
}

func TestWattpadCheckpointDir(t *testing.T) {
	got := wattpadCheckpointDir(`C:\data`, "6315313")
	if !strings.HasSuffix(got, `wattpad\downloads\6315313`) {
		t.Fatalf("dir=%q", got)
	}
	if strings.Contains(wattpadCheckpointDir(`C:\data`, `..\x`), "..") {
		t.Fatal("story id must not escape checkpoint directory")
	}
}

func TestBuildWattpadHTML(t *testing.T) {
	out := string(buildWattpadHTML(&wattpad.Story{
		Categories: []string{"Fantasy"}, Tags: []string{"magic"}, Rating: "mature",
		Status: "complete", Language: "English", Length: 100, Reads: 20, Votes: 3,
	}, ranobelib.Ebook{
		Title: "Emperor", Author: "Marquis Black", Language: "en",
		Chapters: []ranobelib.EbookChapter{{Title: "Part 1", HTML: "<p>Hello</p>"}},
	}))
	if !strings.Contains(out, "<title>Emperor - Marquis Black - Wattpad</title>") || !strings.Contains(out, "<p>Hello</p>") ||
		!strings.Contains(out, "<h2 class=\"heading\">Part 1</h2>") ||
		!strings.Contains(out, "<div id=\"chapters\" class=\"userstuff\">") ||
		!strings.Contains(out, "<dt>Category:</dt>") ||
		!strings.Contains(out, "<dt>Additional Tags:</dt>") {
		t.Fatalf("html=%q", out)
	}
}
