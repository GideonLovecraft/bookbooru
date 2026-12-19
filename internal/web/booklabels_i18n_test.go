package web

import (
	"strings"
	"testing"

	"bookbooru/internal/i18n"
)

func TestBookTypeOptionsSortedLocalized(t *testing.T) {
	previous := i18n.Current()
	defer i18n.SetLanguage(previous)
	for _, lang := range []string{"en", "ru"} {
		i18n.SetLanguage(lang)
		options := bookTypeOptions()
		if len(options) != len(bookTypeValues) {
			t.Fatalf("%s: got %d options, want %d", lang, len(options), len(bookTypeValues))
		}
		for i := 1; i < len(options); i++ {
			prev := strings.ToLower(options[i-1].Label)
			next := strings.ToLower(options[i].Label)
			if strings.Compare(prev, next) > 0 {
				t.Errorf("%s: %q sorts before %q", lang, options[i].Label, options[i-1].Label)
			}
		}
	}
}

func TestLocalizedBookLabels(t *testing.T) {
	previous := i18n.Current()
	defer i18n.SetLanguage(previous)
	i18n.SetLanguage("ru")
	if got := localizedBookType("short_story"); got != "Короткий рассказ" {
		t.Errorf("short story = %q", got)
	}
	if got := localizedBookType("fanfiction"); got != "Фанфик" {
		t.Errorf("fanfiction = %q", got)
	}
	for slug, want := range map[string]string{
		"article":       "Статья",
		"textbook":      "Учебник",
		"non_fiction":   "Нон-фикшн",
		"academic_work": "Научная работа",
	} {
		if got := localizedBookType(slug); got != want {
			t.Errorf("book type %q = %q, want %q", slug, got, want)
		}
	}
	if got := localizedBookStatus("in_progress"); got != "В процессе" {
		t.Errorf("in-progress status = %q", got)
	}
	if got := localizedBookRating("explicit"); got != "Явный" {
		t.Errorf("explicit rating = %q", got)
	}
	if got := localizedBookRating(""); got != "Без рейтинга" {
		t.Errorf("unrated = %q", got)
	}
}
