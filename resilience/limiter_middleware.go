package resilience

type Permit interface {
	Done(success bool)
}

type Limiter[P Permit] interface {
	Acquire() (P, bool)
}

// LimiterMiddleware tipado estaticamente para devirtualizar o limiter e o próximo handler.
type LimiterMiddleware[P Permit, L Limiter[P], H Handler] struct {
	limiter L
	next    H
}

func NewLimiterMiddleware[P Permit, L Limiter[P], H Handler](limiter L, next H) LimiterMiddleware[P, L, H] {
	return LimiterMiddleware[P, L, H]{
		limiter: limiter,
		next:    next,
	}
}

func (m LimiterMiddleware[P, L, H]) Execute(r *Request) error {
	permit, ok := m.limiter.Acquire()
	if !ok {
		r.Err = ErrLimited
		return r.Err
	}

	err := m.next.Execute(r)

	permit.Done(err == nil)

	return err
}
