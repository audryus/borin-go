package resilience

import "github.com/audryus/borin-go/breaker"

// breakerAction adapta o Handlers para a interface ResultAction do Circuit Breaker.
// Retorna (Response, error) diretamente, sem ponteiros side-channel.
// O compilador mantém tudo na Stack → 0 allocs.
type breakerAction struct {
	next Handler
	req  Request
}

func (a breakerAction) Execute() (Response, error) {
	return a.next(a.req)
}

func BreakerMiddleware(cb *breaker.CircuitBreaker) Middleware {
	return func(next Handler) Handler {
		return func(req Request) (Response, error) {
			return breaker.ExecuteWithResult(cb, breakerAction{
				next: next,
				req:  req,
			})
		}
	}
}
