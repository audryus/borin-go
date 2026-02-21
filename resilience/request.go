package resilience

import "net/http"

// Request compartilhado pelo pipeline.
// Evita allocs extras passando estado entre middlewares.
type Request struct {
	HTTP *http.Request
	Resp *http.Response
	Err  error
}
