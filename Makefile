COVERAGE_FILE ?= coverage.out

TARGET ?= main # CHANGE THIS TO YOUR BINARY NAME

.PHONY: build
build:
	@echo "Выполняется go build для таргета ${TARGET}"
	@mkdir -p bin
	@go build -o bin/${TARGET} ./cmd/fractalflame/main.go

## test: run all tests
.PHONY: test
test:
	@go test -coverpkg='hw4/internal/application/...,hw4/internal/domain/generate/...,hw4/internal/domain/image/...,hw4/internal/domain/postProcessing/...,hw4/internal/domain/transformation/...,hw4/internal/infrastructure/...' --race -count=1 -coverprofile='$(COVERAGE_FILE)' ./...
	@go tool cover -func='$(COVERAGE_FILE)' | grep ^total | tr -s '\t'

## benchmark: run performance benchmark tests
.PHONY: benchmark
benchmark:
	@echo "Запуск benchmark тестов производительности..."
	@go test -bench=BenchmarkGenerator_PerformanceComparison -benchtime=5s -count=1 ./internal/domain/generate
## lint: run golangci-lint
.PHONY: lint
lint:
	@echo "Выполняется линтинг с golangci-lint"
	@golangci-lint run
