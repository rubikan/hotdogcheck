package ratelimit

import (
	"testing"
	"time"
)

func TestSlidingWindowLimiterAllow(t *testing.T) {
	limiter := NewSlidingWindowLimiter(2, 60)
	now := time.Date(2026, 4, 17, 12, 0, 0, 0, time.UTC)

	allowed, retryAfter := limiter.Allow("127.0.0.1", now)
	if !allowed || retryAfter != 0 {
		t.Fatalf("expected first request to be allowed")
	}

	allowed, retryAfter = limiter.Allow("127.0.0.1", now.Add(1*time.Second))
	if !allowed || retryAfter != 0 {
		t.Fatalf("expected second request to be allowed")
	}

	allowed, retryAfter = limiter.Allow("127.0.0.1", now.Add(2*time.Second))
	if allowed {
		t.Fatalf("expected third request to be blocked")
	}
	if retryAfter <= 0 {
		t.Fatalf("expected positive retryAfter")
	}
}

func TestSlidingWindowLimiterWindowExpiry(t *testing.T) {
	limiter := NewSlidingWindowLimiter(1, 5)
	base := time.Date(2026, 4, 17, 12, 0, 0, 0, time.UTC)

	allowed, _ := limiter.Allow("127.0.0.1", base)
	if !allowed {
		t.Fatalf("expected first request to pass")
	}

	allowed, _ = limiter.Allow("127.0.0.1", base.Add(2*time.Second))
	if allowed {
		t.Fatalf("expected request to be blocked within same window")
	}

	allowed, _ = limiter.Allow("127.0.0.1", base.Add(6*time.Second))
	if !allowed {
		t.Fatalf("expected request to pass after window expiration")
	}
}
