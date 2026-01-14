# Flox Service

A new service in the fluxor-project that demonstrates how to create and develop a service using Fluxor.

## Structure

- `main.go` - Entry point using MainVerticle pattern
- `verticles/flox.go` - FloxVerticle implementation with HTTP server and EventBus consumer
- `config.json` - Configuration for NATS and HTTP server

## Features

- HTTP server on port 8082 (configurable via `flox_http_addr`)
- EventBus consumer on `flox.process` address
- Health check endpoint at `/health`
- Flox endpoint at `/flox`

## Development

### Prerequisites

1. NATS server running:
```bash
nats-server -js -p 4222
```

### Run the service

```bash
cd examples/fluxor-project/flox-service
go mod tidy
go run .
```

### Test HTTP endpoint

```bash
curl http://127.0.0.1:8082/health
curl http://127.0.0.1:8082/flox
```

### Test EventBus

Send a request via EventBus (from another service or test client):

```go
reply, err := eventBus.Request("flox.process", contracts.FloxProcessRequest{
    RequestID: "req_123",
    Data: map[string]interface{}{"action": "process"},
}, 5*time.Second)
```

## Integration

The Flox service is integrated into `all-in-one` example. To run all services together:

```bash
cd examples/fluxor-project/all-in-one
go run .
```

This will deploy API Gateway, Payment Service, and Flox Service in a single process.

