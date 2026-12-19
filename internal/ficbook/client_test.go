package ficbook

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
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
