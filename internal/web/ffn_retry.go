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
		deadline := time.Now().Add(wait)
		for {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				break
			}
			step := time.Second
			if remaining < step {
				step = remaining
			}
			t := time.NewTimer(step)
			select {
			case <-ctx.Done():
				t.Stop()
				return ctx.Err()
			case <-t.C:
			}
			remaining = time.Until(deadline)
			if remaining > 0 && onRetry != nil {
				onRetry(i+2, remaining)
			}
		}
	}
	return err
}

func ffnRetrySeconds(d time.Duration) int {
	if d <= 0 {
		return 0
	}
	return int((d + time.Second - 1) / time.Second)
}
