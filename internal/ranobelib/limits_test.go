package ranobelib

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestLimiterSlidingWindow(t *testing.T) {
	l := &Limiters{apiMax: 2, imgMax: 2, period: 120 * time.Millisecond}
	ctx := context.Background()
	start := time.Now()
	if err := l.wait(ctx, "api"); err != nil {
		t.Fatal(err)
	}
	if err := l.wait(ctx, "api"); err != nil {
		t.Fatal(err)
	}
	if err := l.wait(ctx, "api"); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) < 90*time.Millisecond {
		t.Fatalf("third API request was not throttled: %v", time.Since(start))
	}
	// Image service has its own budget.
	start = time.Now()
	_ = l.wait(ctx, "images")
	_ = l.wait(ctx, "images")
	if time.Since(start) > 40*time.Millisecond {
		t.Fatalf("image budget shared the API window: %v", time.Since(start))
	}
}

func TestLimiterBackpressure(t *testing.T) {
	l := &Limiters{apiMax: 100, imgMax: 100, period: time.Minute}
	h := make(http.Header)
	h.Set("Retry-After", "1")
	l.observe("api", http.StatusTooManyRequests, h)
	if l.blocked.Before(time.Now().Add(800 * time.Millisecond)) {
		t.Fatalf("Retry-After did not pause requests: %v", time.Until(l.blocked))
	}
	until, kind, reason := l.WaitInfo()
	if until.IsZero() || kind != "API" || reason != "server rate limit" {
		t.Fatalf("WaitInfo = %v %q %q", until, kind, reason)
	}
}

func TestWaitInfoRequestBudget(t *testing.T) {
	l := &Limiters{apiMax: 1, imgMax: 1, period: 120 * time.Millisecond}
	if err := l.wait(context.Background(), "api"); err != nil {
		t.Fatal(err)
	}
	until, kind, reason := l.WaitInfo()
	if until.IsZero() || kind != "API" || reason != "request budget" {
		t.Fatalf("WaitInfo = %v %q %q", until, kind, reason)
	}
}
