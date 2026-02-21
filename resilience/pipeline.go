package resilience

import "errors"

var ErrLimited = errors.New("rate limited")

// Handler final executado pelo pipeline.
type Handler interface {
	Execute(*Request) error
}

// HandlerFunc permite uso de funções anônimas como Handler.
type HandlerFunc func(*Request) error

func (f HandlerFunc) Execute(r *Request) error {
	return f(r)
}

// Pipeline encapsula um Handler genérico.
type Pipeline[H Handler] struct {
	handler H
}

// NewPipeline cria o pipeline com o tipo resolvido na compilação.
func NewPipeline[H Handler](handler H) Pipeline[H] {
	return Pipeline[H]{
		handler: handler,
	}
}

func (p Pipeline[H]) Execute(r *Request) error {
	return p.handler.Execute(r)
}
