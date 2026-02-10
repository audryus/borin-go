package logger

type noopLogger struct {
}

func NewNoop() Logger {
	return &noopLogger{}
}

func (n *noopLogger) With(_ ...Field) Logger {
	return n
}

func (n *noopLogger) Debug(_ string, _ ...Field) {}
func (n *noopLogger) Info(_ string, _ ...Field)  {}
func (n *noopLogger) Warn(_ string, _ ...Field)  {}
func (n *noopLogger) Error(_ string, _ ...Field) {}
