package resilience

import "github.com/audryus/borin-go/breaker"

func BreakerMiddleware(cb *breaker.CircuitBreaker) Middleware {
	return func(next Handler) Handler {
		return func(req Request) (Response, error) {
			if !cb.Allow() {
				return Response{Err: breaker.ErrCircuitOpen}, breaker.ErrCircuitOpen
			}

			resp, err := next(req)
			cb.RecordResult(err)

			return resp, err
		}
	}
}
