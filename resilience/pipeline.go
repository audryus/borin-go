package resilience

import (
	"errors"
	"net/http"
	"time"
)

var ErrLimited = errors.New("rate limited")
var ErrTimeout = errors.New("request timeout")

type Handler func(Request) (Response, error)
type Middleware func(Handler) Handler

// Request compartilhado pelo pipeline.
// Evita allocs extras passando estado entre middlewares.
type Request struct {
	Req *http.Request

	Timeout time.Duration
	// timestamps absolutos (monotonic nanos)
	RequestDeadline int64
	TryDeadline     int64
	HedgeDeadline   int64

	Attempt int
}

type Response struct {
	Resp *http.Response
	Err  error
}

func Chain(final Handler, m ...Middleware) Handler {
	h := final
	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}
	return h
}

func nowNano() int64 {
	return time.Now().UnixNano()
}
