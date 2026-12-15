package ranobelib

import (
	"context"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Same budgets as the reference downloader. Requests are made sequentially
// (one chapter at a time); these limits protect the API and image CDN.
const (
	apiRequestLimit   = 100
	imageRequestLimit = 400
	requestPeriod     = time.Minute
)

// Limiters is shared by every client in the process so page previews, job
// downloads and auth calls compete for one API budget.
type Limiters struct {
	mu      sync.Mutex
	api     []time.Time
	images  []time.Time
	apiMax  int
	imgMax  int
	period  time.Duration // tests can shrink the window; zero = requestPeriod
	blocked time.Time     // shared server backpressure (Retry-After)
	apiHold time.Time     // identity budget exhausted
	imgHold time.Time
}

var processLimiters = NewLimiters()

func NewLimiters() *Limiters {
	return &Limiters{apiMax: apiRequestLimit, imgMax: imageRequestLimit, period: requestPeriod}
}

// DefaultLimiters is the process-wide limiter used by NewClient.
func DefaultLimiters() *Limiters { return processLimiters }

// wait reserves one request in kind ("api" or "images"), sleeping until the
// sliding window has room and any server backpressure has passed.
func (l *Limiters) wait(ctx context.Context, kind string) error {
	for {
		l.mu.Lock()
		now := time.Now()
		period := l.period
		if period <= 0 {
			period = requestPeriod
		}
		l.pruneLocked(now)
		var hold time.Time
		var list *[]time.Time
		limit := l.apiMax
		if kind == "images" {
			list, limit, hold = &l.images, l.imgMax, l.imgHold
		} else {
			list, hold = &l.api, l.apiHold
		}
		until := l.blocked
		if hold.After(until) {
			until = hold
		}
		wait := time.Until(until)
		if len(*list) >= limit {
			if budget := period - now.Sub((*list)[0]); budget > wait {
				wait = budget
			}
		}
		if wait <= 0 {
			*list = append(*list, now)
			l.mu.Unlock()
			return nil
		}
		l.mu.Unlock()
		if wait > 5*time.Second {
			wait = 5 * time.Second // re-check backpressure while waiting
		}
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return ctx.Err()
		case <-t.C:
		}
	}
}

func (l *Limiters) pruneLocked(now time.Time) {
	period := l.period
	if period <= 0 {
		period = requestPeriod
	}
	cut := now.Add(-period)
	for len(l.api) > 0 && !l.api[0].After(cut) {
		l.api = l.api[1:]
	}
	for len(l.images) > 0 && !l.images[0].After(cut) {
		l.images = l.images[1:]
	}
}

// observe mirrors server rate-limit headers and pauses on 429/503 so the
// next request never hammers a throttled host.
func (l *Limiters) observe(kind string, status int, h http.Header) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if v := strings.TrimSpace(h.Get("X-RateLimit-Limit")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			if kind == "images" {
				l.imgMax = n
			} else {
				l.apiMax = n
			}
		}
	}
	pause := retryAfter(h.Get("Retry-After"))
	remaining := strings.TrimSpace(h.Get("X-RateLimit-Remaining"))
	if status == http.StatusTooManyRequests || (status == http.StatusServiceUnavailable && pause > 0) {
		if pause <= 0 {
			pause = l.effectivePeriod()
		}
		if until := now.Add(pause); until.After(l.blocked) {
			l.blocked = until
		}
	}
	if status == http.StatusTooManyRequests || remaining == "0" {
		if pause <= 0 {
			pause = l.effectivePeriod()
		}
		until := now.Add(pause)
		if kind == "images" {
			if until.After(l.imgHold) {
				l.imgHold = until
			}
		} else if until.After(l.apiHold) {
			l.apiHold = until
		}
	}
}

func (l *Limiters) effectivePeriod() time.Duration {
	if l.period > 0 {
		return l.period
	}
	return requestPeriod
}

// WaitInfo reports the current throttle window, if any, for UI status:
// the time to resume, whether it is the API or image budget, and why.
func (l *Limiters) WaitInfo() (until time.Time, kind, reason string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	period := l.effectivePeriod()
	l.pruneLocked(now)
	type candidate struct {
		until  time.Time
		kind   string
		reason string
	}
	var best candidate
	check := func(kindName string, hold time.Time, list []time.Time, limit int) {
		u := l.blocked
		r := ""
		if u.After(now) {
			r = "server rate limit"
		}
		if hold.After(u) {
			u, r = hold, "identity rate limit"
		}
		if limit > 0 && len(list) >= limit {
			if b := list[len(list)-limit].Add(period); b.After(u) {
				u, r = b, "request budget"
			}
		}
		if u.After(now) && u.After(best.until) {
			best = candidate{until: u, kind: kindName, reason: r}
		}
	}
	check("API", l.apiHold, l.api, l.apiMax)
	check("images", l.imgHold, l.images, l.imgMax)
	if best.until.IsZero() {
		return time.Time{}, "", ""
	}
	return best.until, best.kind, best.reason
}

func retryAfter(raw string) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	if sec, err := strconv.Atoi(raw); err == nil && sec > 0 {
		return time.Duration(sec) * time.Second
	}
	if t, err := http.ParseTime(raw); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

// retryDelay reproduces the reference client: five attempts, 2s base (4s
// for 429), exponential, plus up to one second of jitter.
func retryDelay(attempt, status int) time.Duration {
	base := 2.0
	if status == http.StatusTooManyRequests {
		base = 4.0
	}
	delay := base * float64(int(1)<<attempt)
	return time.Duration((delay + rand.Float64()) * float64(time.Second))
}
