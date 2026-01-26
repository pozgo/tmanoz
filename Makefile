.PHONY: help templ build run test test-coverage lint fmt vet clean dev install

.DEFAULT_GOAL := help

# Build variables
BINARY_NAME := tmanoz
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -ldflags "-X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)"

help: ## Show help
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: ## Install dependencies
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

templ: ## Generate Templ templates
	@echo "Generating Templ templates..."
	@if command -v templ > /dev/null; then \
		templ generate; \
	else \
		echo "templ not installed. Install with: go install github.com/a-h/templ/cmd/templ@latest"; \
		exit 1; \
	fi

build: templ ## Build production binary
	@echo "Building $(BINARY_NAME)..."
	CGO_ENABLED=1 go build $(LDFLAGS) -o bin/$(BINARY_NAME) ./cmd/tmanoz

build-static: ## Build static binary (Linux)
	@echo "Building static $(BINARY_NAME)..."
	CGO_ENABLED=1 go build $(LDFLAGS) -a -ldflags '-extldflags "-static"' -o bin/$(BINARY_NAME) ./cmd/tmanoz

run: build ## Build and run the application
	@echo "Starting $(BINARY_NAME)..."
	./bin/$(BINARY_NAME)

dev: ## Run with hot reload (requires air)
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "Air not installed. Install with: go install github.com/cosmtrek/air@latest"; \
		echo "Falling back to regular run..."; \
		go run ./cmd/tmanoz; \
	fi

test: ## Run tests
	@echo "Running tests..."
	go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-race: ## Run tests with race detector
	@echo "Running tests with race detector..."
	go test -race ./...

lint: ## Run linter (requires golangci-lint)
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Install with:"; \
		echo "  curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b \$$(go env GOPATH)/bin"; \
	fi

fmt: ## Format code
	@echo "Formatting code..."
	go fmt ./...
	gofmt -s -w .

vet: ## Run go vet
	@echo "Running go vet..."
	go vet ./...

check: fmt vet test ## Run all checks (fmt, vet, test)

clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	rm -rf data/

# Development helpers
create-data-dir: ## Create data directory
	mkdir -p data

run-local: create-data-dir build ## Build and run locally (foreground)
	TMANOZ_DATA_DIR=./data ./bin/$(BINARY_NAME)

# Background server management
PID_FILE := ./data/tmanoz.pid

start: create-data-dir build ## Start server in background
	@if [ -f $(PID_FILE) ] && kill -0 $$(cat $(PID_FILE)) 2>/dev/null; then \
		echo "Server already running (PID: $$(cat $(PID_FILE)))"; \
	else \
		echo "Starting $(BINARY_NAME) in background..."; \
		TMANOZ_DATA_DIR=./data ./bin/$(BINARY_NAME) & echo $$! > $(PID_FILE); \
		sleep 1; \
		echo "Server started (PID: $$(cat $(PID_FILE)))"; \
		echo "Open http://localhost:8080 in your browser"; \
	fi

stop: ## Stop background server
	@if [ -f $(PID_FILE) ]; then \
		PID=$$(cat $(PID_FILE)); \
		if kill -0 $$PID 2>/dev/null; then \
			echo "Stopping $(BINARY_NAME) (PID: $$PID)..."; \
			kill $$PID; \
			rm -f $(PID_FILE); \
			echo "Server stopped"; \
		else \
			echo "Server not running (stale PID file)"; \
			rm -f $(PID_FILE); \
		fi \
	else \
		echo "No PID file found. Server may not be running."; \
		pkill -f "bin/$(BINARY_NAME)" 2>/dev/null || true; \
	fi

restart: stop start ## Restart background server

status: ## Show server status
	@if [ -f $(PID_FILE) ] && kill -0 $$(cat $(PID_FILE)) 2>/dev/null; then \
		echo "Server is running (PID: $$(cat $(PID_FILE)))"; \
		echo "URL: http://localhost:8080"; \
	else \
		echo "Server is not running"; \
	fi

logs: ## Show server logs (if running in foreground with tee)
	@echo "Note: For logs, run 'make run-local' or check terminal where server started"

# Docker targets (optional)
docker-build: ## Build Docker image
	./scripts/build.sh

docker-push: ## Build and push Docker image
	./scripts/build.sh --push

# Version info
version: ## Show version info
	@echo "Version: $(VERSION)"
	@echo "Commit: $(COMMIT)"
	@echo "Date: $(DATE)"
