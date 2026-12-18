package ffn

import (
	"context"
	"testing"
	"time"
)

type pacingBrowser struct{ calls int }

func (p *pacingBrowser) BrowserHTML(context.Context, string) ([]byte, error) {
	p.calls++
	return []byte("<html></html>"), nil
}

func TestFFNRequestPacing(t *testing.T) {
	c := NewClient()
	browser := &pacingBrowser{}
	c.Browser = browser
	c.Delay = 40 * time.Millisecond
	c.MaxPerHour = 0
	start := time.Now()
	if _, err := c.FetchHTML(context.Background(), "https://www.fanfiction.net/s/1/1/"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.FetchHTML(context.Background(), "https://www.fanfiction.net/s/1/2/"); err != nil {
		t.Fatal(err)
	}
	if browser.calls != 2 || time.Since(start) < c.Delay {
		t.Fatalf("calls=%d elapsed=%v", browser.calls, time.Since(start))
	}
	for i := 0; i < 100; i++ {
		gap := ffnRequestGap(2 * time.Second)
		if gap < 2*time.Second || gap >= 6*time.Second {
			t.Fatalf("gap=%v", gap)
		}
	}
}
