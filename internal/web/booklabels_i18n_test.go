package web

import (
	"testing"

	"bookbooru/internal/i18n"
)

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
