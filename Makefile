# ==============================================================================
# Go Engineering Mastery — Makefile (Enterprise Edition)
# ==============================================================================

FILE ?= phase_01_foundations/01_hello/01_hello.go

.PHONY: all run test race bench vet escape tidy clean help format lint install-tools

all: help

# ==============================================================================
# Development Commands
# ==============================================================================

help:
	@echo "=========================================================="
	@echo "       GOLANG ENGINEERING MASTERY — COMMAND CHEATSHEET    "
	@echo "=========================================================="
	@echo ""
	@echo "  Development:"
	@echo "    make run FILE=<path>     Run a specific Go file"
	@echo "    make test                Run all unit tests with coverage"
	@echo "    make race FILE=<path>    Run with Race Detector"
	@echo "    make bench               Run micro-benchmarks with memory stats"
	@echo ""
	@echo "  Code Quality:"
	@echo "    make format              Format all code (gofmt + goimports)"
	@echo "    make lint                Run golangci-lint (fast mode)"
	@echo "    make lint-full           Run golangci-lint (full analysis)"
	@echo "    make vet                 Run go vet"
	@echo "    make escape FILE=<path>  Run escape analysis"
	@echo ""
	@echo "  Maintenance:"
	@echo "    make tidy                Clean and sync go.mod / go.sum"
	@echo "    make clean               Remove compiled binaries and cache"
	@echo "    make install-tools       Install all required tools"
	@echo "=========================================================="

run:
	go run $(FILE)

test:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

race:
	go run -race $(FILE)

bench:
	go test -bench=. -benchmem -count=3 ./...

# ==============================================================================
# Code Quality & Formatting
# ==============================================================================

format:
	@echo "Formatting Go code..."
	gofmt -s -w .
	@echo "Organizing imports..."
	goimports -w -local github.com/mr-deepansh/go-mastery .
	@echo "✓ Code formatted successfully"

lint:
	@echo "Running golangci-lint (fast mode)..."
	golangci-lint run --fast --config=.golangci.yml ./...

lint-full:
	@echo "Running golangci-lint (full analysis)..."
	golangci-lint run --config=.golangci.yml ./...

vet:
	go vet ./...

escape:
	go build -gcflags="-m" $(FILE)

# ==============================================================================
# Maintenance
# ==============================================================================

tidy:
	go mod tidy
	go mod verify

clean:
	go clean -cache -testcache -modcache
	rm -f *.exe *.out coverage.html coverage.out

install-tools:
	@echo "Installing Go development tools..."
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/gopls@latest
	go install github.com/air-verse/air@latest
	@echo "✓ All tools installed successfully"

# ==============================================================================
# CI/CD Commands
# ==============================================================================

ci: format lint test
	@echo "✓ CI checks passed"

pre-commit:
	pre-commit run --all-files
