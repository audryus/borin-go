package logger_test

import (
	"testing"

	"github.com/audryus/borin-go/logger"
)

func TestNew(t *testing.T) {
	log := logger.New("info")
	if log == nil {
		t.Error("Expected non-nil logger")
	}
}

type Customer struct {
	ID         int    `json:"id"`
	Name       string `json:"name" hide:"text"`     // Mask metade + 1 de cada palavra
	Password   string `json:"password" hide:"all"`  // Vira "***"
	CreditCard string `json:"cc" hide:"card"`       // Fica apenas os ultimos 4 digitos
	Amount     int    `json:"amount" hide:"number"` // Vira 0
	Metadata   Config `json:"metadata"`             // Struct interna (recursão)
}

type Config struct {
	Token string `hide:"all"` // Mesmo dentro de outra struct, será limpo
}

func TestSafeLog(t *testing.T) {
	log := logger.New("debug")
	c := Customer{
		ID:         1,
		Name:       "Bob The Builder John Doe",
		Password:   "Secret123",
		CreditCard: "4111-2222-3333-4444",
		Amount:     5000,
		Metadata:   Config{Token: "TOKEN-SECRET"},
	}

	log.Info("customer",
		logger.Struct("custoimer", c))
}
