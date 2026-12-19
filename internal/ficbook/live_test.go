package ficbook

import (
	"context"
	"os"
	"strings"
	"testing"
)

// Optional live contract check:
// BOOKBOORU_LIVE_FICBOOK=1 go test ./internal/ficbook -run TestLive
func TestLiveFicbookPublicPage(t *testing.T) {
	if os.Getenv("BOOKBOORU_LIVE_FICBOOK") == "" {
		t.Skip("set BOOKBOORU_LIVE_FICBOOK=1 to check a public Ficbook work page")
	}
	c := NewClient()
	ctx := context.Background()
	story, err := c.FetchStory(ctx, "https://ficbook.net/readfic/019e557e-a253-761c-be82-960dcbc3bf15")
	if err != nil {
		t.Fatal(err)
	}
	if story.ID == "" || story.Title == "" || len(story.Chapters) == 0 {
		t.Fatalf("story=%+v", story)
	}
	html, err := c.FetchChapter(ctx, story.Chapters[0].URL)
	if err != nil {
		t.Fatal(err)
	}
	if len(html) == 0 {
		t.Fatal("empty chapter")
	}
}

func TestLiveFicbookSearch(t *testing.T) {
	if os.Getenv("BOOKBOORU_LIVE_FICBOOK") == "" {
		t.Skip("set BOOKBOORU_LIVE_FICBOOK=1 to check current Ficbook search")
	}
	c := NewClient()
	ctx := context.Background()
	page, err := c.FetchListing(ctx, "test")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Works) == 0 || !strings.Contains(page.URL, "/search_fanfics?") || page.NextURL == "" {
		t.Fatalf("search page=%+v", page)
	}
	next, err := c.FetchListing(ctx, page.NextURL)
	if err != nil {
		t.Fatal(err)
	}
	if len(next.Works) == 0 || !strings.Contains(next.URL, "p=2") {
		t.Fatalf("next page=%+v", next)
	}
	old, err := c.FetchListing(ctx, "https://ficbook.net/find?find=1&q=test")
	if err != nil || len(old.Works) == 0 {
		t.Fatalf("old /find link: page=%+v err=%v", old, err)
	}
}
