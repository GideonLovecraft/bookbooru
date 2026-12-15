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
