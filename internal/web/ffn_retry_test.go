package web

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestFFNRetry(t *testing.T) {
	failures := 2
	attempts := 0
	var waits []time.Duration
	err := ffnRetry(context.Background(), 4, func() time.Duration { return time.Millisecond }, func(next int, wait time.Duration) {
		waits = append(waits, wait)
	}, func() error {
		attempts++
		if failures > 0 {
			failures--
			return errors.New("temporary")
		}
		return nil
	})
	if err != nil || attempts != 3 || len(waits) != 2 {
		t.Fatalf("err=%v attempts=%d waits=%v", err, attempts, waits)
	}
	if waits[0] != time.Millisecond || waits[1] != 2*time.Millisecond {
		t.Fatalf("waits=%v", waits)
	}
}

func TestFFNRetryCancelledDuringSleep(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	attempts := 0
	err := ffnRetry(ctx, 3, func() time.Duration { return time.Hour }, func(int, time.Duration) { cancel() }, func() error {
		attempts++
		return errors.New("temporary")
	})
	if !errors.Is(err, context.Canceled) || attempts != 1 {
		t.Fatalf("err=%v attempts=%d", err, attempts)
	}
}
