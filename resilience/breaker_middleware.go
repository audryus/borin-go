package resilience

// breakerAction resolve o closure no CircuitBreaker.
type breakerAction[H Handler] struct {
	next H
	r    *Request
}

func (a breakerAction[H]) Execute() error {
	return a.next.Execute(a.r)
}

// CircuitBreakerMiddleware compõe o circuit breaker de forma fully inlineable.
type CircuitBreakerMiddleware[H Handler] struct {
	cb   *CircuitBreaker
	next H
}

func NewCircuitBreakerMiddleware[H Handler](cb *CircuitBreaker, next H) CircuitBreakerMiddleware[H] {
	return CircuitBreakerMiddleware[H]{
		cb:   cb,
		next: next,
	}
}

func (m CircuitBreakerMiddleware[H]) Execute(r *Request) error {
	err := ExecuteAction(m.cb, breakerAction[H]{
		next: m.next,
		r:    r,
	})

	if err != nil {
		r.Err = err
	}

	return err
}
