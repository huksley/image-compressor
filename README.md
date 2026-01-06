# Golang Image Compression HTTP Service

## Overview

> This project is an HTTP service for compressing images with [bimg](https://github.com/h2non/bimg) (libvips wrapper)

The service listens on port 8080 (configurable via `PORT` environment variable) and provides endpoints for image compression and health checks.

## Features

- Fast image compression using libvips
- Support for PNG and JPEG formats
- Metadata stripping for reduced file size
- RESTful API with JSON responses
- Health check endpoint
- Comprehensive test coverage

## Prerequisites

- Go 1.21 or higher
- libvips development library

### Installing libvips

**macOS:**
```bash
brew install vips
```

**Ubuntu/Debian:**
```bash
apt-get install libvips-dev
```

**Fedora/RHEL:**
```bash
dnf install vips-devel
```

## Quick Start

### Using Make (Recommended)

```bash
# Install dependencies
make deps

# Run tests
make test

# Build and run (for your current platform)
make run

# Or build separately
make build
./bin/image-compressor-<os>-<arch>
```

### Cross-Platform Builds

The Makefile automatically detects your OS and architecture and builds accordingly. You can also build for specific platforms:

```bash
# Build for specific platform
make build GOOS=linux ARCH=amd64

# Or use convenient shortcuts
make build-linux-amd64      # Linux AMD64
make build-linux-arm64      # Linux ARM64
make build-darwin-amd64     # macOS Intel
make build-darwin-arm64     # macOS Apple Silicon
make build-windows-amd64    # Windows AMD64
make build-windows-arm64    # Windows ARM64

# Build for all platforms at once
make build-all
```

All binaries are placed in the `bin/` directory with the naming pattern: `image-compressor-<os>-<arch>`

### Manual Build

```bash
# Install dependencies
go mod download

# Run tests
go test -v ./...

# Build
go build -o image-compressor .

# Run
./image-compressor
```

## Usage

### Web Interface

The easiest way to use the service is through the built-in web interface:

1. Start the service: `make run` or `./image-compressor`
2. Open your browser to `http://localhost:8080`
3. Upload an image using the web form or drag and drop
4. View the compression results and download the compressed image

The web interface has zero external dependencies - all HTML, CSS, and JavaScript are embedded in the binary.

**Features:**
- Drag and drop support
- Side-by-side comparison of original and compressed images
- Real-time compression statistics
- Download compressed images
- Mobile responsive design

### API Endpoints

#### GET /

Serves the web interface for image compression.

### POST /compress

Compress an image file.

**Request:**
- Method: `POST`
- Content-Type: `multipart/form-data`
- Body: Form field named `upload` with image file

**Response:**
```json
{
  "image": "<base64-encoded-compressed-image>",
  "content_type": "image/png",
  "size": 12345
}
```

**Error Response:**
```json
{
  "error": "error message"
}
```

**Example using curl:**
```bash
curl -X POST http://localhost:8080/compress \
  -F "upload=@/path/to/image.png"
```

**Example using curl to save compressed image:**
```bash
curl -X POST http://localhost:8080/compress \
  -F "upload=@/path/to/image.png" | \
  jq -r '.image' | base64 -d > compressed.png
```

### GET /health

Health check endpoint.

**Response:**
```json
{
  "status": "healthy"
}
```

## Configuration

The service can be configured using environment variables:

- `PORT` - HTTP port to listen on (default: 8080)
- `LD_LIBRARY_PATH` - Path to shared libraries (automatically set for libvips)

**Example:**
```bash
PORT=9090 ./image-compressor
```

## Docker Support

### Build Docker Image

```bash
make docker-build
```

Or manually:
```bash
docker build --platform linux/amd64 -t image-compressor:latest .
```

### Run Docker Container

```bash
make docker-run
```

Or manually:
```bash
docker run -p 8080:8080 image-compressor:latest
```

## Testing

### Run all tests
```bash
make test
```

### Run tests with coverage
```bash
make test-coverage
```

### Run quick test
```bash
make test-quick
```

## Development

### Available Make targets

Run `make help` to see all available targets:

```
make all            # Run tests and build (default)
make build          # Build the application binary
make test           # Run all tests
make test-coverage  # Run tests with coverage report
make run            # Build and run the application
make clean          # Remove build artifacts
make fmt            # Format Go code
make lint           # Run linter
make docker-build   # Build Docker image
make docker-run     # Run Docker container
```

## Limitations

- Maximum upload size: 10MB
- Maximum compressed image size: 6MB
- Supported formats: PNG, JPEG

## License

MIT
