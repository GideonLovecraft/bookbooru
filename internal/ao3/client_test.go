package ao3

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestClientFetchAndDownload(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/works/search":
			_, _ = w.Write([]byte(searchFixture))
		case "/works/429134":
			_, _ = w.Write([]byte(workFixture))
		case "/downloads/429134/Work.html":
			_, _ = w.Write([]byte("<html>book</html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewClient()
	c.BaseURL = srv.URL
	c.HTTP = srv.Client()
	c.Delay = 0

	page, err := c.FetchSearch(context.Background(), srv.URL+"/works/search?work_search%5Bfandom_names%5D=Harry+Potter")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Works) != 1 || page.Works[0].ID != 429134 {
		t.Fatalf("works=%+v", page.Works)
	}
	wp, err := c.FetchWork(context.Background(), srv.URL+"/works/429134")
	if err != nil {
		t.Fatal(err)
	}
	if wp.ID != 429134 || wp.Title != "Difference of Opinion" {
		t.Fatalf("work=%+v", wp)
	}
	link := wp.Links["html"]
	if !strings.Contains(link, "/downloads/429134/Work.html") {
		t.Fatalf("html link=%q", link)
	}
	body, err := c.Download(context.Background(), link)
	if err != nil || string(body) != "<html>book</html>" {
		t.Fatalf("body=%q err=%v", body, err)
	}
}

func TestClientFetchWorkKeepsAdultConsentCookie(t *testing.T) {
	const warning = `<html><body><p class="caution notice"><h2>Adult Content Warning</h2>
This work could have adult content. <a href="/works/429134?view_adult=true">Yes, Continue</a></p></body></html>`
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/works/429134":
			if r.URL.Query().Get("view_adult") == "true" {
				http.SetCookie(w, &http.Cookie{Name: "view_adult", Value: "true", Path: "/"})
				http.Redirect(w, r, "/works/429134/chapters/2", http.StatusFound)
				return
			}
			_, _ = w.Write([]byte(warning))
		case "/works/429134/chapters/2":
			if c, err := r.Cookie("view_adult"); err != nil || c.Value != "true" {
				_, _ = w.Write([]byte(warning))
				return
			}
			_, _ = w.Write([]byte(workFixture))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewClient()
	c.BaseURL = srv.URL
	c.HTTP.Transport = srv.Client().Transport
	c.Delay = 0
	wp, err := c.FetchWork(context.Background(), srv.URL+"/works/429134")
	if err != nil {
		t.Fatal(err)
	}
	if wp.Title != "Difference of Opinion" || wp.Links["html"] == "" {
		t.Fatalf("wp = %+v", wp)
	}
}

func TestClientRateLimit(t *testing.T) {
	requests := 0
	cooldown := filepath.Join(t.TempDir(), "cooldown.json")
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Retry-After", "60")
		http.Error(w, "slow down", http.StatusTooManyRequests)
	}))
	defer srv.Close()
	c := NewClient()
	c.BaseURL = srv.URL
	c.HTTP = srv.Client()
	c.Delay = 0
	c.SetCooldownPath(cooldown)

	_, err := c.FetchSearch(context.Background(), srv.URL+"/works/search")
	var limited *RateLimitError
	if !errors.As(err, &limited) || limited.RetryAfter < 30*time.Second {
		t.Fatalf("err=%v", err)
	}
	if _, err := c.FetchSearch(context.Background(), srv.URL+"/works/search"); !errors.As(err, &limited) {
		t.Fatalf("second err=%v", err)
	}
	if requests != 1 {
		t.Fatalf("requests=%d, expected the client to remember the pause", requests)
	}
	restarted := NewClient()
	restarted.BaseURL = srv.URL
	restarted.HTTP = srv.Client()
	restarted.Delay = 0
	restarted.SetCooldownPath(cooldown)
	if _, err := restarted.FetchSearch(context.Background(), srv.URL+"/works/search"); !errors.As(err, &limited) || !limited.Cached {
		t.Fatalf("restarted client err=%v", err)
	}
	if requests != 1 {
		t.Fatalf("requests=%d, expected the persisted cooldown to skip the request", requests)
	}
}

func TestRequestGapJitter(t *testing.T) {
	base := time.Second
	for i := 0; i < 50; i++ {
		gap := requestGap(base)
		if gap < base || gap >= 3*base {
			t.Fatalf("gap %s outside [%s, %s)", gap, base, 3*base)
		}
	}
	if requestGap(0) != 0 {
		t.Fatal("zero delay should stay disabled")
	}
}

func TestClientHourlyRequestCap(t *testing.T) {
	requests := 0
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_, _ = w.Write([]byte(searchFixture))
	}))
	defer srv.Close()
	c := NewClient()
	c.BaseURL = srv.URL
	c.HTTP = srv.Client()
	c.Delay = 0
	c.MaxPerHour = 1
	if _, err := c.FetchSearch(context.Background(), srv.URL+"/works/search"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := c.FetchSearch(ctx, srv.URL+"/works/search"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("second request err = %v", err)
	}
	if requests != 1 {
		t.Fatalf("requests = %d, expected the hourly cap to delay the second", requests)
	}
}

func TestClientWaitInfo(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(searchFixture))
	}))
	defer srv.Close()
	c := NewClient()
	c.BaseURL = srv.URL
	c.HTTP = srv.Client()
	c.Delay = 0
	c.MaxPerHour = 1
	if _, err := c.FetchSearch(context.Background(), srv.URL+"/works/search"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = c.FetchSearch(ctx, srv.URL+"/works/search")
	}()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if wait := c.WaitInfo(); !wait.Until.IsZero() {
			if wait.Kind != "hourly" {
				cancel()
				<-done
				t.Fatalf("wait = %+v", wait)
			}
			cancel()
			<-done
			return
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	<-done
	t.Fatal("wait info was never set")
}
