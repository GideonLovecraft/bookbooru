package ao3

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
)

func testPort(t *testing.T, rawURL string) int {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	return port
}

func TestBrowserVerifiedRequiresLiveVerifiedWindow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, "[]")
	}))
	port := testPort(t, srv.URL)
	a := &Auth{}
	if a.BrowserVerified() {
		t.Fatal("no window must not be verified")
	}
	a.window = &browserWindow{running: true, verified: false, port: port}
	if a.BrowserVerified() {
		t.Fatal("unverified window must not be connected")
	}
	a.window.verified = true
	if !a.BrowserVerified() {
		t.Fatal("live verified window should be connected")
	}
	// Connect during a live verified session reuses it.
	if err := a.StartWindowLogin(false); err != nil {
		t.Fatalf("reuse live window: %v", err)
	}
	srv.Close()
	if a.BrowserVerified() {
		t.Fatal("closed window must not be connected")
	}
	if !a.BrowserBackgroundClosed() {
		t.Fatal("closed verified window should report closed")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedPort := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	a.window.port = closedPort
	if a.BrowserVerified() || !a.BrowserBackgroundClosed() {
		t.Fatal("unreachable verified window should be closed")
	}
}
