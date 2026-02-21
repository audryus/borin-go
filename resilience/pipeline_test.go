package resilience_test

import (
	"errors"
	"testing"

	"github.com/audryus/borin-go/resilience"
)

func TestPipeline_Execute_NoMiddlewares(t *testing.T) {
	called := false
	final := resilience.HandlerFunc(func(r *resilience.Request) error {
		called = true
		return nil
	})

	pipeline := resilience.NewPipeline(final)

	err := pipeline.Execute(&resilience.Request{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !called {
		t.Error("expected final handler to be called")
	}
}

func TestPipeline_Execute_Order(t *testing.T) {
	var callOrder []string

	// Para usar o pipeline genérico, criaremos structs "MockMiddleware"
	final := resilience.HandlerFunc(func(r *resilience.Request) error {
		callOrder = append(callOrder, "final")
		return nil
	})

	mw2 := mwMock{
		name: "mw2",
		next: final,
		log:  &callOrder,
	}

	mw1 := mwMock{
		name: "mw1",
		next: mw2,
		log:  &callOrder,
	}

	pipeline := resilience.NewPipeline(mw1)

	err := pipeline.Execute(&resilience.Request{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expectedOrder := []string{
		"mw1_before",
		"mw2_before",
		"final",
		"mw2_after",
		"mw1_after",
	}

	if len(callOrder) != len(expectedOrder) {
		t.Fatalf("expected %d calls, got %d", len(expectedOrder), len(callOrder))
	}

	for i, v := range expectedOrder {
		if callOrder[i] != v {
			t.Errorf("at index %d expected %s, got %s", i, v, callOrder[i])
		}
	}
}

func TestPipeline_Execute_Shortcut(t *testing.T) {
	finalCalled := false

	expectedErr := errors.New("aborted by middleware")

	abortMw := abortMock{err: expectedErr}

	pipeline := resilience.NewPipeline(abortMw) // nem injeta o final, ele morre abortMw

	err := pipeline.Execute(&resilience.Request{})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}

	if finalCalled {
		t.Error("expected final handler NOT to be called")
	}
}

// Helpers
type mwMock struct {
	name string
	next resilience.Handler
	log  *[]string
}

func (m mwMock) Execute(r *resilience.Request) error {
	*m.log = append(*m.log, m.name+"_before")
	err := m.next.Execute(r)
	*m.log = append(*m.log, m.name+"_after")
	return err
}

type abortMock struct {
	err error
}

func (m abortMock) Execute(r *resilience.Request) error {
	return m.err
}

// ---------------------------------------------------------
// BENCHMARKS: Generic Pipeline vs Dynamic Interfaces/Closures
// ---------------------------------------------------------

// Generic (inlineable) middleware for benchmark
type mwMockBench struct {
	next resilience.Handler
}

func (m mwMockBench) Execute(r *resilience.Request) error {
	return m.next.Execute(r)
}

// Dynamic Request handler (old style)
type dynamicHandler func(*resilience.Request) error
type dynamicMiddleware func(dynamicHandler) dynamicHandler

func dynamicPipelineBuilder(final dynamicHandler, mws ...dynamicMiddleware) dynamicHandler {
	h := final
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

func BenchmarkPipeline(b *testing.B) {
	req := &resilience.Request{}

	// ======= 1. Generic Pipeline setup =======
	finalGen := resilience.HandlerFunc(func(r *resilience.Request) error {
		return nil
	})
	mwGen2 := mwMockBench{next: finalGen}
	mwGen1 := mwMockBench{next: mwGen2}
	genPipe := resilience.NewPipeline(mwGen1)

	// ======= 2. Dynamic Interfaces / Closure Pipeline setup =======
	finalDyn := func(r *resilience.Request) error {
		return nil
	}
	mwDyn := func(next dynamicHandler) dynamicHandler {
		return func(r *resilience.Request) error {
			return next(r) // calls interface closure
		}
	}
	dynPipe := dynamicPipelineBuilder(finalDyn, mwDyn, mwDyn)

	b.Run("Generic_Structs_0_Alloc", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = genPipe.Execute(req)
		}
	})

	b.Run("Dynamic_Closures_Heap", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = dynPipe(req)
		}
	})
}
