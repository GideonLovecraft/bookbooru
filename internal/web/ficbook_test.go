package web

import (
	"testing"

	"bookbooru/internal/ficbook"
)

func TestFicbookWorkTags(t *testing.T) {
	tags := ficbookWorkTags(&ficbook.Story{
		Fandoms:       []string{"Фэндом"},
		Tags:          []string{"Ангст", "Hurt/Comfort"},
		Relationships: []string{"А/Б"},
		Characters:    []string{"В"},
		Directions:    []string{"Слэш"},
	})
	want := map[string]bool{
		"fandom:Фэндом": true, "general:Ангст": true, "general:Hurt/Comfort": true,
		"relationship:А/Б": true, "character:В": true, "direction:Слэш": true,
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

func TestFicbookYear(t *testing.T) {
	for raw, want := range map[string]string{
		"23 мая 2026 г., 18:55": "2026",
		"":                      "",
		"no year":               "",
	} {
		if got := ficbookYear(raw); got != want {
			t.Errorf("ficbookYear(%q)=%q want %q", raw, got, want)
		}
	}
}
