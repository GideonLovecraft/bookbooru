package web

import (
	"testing"

	"bookbooru/internal/ao3"
)

func TestAO3MetadataHelpers(t *testing.T) {
	if ao3RatingValue("Teen And Up Audiences") != "teen" || ao3RatingValue("Explicit") != "explicit" {
		t.Fatal("rating mapping")
	}
	if ao3LanguageCode("English") != "en" || ao3LanguageCode("Русский") != "ru" {
		t.Fatal("language mapping")
	}
	if ao3Year("2012-06-09") != "2012" || ao3Year("not a date") != "" {
		t.Fatal("year mapping")
	}
	if got := ao3DownloadName(12345, "Author Name", "Work Title"); got != "Author Name - Work Title - ao3_12345" {
		t.Fatalf("filename = %q", got)
	}
	tags := ao3WorkTags(ao3.Work{
		Fandoms: []string{"F"}, Warnings: []string{"W"}, Categories: []string{"Gen"},
		Relationships: []string{"R"}, Characters: []string{"C"}, Tags: []string{"T"},
	})
	if len(tags) != 6 || tags[0].Category != "fandom" || tags[4].Category != "character" || tags[5].Category != "general" {
		t.Fatalf("tags = %+v", tags)
	}
}

func TestAO3ChapterUpdateCheck(t *testing.T) {
	if ao3ChapterCount("4/6") != 4 || ao3ChapterCount("12/12") != 12 || ao3ChapterCount("?") != 0 {
		t.Fatal("chapter count parsing")
	}
	old := ao3Existing{Chapters: "1/1"}
	if !ao3ShouldSkip([]ao3Existing{old}, "1/1") {
		t.Fatal("same chapter count should skip")
	}
	if ao3ShouldSkip([]ao3Existing{old}, "2/2") {
		t.Fatal("more chapters should queue an update")
	}
	if ao3ShouldSkip(nil, "1/1") {
		t.Fatal("new work should not be skipped")
	}
	// Existing rows with unknown chapters are allowed through so the work page
	// can decide, rather than being treated as up to date.
	if ao3ShouldSkip([]ao3Existing{{Chapters: ""}}, "2/2") {
		t.Fatal("unknown existing chapters should be checked")
	}
}
