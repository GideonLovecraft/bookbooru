package ao3

import (
	"strings"
	"testing"
)

func TestBrowserCookieHeader(t *testing.T) {
	got := browserCookieHeader([]cdpCookie{
		{Name: "cf_clearance", Value: "cf", Domain: ".archiveofourown.org"},
		{Name: "_otwarchive_session", Value: "session", Domain: ".archiveofourown.org"},
		{Name: "cf_clearance", Value: "wrong", Domain: ".example.com"},
		{Name: "__cf_bm", Value: "bm", Domain: ".ao3.org"},
	})
	if got != "cf_clearance=cf; _otwarchive_session=session; __cf_bm=bm" {
		t.Fatalf("cookie header = %q", got)
	}
	if strings.Contains(got, "wrong") {
		t.Fatal("included a non-AO3 cookie")
	}
}

func TestAuthSessionRoundTrip(t *testing.T) {
	dir := t.TempDir()
	c := NewClient()
	a := NewAuth(c, dir)
	if err := a.saveSession("cf_clearance=cf; _otwarchive_session=s", "TestBrowser/1", "Tester"); err != nil {
		t.Fatal(err)
	}
	if connected, user := a.Status(); !connected || user != "Tester" {
		t.Fatalf("status connected=%v user=%q", connected, user)
	}
	c2 := NewClient()
	b := NewAuth(c2, dir)
	if connected, user := b.Status(); !connected || user != "Tester" {
		t.Fatalf("reloaded connected=%v user=%q", connected, user)
	}
	if c2.Cookie == "" || c2.UserAgent != "TestBrowser/1" {
		t.Fatalf("client session cookie=%q ua=%q", c2.Cookie, c2.UserAgent)
	}
	if err := b.Clear(); err != nil {
		t.Fatal(err)
	}
	if connected, _ := b.Status(); connected {
		t.Fatal("session still connected after clear")
	}
	if c2.Cookie != "" {
		t.Fatal("client cookie not cleared")
	}
}
