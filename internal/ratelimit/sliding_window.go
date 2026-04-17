package ratelimit

import (
	"sync"
	"time"
)

// SlidingWindowLimiter enforces a fixed request count per rolling time window.
type SlidingWindowLimiter struct {
	limit  int
	window time.Duration

	mu      sync.Mutex
	records map[string][]time.Time
}

// NewSlidingWindowLimiter creates a new limiter instance.
func NewSlidingWindowLimiter(limit int, windowSeconds int) *SlidingWindowLimiter {
	return &SlidingWindowLimiter{
		limit:   limit,
		window:  time.Duration(windowSeconds) * time.Second,
		records: make(map[string][]time.Time),
	}
}

// Allow reports whether a request for the given key is allowed.
// When disallowed, retryAfter indicates when the next request may pass.
func (l *SlidingWindowLimiter) Allow(key string, now time.Time) (bool, time.Duration) {
	if l.limit <= 0 || l.window <= 0 {
		return true, 0
	}
	if key == "" {
		key = "unknown"
	}

	cutoff := now.Add(-l.window)

	l.mu.Lock()
	defer l.mu.Unlock()

	existing := l.records[key]
	trimmed := existing[:0]
	for _, timestamp := range existing {
		if timestamp.After(cutoff) {
			trimmed = append(trimmed, timestamp)
		}
	}

	if len(trimmed) >= l.limit {
		retryAfter := l.window - now.Sub(trimmed[0])
		if retryAfter < 0 {
			retryAfter = 0
		}
		l.records[key] = trimmed
		return false, retryAfter
	}

	trimmed = append(trimmed, now)
	l.records[key] = trimmed
	return true, 0
}
