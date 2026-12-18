package web

import (
	"context"
	"time"
)

const (
	ffnRetryAttempts  = 4
	ffnRetryBaseDelay = 30 * time.Second
)

func ffnRetry(ctx context.Context, attempts int, base time.Duration, onRetry func(nextAttempt int, wait time.Duration), fn func() error) error {
	var err error
	for i := 0; i < attempts; i++ {
		err = fn()
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if i == attempts-1 {
			return err
		}
		wait := base * time.Duration(1<<i)
		if onRetry != nil {
			onRetry(i+2, wait)
		}
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return ctx.Err()
		case <-t.C:
		}
	}
	return err
}
