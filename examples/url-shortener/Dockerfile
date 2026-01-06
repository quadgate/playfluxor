FROM golang:1.24 AS builder

WORKDIR /src

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the URL shortener service
RUN CGO_ENABLED=1 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/url-shortener ./cmd/url-shortener

FROM gcr.io/distroless/base:nonroot

# OCI labels for GitHub Container Registry
# Update org.opencontainers.image.source with your actual repository URL
LABEL org.opencontainers.image.source="https://github.com/fluxorio/fluxor-homework"
LABEL org.opencontainers.image.description="High-performance URL shortener service with analytics, built with Go and Fluxor framework"
LABEL org.opencontainers.image.licenses="Proprietary"

# Copy the binary (SQLite requires CGO, so we need base image with libc)
COPY --from=builder /out/url-shortener /app/url-shortener

# Set working directory
WORKDIR /app

USER nonroot:nonroot

# Expose port
EXPOSE 8080

# Run the application
ENTRYPOINT ["/app/url-shortener"]

