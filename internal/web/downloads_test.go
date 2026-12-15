package web

import "testing"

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
