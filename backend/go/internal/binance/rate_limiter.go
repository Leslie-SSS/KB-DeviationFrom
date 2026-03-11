package binance

import (
	"context"
	"sync"
	"time"
)

// RateLimiter implements a token bucket rate limiter
type RateLimiter struct {
	tokens     int
	maxTokens  int
	refillRate int // tokens per interval
	interval   time.Duration
	mu         sync.Mutex
	lastRefill time.Time
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(maxTokens int, interval time.Duration) *RateLimiter {
	return &RateLimiter{
		tokens:     maxTokens,
		maxTokens:  maxTokens,
		refillRate: maxTokens,
		interval:   interval,
		lastRefill: time.Now(),
	}
}

// Wait waits for a token to be available
func (rl *RateLimiter) Wait(ctx context.Context) error {
	return rl.WaitN(ctx, 1)
}

// WaitN waits for n tokens to be available
func (rl *RateLimiter) WaitN(ctx context.Context, n int) error {
	for {
		rl.mu.Lock()

		// Refill tokens
		now := time.Now()
		elapsed := now.Sub(rl.lastRefill)
		if elapsed >= rl.interval {
			rl.tokens = rl.maxTokens
			rl.lastRefill = now
		}

		// Check if we have enough tokens
		if rl.tokens >= n {
			rl.tokens -= n
			rl.mu.Unlock()
			return nil
		}

		// Calculate wait time
		waitTime := rl.interval - elapsed
		rl.mu.Unlock()

		// Wait for refill or context cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(waitTime):
			continue
		}
	}
}

// Available returns the number of available tokens
func (rl *RateLimiter) Available() int {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	return rl.tokens
}
