package resilience

import (
	"time"

	"github.com/audryus/borin-go/retry"
)

// RetryMiddleware compõe o retry de forma fully inlineable.
type RetryMiddleware[H Handler] struct {
	policy *retry.RetryPolicy
	next   H
}

func NewRetryMiddleware[H Handler](policy *retry.RetryPolicy, next H) RetryMiddleware[H] {
	return RetryMiddleware[H]{
		policy: policy,
		next:   next,
	}
}

func (m RetryMiddleware[H]) Execute(r *Request) error {
	for attempt := 0; attempt < m.policy.MaxAttempts; attempt++ {
		err := m.next.Execute(r)

		shouldRetry := false
		if m.policy.ShouldRetry != nil {
			shouldRetry = m.policy.ShouldRetry(r.Resp, err)
		}

		if !shouldRetry {
			// Uma resposta final (sucesso ou 4xx) melhora o budget de "sucessos" para retries
			if m.policy.Budget != nil {
				m.policy.Budget.RecordSuccess()
			}
			return err
		}

		// Chegamos ao limite de tentativas
		if attempt+1 == m.policy.MaxAttempts {
			return err
		}

		// Verificar se há quota para retry e gastá-la
		if m.policy.Budget != nil && !m.policy.Budget.AllowRetry() {
			return err
		}

		// Backoff antes do próximo retry
		if m.policy.Backoff != nil {
			time.Sleep(m.policy.Backoff(attempt))
		}
	}

	return r.Err
}
