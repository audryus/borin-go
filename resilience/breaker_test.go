package resilience_test

import (
	"errors"
	"testing"
	"time"

	"github.com/audryus/borin-go/resilience"
)

func TestCircuitBreaker(t *testing.T) {
	t.Run("inicia no estado CLOSED", func(t *testing.T) {
		cb := resilience.NewBreaker(
			resilience.WithMinRequests(3),
			resilience.WithTimeout(100*time.Millisecond),
		)

		if cb.State() != resilience.StateClosed {
			t.Errorf("esperado StateClosed, teve %s", cb.State())
		}
	})

	t.Run("permite requests em CLOSED", func(t *testing.T) {
		cb := resilience.NewBreaker(
			resilience.WithMinRequests(3),
			resilience.WithTimeout(100*time.Millisecond),
		)

		called := false
		err := cb.Execute(func() error {
			called = true
			return nil
		})

		if err != nil {
			t.Errorf("Execute não deveria retornar erro: %v", err)
		}
		if !called {
			t.Error("função não foi executada")
		}
	})

	t.Run("transita para OPEN após maxFailures", func(t *testing.T) {
		cb := resilience.NewBreaker(
			resilience.WithMinRequests(3),
			resilience.WithTimeout(100*time.Millisecond),
			resilience.WithErrorThreshold(0.9),
		)
		failErr := errors.New("service down")

		// Falhar 3 vezes (minRequests = 3)
		for range 3 {
			cb.Execute(func() error { return failErr })
		}

		// Circuit deve estar OPEN agora
		if cb.State() != resilience.StateOpen {
			t.Errorf("esperado StateOpen, teve %s", cb.State())
		}
	})

	t.Run("rejeita requests em OPEN com ErrCircuitOpen", func(t *testing.T) {
		cb := resilience.NewBreaker(
			resilience.WithMinRequests(2),
			resilience.WithTimeout(100*time.Millisecond),
			resilience.WithErrorThreshold(0.9),
		)

		// Abrir o circuit
		cb.Execute(func() error { return errors.New("fail") })
		cb.Execute(func() error { return errors.New("fail") })

		// Tentar executar em OPEN
		called := false
		err := cb.Execute(func() error {
			called = true
			return nil
		})

		if !errors.Is(err, resilience.ErrCircuitOpen) {
			t.Errorf("esperado ErrCircuitOpen, teve: %v", err)
		}
		if called {
			t.Error("função não deveria ser executada em OPEN")
		}
	})

	t.Run("transita OPEN → HALF-OPEN após timeout", func(t *testing.T) {
		cb := resilience.NewBreaker(
			resilience.WithMinRequests(2),
			resilience.WithTimeout(50*time.Millisecond),
			resilience.WithErrorThreshold(0.9),
		)

		// Abrir o circuit
		cb.Execute(func() error { return errors.New("fail") })
		cb.Execute(func() error { return errors.New("fail") })

		if cb.State() != resilience.StateOpen {
			t.Fatalf("circuit deveria estar OPEN")
		}

		// Esperar timeout
		time.Sleep(60 * time.Millisecond)

		// Próximo Execute deve tentar HALF-OPEN
		err := cb.Execute(func() error { return nil })
		if err != nil {
			t.Errorf("Execute em HALF-OPEN não deveria retornar erro: %v", err)
		}

		// Sucesso em HALF-OPEN → volta para CLOSED
		if cb.State() != resilience.StateClosed {
			t.Errorf("esperado StateClosed após sucesso em HALF-OPEN, teve %s", cb.State())
		}
	})

	t.Run("volta para OPEN se falha em HALF-OPEN", func(t *testing.T) {
		cb := resilience.NewBreaker(
			resilience.WithMinRequests(2),
			resilience.WithTimeout(50*time.Millisecond),
			resilience.WithErrorThreshold(0.9),
		)

		// Abrir
		cb.Execute(func() error { return errors.New("fail") })
		cb.Execute(func() error { return errors.New("fail") })

		// Esperar timeout
		time.Sleep(60 * time.Millisecond)

		// Falhar em HALF-OPEN
		cb.Execute(func() error { return errors.New("still broken") })

		// Deve voltar para OPEN
		if cb.State() != resilience.StateOpen {
			t.Errorf("esperado StateOpen após falha em HALF-OPEN, teve %s", cb.State())
		}
	})

	t.Run("reset de falhas após expirado o tempo da janela", func(t *testing.T) {
		cb := resilience.NewBreaker(
			resilience.WithMinRequests(3),
			resilience.WithWindow(50*time.Millisecond),
		)

		// Falhar 2 vezes (menos que minRequests)
		cb.Execute(func() error { return errors.New("fail") })
		cb.Execute(func() error { return errors.New("fail") })

		if cb.Failures() != 2 {
			t.Errorf("esperado 2 falhas, teve %d", cb.Failures())
		}

		// Aguardar a janela expirar
		time.Sleep(60 * time.Millisecond)

		// Próxima execução com sucesso ou falha causa o reset da janela
		cb.Execute(func() error { return nil })

		if cb.Failures() != 0 {
			t.Errorf("esperado 0 falhas após reset de janela, teve %d", cb.Failures())
		}
		if cb.State() != resilience.StateClosed {
			t.Errorf("esperado StateClosed, teve %s", cb.State())
		}
	})
}

type BusinessError struct{}

func (e *BusinessError) Error() string { return "business error" }

func TestCircuitBreaker_IgnoresBusinessErrors(t *testing.T) {
	cb := resilience.NewBreaker(
		resilience.WithMinRequests(3),
		resilience.WithTimeout(100*time.Millisecond),
		resilience.IgnoreErrors(func(err error) bool {
			var bErr *BusinessError
			return errors.As(err, &bErr)
		}),
	)

	businessErr := &BusinessError{}

	// Executar 5 vezes com BusinessError
	for i := 0; i < 5; i++ {
		err := cb.Execute(func() error {
			return businessErr
		})

		if !errors.Is(err, businessErr) {
			t.Errorf("deveria retornar BusinessError")
		}
	}

	// Circuit deve continuar CLOSED (não conta como falha)
	if cb.State() != resilience.StateClosed {
		t.Errorf("circuit não deveria abrir para BusinessError, estado: %s", cb.State())
	}

	if cb.Failures() != 0 {
		t.Errorf("não deveria contar falhas para BusinessError, teve: %d", cb.Failures())
	}
}

func TestCircuitBreaker_CountsSystemErrors(t *testing.T) {
	cb := resilience.NewBreaker(
		resilience.WithMinRequests(3),
		resilience.WithTimeout(100*time.Millisecond),
		resilience.WithErrorThreshold(0.9),
	)

	systemErr := errors.New("database connection failed")

	// Executar 3 vezes com erro de sistema
	for i := 0; i < 3; i++ {
		cb.Execute(func() error {
			return systemErr
		})
	}

	// Circuit deve abrir (erro de sistema)
	if cb.State() != resilience.StateOpen {
		t.Errorf("circuit deveria abrir para erros de sistema, estado: %s", cb.State())
	}

	if cb.Failures() != 3 {
		t.Errorf("deveria contar 3 falhas, teve: %d", cb.Failures())
	}
}
