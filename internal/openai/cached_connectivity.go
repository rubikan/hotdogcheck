package openai

import (
	"context"
	"sync"
	"time"
)

type connectivityChecker interface {
	Check(ctx context.Context) error
}

// CachedConnectivityChecker caches readiness checks for a short TTL to avoid excessive upstream calls.
type CachedConnectivityChecker struct {
	checker connectivityChecker
	ttl     time.Duration

	mu        sync.Mutex
	cachedAt  time.Time
	cachedErr error
	hasValue  bool
	inFlight  chan struct{}
}

// NewCachedConnectivityChecker wraps a checker with short-lived cache semantics.
func NewCachedConnectivityChecker(checker connectivityChecker, ttl time.Duration) *CachedConnectivityChecker {
	return &CachedConnectivityChecker{
		checker: checker,
		ttl:     ttl,
	}
}

// Check returns cached readiness result if within TTL, otherwise refreshes the result.
func (c *CachedConnectivityChecker) Check(ctx context.Context) error {
	for {
		c.mu.Lock()

		if c.hasValue && time.Since(c.cachedAt) < c.ttl {
			err := c.cachedErr
			c.mu.Unlock()
			return err
		}

		if c.inFlight != nil {
			wait := c.inFlight
			c.mu.Unlock()

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-wait:
				continue
			}
		}

		c.inFlight = make(chan struct{})
		wait := c.inFlight
		c.mu.Unlock()

		err := c.checker.Check(ctx)

		c.mu.Lock()
		c.cachedErr = err
		c.cachedAt = time.Now()
		c.hasValue = true
		c.inFlight = nil
		close(wait)
		c.mu.Unlock()

		return err
	}
}
