package requester

import (
	"net/http"

	"github.com/audryus/borin-go/resilience"
)

type Client struct {
	http     *http.Client
	pipeline resilience.Handler
}

// New constrói o Client com o pipeline montado via Chain
func New(
	httpClient *http.Client,
	pipe resilience.Handler,
	opts ...Option,
) *Client {

	o := defaultOptions()
	for _, opt := range opts {
		opt(&o)
	}

	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: o.timeout,
		}
	}

	return &Client{
		http:     httpClient,
		pipeline: pipe,
	}
}

// HTTPHandler converte o client HTTP nativo para o tipo Handlers do pipeline
func HTTPHandler(c *http.Client) resilience.Handler {
	return func(r resilience.Request) (resilience.Response, error) {
		resp, err := c.Do(r.Req)
		return resilience.Response{Resp: resp, Err: err}, err
	}
}

func (c *Client) Do(req *http.Request) (*http.Response, error) {
	r := resilience.Request{
		Req: req,
	}

	resp, err := c.pipeline(r)
	return resp.Resp, err
}
