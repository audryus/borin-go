package resilience

import (
	"time"
)

func TimeoutMiddleware(d time.Duration) Middleware {
	return func(next Handler) Handler {
		return func(req Request) (Response, error) {
			if req.RequestDeadline == 0 {
				req.RequestDeadline = nowNano() + int64(d)
			}

			if nowNano() > req.RequestDeadline {
				return Response{Err: ErrTimeout}, ErrTimeout
			}

			resp, err := next(req)

			// check após execução (caso o handler seguinte não tenha respeitado o deadline)
			if err == nil && nowNano() > req.RequestDeadline {
				resp.Err = ErrTimeout
				return resp, ErrTimeout
			}

			return resp, err
		}
	}
}
