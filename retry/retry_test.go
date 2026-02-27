package retry

import (
	"net/http"
	"testing"
	"time"
)

func TestRetryPolicy_DefaultShouldRetry(t *testing.T) {
	tests := []struct {
		err      error
		resp     *http.Response
		name     string
		expected bool
	}{
		{
			name:     "Error present",
			resp:     nil,
			err:      http.ErrHandlerTimeout,
			expected: true,
		},
		{
			name:     "Success 200",
			resp:     &http.Response{StatusCode: 200},
			err:      nil,
			expected: false,
		},
		{
			name:     "Client Error 400",
			resp:     &http.Response{StatusCode: 400},
			err:      nil,
			expected: false,
		},
		{
			name:     "Server Error 500",
			resp:     &http.Response{StatusCode: 500},
			err:      nil,
			expected: true,
		},
		{
			name:     "Rate Limit 429",
			resp:     &http.Response{StatusCode: 429},
			err:      nil,
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DefaultShouldRetry(tt.resp, tt.err); got != tt.expected {
				t.Errorf("DefaultShouldRetry() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestNewLinearBackoffPolicy(t *testing.T) {
	p := NewLinearBackoffPolicy(3)
	if p.MaxAttempts != 3 {
		t.Errorf("Expected MaxAttempts 3, got %d", p.MaxAttempts)
	}

	d := p.Backoff(2)
	if d != 2*time.Second {
		t.Errorf("Expected 2s backoff, got %v", d)
	}
}

func TestNewExponentialBackoffPolicy(t *testing.T) {
	p := NewExponentialBackoffPolicy(5)

	// 1 << 0 = 1s
	if d := p.Backoff(0); d != 1*time.Second {
		t.Errorf("Attempt 0: expected 1s, got %v", d)
	}
	// 1 << 3 = 8s
	if d := p.Backoff(3); d != 8*time.Second {
		t.Errorf("Attempt 3: expected 8s, got %v", d)
	}
}
