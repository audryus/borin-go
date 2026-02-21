package limiter

import (
	"sync/atomic"
	"time"
)

type Limiter struct {
	limit    atomic.Int64
	inflight atomic.Int64

	// RTT mínimo observado (baseline)
	rttMin atomic.Int64

	// RTT suavizado
	rttEMA atomic.Int64

	opts Options

	cycleIndex atomic.Uint32
}

func New(opts ...Option) *Limiter {
	o := defaultOptions()

	for _, fn := range opts {
		fn(&o)
	}

	l := &Limiter{
		opts: o,
	}

	l.limit.Store(o.InitialLimit)
	l.rttMin.Store(int64(time.Hour)) // valor alto inicial

	go l.controlLoop()

	return l
}

func (l *Limiter) Acquire() (time.Time, bool) {
	for {
		in := l.inflight.Load()
		lim := l.limit.Load()

		if in >= lim {
			return time.Time{}, false
		}

		if l.inflight.CompareAndSwap(in, in+1) {
			return time.Now(), true
		}
	}
}

func (l *Limiter) Done(start time.Time, success bool) {
	l.inflight.Add(-1)

	if !success {
		return
	}

	l.observeRTT(time.Since(start))
}

func (l *Limiter) observeRTT(d time.Duration) {
	ns := d.Nanoseconds()

	for {
		min := l.rttMin.Load()
		if ns >= min {
			break
		}
		if l.rttMin.CompareAndSwap(min, ns) {
			break
		}
	}

	for {
		old := l.rttEMA.Load()

		if old == 0 {
			if l.rttEMA.CompareAndSwap(0, ns) {
				return
			}
			continue
		}

		ema := int64(
			float64(old)*(1-l.opts.Smoothing) +
				float64(ns)*l.opts.Smoothing,
		)

		if l.rttEMA.CompareAndSwap(old, ema) {
			return
		}
	}
}

func (l *Limiter) controlLoop() {
	t := time.NewTicker(l.opts.UpdateInterval)

	for range t.C {
		l.adjust()
	}
}

func (l *Limiter) adjust() {
	minRTT := l.rttMin.Load()
	emaRTT := l.rttEMA.Load()

	if emaRTT == 0 {
		return
	}

	queue := emaRTT - minRTT

	limit := l.limit.Load()

	// ============================
	// Gain Cycling (BBR probing)
	// ============================

	idx := l.cycleIndex.Add(1)
	gain := l.opts.GainCycle[int(idx)%len(l.opts.GainCycle)]

	target := int64(float64(limit) * gain)

	if queue > 0 {
		// congestionamento → reduzir proporcional
		factor := float64(minRTT) / float64(emaRTT)
		target = int64(float64(target) * factor)
	}

	if target < l.opts.MinLimit {
		target = l.opts.MinLimit
	}

	if target > l.opts.MaxLimit {
		target = l.opts.MaxLimit
	}

	l.limit.Store(target)
}
