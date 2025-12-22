# Multi-platform Dockerfile for Image Compressor HTTP Service
# Supports linux/amd64 and linux/arm64

# Build arguments for cross-platform support
ARG TARGETOS=linux
ARG TARGETARCH=amd64

# Build stage
FROM --platform=$TARGETOS/$TARGETARCH golang:1.22.2-bullseye as build

# Set the working directory
WORKDIR /app

# Install libvips development libraries
RUN apt-get update && apt-get install -y --no-install-recommends \
    libvips-dev \
    && rm -rf /var/lib/apt/lists/*

# Copy dependency files
COPY go.mod ./
RUN go mod download

# Copy source code
COPY main.go ./

# Build the Go binary with CGO enabled for libvips
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=1 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -o main .

# Runtime stage
FROM --platform=$TARGETOS/$TARGETARCH debian:bullseye-slim

# Install libvips runtime libraries and curl for healthcheck
RUN apt-get update && apt-get install -y --no-install-recommends \
    libvips42 \
    ca-certificates \
    curl \
    && rm -rf /var/lib/apt/lists/*

# Create non-root user
RUN useradd -m -u 1000 appuser

# Set working directory
WORKDIR /app

# Copy the binary from build stage
COPY --from=build /app/main .

# Change ownership to non-root user
RUN chown -R appuser:appuser /app

# Switch to non-root user
USER appuser

# Expose port 8080
EXPOSE 8080

# Set environment variable for port
ENV PORT=8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

# Run the application
CMD ["./main"]