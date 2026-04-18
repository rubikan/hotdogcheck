package openai

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type stubConnectivityChecker struct {
	mu    sync.Mutex
	err   error
	calls int
}

func (s *stubConnectivityChecker) Check(_ context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	return s.err
}

func (s *stubConnectivityChecker) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func TestCachedConnectivityCheckerCachesSuccess(t *testing.T) {
	stub := &stubConnectivityChecker{}
	cached := NewCachedConnectivityChecker(stub, 5*time.Second)

	if err := cached.Check(context.Background()); err != nil {
		t.Fatalf("unexpected error on first check: %v", err)
	}
	if err := cached.Check(context.Background()); err != nil {
		t.Fatalf("unexpected error on second check: %v", err)
	}
	if count := stub.callCount(); count != 1 {
		t.Fatalf("expected one upstream call, got %d", count)
	}
}

func TestCachedConnectivityCheckerCachesError(t *testing.T) {
	upstreamErr := errors.New("upstream unavailable")
	stub := &stubConnectivityChecker{err: upstreamErr}
	cached := NewCachedConnectivityChecker(stub, 5*time.Second)

	err := cached.Check(context.Background())
	if !errors.Is(err, upstreamErr) {
		t.Fatalf("expected upstream error on first call, got %v", err)
	}

	err = cached.Check(context.Background())
	if !errors.Is(err, upstreamErr) {
		t.Fatalf("expected cached upstream error on second call, got %v", err)
	}

	if count := stub.callCount(); count != 1 {
		t.Fatalf("expected one upstream call, got %d", count)
	}
}

func TestCachedConnectivityCheckerExpiresAfterTTL(t *testing.T) {
	stub := &stubConnectivityChecker{}
	cached := NewCachedConnectivityChecker(stub, 20*time.Millisecond)

	if err := cached.Check(context.Background()); err != nil {
		t.Fatalf("unexpected error on first call: %v", err)
	}
	time.Sleep(30 * time.Millisecond)
	if err := cached.Check(context.Background()); err != nil {
		t.Fatalf("unexpected error after ttl expiration: %v", err)
	}

	if count := stub.callCount(); count != 2 {
		t.Fatalf("expected two upstream calls after ttl expiry, got %d", count)
	}
}
