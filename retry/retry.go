package retry

import (
	"net/http"
	"time"
)

type RetryPolicy struct {
	MaxAttempts int
	Backoff     func(int) time.Duration
	ShouldRetry func(*http.Response, error) bool
	Budget      *Budget
}

func DefaultBackoff(attempt int) time.Duration {
	return time.Duration(attempt) * time.Second
}

func DefaultShouldRetry(resp *http.Response, err error) bool {
	if err != nil {
		return true
	}

	if resp != nil {
		// Retenta em erros de servidor e Rate Limit
		if resp.StatusCode >= 500 || resp.StatusCode == 429 {
			return true
		}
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
