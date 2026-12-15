package web

import (
	"testing"

	"bookbooru/internal/ranobelib"
)

func TestParseRanobeInput(t *testing.T) {
	slug, lang, err := parseRanobeInput("https://ranobelib.me/ru/book/26690--omniscient-readers-viewpoint-novel")
	if err != nil || slug != "26690--omniscient-readers-viewpoint-novel" || lang != "ru" {
		t.Fatalf("slug=%q lang=%q err=%v", slug, lang, err)
	}
	slug, lang, err = parseRanobeInput("en/book/123--title")
	if err != nil || slug != "123--title" || lang != "en" {
		t.Fatalf("slug=%q lang=%q err=%v", slug, lang, err)
	}
	if _, _, err := parseRanobeInput("26690"); err == nil {
		t.Fatal("numeric-only input should be rejected with a URL hint")
	}
}

func TestRanobeChapterTitle(t *testing.T) {
	cases := []struct {
		ch   ranobelib.Chapter
		want string
	}{
		{ranobelib.Chapter{Number: "1.1", Name: "Start"}, "1.1. Start"},
		{ranobelib.Chapter{Number: "2", Name: "2. Start"}, "2. Start"},
		{ranobelib.Chapter{Number: "3", Name: ""}, "Chapter 3"},
		{ranobelib.Chapter{Name: "Prologue"}, "Prologue"},
	}
	for _, c := range cases {
		if got := ranobeChapterTitle(c.ch); got != c.want {
			t.Errorf("ranobeChapterTitle(%+v) = %q, want %q", c.ch, got, c.want)
		}
	}
}
