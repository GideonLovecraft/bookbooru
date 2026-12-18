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

func TestFFNShouldSkip(t *testing.T) {
	cases := []struct {
		existing int
		chapters string
		want     bool
	}{
		{0, "10", false},
		{10, "10", true},
		{10, "11", false},
		{10, "", true},
		{10, "10/12", true},
	}
	for _, tc := range cases {
		if got := ffnShouldSkip(tc.existing, tc.chapters); got != tc.want {
			t.Errorf("ffnShouldSkip(%d,%q)=%v want %v", tc.existing, tc.chapters, got, tc.want)
		}
	}
}

func TestFFNQueueMatches(t *testing.T) {
	req := downloadRequest{Source: "ffn", FFNID: 5904185}
	if !ffnQueueMatches(req, 5904185) {
		t.Fatal("same FFN story should match")
	}
	if ffnQueueMatches(req, 5904186) || ffnQueueMatches(downloadRequest{Source: "ao3", FFNID: 5904185}, 5904185) {
		t.Fatal("different story/source should not match")
	}
}
