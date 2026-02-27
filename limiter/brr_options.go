package limiter

import "time"

type Option func(*Options)

// Options configura o limiter adaptativo.
type Options struct {
	GainCycle      []float64
	InitialLimit   int64
	MinLimit       int64
	MaxLimit       int64
	Smoothing      float64
	UpdateInterval time.Duration
}

func defaultOptions() Options {
	return Options{
		InitialLimit:   50,
		MinLimit:       1,
		MaxLimit:       10000,
		Smoothing:      0.2,
		UpdateInterval: 200 * time.Millisecond,

		// BBR-like probing cycle
		GainCycle: []float64{
			1.25,
			1.0,
			0.75,
			1.0,
			1.0,
			1.0,
			1.0,
			1.0,
		},
	}
}

func WithInitialLimit(v int64) Option {
	return func(o *Options) { o.InitialLimit = v }
}

func WithLimits(min, max int64) Option {
	return func(o *Options) {
		o.MinLimit = min
		o.MaxLimit = max
	}
}
