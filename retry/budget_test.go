package retry

import "testing"

func TestBudget_AllowRetry(t *testing.T) {
	// Ratio de 0.1 (10%)
	b := NewBudget(0.1)

	// Sem sucessos, não deve permitir retry
	if b.AllowRetry() {
		t.Error("Expected AllowRetry to be false when no successes recorded")
	}

	// Grava 10 sucessos -> permite 1 retry (10 * 0.1 = 1)
	for i := 0; i < 10; i++ {
		b.RecordSuccess()
	}

	if !b.AllowRetry() {
		t.Error("Expected AllowRetry to be true after 10 successes")
	}

	// Tentativa seguinte deve ser negada (quota esgotada)
	if b.AllowRetry() {
		t.Error("Expected second AllowRetry to be false (quota exceeded)")
	}

	// Grava mais 10 sucessos -> permite mais 1
	for i := 0; i < 10; i++ {
		b.RecordSuccess()
	}

	if !b.AllowRetry() {
		t.Error("Expected AllowRetry to be true again after more successes")
	}
}

func TestBudget_Decay(t *testing.T) {
	b := NewBudget(0.5)

	for i := 0; i < 10; i++ {
		b.RecordSuccess()
	}

	// Permite 5 retries
	for i := 0; i < 5; i++ {
		if !b.AllowRetry() {
			t.Errorf("Expected retry %d to be allowed", i)
		}
	}

	if b.AllowRetry() {
		t.Error("Expected retry 6 to be denied")
	}

	b.Decay()

	// 10 sucessos / 2 = 5 sucessos
	// 5 retries / 2 = 2 retries (inteiro)
	// allowed = 5 * 0.5 = 2.5 -> ceil? floor?
	// Na impl atual: allowed := uint64(float64(5) * 0.5) = 2
	// retries agora é 2. 2 >= 2 -> false.

	if b.AllowRetry() {
		t.Error("Expected retry after decay to be denied if quota was already consumed proportionally")
	}
}
