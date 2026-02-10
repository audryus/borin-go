package logger

import (
	"os"
	"strings"

	"github.com/rs/zerolog"
)

const projectCallerSkipFrameCount = 3

type log struct {
	logger zerolog.Logger
}

var _ Logger = (*log)(nil)

func New(levelStr string) Logger {
	level := parseLevel(levelStr)

	ctx := zerolog.New(os.Stdout).
		Level(level).
		With().
		Timestamp()

	return log{logger: ctx.Logger()}
}

func parseLevel(levelStr string) zerolog.Level {
	switch strings.ToLower(levelStr) {
	case "error":
		return zerolog.ErrorLevel
	case "warn":
		return zerolog.WarnLevel
	case "debug":
		return zerolog.DebugLevel
	default:
		return zerolog.InfoLevel
	}
}

func (l log) With(fields ...Field) Logger {
	ctx := l.logger.With()
	for _, f := range fields {
		ctx = ctx.Any(f.Key, f.Value)
	}
	return log{logger: ctx.Logger()}
}

func (l log) Info(message string, fields ...Field) {
	l.log(zerolog.InfoLevel, message, fields...)
}

func (l log) Debug(message string, fields ...Field) {
	l.log(zerolog.DebugLevel, message, fields...)
}

func (l log) Warn(message string, fields ...Field) {
	l.log(zerolog.WarnLevel, message, fields...)
}

func (l log) Error(message string, fields ...Field) {
	l.log(zerolog.ErrorLevel, message, fields...)
}

func String(key, val string) Field {
	return Field{Key: key, Value: val}
}

func Int(key string, val int) Field {
	return Field{Key: key, Value: val}
}

func Bool(key string, val bool) Field {
	return Field{Key: key, Value: val}
}

func Err(err error) Field {
	return Field{Key: "error", Value: err}
}

func (l log) log(level zerolog.Level, message string, fields ...Field) {
	var event *zerolog.Event

	switch level {
	case zerolog.ErrorLevel:
		event = l.logger.Error()
	case zerolog.DebugLevel:
		event = l.logger.Debug()
	case zerolog.WarnLevel:
		event = l.logger.Warn()
	default:
		event = l.logger.Info()
	}

	// Add caller information with skip frame to show the actual caller
	event = event.CallerSkipFrame(projectCallerSkipFrameCount)

	for _, f := range fields {
		event = event.Any(f.Key, f.Value)
	}

	event.Msg(message)
}
