.PHONY: all build test run clean docker-build docker-run help

# Variables
BINARY_NAME=image-compressor
DOCKER_IMAGE=image-compressor:latest
PORT=8080

# Default target
all: test build

# Build the application
build:
	@echo "Building $(BINARY_NAME)..."
	go build -o $(BINARY_NAME) .
	@echo "Build complete: $(BINARY_NAME)"

# Run tests
test:
	@echo "Running tests..."
	go test -v -cover ./...

# Run tests with coverage report
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run the application
run: build
	@echo "Starting $(BINARY_NAME) on port $(PORT)..."
	./$(BINARY_NAME)

# Run without building (assumes binary exists)
run-only:
	@echo "Starting $(BINARY_NAME) on port $(PORT)..."
	./$(BINARY_NAME)

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run linter
lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

# Run the application with custom port
run-port:
	@echo "Starting $(BINARY_NAME) on port $(PORT)..."
	PORT=$(PORT) ./$(BINARY_NAME)

# Build Docker image
docker-build:
	@echo "Building Docker image $(DOCKER_IMAGE)..."
	docker build --platform linux/amd64 -t $(DOCKER_IMAGE) .
	@echo "Docker image built: $(DOCKER_IMAGE)"

# Run Docker container
docker-run:
	@echo "Running Docker container on port $(PORT)..."
	docker run -p $(PORT):8080 $(DOCKER_IMAGE)

# Clean build artifacts
clean:
	@echo "Cleaning up..."
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html
	rm -f image-compressor.zip
	@echo "Clean complete"

# Development mode with auto-reload (requires air)
dev:
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "air not installed. Install with: go install github.com/cosmtrek/air@latest"; \
		echo "Falling back to regular run..."; \
		$(MAKE) run; \
	fi

# Quick test - run a single test
test-quick:
	@echo "Running quick test..."
	go test -v -run TestHealthHandler

# Benchmark tests
bench:
	@echo "Running benchmarks..."
	go test -bench=. -benchmem ./...

# Check for security vulnerabilities
vuln-check:
	@echo "Checking for vulnerabilities..."
	@if command -v govulncheck >/dev/null 2>&1; then \
		govulncheck ./...; \
	else \
		echo "govulncheck not installed. Install with: go install golang.org/x/vuln/cmd/govulncheck@latest"; \
	fi

# Help target
help:
	@echo "Available targets:"
	@echo "  all            - Run tests and build (default)"
	@echo "  build          - Build the application binary"
	@echo "  test           - Run all tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  run            - Build and run the application"
	@echo "  run-only       - Run existing binary without building"
	@echo "  run-port       - Run with custom port (use PORT=XXXX)"
	@echo "  deps           - Install/update dependencies"
	@echo "  fmt            - Format Go code"
	@echo "  lint           - Run linter (requires golangci-lint)"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run Docker container"
	@echo "  clean          - Remove build artifacts"
	@echo "  dev            - Run in development mode with auto-reload (requires air)"
	@echo "  test-quick     - Run a single quick test"
	@echo "  bench          - Run benchmark tests"
	@echo "  vuln-check     - Check for security vulnerabilities"
	@echo "  help           - Show this help message"
	@echo ""
	@echo "Examples:"
	@echo "  make build"
	@echo "  make test"
	@echo "  make run"
	@echo "  make PORT=9090 run-port"
	@echo "  make docker-build"
