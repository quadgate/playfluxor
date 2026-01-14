# Multi-stage build for SSR App
# Note: This Dockerfile should be run from the project root, not from cmd/ssr-example
# Usage: docker build -f cmd/ssr-example/Dockerfile -t fluxor-ssr:latest .

# Stage 1: Build
FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files (from project root)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY pkg/ ./pkg/
COPY cmd/ssr-example/ ./cmd/ssr-example/

# Build binary with copyright protection
WORKDIR /app/cmd/ssr-example
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w -X 'main.buildCopyright=Copyright (c) 2024 Fluxor Framework. All Rights Reserved.' -X 'main.buildLicense=Proprietary - Unauthorized copying, modification, or distribution is prohibited.'" \
    -o /ssr-app main.go

# Stage 2: Runtime (ultra-lightweight)
FROM alpine:latest

# Add license label
LABEL org.opencontainers.image.licenses="Proprietary"

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata && \
    update-ca-certificates

# Create non-root user for security
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

WORKDIR /home/appuser

# Copy binary from builder
COPY --from=builder /ssr-app .

# Change ownership
RUN chown -R appuser:appuser /home/appuser

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/health || exit 1

# Run the application
CMD ["./ssr-app"]
