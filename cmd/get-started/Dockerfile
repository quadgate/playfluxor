# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /src

# Copy entire project (hellowork uses local fluxor packages)
COPY . .

# Build from cmd/hellowork directory
WORKDIR /src/cmd/get-started
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /get-started \
    .

# Runtime stage - minimal image
FROM gcr.io/distroless/static:nonroot

# Copy binary
COPY --from=builder /get-started /app/get-started

# Copy config (use docker config - TLS disabled)
COPY cmd/get-started/config.docker.json /app/config.json
COPY cmd/get-started/hello.html /app/

WORKDIR /app

# Non-root user for security
USER nonroot:nonroot

# Expose port (HTTP)
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s \
    CMD wget -q -O /dev/null http://localhost:8080/health || exit 1

ENTRYPOINT ["/app/get-started"]
