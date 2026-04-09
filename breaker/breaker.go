package breaker

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

var ErrCircuitOpen = errors.New("circuit breaker is open")

// State representa o estado do circuit breaker.
type State uint32
type ErrorClassifier func(error) bool
type Option func(*CircuitBreaker)

func WithTimeout(d time.Duration) Option {
	return func(cb *CircuitBreaker) {
		cb.openTimeout = d
	}
}

func WithWindow(d time.Duration) Option {
	return func(cb *CircuitBreaker) {
		cb.windowDuration = d
	}
}

func WithMinRequests(n uint64) Option {
	return func(cb *CircuitBreaker) {
		cb.minRequests = n
	}
}

func WithErrorThreshold(v float64) Option {
	return func(cb *CircuitBreaker) {
		cb.errorThreshold = v
	}
}

func WithErrorClassifier(fn ErrorClassifier) Option {
	return func(cb *CircuitBreaker) {
		cb.errorClassifier = fn
	}
}

func defaultClassifier(err error) bool {
	return err != nil // todo erro conta como failure
}

func IgnoreErrors(pred func(error) bool) Option {
	return WithErrorClassifier(func(err error) bool {
		if err == nil {
			return false
		}
		return !pred(err)
	})
}

const (
	StateClosed   State = iota // permite requests
	StateOpen                  // rejeita requests
	StateHalfOpen              // testando recovery
)

func (s State) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

// CircuitBreaker implementa o padrão circuit breaker.
type CircuitBreaker struct {
	lastFailTime     time.Time
	errorClassifier  ErrorClassifier
	openTimeout      time.Duration
	windowDuration   time.Duration
	minRequests      uint64
	errorThreshold   float64
	requests         atomic.Uint64
	failures         atomic.Uint64
	windowStart      atomic.Int64
	mu               sync.Mutex
	state            atomic.Uint32
	halfOpenInFlight bool
}

// NewBreaker cria um circuit breaker com configurações.
func NewBreaker(opts ...Option) *CircuitBreaker {
	cb := &CircuitBreaker{
		openTimeout:     5 * time.Second,
		windowDuration:  10 * time.Second,
		minRequests:     20,
		errorThreshold:  0.5,
		errorClassifier: defaultClassifier,
	}

	for _, opt := range opts {
		opt(cb)
	}

	cb.state.Store(uint32(StateClosed))
	cb.windowStart.Store(time.Now().UnixNano())

	return cb
}

func (cb *CircuitBreaker) isFailure(err error) bool {
	return cb.errorClassifier(err)
}

// rotateWindow reinicia a janela estatística
// sem lock (CAS garante apenas um reset)
func (cb *CircuitBreaker) rotateWindow(now time.Time) {
	start := time.Unix(0, cb.windowStart.Load())

	if now.Sub(start) < cb.windowDuration {
		return
	}

	if cb.windowStart.CompareAndSwap(
		start.UnixNano(),
		now.UnixNano(),
	) {
		cb.requests.Store(0)
		cb.failures.Store(0)
	}
}

// Action represents an inlineable operation for CircuitBreaker.
type Action interface {
	Execute() error
}

type FuncAction func() error

func (f FuncAction) Execute() error {
	return f()
}

// Execute executa fn (com closure fallback) se o circuit estiver permitindo requests.
func (cb *CircuitBreaker) Execute(fn func() error) (err error) {
	return ExecuteAction(cb, FuncAction(fn))
}

// ExecuteAction executa operation estaticamente sem allocations na heap.
// Retorna ErrCircuitOpen se circuit estiver aberto.
func ExecuteAction[A Action](cb *CircuitBreaker, action A) (err error) {
	// ======================================
	// FAST PATH — CLOSED
	// ======================================

	if State(cb.state.Load()) == StateClosed {
		cb.rotateWindow(time.Now())
		cb.requests.Add(1)

		err = action.Execute()

		if cb.isFailure(err) {
			cb.failures.Add(1)
		}

		req := cb.requests.Load()
		fail := cb.failures.Load()

		if req >= cb.minRequests {
			if float64(fail)/float64(req) >= cb.errorThreshold {

				cb.mu.Lock()
				if State(cb.state.Load()) == StateClosed {
					cb.state.Store(uint32(StateOpen))
					cb.lastFailTime = time.Now()
				}
				cb.mu.Unlock()
			}
		}

		return err
	}

	// ======================================
	// SLOW PATH
	// ======================================

	cb.mu.Lock()

	state := State(cb.state.Load())
	now := time.Now()

	if state == StateOpen {
		if now.Sub(cb.lastFailTime) >= cb.openTimeout {
			cb.state.Store(uint32(StateHalfOpen))
			state = StateHalfOpen
		} else {
			cb.mu.Unlock()
			return ErrCircuitOpen
		}
	}

	if state == StateHalfOpen {
		if cb.halfOpenInFlight {
			cb.mu.Unlock()
			return ErrCircuitOpen
		}
		cb.halfOpenInFlight = true
	}

	cb.mu.Unlock()

	err = action.Execute()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if State(cb.state.Load()) == StateHalfOpen {
		cb.halfOpenInFlight = false

		if cb.isFailure(err) {
			cb.state.Store(uint32(StateOpen))
			cb.lastFailTime = time.Now()
		} else {
			cb.state.Store(uint32(StateClosed))
			cb.requests.Store(0)
			cb.failures.Store(0)
			cb.windowStart.Store(time.Now().UnixNano())
		}
	}

	return err
}

