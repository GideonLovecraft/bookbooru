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
		"bot_retry_wait_seconds":    {"7"},
		"bot_retry_attempts":        {"5"},
		"ao3_retry_attempts":        {"6"},
		"ao3_network_retry_seconds": {"3"},
		"ao3_server_retry_seconds":  {"4"},
		"ffn_retry_attempts":        {"7"},
		"ffn_retry_seconds":         {"8"},
		"ficbook_retry_attempts":    {"9"},
		"ficbook_retry_seconds":     {"10"},
		"ficbook_max_retry_seconds": {"33"},
	}
	req := httptest.NewRequest("POST", "/settings/loaders", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	got, err := parseLoaderTimersForm(req)
	if err != nil {
		t.Fatal(err)
	}
	want := config.LoaderTimersConfig{RequestDelayMinSeconds: 3, RequestDelayMaxSeconds: 18, RateLimitSeconds: 42, MaxPerHour: 17, BotRetryWaitSeconds: 7, BotRetryAttempts: 5,
		AO3RetryAttempts: 6, AO3NetworkRetrySeconds: 3, AO3ServerRetrySeconds: 4,
		FFNRetryAttempts: 7, FFNRetrySeconds: 8,
		FicbookRetryAttempts: 9, FicbookRetrySeconds: 10, FicbookMaxRetrySeconds: 33}
	if got != want {
		t.Fatalf("timers = %+v, want %+v", got, want)
	}
	bad := []struct{ name, value string }{
		{"request_delay_min_seconds", "-1"}, {"request_delay_max_seconds", "2"}, {"rate_limit_seconds", "0"},
		{"max_per_hour", "nope"}, {"bot_retry_wait_seconds", "0"}, {"bot_retry_attempts", "0"},
		{"ao3_retry_attempts", "0"}, {"ao3_network_retry_seconds", "0"}, {"ao3_server_retry_seconds", "0"},
		{"ffn_retry_attempts", "0"}, {"ffn_retry_seconds", "0"}, {"ficbook_retry_attempts", "0"},
		{"ficbook_retry_seconds", "0"}, {"ficbook_max_retry_seconds", "0"}, {"ficbook_max_retry_seconds", "9"},
	}
	for _, tc := range bad {
		badForm := url.Values{}
		for k, v := range form {
			badForm[k] = append([]string(nil), v...)
		}
		badForm.Set(tc.name, tc.value)
		req := httptest.NewRequest("POST", "/settings/loaders", strings.NewReader(badForm.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if _, err := parseLoaderTimersForm(req); err == nil {
			t.Fatalf("%s=%s should be rejected", tc.name, tc.value)
		}
	}
}

func TestApplyLoaderTimers(t *testing.T) {
	s := &Server{
		ao3: ao3.NewClient(), ffn: ffn.NewClient(),
		wattpad: wattpad.NewClient(), ficbook: ficbook.NewClient(),
	}
	timers := config.LoaderTimersConfig{RequestDelayMinSeconds: 3, RequestDelayMaxSeconds: 18, RateLimitSeconds: 42, MaxPerHour: 17, BotRetryWaitSeconds: 7, BotRetryAttempts: 5,
		AO3RetryAttempts: 6, AO3NetworkRetrySeconds: 3, AO3ServerRetrySeconds: 4,
		FFNRetryAttempts: 7, FFNRetrySeconds: 8,
		FicbookRetryAttempts: 9, FicbookRetrySeconds: 10, FicbookMaxRetrySeconds: 33}
	s.applyLoaderTimers(timers)
	if s.ao3.Delay != 3*time.Second || s.ao3.MaxDelay != 18*time.Second || s.ao3.RateLimitDelay != 42*time.Second || s.ao3.MaxPerHour != 17 {
		t.Fatalf("AO3 timers = delay %v..%v rate limit %v max %d", s.ao3.Delay, s.ao3.MaxDelay, s.ao3.RateLimitDelay, s.ao3.MaxPerHour)
	}
	if s.ao3.BotRetryDelay != 7*time.Second || s.ao3.BotRetryAttempts != 5 {
		t.Fatalf("AO3 bot retry = %v x %d", s.ao3.BotRetryDelay, s.ao3.BotRetryAttempts)
	}
	if s.ao3.RetryAttempts != 6 || s.ao3.NetworkRetryDelay != 3*time.Second || s.ao3.ServerRetryDelay != 4*time.Second {
		t.Fatalf("AO3 transient retry = %d, %v, %v", s.ao3.RetryAttempts, s.ao3.NetworkRetryDelay, s.ao3.ServerRetryDelay)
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
	if s.ficbook.RetryAttempts != 9 || s.ficbook.RetryDelay != 10*time.Second || s.ficbook.MaxRetryDelay != 33*time.Second {
		t.Fatalf("Ficbook retry = %d, %v, %v", s.ficbook.RetryAttempts, s.ficbook.RetryDelay, s.ficbook.MaxRetryDelay)
	}
}

func TestDefaultLoaderTimers(t *testing.T) {
	got := config.DefaultLoaderTimers()
	want := config.LoaderTimersConfig{RequestDelayMinSeconds: 5, RequestDelayMaxSeconds: 15, RateLimitSeconds: 300, MaxPerHour: 240, BotRetryWaitSeconds: 2, BotRetryAttempts: 3,
		AO3RetryAttempts: 3, AO3NetworkRetrySeconds: 1, AO3ServerRetrySeconds: 2,
		FFNRetryAttempts: 4, FFNRetrySeconds: 300,
		FicbookRetryAttempts: 5, FicbookRetrySeconds: 2, FicbookMaxRetrySeconds: 120}
	if got != want {
		t.Fatalf("default timers = %+v, want %+v", got, want)
	}
}
