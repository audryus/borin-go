package limiter_test

import (
	"testing"

	"github.com/audryus/borin-go/limiter"
)

func TestLimiter_AcquireExhaust(t *testing.T) {
	l := limiter.New(limiter.WithInitialLimit(2), limiter.WithLimits(1, 10))

	// Acquire 1
	start1, ok := l.Acquire()
	if !ok {
		t.Fatalf("Expected to acquire first permit")
	}

	// Acquire 2
	start2, ok := l.Acquire()
	if !ok {
		t.Fatalf("Expected to acquire second permit")
	}

	// Acquire 3 - should fail because InitialLimit is 2
	_, ok = l.Acquire()
	if ok {
		t.Fatalf("Expected to fail acquiring third permit")
	}

	// Release 1
	l.Done(start1, true)

	// Acquire again - should succeed
	_, ok = l.Acquire()
	if !ok {
		t.Fatalf("Expected to acquire permit after Done")
	}

	// Release the remaining permits so we don't leak logic
	l.Done(start2, true)
}

func TestLimiter_DoneFails(t *testing.T) {
	l := limiter.New(limiter.WithInitialLimit(1))

	start, ok := l.Acquire()
	if !ok {
		t.Fatalf("Expected to acquire permit")
	}

	// Mark as failed
	l.Done(start, false)

	// Still should free the permit
	_, ok = l.Acquire()
	if !ok {
		t.Fatalf("Expected to acquire permit after Done(false)")
	}
}
