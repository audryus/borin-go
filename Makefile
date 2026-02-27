.PHONY: test test-all bench bench-resilience clean deps lint

# Executa os testes unitários do projeto
test:
	go test -v ./...

# Executa todos os testes (unitários e de corrida de dados / race detector)
test-all:
	go test -v -race ./...

# Executa todos os benchmarks do projeto
bench:
	go test -bench=. -benchmem ./...

# Executa especificamente o benchmark comparativo da Pipeline (Full Stack)
bench-resilience:
	go test -bench=BenchmarkFullStack -benchmem ./resilience

# Analisa escapes para o Heap (provar que o hot-path é 0-alloc)
# Filtra apenas o pacote resilience para não poluir a saída
check-escape:
	go build -gcflags="-m -m" ./resilience 2>&1 | grep -v "skip"

# Executa profiling de CPU para ver onde o sistema gasta mais tempo (locks vs execução)
# Gera um arquivo cpu.pprof que pode ser lido com 'go tool pprof cpu.pprof'
profile:
	go test -bench=BenchmarkFullStack -cpuprofile cpu.pprof ./resilience
	@echo "Profile gerado em cpu.pprof. Use 'make profile-web' para analisar na interface visual."

# Abre a interface web do pprof para análise visual (precisa ter o Graphviz instalado para ver o grafo)
profile-web:
	go tool pprof -http=:8080 cpu.pprof

# Limpa cache de testes e arquivos de profile
clean:
	go clean -testcache
	rm -f cpu.pprof

deps:
	@echo "Installing golangci-lint..."
	@go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.10.1
	@echo "Installing fieldalignment..."
	@go install golang.org/x/tools/go/analysis/passes/fieldalignment/cmd/fieldalignment@latest

lint:
	@echo "Running golangci-lint..."
	@fieldalignment -fix ./... || true
	@golangci-lint run --output.checkstyle.path report.xml --issues-exit-code=0 ./...