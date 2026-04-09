package resilience_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/audryus/borin-go/breaker"
	"github.com/audryus/borin-go/limiter"
	"github.com/audryus/borin-go/resilience"
	"github.com/audryus/borin-go/retry"
)

func TestChain_Order(t *testing.T) {
	var callOrder []string

	final := func(r resilience.Request) (resilience.Response, error) {
		callOrder = append(callOrder, "final")
		return resilience.Response{}, nil
	}

	mw1 := func(next resilience.Handler) resilience.Handler {
		return func(r resilience.Request) (resilience.Response, error) {
			callOrder = append(callOrder, "mw1_before")
			res, err := next(r)
			callOrder = append(callOrder, "mw1_after")
			return res, err
		}
	}

	mw2 := func(next resilience.Handler) resilience.Handler {
		return func(r resilience.Request) (resilience.Response, error) {
			callOrder = append(callOrder, "mw2_before")
			res, err := next(r)
			callOrder = append(callOrder, "mw2_after")
			return res, err
		}
	}

	chained := resilience.Chain(final, mw1, mw2)

	_, err := chained(resilience.Request{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expectedOrder := []string{
		"mw1_before",
		"mw2_before",
		"final",
		"mw2_after",
		"mw1_after",
	}

	if len(callOrder) != len(expectedOrder) {
		t.Fatalf("expected %d calls, got %d", len(expectedOrder), len(callOrder))
	}

	for i, v := range expectedOrder {
		if callOrder[i] != v {
			t.Errorf("at index %d expected %s, got %s", i, v, callOrder[i])
		}
	}
}

// ---------------------------------------------------------
// BENCHMARKS: Comparing Generic Structs vs Functional Chain
// ---------------------------------------------------------

func BenchmarkFullStack(b *testing.B) {
	// Setup real components
	l := limiter.New(limiter.WithInitialLimit(1000000)) // limite alto para não bater
	cb := breaker.NewBreaker()
	retryPolicy := retry.NewLinearBackoffPolicy(3)
	req, _ := http.NewRequest(http.MethodGet, "http://localhost", nil)

	final := func(r resilience.Request) (resilience.Response, error) {
		return resilience.Response{}, nil
	}

	// 1. Full Stack com Timeout (custo do context.WithTimeout é inevitável)
	withTimeout := resilience.Chain(
		final,
		//deadline total da operação
		resilience.TimeoutMiddleware(10*time.Second),
		//cria requests paralelos se lento
		resilience.HedgeMiddleware(100*time.Millisecond, 3),
		//decide novas tentativas
		resilience.RetryMiddleware(retryPolicy),
		//imeout individual por tentativa
		resilience.PerTryTimeoutMiddleware(),
		//protege contra serviço quebrado
		resilience.BreakerMiddleware(cb),
		//protege contra overload local
		resilience.LimiterMiddleware(l),
	)

	b.Run("All_With_Timeout", func(b *testing.B) {
		r := resilience.Request{Req: req}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = withTimeout(r)
		}
	})

	// 2. Full Stack SEM Timeout (prova que Limiter+Breaker+Retry = 0 alloc)
	withoutTimeout := resilience.Chain(
		final,
		resilience.RetryMiddleware(retryPolicy),
		resilience.LimiterMiddleware(l),
		resilience.BreakerMiddleware(cb),
	)

	b.Run("All_Without_Timeout", func(b *testing.B) {
		r := resilience.Request{Req: req}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = withoutTimeout(r)
		}
	})

	// 3. Baseline (sem middlewares)
	mockChain := resilience.Chain(final)

	b.Run("All_Without_Middleware", func(b *testing.B) {
		r := resilience.Request{Req: req}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, _ = mockChain(r)
		}
	})
}
