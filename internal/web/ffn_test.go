package web

import (
	"testing"

	"bookbooru/internal/ffn"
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
