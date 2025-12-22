.PHONY: all build build-linux-amd64 build-linux-arm64 build-darwin-amd64 build-darwin-arm64 build-windows-amd64 build-windows-arm64 docker-build-linux-amd64 docker-build-linux-arm64 docker-build-all-platforms test test-coverage test-quick run run-only run-direct run-port clean docker-build docker-run help deps fmt lint dev bench vuln-check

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
# Note: For image-compressor, we need CGO for libvips
# Cross-compiling with CGO requires proper cross-compilation toolchain setup
# Set FORCE_CROSS=1 to attempt cross-compilation anyway
ifeq ($(GOOS)-$(ARCH), $(HOST_GOOS)-$(HOST_GOARCH))
    # Native build - enable CGO
    CGO_FLAG = CGO_ENABLED=1
else
    # Cross-compilation detected
    ifndef FORCE_CROSS
        $(warning )
        $(warning ========================================================================)
        $(warning WARNING: Cross-compiling from $(HOST_GOOS)/$(HOST_GOARCH) to $(GOOS)/$(ARCH))
        $(warning )
        $(warning This requires libvips development libraries for the target platform.)
        $(warning Cross-compiling with CGO is complex and usually fails.)
        $(warning )
        $(warning Recommended alternatives:)
        $(warning   1. Build on the target platform directly)
        $(warning   2. Use Docker: make docker-build-<platform>)
        $(warning   3. Set FORCE_CROSS=1 to attempt anyway (advanced users))
        $(warning ========================================================================)
        $(warning )
        $(error Stopping build. See warning above for alternatives.)
    else
        CGO_FLAG = CGO_ENABLED=1
        $(warning Attempting cross-compilation with FORCE_CROSS=1)
    endif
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

# Native build targets (will fail if cross-compiling without proper toolchain)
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

# Docker-based cross-platform builds (recommended for cross-compilation)
docker-build-linux-amd64:
	@echo "Building for Linux AMD64 using Docker..."
	docker buildx build --platform linux/amd64 --build-arg TARGETOS=linux --build-arg TARGETARCH=amd64 -t $(APP_NAME):linux-amd64 --load .
	@echo "Extracting binary..."
	@mkdir -p $(BUILD_DIR)
	docker create --name temp-container $(APP_NAME):linux-amd64
	docker cp temp-container:/app/main $(BUILD_DIR)/$(APP_NAME)-linux-amd64
	docker rm temp-container
	@echo "Build complete: $(BUILD_DIR)/$(APP_NAME)-linux-amd64"

docker-build-linux-arm64:
	@echo "Building for Linux ARM64 using Docker..."
	docker buildx build --platform linux/arm64 --build-arg TARGETOS=linux --build-arg TARGETARCH=arm64 -t $(APP_NAME):linux-arm64 --load .
	@echo "Build complete (image only, cannot extract ARM64 binary on AMD64 host)"
	@echo "To use: docker run -p 8080:8080 $(APP_NAME):linux-arm64"

# Build for all common platforms using Docker
docker-build-all-platforms:
	@echo "Building for all platforms using Docker..."
	docker buildx build --platform linux/amd64,linux/arm64 -t $(APP_NAME):multiplatform .
	@echo "Multi-platform build complete!"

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
	@echo "=========================================="
	@echo "Image Compressor Makefile"
	@echo "=========================================="
	@echo ""
	@echo "Host Platform: $(HOST_GOOS)/$(HOST_GOARCH)"
	@echo "Target Platform: $(GOOS)/$(ARCH)"
	@echo ""
	@echo "NATIVE BUILD TARGETS (current platform only):"
	@echo "  all                         - Run tests and build (default)"
	@echo "  build                       - Build for current/target platform"
	@echo "  test                        - Run all tests"
	@echo "  test-coverage               - Run tests with coverage report"
	@echo "  run                         - Build and run the application"
	@echo "  run-direct                  - Run using 'go run' (no build)"
	@echo ""
	@echo "CROSS-PLATFORM BUILD TARGETS (using Docker - recommended):"
	@echo "  docker-build                - Build Docker image for current platform"
	@echo "  docker-build-linux-amd64    - Build for Linux AMD64 (extracts binary)"
	@echo "  docker-build-linux-arm64    - Build for Linux ARM64 (image only)"
	@echo "  docker-build-all-platforms  - Build multi-platform Docker image"
	@echo "  docker-run                  - Run Docker container"
	@echo ""
	@echo "NATIVE CROSS-COMPILE ATTEMPTS (requires toolchain setup):"
	@echo "  build-linux-amd64           - Attempt native cross-compile to Linux AMD64"
	@echo "  build-linux-arm64           - Attempt native cross-compile to Linux ARM64"
	@echo "  build-darwin-amd64          - Attempt native cross-compile to macOS Intel"
	@echo "  build-darwin-arm64          - Attempt native cross-compile to macOS Apple Silicon"
	@echo "  build-windows-amd64         - Attempt native cross-compile to Windows AMD64"
	@echo "  build-windows-arm64         - Attempt native cross-compile to Windows ARM64"
	@echo ""
	@echo "  Note: Native cross-compilation requires FORCE_CROSS=1 and proper CGO setup"
	@echo "        For cross-platform builds, use docker-build-* targets instead"
	@echo ""
	@echo "OTHER TARGETS:"
	@echo "  deps                        - Install/update dependencies"
	@echo "  fmt                         - Format Go code"
	@echo "  lint                        - Run linter (requires golangci-lint)"
	@echo "  clean                       - Remove build artifacts"
	@echo "  dev                         - Run with auto-reload (requires air)"
	@echo "  test-quick                  - Run a single quick test"
	@echo "  bench                       - Run benchmark tests"
	@echo "  vuln-check                  - Check for vulnerabilities"
	@echo "  help                        - Show this help message"
	@echo ""
	@echo "BUILD VARIABLES:"
	@echo "  GOOS=<os>                   - Target OS (linux, darwin, windows)"
	@echo "  ARCH=<arch>                 - Target arch (amd64, arm64)"
	@echo "  PORT=<port>                 - Server port (default: 8080)"
	@echo "  FORCE_CROSS=1               - Force cross-compilation (advanced)"
	@echo ""
	@echo "EXAMPLES:"
	@echo "  make build                           # Build for current platform"
	@echo "  make test                            # Run tests"
	@echo "  make run                             # Build and run"
	@echo "  make docker-build-linux-amd64        # Cross-compile using Docker"
	@echo "  make docker-build-all-platforms      # Build for multiple platforms"
	@echo "  make build GOOS=linux ARCH=amd64 FORCE_CROSS=1  # Force cross-compile"
	@echo "  make PORT=9090 run-port              # Run on custom port"
	@echo "=========================================="
