package resilience

import (
	"sync/atomic"
	"time"
)

func HedgeMiddleware(delay time.Duration, maxAttempts int) Middleware {
	return func(next Handler) Handler {
		return func(req Request) (Response, error) {
			if maxAttempts <= 1 || delay <= 0 {
				return next(req)
			}

			// state: 0 (em vôo), 1 (escrevendo), 2 (pronto/winner)
			var state uint32
			var resp Response
			var err error

			target := nowNano() + delay.Nanoseconds()

			// Dispara a tentativa inicial imediatamente
			go hedgeRun(0, next, req, &state, &resp, &err)

			for i := 1; i < maxAttempts; i++ {
				for nowNano() < target {
					// Se alguém já terminou, sair do loop de espera
					if atomic.LoadUint32(&state) == 2 {
						return resp, err
					}
					time.Sleep(time.Millisecond) // Espera cooperativa curta
				}

				// Se o vencedor já saiu, retorna
				if atomic.LoadUint32(&state) == 2 {
					return resp, err
				}

				// Dispara nova tentativa
				go hedgeRun(i, next, req, &state, &resp, &err)

				// Novo target para a próxima tentativa
				target = nowNano() + delay.Nanoseconds()
			}

			// Aguarda o primeiro resultado se todas as tentativas foram disparadas
			for {
				if atomic.LoadUint32(&state) == 2 {
					return resp, err
				}
				time.Sleep(time.Millisecond)
			}
		}
	}
}

// hedgeRun é uma função dedicada para evitar captura de closures no hot path.
func hedgeRun(attempt int, next Handler, req Request, state *uint32, resp *Response, err *error) {
	req.Attempt = attempt
	rResp, rErr := next(req)

	// CAS garante que apenas o primeiro vencedor publica o resultado
	if atomic.CompareAndSwapUint32(state, 0, 1) {
		*resp = rResp
		*err = rErr
		atomic.StoreUint32(state, 2)
	}
}
