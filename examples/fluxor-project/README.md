# examples/fluxor-project (Multi-Module Microservices Example)

This folder demonstrates a complete microservices architecture using Fluxor, showing how to build multiple services that communicate via a **cluster EventBus** backed by **NATS**, while using Fluxor's "main-like" bootstrap API.

## Architecture Overview

```
┌─────────────┐      ┌──────────────┐      ┌─────────────┐
│ API Gateway │─────▶│  EventBus    │◀─────│  Payment    │
│  (HTTP)     │      │  (NATS)      │      │  Service    │
└─────────────┘      └──────────────┘      └─────────────┘
                            │
                            ▼
                     ┌─────────────┐
                     │  Flox       │
                     │  Service    │
                     └─────────────┘
```

## Services

### 1. **api-gateway/** - API Gateway Service
- **Purpose**: HTTP entry point that routes requests to backend services
- **Pattern**: HTTP server with EventBus request-reply
- **Port**: `:8080`
- **Features**:
  - HTTP endpoints (`/health`, `/payments/authorize`)
  - Request-reply messaging via EventBus
  - Error handling and status codes

### 2. **payment-service/** - Payment Processing Service
- **Purpose**: Handles payment authorization requests
- **Pattern**: Hybrid service (HTTP + EventBus consumer)
- **Port**: `:8081`
- **Features**:
  - HTTP health endpoint
  - EventBus consumer on `payments.authorize`
  - Publishes log events

### 3. **flox-service/** - Flow Processing Service
- **Purpose**: Processes flow/workflow requests
- **Pattern**: Hybrid service (HTTP + EventBus consumer)
- **Port**: `:8082`
- **Features**:
  - HTTP endpoints (`/health`, `/flox`)
  - EventBus consumer on `flox.process`
  - Request-reply handling

### 4. **hellowork1/** - Full-Featured Service
- **Purpose**: Demonstrates advanced features
- **Pattern**: File-based routing + templates + workflows
- **Port**: `:8083`
- **Features**:
  - File-based routing (auto-routing from `html/` folder)
  - Go template engine with properties injection
  - Structured configuration (`application.properties`)
  - Workflow engine integration
  - AI chat functionality
  - Rate limiting per IP
  - Performance optimizations (ETag, gzip, caching)

### 5. **hellowork/** - Event Listener Service
- **Purpose**: Listens to events from other services
- **Pattern**: EventBus consumer only
- **Features**:
  - Consumes `flox.process` events
  - Consumes `logs` events
  - Demonstrates event-driven patterns

### 6. **all-in-one/** - Single Process Deployment
- **Purpose**: All services in one process
- **Pattern**: Multiple verticles in single runtime
- **Use Case**: Development, testing, or small deployments

## Patterns Demonstrated

### 1. MainVerticle Pattern with Cluster EventBus

```go
app, err := entrypoint.NewMainVerticleWithOptions("config.json", entrypoint.MainVerticleOptions{
    EventBusFactory: func(ctx context.Context, gocmd core.GoCMD, cfg map[string]any) (core.EventBus, error) {
        natsCfg, _ := cfg["nats"].(map[string]any)
        return core.NewClusterEventBusJetStream(ctx, gocmd, core.ClusterJetStreamConfig{
            URL:     natsCfg["url"].(string),
            Prefix:  natsCfg["prefix"].(string),
            Service: "api-gateway",
        })
    },
})
```

### 2. BaseVerticle Premium Pattern

```go
type ApiGatewayVerticle struct {
    *core.BaseVerticle // Embed for lifecycle management
    server *web.FastHTTPServer
}

func (v *ApiGatewayVerticle) Start(ctx core.FluxorContext) error {
    // Call base Start first
    if err := v.BaseVerticle.Start(ctx); err != nil {
        return err
    }
    // Setup logic...
    return nil
}
```

### 3. Hybrid Service Pattern (HTTP + EventBus)

```go
// HTTP server for external API
v.server = web.NewFastHTTPServer(gocmd, config)
router := v.server.FastRouter()
router.GETFast("/health", healthHandler)

// EventBus consumer for internal communication
consumer := ctx.EventBus().Consumer("payments.authorize")
consumer.Handler(paymentHandler)
```

### 4. Contract-Based Communication

Shared contracts in `common/contracts/events.go`:
- `PaymentAuthorizeRequest` / `PaymentAuthorizeReply`
- `FloxProcessRequest` / `FloxProcessReply`
- `LogEvent`
- EventBus addresses as constants

### 5. Configuration Management

**Runtime Config** (`config.json`):
```json
{
  "nats": {
    "url": "nats://127.0.0.1:4222",
    "prefix": "fluxor.demo"
  },
  "http_addr": ":8080"
}
```

**Application Config** (`application.properties` - hellowork1):
```properties
service.name=hellowork1
service.port=8083
workflow.enabled=true
ai.provider=gemini
```

## Prerequisites

1. **NATS Server** (required for cluster EventBus):
```bash
nats-server -js -p 4222
```

2. **Go Workspace** (optional, for multi-module development):
```bash
cd examples/fluxor-project
go work init
go work use api-gateway payment-service flox-service all-in-one hellowork1 hellowork
```

## Running Services

### Option 1: Separate Processes (Distributed)

**Terminal 1 - Payment Service:**
```bash
cd examples/fluxor-project/payment-service
go run .
```

**Terminal 2 - API Gateway:**
```bash
cd examples/fluxor-project/api-gateway
go run .
```

**Terminal 3 - Flox Service (optional):**
```bash
cd examples/fluxor-project/flox-service
go run .
```

### Option 2: All-in-One (Single Process)

```bash
cd examples/fluxor-project/all-in-one
go run .
```

This deploys all services (API Gateway, Payment Service, Flox Service) in a single process.

## Testing

### Test Payment Authorization

```bash
curl -X POST http://127.0.0.1:8080/payments/authorize \
  -H 'content-type: application/json' \
  -d '{"paymentId":"p_123","userId":"u_1","amount":1200,"currency":"VND"}'
```

**Expected Response:**
```json
{
  "ok": true,
  "authId": "auth_p_123"
}
```

### Test Health Endpoints

```bash
# API Gateway
curl http://127.0.0.1:8080/health

# Payment Service
curl http://127.0.0.1:8081/health

# Flox Service
curl http://127.0.0.1:8082/health
```

### Test Hellowork1 Service

```bash
cd examples/fluxor-project/hellowork1
go run .

# Access templates
curl http://localhost:8083/index
curl http://localhost:8083/about/team
```

## Common Directory

The `common/` directory contains shared code:

- **`contracts/events.go`** - Shared message types and EventBus addresses
- **`models/models.go`** - Shared data models
- **`utils/utils.go`** - Shared utility functions

**Best Practice**: Keep contracts stable to avoid tight coupling between services.

## Configuration Files

Each service has its own `config.json`:
- **`api-gateway/config.json`** - API Gateway config
- **`payment-service/config.json`** - Payment service config
- **`all-in-one/config.json`** - Combined config for all services

**hellowork1** also uses `application.properties` for application-specific configuration.

## Key Learnings

1. **Service Isolation**: Each service is independent and can be deployed separately
2. **EventBus Communication**: Services communicate via EventBus, not direct calls
3. **Contract Stability**: Shared contracts enable loose coupling
4. **Configuration**: Runtime config (JSON) vs application config (properties)
5. **Deployment Flexibility**: Run separately or all-in-one based on needs
6. **Lifecycle Management**: BaseVerticle pattern provides consistent lifecycle hooks

