package web

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"bookbooru/internal/ao3"
	"bookbooru/internal/config"
	"bookbooru/internal/ffn"
	"bookbooru/internal/ficbook"
	"bookbooru/internal/wattpad"
)

func TestParseLoaderTimersForm(t *testing.T) {
	form := url.Values{
		"request_delay_min_seconds": {"3"},
		"request_delay_max_seconds": {"18"},
		"rate_limit_seconds":        {"42"},
		"max_per_hour":              {"17"},
	}
	req := httptest.NewRequest("POST", "/settings/loaders", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	got, err := parseLoaderTimersForm(req)
	if err != nil {
		t.Fatal(err)
	}
	want := config.LoaderTimersConfig{RequestDelayMinSeconds: 3, RequestDelayMaxSeconds: 18, RateLimitSeconds: 42, MaxPerHour: 17}
	if got != want {
		t.Fatalf("timers = %+v, want %+v", got, want)
	}
	for _, field := range []string{
		"request_delay_min_seconds=-1&request_delay_max_seconds=18&rate_limit_seconds=42&max_per_hour=17",
		"request_delay_min_seconds=20&request_delay_max_seconds=18&rate_limit_seconds=42&max_per_hour=17",
		"request_delay_min_seconds=3&request_delay_max_seconds=18&rate_limit_seconds=0&max_per_hour=17",
		"request_delay_min_seconds=3&request_delay_max_seconds=18&rate_limit_seconds=42&max_per_hour=nope",
	} {
		req := httptest.NewRequest("POST", "/settings/loaders", strings.NewReader(field))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if _, err := parseLoaderTimersForm(req); err == nil {
			t.Fatalf("%s should be rejected", field)
		}
	}
}

func TestApplyLoaderTimers(t *testing.T) {
	s := &Server{
		ao3: ao3.NewClient(), ffn: ffn.NewClient(),
		wattpad: wattpad.NewClient(), ficbook: ficbook.NewClient(),
	}
	timers := config.LoaderTimersConfig{RequestDelayMinSeconds: 3, RequestDelayMaxSeconds: 18, RateLimitSeconds: 42, MaxPerHour: 17}
	s.applyLoaderTimers(timers)
	if s.ao3.Delay != 3*time.Second || s.ao3.MaxDelay != 18*time.Second || s.ao3.RateLimitDelay != 42*time.Second || s.ao3.MaxPerHour != 17 {
		t.Fatalf("AO3 timers = delay %v..%v rate limit %v max %d", s.ao3.Delay, s.ao3.MaxDelay, s.ao3.RateLimitDelay, s.ao3.MaxPerHour)
	}
	if s.ffn.Delay != 3*time.Second || s.ffn.MaxDelay != 18*time.Second || s.ffn.MaxPerHour != 17 {
		t.Fatalf("FFN timers = delay %v..%v max %d", s.ffn.Delay, s.ffn.MaxDelay, s.ffn.MaxPerHour)
	}
	if s.wattpad.Delay != 3*time.Second || s.wattpad.MaxDelay != 18*time.Second || s.wattpad.MaxPerHour != 17 {
		t.Fatalf("Wattpad timers = delay %v..%v max %d", s.wattpad.Delay, s.wattpad.MaxDelay, s.wattpad.MaxPerHour)
	}
	if s.ficbook.Delay != 3*time.Second || s.ficbook.MaxDelay != 18*time.Second || s.ficbook.RateLimitDelay != 42*time.Second || s.ficbook.MaxPerHour != 17 {
		t.Fatalf("Ficbook timers = delay %v..%v rate limit %v max %d", s.ficbook.Delay, s.ficbook.MaxDelay, s.ficbook.RateLimitDelay, s.ficbook.MaxPerHour)
	}
}

func TestDefaultLoaderTimers(t *testing.T) {
	got := config.DefaultLoaderTimers()
	want := config.LoaderTimersConfig{RequestDelayMinSeconds: 5, RequestDelayMaxSeconds: 15, RateLimitSeconds: 300, MaxPerHour: 240}
	if got != want {
		t.Fatalf("default timers = %+v, want %+v", got, want)
	}
}
