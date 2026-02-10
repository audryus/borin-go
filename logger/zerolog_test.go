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
