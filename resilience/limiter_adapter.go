package resilience

import (
	"time"

	"github.com/audryus/borin-go/limiter"
)

type LimiterPermit struct {
	l     *limiter.Limiter
	start time.Time
}

func (p LimiterPermit) Done(success bool) {
	if p.l != nil {
		p.l.Done(p.start, success)
	}
}

type LimiterAdapter struct {
	inner *limiter.Limiter
}

func NewLimiterAdapter(l *limiter.Limiter) LimiterAdapter {
	return LimiterAdapter{inner: l}
}

func (a LimiterAdapter) Acquire() (LimiterPermit, bool) {
	start, ok := a.inner.Acquire()
	return LimiterPermit{
		l:     a.inner,
		start: start,
	}, ok
}
