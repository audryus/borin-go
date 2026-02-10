package logger_test

import (
	"context"
	"testing"

	"github.com/audryus/borin-go/logger"
)

func TestCtx(t *testing.T) {
	log := logger.NewNoop()
	ctx := logger.ToCtx(context.Background(), log)
	if ctx == nil {
		t.Error("Expected non-nil context")
	}

	retrievedLog := logger.FromCtx(ctx)
	if retrievedLog != log {
		t.Error("Expected retrieved logger to be the same as the original")
	}
}
