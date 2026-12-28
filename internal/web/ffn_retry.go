package web

import (
	"context"
	"time"
)

func ffnRetry(ctx context.Context, attempts int, base func() time.Duration, onRetry func(nextAttempt int, wait time.Duration), fn func() error) error {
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
		started := time.Now()
		wait := base() * time.Duration(1<<i)
		if onRetry != nil {
			onRetry(i+2, wait)
		}
		for {
			// Re-read the configured limit so a settings save shortens (or
			// lengthens) a sleep that is already in progress.
			remaining := started.Add(base() * time.Duration(1<<i)).Sub(time.Now())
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
			remaining = started.Add(base() * time.Duration(1<<i)).Sub(time.Now())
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
