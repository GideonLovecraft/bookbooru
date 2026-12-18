package web

import (
	"testing"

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
