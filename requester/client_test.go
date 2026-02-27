package requester_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/audryus/borin-go/breaker"
	"github.com/audryus/borin-go/limiter"
	"github.com/audryus/borin-go/requester"
	"github.com/audryus/borin-go/resilience"
	"github.com/audryus/borin-go/retry"
)

func TestClient_PipelineExecution(t *testing.T) {
	// Cria servidor http para mocking
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// Inicia base e adapters
	l := limiter.New(limiter.WithInitialLimit(5), limiter.WithLimits(1, 10))

	breaker := breaker.NewBreaker(
		breaker.WithMinRequests(2),
		breaker.WithTimeout(1*time.Second),
		breaker.WithErrorThreshold(0.5),
	)

	customHTTP := &http.Client{
		Timeout: 5 * time.Second,
	}

	// Composição Funcional via Chain
	retryPolicy := retry.NewLinearBackoffPolicy(1)

	pipe := resilience.Chain(
		requester.HTTPHandler(customHTTP),
		resilience.TimeoutMiddleware(5*time.Second),
		resilience.RetryMiddleware(retryPolicy),
		resilience.BreakerMiddleware(breaker),
		resilience.LimiterMiddleware(l),
	)

	client := requester.New(customHTTP, pipe)

	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)

	// Primeiro request deve funcionar (200 OK)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected 200 OK, got: %v", resp.StatusCode)
	}

	// Forçar limite
	for range 5 {
		l.Acquire() // consumir os 5 limties iniciais
	}

	// Agora o limiter vai retornar false
	resp, err = client.Do(req)
	if !errors.Is(err, resilience.ErrLimited) {
		t.Fatalf("Expected wrapped ErrLimited, got: %v", err)
	}
	if resp != nil {
		t.Errorf("Expected nil response on error, got: %v", resp)
	}
}

func TestClient_CircuitBreakerTrips(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cb := breaker.NewBreaker(
		breaker.WithMinRequests(1),
		breaker.WithTimeout(1*time.Second),
		breaker.WithErrorThreshold(0.1),
	)

	customHTTP := &http.Client{
		Timeout: 10 * time.Millisecond,
	}

	pipe := resilience.Chain(
		requester.HTTPHandler(customHTTP),
		resilience.BreakerMiddleware(cb),
	)

	client := requester.New(customHTTP, pipe)

	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)

	_, err := client.Do(req)
	if err == nil {
		t.Fatalf("Expected network timeout error")
	}

	_, err = client.Do(req)
	if !errors.Is(err, breaker.ErrCircuitOpen) {
		t.Fatalf("Expected ErrCircuitOpen, got: %v", err)
	}
}
