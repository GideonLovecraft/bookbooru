package ranobelib

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDirectTokenAndStore(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/me" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer secret-token" {
			http.Error(w, "no bearer", http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"data":{"id":1,"username":"alice"}}`))
	}))
	defer srv.Close()
	c := NewClient()
	c.BaseURL = srv.URL
	a := NewAuth(c, t.TempDir())
	user, err := a.DirectToken(context.Background(), "Bearer secret-token")
	if err != nil || user != "alice" {
		t.Fatalf("user=%q err=%v", user, err)
	}
	if info, err := os.Stat(a.StorePath); err != nil {
		t.Fatal(err)
	} else if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("token file mode = %o", info.Mode().Perm())
	}
	logged, gotUser := a.Status()
	if !logged || gotUser != "alice" {
		t.Fatalf("status=%v user=%q", logged, gotUser)
	}
	if err := a.Clear(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(a.StorePath); !os.IsNotExist(err) {
		t.Fatalf("token file remained after clear: %v", err)
	}
}

func TestBrowserAuthFlow(t *testing.T) {
	var gotVerifier string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/oauth/token":
			var payload map[string]any
			_ = json.NewDecoder(r.Body).Decode(&payload)
			gotVerifier, _ = payload["code_verifier"].(string)
			if payload["code"] != "the-code" {
				http.Error(w, "bad code", http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"access-1","refresh_token":"refresh-1"}`))
		case "/auth/me":
			if r.Header.Get("Authorization") != "Bearer access-1" {
				http.Error(w, "bad token", http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"data":{"id":2,"username":"bob"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewClient()
	c.BaseURL = srv.URL
	a := NewAuth(c, t.TempDir())
	loginURL, err := a.StartBrowserAuth()
	if err != nil {
		t.Fatal(err)
	}
	loginURL2, err := a.StartBrowserAuth()
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(loginURL)
	if err != nil {
		t.Fatal(err)
	}
	if u.Query().Get("code_challenge_method") != "S256" || u.Query().Get("state") == "" {
		t.Fatalf("login URL missing PKCE/state: %s", loginURL)
	}
	if u2, _ := url.Parse(loginURL2); u2.Query().Get("state") != u.Query().Get("state") {
		t.Fatal("a pending login should be reused instead of creating a new state")
	}
	callback := redirectURI + "?code=the-code&state=" + url.QueryEscape(u.Query().Get("state"))
	user, err := a.CompleteBrowserAuth(context.Background(), callback)
	if err != nil || user != "bob" {
		t.Fatalf("user=%q err=%v", user, err)
	}
	if gotVerifier == "" {
		t.Fatal("code_verifier was not sent")
	}
	raw, _ := os.ReadFile(filepath.Join(a.StorePath))
	if len(raw) == 0 {
		t.Fatal("token was not stored")
	}
}
