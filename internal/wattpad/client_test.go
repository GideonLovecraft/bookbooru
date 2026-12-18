package wattpad

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestConvertStory(t *testing.T) {
	const raw = `{
		"id":"6315313","title":"Harry Potter One Shots","url":"https://www.wattpad.com/story/6315313-harry",
		"description":"A summary.","cover":"https://img.example/cover.jpg","tags":["fanfiction","harry"],
		"categories":[6,0],"language":{"id":1,"name":"English"},"length":1234,"numParts":2,
		"parts":[{"id":19039979,"title":"One","url":"https://www.wattpad.com/19039979-one"}],
		"completed":true,"mature":true,"readCount":100,"voteCount":20,"commentCount":3,
		"createDate":"2013-06-17T18:35:46Z","modifyDate":"2024-08-18T22:42:30Z",
		"user":{"name":"everlovingdeer"}
	}`
	var api apiStory
	if err := json.Unmarshal([]byte(raw), &api); err != nil {
		t.Fatal(err)
	}
	got := convertStory(api)
	if got.ID != "6315313" || got.Author != "everlovingdeer" || got.Title != "Harry Potter One Shots" {
		t.Fatalf("story=%+v", got)
	}
	if got.AuthorURL != "https://www.wattpad.com/user/everlovingdeer" || got.Status != "complete" || got.Rating != "mature" {
		t.Fatalf("derived=%+v", got)
	}
	if len(got.Categories) != 1 || got.Categories[0] != "Fanfiction" || len(got.Tags) != 2 {
		t.Fatalf("categories=%v tags=%v", got.Categories, got.Tags)
	}
	if got.Reads != 100 || got.Votes != 20 || got.Comments != 3 || got.PartCount != 2 || len(got.Parts) != 1 {
		t.Fatalf("stats=%+v", got)
	}
}

func TestStoryIDFromRaw(t *testing.T) {
	for raw, want := range map[string]string{
		"6315313": "6315313",
		"https://www.wattpad.com/story/6315313-harry-potter": "6315313",
		"https://www.wattpad.com/19039979-chapter":           "19039979",
		"harry potter": "",
	} {
		if got := storyIDFromRaw(raw); got != want {
			t.Errorf("storyIDFromRaw(%q)=%q want %q", raw, got, want)
		}
	}
}

func TestWattpadListingPage(t *testing.T) {
	page, prev := wattpadListingPage("https://www.wattpad.com/api/v3/stories?query=harry+potter&limit=20&offset=40")
	if page != 3 {
		t.Fatalf("page=%d", page)
	}
	u, err := url.Parse(prev)
	if err != nil {
		t.Fatal(err)
	}
	if u.Query().Get("offset") != "20" || u.Query().Get("query") != "harry potter" {
		t.Fatalf("prev=%q", prev)
	}
	if page, prev := wattpadListingPage("https://www.wattpad.com/api/v3/stories?query=x&limit=20&offset=0"); page != 1 || prev != "" {
		t.Fatalf("first page=%d prev=%q", page, prev)
	}
}

func TestWattpadRequestPacing(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	c := NewClient()
	c.Delay = 30 * time.Millisecond
	c.MaxPerHour = 0
	start := time.Now()
	for i := 0; i < 2; i++ {
		if _, err := c.get(context.Background(), srv.URL); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 2 || time.Since(start) < c.Delay {
		t.Fatalf("calls=%d elapsed=%v", calls, time.Since(start))
	}
	for i := 0; i < 100; i++ {
		gap := wattpadRequestGap(2 * time.Second)
		if gap < 2*time.Second || gap >= 6*time.Second {
			t.Fatalf("gap=%v", gap)
		}
	}
}