// ResultAction representa uma operação que devolve um resultado tipado.
// Elimina a necessidade de ponteiros side-channel (que causam escape para o Heap).
type ResultAction[R any] interface {
	Execute() (R, error)
}

// ExecuteWithResult é idêntico ao ExecuteAction mas retorna (R, error).
// Isso permite que o caller receba o resultado por valor, sem alocação no Heap.
func ExecuteWithResult[R any, A ResultAction[R]](cb *CircuitBreaker, action A) (result R, err error) {
	// ======================================
	// FAST PATH — CLOSED
	// ======================================

	if State(cb.state.Load()) == StateClosed {
		cb.rotateWindow(time.Now())
		cb.requests.Add(1)

		result, err = action.Execute()

		if cb.isFailure(err) {
			cb.failures.Add(1)
		}

		req := cb.requests.Load()
		fail := cb.failures.Load()

		if req >= cb.minRequests {
			if float64(fail)/float64(req) >= cb.errorThreshold {

				cb.mu.Lock()
				if State(cb.state.Load()) == StateClosed {
					cb.state.Store(uint32(StateOpen))
					cb.lastFailTime = time.Now()
				}
				cb.mu.Unlock()
			}
		}

		return result, err
	}

	// ======================================
	// SLOW PATH
	// ======================================

	cb.mu.Lock()

	state := State(cb.state.Load())
	now := time.Now()

	if state == StateOpen {
		if now.Sub(cb.lastFailTime) >= cb.openTimeout {
			cb.state.Store(uint32(StateHalfOpen))
			state = StateHalfOpen
		} else {
			cb.mu.Unlock()
			return result, ErrCircuitOpen
		}
	}

	if state == StateHalfOpen {
		if cb.halfOpenInFlight {
			cb.mu.Unlock()
			return result, ErrCircuitOpen
		}
		cb.halfOpenInFlight = true
	}

	cb.mu.Unlock()

	result, err = action.Execute()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if State(cb.state.Load()) == StateHalfOpen {
		cb.halfOpenInFlight = false

		if cb.isFailure(err) {
			cb.state.Store(uint32(StateOpen))
			cb.lastFailTime = time.Now()
		} else {
			cb.state.Store(uint32(StateClosed))
			cb.requests.Store(0)
			cb.failures.Store(0)
			cb.windowStart.Store(time.Now().UnixNano())
		}
	}

	return result, err
}

// Allow verifica se o request pode prosseguir.
// Implementa a lógica de transição entre CLOSED, OPEN e HALF-OPEN.
func (cb *CircuitBreaker) Allow() bool {
	state := State(cb.state.Load())

	if state == StateClosed {
		cb.rotateWindow(time.Now())
		cb.requests.Add(1)
		return true
	}

	cb.mu.Lock()
	defer cb.mu.Unlock()

	state = State(cb.state.Load())
	now := time.Now()

	if state == StateOpen {
		if now.Sub(cb.lastFailTime) >= cb.openTimeout {
			cb.state.Store(uint32(StateHalfOpen))
			state = StateHalfOpen
		} else {
			return false
		}
	}

	if state == StateHalfOpen {
		if cb.halfOpenInFlight {
			return false
		}
		cb.halfOpenInFlight = true
		return true
	}

	return state == StateClosed
}

// RecordResult registra o sucesso ou falha de uma operação e atualiza o estado do circuit.
func (cb *CircuitBreaker) RecordResult(err error) {
	isFail := cb.isFailure(err)

	if State(cb.state.Load()) == StateClosed {
		if isFail {
			cb.failures.Add(1)
		}

		req := cb.requests.Load()
		fail := cb.failures.Load()

		if req >= cb.minRequests {
			if float64(fail)/float64(req) >= cb.errorThreshold {
				cb.mu.Lock()
				if State(cb.state.Load()) == StateClosed {
					cb.state.Store(uint32(StateOpen))
					cb.lastFailTime = time.Now()
				}
				cb.mu.Unlock()
			}
		}
		return
	}

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if State(cb.state.Load()) == StateHalfOpen {
		cb.halfOpenInFlight = false

		if isFail {
			cb.state.Store(uint32(StateOpen))
			cb.lastFailTime = time.Now()
		} else {
			cb.state.Store(uint32(StateClosed))
			cb.requests.Store(0)
			cb.failures.Store(0)
			cb.windowStart.Store(time.Now().UnixNano())
		}
	}
}

// State retorna o estado atual do circuit.
func (cb *CircuitBreaker) State() State {
	return State(cb.state.Load())
}

// Failures retorna o número de falhas consecutivas.
func (cb *CircuitBreaker) Failures() uint64 {
	return cb.failures.Load()
}

func (cb *CircuitBreaker) ErrorRate() float64 {
	req := cb.requests.Load()
	if req == 0 {
		return 0
	}
	return float64(cb.failures.Load()) / float64(req)
}
