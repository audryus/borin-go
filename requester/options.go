package requester

import "time"

type options struct {
	timeout time.Duration
}

type Option func(*options)

func defaultOptions() options {
	return options{
		timeout: 2 * time.Second,
	}
}

func WithTimeout(d time.Duration) Option {
	return func(o *options) {
		o.timeout = d
	}
}
