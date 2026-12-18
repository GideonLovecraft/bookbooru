package wattpad

import (
	"context"
	"os"
	"testing"
)

// Optional live contract check:
// BOOKBOORU_LIVE_WATTPAD=1 go test ./internal/wattpad -run TestLive
func TestLiveWattpadAPI(t *testing.T) {
	if os.Getenv("BOOKBOORU_LIVE_WATTPAD") == "" {
		t.Skip("set BOOKBOORU_LIVE_WATTPAD=1 to check the public Wattpad API")
	}
	c := NewClient()
	ctx := context.Background()
	page, err := c.FetchListing(ctx, "harry potter")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Works) == 0 || page.Works[0].ID == "" || page.Works[0].Categories == nil {
		t.Fatalf("listing=%+v", page)
	}
	story, err := c.FetchStory(ctx, page.Works[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(story.Parts) == 0 || story.Title == "" {
		t.Fatalf("story=%+v", story)
	}
	chapter, err := c.FetchChapter(ctx, story.Parts[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(chapter) == 0 {
		t.Fatal("empty chapter")
	}
}
