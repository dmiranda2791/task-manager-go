# Multi-stage production Docker build
# Optimized for security, performance, and minimal image size

# Build stage
FROM golang:1.24.5-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy dependency files first for better Docker layer caching
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build static binary with optimizations
# CGO_ENABLED=0: Static binary, no libc dependencies
# -ldflags: Strip debug info and reduce binary size
# -a: Force rebuild of all packages
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -a -installsuffix cgo \
    -ldflags='-w -s -extldflags "-static"' \
    -o /app/bin/task-manager-api \
    ./main.go

# Production stage
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata

# Create non-root user for security
RUN adduser -D -s /bin/sh -u 1001 appuser

# Set working directory
WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/bin/task-manager-api ./task-manager-api

# Copy any additional files if needed (e.g., config templates)
# COPY --from=builder /app/config ./config

# Change ownership to non-root user
RUN chown -R appuser:appuser /app

# Switch to non-root user
USER appuser

# Expose port (configurable via PORT env var, defaults to 3000)
EXPOSE 3000

# Health check for container orchestration
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:${PORT:-3000}/health || exit 1

# Environment variables with defaults
ENV PORT=3000

# Add labels for better container management
LABEL maintainer="Task Manager API Team"
LABEL version="1.0.0"
LABEL description="High-performance task management API built with Go and Echo"

# Run the application
CMD ["./task-manager-api"]