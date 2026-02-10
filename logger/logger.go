package logger

import "context"

type logKey struct{}

type Field struct {
	Value any
	Key   string
}

type Logger interface {
	With(fields ...Field) Logger
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
}

func ToCtx(ctx context.Context, log Logger) context.Context {
	return context.WithValue(ctx, logKey{}, log)
}

func FromCtx(ctx context.Context) Logger {
	return ctx.Value(logKey{}).(Logger)
}
