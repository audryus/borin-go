package resilience

import (
	"net/http"
	"time"

	"github.com/audryus/borin-go/retry"
)

func RetryMiddleware(policy *retry.RetryPolicy) Middleware {
	// Puxamos os campos para o escopo local para tentar reduzir a profundidade do escape analysis
	maxAttempts := policy.MaxAttempts
	backoffFn := policy.Backoff
	shouldRetryFn := policy.ShouldRetry
	budget := policy.Budget

	return func(next Handler) Handler {
		return func(req Request) (Response, error) {
			var resp Response
			var err error

			for attempt := 0; attempt < maxAttempts; attempt++ {
				if req.TryDeadline > 0 && nowNano() > req.TryDeadline {
					return Response{Err: ErrTimeout}, ErrTimeout
				}

				req.Attempt = attempt
				resp, err = next(req)

				// Verificação rápida de sucesso para o fast-path
				if err == nil && resp.Resp != nil && resp.Resp.StatusCode < 400 {
					return resp, nil
				}

				var httpResp *http.Response
				if resp.Resp != nil {
					httpResp = resp.Resp
				}

				if !shouldRetryFn(httpResp, err) {
					return resp, err
				}

				if budget != nil && !budget.AllowRetry() {
					return resp, err
				}

				delay := backoffFn(attempt)

				// Respeitar deadline global se existir
				if req.RequestDeadline > 0 {
					remaining := req.RequestDeadline - nowNano()
					if remaining <= 0 {
						return Response{Err: ErrTimeout}, ErrTimeout
					}
					if int64(delay) > remaining {
						delay = time.Duration(remaining)
					}
				}

				time.Sleep(delay)
			}

			return resp, err
		}
	}
}
