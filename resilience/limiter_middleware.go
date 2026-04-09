package resilience

import "github.com/audryus/borin-go/limiter"

func LimiterMiddleware(l *limiter.Limiter) Middleware {
	return func(next Handler) Handler {
		return func(req Request) (Response, error) {

			start, ok := l.Acquire()
			if !ok {
				return Response{}, ErrLimited
			}

			resp, err := next(req)

			l.Done(start, err == nil)

			return resp, err
		}
	}
}
