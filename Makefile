.PHONY: all build build-linux-amd64 build-linux-arm64 build-darwin-amd64 build-darwin-arm64 build-windows-amd64 build-windows-arm64 build-all test test-coverage test-quick run run-only run-direct run-port clean docker-build docker-run help deps fmt lint dev bench vuln-check

# Go parameters
GO = go
APP_NAME = image-compressor

# Build parameters - Default to host OS/ARCH, allow overrides
HOST_GOOS := $(shell $(GO) env GOOS)
HOST_GOARCH := $(shell $(GO) env GOARCH)
GOOS ?= $(HOST_GOOS)
ARCH ?= $(HOST_GOARCH)

# Determine binary suffix for Windows
ifeq ($(GOOS), windows)
    BINARY_SUFFIX = .exe
else
    BINARY_SUFFIX =
endif

# Target directories
BUILD_DIR = bin
BINARY_NAME = $(APP_NAME)-$(GOOS)-$(ARCH)$(BINARY_SUFFIX)
OUTPUT_PATH = $(BUILD_DIR)/$(BINARY_NAME)

# Cross-compilation flag
# Note: For image-compressor, we need CGO for libvips, so we always enable it
# but warn when cross-compiling as libvips must be available for target platform
CGO_FLAG = CGO_ENABLED=1
ifneq ($(GOOS)-$(ARCH), $(HOST_GOOS)-$(HOST_GOARCH))
    $(warning Cross-compiling to $(GOOS)-$(ARCH). Ensure libvips is available for the target platform.)
endif

# Other variables
DOCKER_IMAGE = $(APP_NAME):latest
PORT = 8080

# Default target
all: test build

# Build the application for the specified GOOS/ARCH
build:
	@echo "Building for GOOS=$(GOOS) GOARCH=$(ARCH)..."
	@echo "Host platform: $(HOST_GOOS)/$(HOST_GOARCH)"
	@mkdir -p $(BUILD_DIR)
	$(CGO_FLAG) GOOS=$(GOOS) GOARCH=$(ARCH) $(GO) build -o $(OUTPUT_PATH) .
	@echo "Build complete: $(OUTPUT_PATH)"

# Specific platform build targets
build-linux-amd64:
	$(MAKE) build GOOS=linux ARCH=amd64

build-linux-arm64:
	$(MAKE) build GOOS=linux ARCH=arm64

build-darwin-amd64:
	$(MAKE) build GOOS=darwin ARCH=amd64

build-darwin-arm64:
	$(MAKE) build GOOS=darwin ARCH=arm64

build-windows-amd64:
	$(MAKE) build GOOS=windows ARCH=amd64

build-windows-arm64:
	$(MAKE) build GOOS=windows ARCH=arm64

# Build for all common platforms
build-all: build-linux-amd64 build-linux-arm64 build-darwin-amd64 build-darwin-arm64 build-windows-amd64 build-windows-arm64
	@echo "All platform builds complete!"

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
	$(OUTPUT_PATH)

# Run without building (assumes binary exists)
run-only:
	@echo "Starting $(BINARY_NAME) on port $(PORT)..."
	$(OUTPUT_PATH)

# Run the application directly using go run (no build required)
run-direct:
	@echo "Running the application using go run (PORT env var can be used)..."
	$(GO) run .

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
run-port: build
	@echo "Starting $(BINARY_NAME) on port $(PORT)..."
	PORT=$(PORT) $(OUTPUT_PATH)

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
	rm -rf $(BUILD_DIR)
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
	@echo "Image Compressor Makefile"
	@echo ""
	@echo "Host Platform: $(HOST_GOOS)/$(HOST_GOARCH)"
	@echo "Target Platform: $(GOOS)/$(ARCH)"
	@echo ""
	@echo "Available targets:"
	@echo "  all                  - Run tests and build (default)"
	@echo "  build                - Build the application binary for target platform"
	@echo "  build-linux-amd64    - Build for Linux AMD64"
	@echo "  build-linux-arm64    - Build for Linux ARM64"
	@echo "  build-darwin-amd64   - Build for macOS Intel"
	@echo "  build-darwin-arm64   - Build for macOS Apple Silicon"
	@echo "  build-windows-amd64  - Build for Windows AMD64"
	@echo "  build-windows-arm64  - Build for Windows ARM64"
	@echo "  build-all            - Build for all platforms"
	@echo "  test                 - Run all tests"
	@echo "  test-coverage        - Run tests with coverage report"
	@echo "  run                  - Build and run the application"
	@echo "  run-only             - Run existing binary without building"
	@echo "  run-direct           - Run using 'go run' (no build)"
	@echo "  run-port             - Build and run with custom port (use PORT=XXXX)"
	@echo "  deps                 - Install/update dependencies"
	@echo "  fmt                  - Format Go code"
	@echo "  lint                 - Run linter (requires golangci-lint)"
	@echo "  docker-build         - Build Docker image"
	@echo "  docker-run           - Run Docker container"
	@echo "  clean                - Remove build artifacts"
	@echo "  dev                  - Run in development mode with auto-reload (requires air)"
	@echo "  test-quick           - Run a single quick test"
	@echo "  bench                - Run benchmark tests"
	@echo "  vuln-check           - Check for security vulnerabilities"
	@echo "  help                 - Show this help message"
	@echo ""
	@echo "Build Variables:"
	@echo "  GOOS=<os>            - Target operating system (linux, darwin, windows)"
	@echo "  ARCH=<arch>          - Target architecture (amd64, arm64)"
	@echo "  PORT=<port>          - Server port (default: 8080)"
	@echo ""
	@echo "Examples:"
	@echo "  make build                          # Build for current platform"
	@echo "  make build GOOS=linux ARCH=amd64    # Build for Linux AMD64"
	@echo "  make build-darwin-arm64             # Build for macOS Apple Silicon"
	@echo "  make build-all                      # Build for all platforms"
	@echo "  make test                           # Run tests"
	@echo "  make run                            # Build and run"
	@echo "  make PORT=9090 run-port             # Run on custom port"
	@echo "  make docker-build                   # Build Docker image"
