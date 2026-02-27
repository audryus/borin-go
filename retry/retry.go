package retry

import (
	"net/http"
	"time"
)

type RetryPolicy struct {
	Backoff     func(int) time.Duration
	ShouldRetry func(*http.Response, error) bool
	Budget      *Budget
	MaxAttempts int
}

func DefaultBackoff(attempt int) time.Duration {
	return time.Duration(attempt) * time.Second
}

func DefaultShouldRetry(resp *http.Response, err error) bool {
	if err != nil {
		return true
	}

	if resp == nil {
		return true
	}

	switch resp.StatusCode {
	case http.StatusRequestTimeout, // 408
		http.StatusTooEarly,            // 425
		http.StatusTooManyRequests,     // 429
		http.StatusInternalServerError, // 500
		http.StatusBadGateway,          // 502
		http.StatusServiceUnavailable,  // 503
		http.StatusGatewayTimeout:      // 504
		return true
	}

	return false
}

func NewPolicy(maxAttempts int, backoff func(int) time.Duration, shouldRetry func(*http.Response, error) bool) *RetryPolicy {
	return &RetryPolicy{
		MaxAttempts: maxAttempts,
		Backoff:     backoff,
		ShouldRetry: shouldRetry,
	}
}

func NewLinearBackoffPolicy(maxAttempts int) *RetryPolicy {
	return NewPolicy(maxAttempts, DefaultBackoff, DefaultShouldRetry)
}

func NewExponentialBackoffPolicy(maxAttempts int) *RetryPolicy {
	return &RetryPolicy{
		MaxAttempts: maxAttempts,
		Backoff: func(attempt int) time.Duration {
			return time.Duration(1<<attempt) * time.Second
		},
		ShouldRetry: DefaultShouldRetry,
	}
}
