package ficbook

import (
	"context"
	"os"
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
