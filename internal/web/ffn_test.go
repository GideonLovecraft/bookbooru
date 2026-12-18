package web

import (
	"strings"
	"testing"

	"bookbooru/internal/ffn"
	"bookbooru/internal/ranobelib"
)

func TestFFNWorkTags(t *testing.T) {
	tags := ffnWorkTags(&ffn.Story{
		Fandoms:       []string{"Harry Potter"},
		Genres:        []string{"Adventure", "Romance"},
		Characters:    []string{"Ron Weasley"},
		Relationships: []string{"Hermione Granger/Harry Potter"},
	})
	want := map[string]bool{
		"fandom:Harry Potter": true, "genre:Adventure": true, "genre:Romance": true,
		"character:Ron Weasley": true, "relationship:Hermione Granger/Harry Potter": true,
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

func TestFFNYear(t *testing.T) {
	for raw, want := range map[string]string{
		"01-02-24":   "2024",
		"12-31-2023": "2023",
		"":           "",
		"unknown":    "",
	} {
		if got := ffnYear(raw); got != want {
			t.Errorf("ffnYear(%q)=%q want %q", raw, got, want)
		}
	}
}

func TestFFNShouldSkip(t *testing.T) {
	cases := []struct {
		existing []ffnExisting
		chapters string
		want     bool
	}{
		{nil, "10", false},
		{[]ffnExisting{{Chapters: "10"}}, "10", true},
		{[]ffnExisting{{Chapters: "10"}}, "11", false},
		{[]ffnExisting{{Chapters: "10"}}, "", true},
		{[]ffnExisting{{Chapters: "10"}}, "10/12", true},
	}
	for _, tc := range cases {
		if got := ffnShouldSkip(tc.existing, tc.chapters); got != tc.want {
			t.Errorf("ffnShouldSkip(%v,%q)=%v want %v", tc.existing, tc.chapters, got, tc.want)
		}
	}
}

func TestFFNQueueMatches(t *testing.T) {
	req := downloadRequest{Source: "ffn", FFNID: 5904185}
	if !ffnQueueMatches(req, 5904185, "epub") {
		t.Fatal("same FFN story should match")
	}
	if ffnQueueMatches(req, 5904186, "epub") || ffnQueueMatches(downloadRequest{Source: "ao3", FFNID: 5904185}, 5904185, "epub") ||
		ffnQueueMatches(req, 5904185, "html") {
		t.Fatal("different story/source should not match")
	}
}

func TestFFNChapterCheckpoint(t *testing.T) {
	dir := t.TempDir()
	if _, err := readFFNChapterCheckpoint(dir, 3); !isFFNCheckpointMissing(err) {
		t.Fatalf("missing chapter err=%v", err)
	}
	if err := writeFFNChapterCheckpoint(dir, 3, "<p>chapter three</p>"); err != nil {
		t.Fatal(err)
	}
	html, err := readFFNChapterCheckpoint(dir, 3)
	if err != nil || html != "<p>chapter three</p>" {
		t.Fatalf("html=%q err=%v", html, err)
	}
	if _, err := readFFNChapterCheckpoint(dir, 4); !isFFNCheckpointMissing(err) {
		t.Fatalf("chapter 4 should be missing: %v", err)
	}
}

func TestBuildFFNHTML(t *testing.T) {
	out := string(buildFFNHTML(&ffn.Story{
		Fandoms: []string{"Harry Potter"}, Genres: []string{"Drama"}, Rating: "T",
		Characters: []string{"Harry P."}, Status: "complete", Language: "English", Words: 100,
	}, ranobelib.Ebook{
		Title: "Emperor", Author: "Marquis Black", Language: "en",
		Chapters: []ranobelib.EbookChapter{{Title: "Chapter 1", HTML: "<p>Hello</p>"}},
	}))
	if !strings.Contains(out, "<title>Emperor - Marquis Black - Harry Potter</title>") || !strings.Contains(out, "<p>Hello</p>") ||
		!strings.Contains(out, "<h2 class=\"heading\">Chapter 1</h2>") ||
		!strings.Contains(out, "<div id=\"chapters\" class=\"userstuff\">") ||
		!strings.Contains(out, "<div class=\"meta group\">") ||
		!strings.Contains(out, "<div class=\"userstuff\">") ||
		!strings.Contains(out, "<dt>Fandom:</dt>") {
		t.Fatalf("html=%q", out)
	}
}
