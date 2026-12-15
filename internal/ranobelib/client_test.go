package ranobelib

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCurrentUserRejectsPublicPayload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"popular":[{"id":1,"name":"x"}]}}`))
	}))
	defer srv.Close()
	c := NewClient()
	c.BaseURL = srv.URL
	if _, err := c.CurrentUser(context.Background(), "not-a-real-token"); err == nil {
		t.Fatal("public home payload must not validate as a logged-in user")
	}
}

func TestCurrentUserAcceptsUserID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer good" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"data":{"id":7,"username":"reader"}}`))
	}))
	defer srv.Close()
	c := NewClient()
	c.BaseURL = srv.URL
	user, err := c.CurrentUser(context.Background(), "good")
	if err != nil || user["username"] != "reader" {
		t.Fatalf("user=%v err=%v", user, err)
	}
}
