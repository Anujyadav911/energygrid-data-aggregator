package main

import (
	"context"
	"time"
)

// RateLimiter uses monotonic time to enforce a strict gap between requests.
type RateLimiter struct {
	interval    time.Duration
	lastRequest time.Time
}

func NewRateLimiter(interval time.Duration) *RateLimiter {
	return &RateLimiter{
		interval:    interval,
		// Set lastRequest to now so the first Wait() call forces a delay.
		lastRequest: time.Now(),
	}
}

// Wait blocks until the interval has passed. Returns error on context cancellation.
func (rl *RateLimiter) Wait(ctx context.Context) error {
	now := time.Now()
	elapsed := now.Sub(rl.lastRequest)

	if elapsed < rl.interval {
		select {
		case <-time.After(rl.interval - elapsed):
			// Wait completed
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	// Reset the gate.
	rl.lastRequest = time.Now()
	return nil
}
