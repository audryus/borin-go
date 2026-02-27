package resilience

import (
	"runtime"
	"sync/atomic"
	"time"
)

// HedgeMiddleware dispara tentativas paralelas se a resposta demorar.
// Utiliza coordenação atômica e spin-wait (runtime.Gosched) para latência p99 ultra-baixa.
// 5 allocs/op
func HedgeMiddleware(delay time.Duration, maxAttempts int) Middleware {
	hedgeNs := delay.Nanoseconds()

	return func(next Handler) Handler {
		return func(req Request) (Response, error) {
			if maxAttempts <= 1 || delay <= 0 {
				return next(req)
			}

			// state: 0 (em vôo), 1 (escrevendo), 2 (pronto/winner)
			var state uint32
			var resp Response
			var err error

			// Função de execução que tenta "ganhar" o gate atômico
			run := func(attempt int) {
				innerReq := req
				innerReq.Attempt = attempt

				rResp, rErr := next(innerReq)

				// CAS garante que apenas o primeiro vencedor publica o resultado
				if atomic.CompareAndSwapUint32(&state, 0, 1) {
					resp = rResp
					err = rErr
					atomic.StoreUint32(&state, 2) // Marca como pronto/estável
				}
			}

			// Inicia tentativa primária em paralelo
			go run(0)

			// Orquestração de Hedges
			for i := 1; i < maxAttempts; i++ {
				target := nowNano() + hedgeNs

				// Spin-wait coordenado: evita o overhead do context e timers do runtime
				for nowNano() < target {
					if atomic.LoadUint32(&state) == 2 {
						return resp, err
					}
					runtime.Gosched() // Cede CPU para a goroutine que está processando o request
				}

				// Se o delay passou e ninguém ganhou ainda, dispara novo hedge
				go run(i)
			}

			// Aguarda o vencedor final (quem chegar primeiro no gate)
			for atomic.LoadUint32(&state) != 2 {
				runtime.Gosched()
			}

			return resp, err
		}
	}
}
