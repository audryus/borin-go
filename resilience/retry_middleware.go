package resilience

import (
	"net/http"
	"time"

	"github.com/audryus/borin-go/retry"
)

func RetryMiddleware(policy *retry.RetryPolicy) Middleware {
	return func(next Handler) Handler {
		return func(req Request) (Response, error) {

			var resp Response
			var err error

			for attempt := 0; attempt < policy.MaxAttempts; attempt++ {

				if nowNano() > req.TryDeadline {
					return Response{Err: ErrTimeout}, ErrTimeout
				}

				req.Attempt = attempt

				resp, err = next(req)

				var httpResp *http.Response
				if resp.Resp != nil {
					httpResp = resp.Resp
				}

				if !policy.ShouldRetry(httpResp, err) {
					return resp, err
				}

				if policy.Budget != nil && !policy.Budget.AllowRetry() {
					return resp, err
				}

				backoff := policy.Backoff(attempt)

				// sleep bounded pelo deadline global
				remaining := req.RequestDeadline - nowNano()

				if remaining <= 0 {
					return Response{Err: ErrTimeout}, ErrTimeout
				}

				if int64(backoff) > remaining {
					backoff = time.Duration(remaining)
				}

				time.Sleep(backoff)
			}

			return resp, err
		}
	}
}
