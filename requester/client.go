package requester

import (
	"net/http"

	"github.com/audryus/borin-go/resilience"
)

type Client[H resilience.Handler] struct {
	http     *http.Client
	pipeline resilience.Pipeline[H] // Valor, e não ponteiro, inlining do struct em memória!
}

// New constrói o Client com a Pipeline genérica em tempo de compilação
func New[H resilience.Handler](
	httpClient *http.Client,
	pipeline resilience.Pipeline[H],
	opts ...Option,
) Client[H] {

	o := defaultOptions()
	for _, opt := range opts {
		opt(&o)
	}

	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: o.timeout,
		}
	}

	return Client[H]{
		http:     httpClient,
		pipeline: pipeline,
	}
}

// HTTPHandler envolve o client HTTP numa função compativel estaticamente com struct type
func HTTPHandler(c *http.Client) resilience.HandlerFunc {
	return func(r *resilience.Request) error {
		resp, err := c.Do(r.HTTP)
		r.Resp = resp
		r.Err = err
		return err
	}
}

func (c Client[H]) Do(req *http.Request) (*http.Response, error) {
	r := &resilience.Request{
		HTTP: req,
	}

	err := c.pipeline.Execute(r)
	return r.Resp, err
}
