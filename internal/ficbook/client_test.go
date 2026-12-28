package ficbook

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestFetchListingUsesCurrentSearchEndpoint(t *testing.T) {
	cases := []struct {
		raw   string
		query string
		page  string
	}{
		{"Гарри Поттер", "Гарри Поттер", ""},
		{"test", "test", ""},
		{"https://ficbook.net/search_fanfics?query=obsession", "obsession", ""},
		{"https://ficbook.net/find?find=1&q=Гарри%20Поттер", "Гарри Поттер", ""},
		{"https://ficbook.net/search_fanfics?query=test&p=2", "test", "2"},
	}
	for _, tc := range cases {
		var got *http.Request
		c := NewClient()
		c.HTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			got = r
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`<a href="/readfic/abc"><h3>Work</h3></a>`)),
				Header:     make(http.Header),
				Request:    r,
			}, nil
		})}
		if _, err := c.FetchListing(context.Background(), tc.raw); err != nil {
			t.Fatalf("%q: %v", tc.raw, err)
		}
		if got == nil || got.URL.Path != "/search_fanfics" || got.URL.Query().Get("query") != tc.query || got.URL.Query().Get("p") != tc.page {
			t.Fatalf("%q: request URL = %v", tc.raw, got)
		}
	}
}

func TestFetchListingStillAcceptsBareStoryID(t *testing.T) {
	const id = "019e557e-a253-761c-be82-960dcbc3bf15"
	var got *http.Request
	c := NewClient()
	c.HTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		got = r
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`<h1>Work</h1>`)),
			Header:     make(http.Header),
			Request:    r,
		}, nil
	})}
	page, err := c.FetchListing(context.Background(), id)
	if err != nil || got == nil || got.URL.Path != "/readfic/"+id || len(page.Works) != 1 {
		t.Fatalf("page=%+v err=%v request=%v", page, err, got)
	}
}

func TestFetchListingAcceptsListingPages(t *testing.T) {
	cases := []string{
		"https://ficbook.net/fanfiction/movies_and_tv_series/garri_potter",
		"https://ficbook.net/fanfiction/movies_and_tv_series/garri_potter?p=2&sort=1",
		"https://ficbook.net/authors/2699956",
		"https://ficbook.net/tags/1682",
	}
	for _, raw := range cases {
		var got *http.Request
		c := NewClient()
		c.HTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			got = r
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`<article class="fanfic-inline"><h3 class="fanfic-inline-title"><a class="visit-link" href="/readfic/abc">Work</a></h3><dl class="fanfic-inline-info"><dt>Автор:</dt><dd><a href="/authors/1">Author</a></dd></dl></article>`)),
				Header:     make(http.Header),
				Request:    r,
			}, nil
		})}
		page, err := c.FetchListing(context.Background(), raw)
		if err != nil || got == nil || len(page.Works) != 1 || page.Works[0].Author != "Author" {
			t.Fatalf("%q: page=%+v err=%v request=%v", raw, page, err, got)
		}
		want, _ := url.Parse(raw)
		if got.URL.Path != want.Path || got.URL.RawQuery != want.RawQuery {
			t.Fatalf("%q: request URL = %v", raw, got.URL)
		}
	}

	called := false
	c := NewClient()
	c.HTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		called = true
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header), Request: r}, nil
	})}
	if _, err := c.FetchListing(context.Background(), "https://example.com/fanfiction/x"); err == nil || called {
		t.Fatalf("foreign listing host should be rejected without a request, err=%v called=%v", err, called)
	}
}

func TestParseListingSearchPagination(t *testing.T) {
	pageURL := "https://ficbook.net/search_fanfics?query=test"
	body := `<a href="/readfic/abc"><h3>Work</h3></a>
<a rel="next" href="/search_fanfics?query=test&p=3">Следующая</a>
<a href="/search_fanfics?query=test&p=2#result">2</a>`
	page, err := ParseListing(pageURL, []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if page.NextURL != "https://ficbook.net/search_fanfics?query=test&p=2" {
		t.Fatalf("next=%q", page.NextURL)
	}
}

func TestFetchRetries429ThenSucceeds(t *testing.T) {
	attempts := 0
	c := NewClient()
	c.HTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		attempts++
		if attempts == 1 {
			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Header:     http.Header{"Retry-After": []string{"0"}},
				Body:       io.NopCloser(strings.NewReader("slow down")),
				Request:    r,
			}, nil
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader("ok")),
			Request:    r,
		}, nil
	})}
	body, _, resp, err := c.fetchAbsolute(context.Background(), "https://ficbook.net/test")
	if err != nil || attempts != 2 || resp.StatusCode != http.StatusOK || string(body) != "ok" || c.RateLimitHits() != 1 {
		t.Fatalf("attempts=%d status=%v body=%q hits=%d err=%v", attempts, resp, body, c.RateLimitHits(), err)
	}
}

func TestFetchRetryWaitHonorsCancel(t *testing.T) {
	c := NewClient()
	c.HTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusTooManyRequests,
			Header:     http.Header{"Retry-After": []string{"60"}},
			Body:       io.NopCloser(strings.NewReader("slow down")),
			Request:    r,
		}, nil
	})}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, _, _, err := c.fetchAbsolute(ctx, "https://ficbook.net/test")
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > time.Second {
		t.Fatalf("err=%v elapsed=%v", err, time.Since(start))
	}
	if until, reason := c.WaitInfo(); until.IsZero() || reason == "" {
		t.Fatalf("wait info missing after 429: until=%v reason=%q", until, reason)
	}
}

func TestRetryDelayUsesPolicyWithoutRetryAfter(t *testing.T) {
	c := NewClient()
	limited := &http.Response{StatusCode: http.StatusTooManyRequests, Header: make(http.Header)}
	if wait := c.retryDelay(4, limited); wait != 30*time.Second {
		t.Fatalf("429 fallback wait=%v", wait)
	}
	c.SetRetryPolicy(5, 2*time.Second, 5*time.Second)
	serverError := &http.Response{StatusCode: http.StatusBadGateway, Header: make(http.Header)}
	if wait := c.retryDelay(0, serverError); wait != 2*time.Second {
		t.Fatalf("first transient wait=%v", wait)
	}
	if wait := c.retryDelay(1, serverError); wait != 4*time.Second {
		t.Fatalf("second transient wait=%v", wait)
	}
	if wait := c.retryDelay(4, serverError); wait != 5*time.Second {
		t.Fatalf("transient wait was not capped: %v", wait)
	}
}
