package resilience

func PerTryTimeoutMiddleware() Middleware {
	return func(next Handler) Handler {
		return func(req Request) (Response, error) {
			req.TryDeadline = nowNano() + int64(req.Timeout)
			return next(req)
		}
	}
}
