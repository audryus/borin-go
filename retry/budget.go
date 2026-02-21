package retry

import "sync/atomic"

type Budget struct {
	success atomic.Uint64
	retries atomic.Uint64

	ratio float64 // ex: 0.2 = 20%
}

func NewBudget(ratio float64) *Budget {
	if ratio <= 0 {
		ratio = 0.2
	}

	return &Budget{
		ratio: ratio,
	}
}

func (b *Budget) RecordSuccess() {
	b.success.Add(1)
}

func (b *Budget) AllowRetry() bool {
	success := b.success.Load()
	retries := b.retries.Load()

	allowed := uint64(float64(success) * b.ratio)

	if retries >= allowed {
		return false
	}

	b.retries.Add(1)
	return true
}

func (b *Budget) Decay() {
	b.success.Store(b.success.Load() / 2)
	b.retries.Store(b.retries.Load() / 2)
}
