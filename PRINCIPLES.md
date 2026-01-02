# Fluxor Principles

This document defines the core principles, design philosophy, and guidelines that guide the development and use of Fluxor.

**Last Updated**: 2025-01-01

---

## Table of Contents

1. [Core Principles](#core-principles)
2. [Design Philosophy](#design-philosophy)
3. [Architectural Principles](#architectural-principles)
4. [Development Principles](#development-principles)
5. [Operational Principles](#operational-principles)
6. [Code Quality Principles](#code-quality-principles)
7. [Decision-Making Framework](#decision-making-framework)

---

## Core Principles

### 1. Framework for Building

> **Fluxor is a framework that helps you build applications, not a runtime you deploy into.**

**What it means:**
- Provides **building blocks** (Verticles, EventBus, Executors, Mailboxes)
- Offers **abstractions** that hide complexity (goroutines, channels, select statements)
- Supplies **patterns** (event-driven, reactive, fail-fast)
- Delivers **tools** (HTTP server, DI, workflows)

**Why it matters:**
- Applications are **built using** Fluxor components, not deployed into a container
- Developers have full control over application structure
- Framework provides structure and abstractions, you build logic on top

**Example:**
```go
// You build your application using Fluxor's components
app := entrypoint.NewMainVerticle("config.json")
app.DeployVerticle(NewApiVerticle())  // Your component
app.DeployVerticle(NewWorkerVerticle()) // Your component
app.Start() // Your application lifecycle
```

---

### 2. Structural Concurrency

> **Concurrency is designed and enforced, not left to chance.**

**What it means:**
- **Bounded queues** prevent unbounded goroutine growth
- **Worker pools** for blocking operations
- **Reactor-based** request handling
- **Explicit backpressure** mechanisms

**Why it matters:**
- **Predictability** > raw throughput
- Prevents goroutine explosions
- Eliminates lock contention chaos
- Removes hidden latency spikes

**Example:**
```go
// Structural: Bounded queue with explicit backpressure
mailbox := concurrency.NewBoundedMailbox(1000) // Bounded
executor := concurrency.NewExecutor(ctx, config) // Worker pool
// No accidental goroutine creation
```

**Anti-pattern:**
```go
// Accidental: Unbounded goroutine growth
for msg := range messages {
    go process(msg) // ❌ Unbounded, unpredictable
}
```

---

### 3. Fail-Fast

> **Errors are detected and reported immediately, never silently ignored.**

**What it means:**
- **Input validation** happens before processing
- **Errors propagate** immediately
- **Panics are caught** and re-panicked with context
- **Invalid state** causes immediate failure

**Why it matters:**
- Errors are easier to fix when caught early
- Invalid state is dangerous
- Silent failures are worse than explicit failures
- Debugging is easier when errors occur immediately

**Example:**
```go
func (eb *eventBus) Publish(address string, body interface{}) error {
    // Fail-fast: Validate before processing
    if err := ValidateAddress(address); err != nil {
        return err // Return immediately
    }
    // Continue only if valid
    return eb.publish(address, body)
}
```

**See**: [FAIL_FAST_PRINCIPLES.md](FAIL_FAST_PRINCIPLES.md) for detailed guide.

---

### 4. Message-First Design

> **Communication happens through message passing, not shared state.**

**What it means:**
- **Event bus** for pub/sub and point-to-point messaging
- **JSON** as default serialization format
- **Request-reply** patterns for synchronous operations
- **Decoupled components** through messaging
- **Contract-based** communication for type safety

**Why it matters:**
- Components are decoupled
- Easier to scale and test
- Clear communication boundaries
- Enables microservice-style composition inside one process
- Type-safe message contracts prevent errors

**Example:**
```go
// Message-first: Components communicate via EventBus
eventBus.Publish("order.created", order) // Publish
eventBus.Send("processor.queue", data)     // Point-to-point
reply, err := eventBus.Request("service.address", req, timeout) // Request-reply

// Contract-based: Shared message types
type PaymentRequest struct {
    PaymentID string `json:"paymentId"`
    Amount    int64  `json:"amount"`
}
// Services use same contract types for type safety
```

**Anti-pattern:**
```go
// Shared state: Direct access to shared variables
var globalState = make(map[string]interface{}) // ❌ Shared state
globalState["key"] = value // ❌ Race conditions

// Untyped messages: No contracts
eventBus.Publish("address", map[string]interface{}{"key": "value"}) // ❌ No type safety
```

---

### 5. Standalone by Default

> **Services can run without external dependencies at runtime.**

**What it means:**
- No control-plane required
- No service mesh required
- No database dependency at runtime (optional)
- Cloud and platform integrations are optional

**Why it matters:**
- Services start fast
- Independent systems
- Feel closer to Node.js/OTP than traditional Go apps
- Can run anywhere (Docker, Kubernetes, bare metal)

**Example:**
```go
// Standalone: Runs without external dependencies
app := entrypoint.NewMainVerticle("config.json")
app.Start() // No external services needed
```

---

### 6. Runtime Over Framework

> **This is a runtime, not just an HTTP framework or API Gateway.**

**What it means:**
- Not an HTTP framework (though it includes one)
- Not an API Gateway product
- A **runtime** that applications are built on top of

**Why it matters:**
- Provides runtime semantics (event loops, workers, deployment)
- Applications feel like mini platforms
- Enables new backend architectures

---

## Design Philosophy

### Predictability Over Raw Throughput

**Principle**: System behavior should be predictable, even if it means slightly lower peak throughput.

**Rationale**:
- Predictable systems are easier to debug
- Predictable systems are easier to scale
- Predictable systems are easier to operate
- 67% utilization target provides headroom for spikes

**Example**:
```go
// Predictable: 67% utilization with headroom
maxCCU := 5000
utilizationPercent := 67  // Normal: 3,350 CCU, 33% headroom
// vs
utilizationPercent := 95  // Higher throughput, but less predictable
```

---

### Backpressure is a Feature

**Principle**: Rejecting requests when overloaded is better than degrading silently.

**Rationale**:
- Immediate feedback (503) is better than slow responses
- Prevents cascading failures
- Protects system stability
- Clients can retry or back off

**Example**:
```go
// Backpressure: Reject immediately when overloaded
if !backpressure.TryAcquire() {
    return 503 // Fail fast, don't queue
}
```

---

### Abstraction Over Complexity

**Principle**: Hide Go's concurrency primitives behind high-level abstractions.

**Rationale**:
- Easier to understand and maintain
- Easier to test (mock abstractions)
- Easier to swap implementations
- Focus on business logic, not concurrency primitives

**Example**:
```go
// Abstraction: Hide channels and goroutines
mailbox := concurrency.NewBoundedMailbox(100)
executor.Submit(task) // No goroutines visible

// vs Direct: Expose complexity
ch := make(chan Task, 100) // Channels visible
go func() { ... }()         // Goroutines visible
```

---

### JSON-First

**Principle**: JSON is the default serialization format for all messages.

**Rationale**:
- Universal compatibility
- Human-readable
- Easy to debug
- Standard library support
- Swappable behind `core.JSONEncode/JSONDecode`

**Example**:
```go
// JSON-first: All EventBus messages are JSON
eventBus.Publish("address", map[string]interface{}{"key": "value"})
// Automatically encoded to JSON
```

---

## Architectural Principles

### 1. Verticle-Based Deployment

**Principle**: Applications are composed of isolated verticles.

**Rationale**:
- Clear boundaries
- Independent lifecycle
- Easy to test
- Enables dynamic deployment

**Patterns**:
- **Raw Interface**: Implement `Verticle` interface directly
- **Premium Pattern**: Embed `*core.BaseVerticle` for lifecycle hooks

**Example (Premium Pattern)**:
```go
type ApiVerticle struct {
    *core.BaseVerticle // Embed for lifecycle management
    server *web.FastHTTPServer
}

func (v *ApiVerticle) Start(ctx core.FluxorContext) error {
    // Call base Start first
    if err := v.BaseVerticle.Start(ctx); err != nil {
        return err
    }
    // Setup logic
    return nil
}

func (v *ApiVerticle) Stop(ctx core.FluxorContext) error {
    // Cleanup
    return v.BaseVerticle.Stop(ctx)
}
```

---

### 2. Event-Driven Architecture

**Principle**: Components communicate through events, not direct calls.

**Rationale**:
- Loose coupling
- Scalability
- Testability
- Flexibility

**Example**:
```go
// Event-driven: Components don't know about each other
consumer := eventBus.Consumer("orders.created")
consumer.Handler(func(ctx core.FluxorContext, msg core.Message) error {
    // Handle event
    return nil
})
```

---

### 3. Non-Blocking I/O

**Principle**: All I/O operations are non-blocking.

**Rationale**:
- High performance
- Efficient resource usage
- Predictable latency
- Scales to high concurrency

**Example**:
```go
// Non-blocking: Request queuing doesn't block
if err := mailbox.Send(msg); err != nil {
    return err // Queue full, fail fast
}
// Continue immediately
```

---

### 4. Resource Utilization Target

**Principle**: Target 67% resource utilization for stability.

**Rationale**:
- Provides 33% headroom for spikes
- Prevents overload
- Maintains predictable performance
- Enables graceful degradation

**Example**:
```go
// 67% utilization: Normal capacity with headroom
maxCCU := 5000
utilizationPercent := 67
// Normal: 3,350 CCU
// Headroom: 1,650 CCU (33%)
```

---

### 5. Contract-Based Communication

**Principle**: Use shared message contracts for type-safe inter-service communication.

**Rationale**:
- Type safety at compile time
- Clear API boundaries
- Easier refactoring
- Better documentation

**Example**:
```go
// common/contracts/events.go - Shared contracts
package contracts

const AddressPaymentsAuthorize = "payments.authorize"

type PaymentAuthorizeRequest struct {
    PaymentID string `json:"paymentId"`
    Amount    int64  `json:"amount"`
}

type PaymentAuthorizeReply struct {
    OK     bool   `json:"ok"`
    AuthID string `json:"authId,omitempty"`
}

// Services use same contracts
reply, err := eventBus.Request(contracts.AddressPaymentsAuthorize, 
    contracts.PaymentAuthorizeRequest{...}, timeout)
```

---

### 6. Phase-Based Initialization

**Principle**: Initialize components in clear phases with explicit dependencies.

**Rationale**:
- Predictable startup order
- Clear dependency relationships
- Easier debugging
- Fail-fast on missing dependencies

**Example**:
```go
func (v *Verticle) Start(ctx core.FluxorContext) error {
    // Phase 0: Configuration (no dependencies)
    cfg, err := v.loadConfig()
    if err != nil {
        return err // Fail-fast
    }
    
    // Phase 1: Base initialization
    if err := v.BaseVerticle.Start(ctx); err != nil {
        return err
    }
    
    // Phase 2: Dependencies (needs config + base)
    v.bus = ctx.EventBus()
    gocmd := ctx.GoCMD()
    
    // Phase 3: Components (needs dependencies)
    v.server = web.NewFastHTTPServer(gocmd, cfg)
    
    return nil
}
```

---

### 7. Hybrid Service Pattern

**Principle**: Services can combine HTTP server and EventBus consumers.

**Rationale**:
- Single service can handle both HTTP and events
- Flexible service boundaries
- Reduces deployment complexity
- Enables service composition

**Example**:
```go
type PaymentVerticle struct {
    *core.BaseVerticle
    server *web.FastHTTPServer
    bus    core.EventBus
}

func (v *PaymentVerticle) Start(ctx core.FluxorContext) error {
    // HTTP server for external API
    v.server = web.NewFastHTTPServer(ctx.GoCMD(), config)
    router := v.server.FastRouter()
    router.GETFast("/health", healthHandler)
    
    // EventBus consumer for internal communication
    consumer := ctx.EventBus().Consumer("payments.authorize")
    consumer.Handler(paymentHandler)
    
    return v.server.Start()
}
```

---

## Development Principles

### 1. Explicit Over Implicit

**Principle**: Make behavior explicit, not implicit.

**Rationale**:
- Easier to understand
- Easier to debug
- Easier to test
- Reduces surprises

**Example**:
```go
// Explicit: Clear error handling
if err := doSomething(); err != nil {
    return err // Explicit error return
}

// vs Implicit: Hidden behavior
doSomething() // ❌ Error might be ignored
```

---

### 2. Type Safety

**Principle**: Use Go's type system for safety.

**Rationale**:
- Compile-time checks
- Prevents runtime errors
- Better IDE support
- Self-documenting code

**Example**:
```go
// Type-safe: Compiler catches errors
type Config struct {
    Port int `validate:"range:1024-65535"`
}

// vs Unsafe: Runtime errors
port := config["port"].(int) // ❌ Might panic
```

---

### 3. Documentation as Code

**Principle**: Document code alongside implementation.

**Rationale**:
- Stays in sync with code
- Easy to find
- Helps onboarding
- Reduces questions

**Example**:
```go
// Publish sends a message to all consumers subscribed to the address.
// Fail-fast: Validates address before processing.
// Returns error if address is invalid or encoding fails.
func (eb *eventBus) Publish(address string, body interface{}) error {
    // Implementation
}
```

---

### 4. Test-Driven Development

**Principle**: Write tests to verify behavior and prevent regressions.

**Rationale**:
- Confidence in changes
- Prevents regressions
- Documents expected behavior
- Enables refactoring

**Example**:
```go
func TestEventBusPublish(t *testing.T) {
    // Test fail-fast behavior
    err := eventBus.Publish("", nil)
    if err == nil {
        t.Error("expected error for empty address")
    }
}
```

---

## Operational Principles

### 1. Observability First

**Principle**: Build observability into the system from the start.

**Rationale**:
- Essential for production
- Enables debugging
- Supports capacity planning
- Aids incident response

**Components**:
- Request ID tracking
- Structured logging
- Metrics collection
- Distributed tracing

**Example**:
```go
// Observability: Built-in request ID tracking
requestID := ctx.RequestID() // Automatic
logger.Info("Processing request", "request_id", requestID)
```

---

### 2. Graceful Degradation

**Principle**: System should degrade gracefully under load.

**Rationale**:
- Maintains stability
- Provides feedback
- Prevents cascading failures
- Enables recovery

**Example**:
```go
// Graceful degradation: Reject overload, continue serving accepted requests
if !backpressure.TryAcquire() {
    return 503 // Reject new requests
}
// Continue processing accepted requests
```

---

### 3. Health Checks

**Principle**: Provide health and readiness endpoints.

**Rationale**:
- Enables orchestration
- Supports load balancing
- Aids monitoring
- Facilitates debugging

**Example**:
```go
// Health checks: Built-in endpoints
GET /health   // Liveness check
GET /ready    // Readiness check with metrics
```

---

### 4. Configuration Management

**Principle**: Configuration should be externalized, validated, and structured.

**Rationale**:
- Environment-specific configs
- Easy to change
- Validation prevents runtime errors
- Supports 12-factor apps
- Type-safe configuration access

**Patterns**:
- **JSON Config**: Runtime configuration (`config.json`)
- **Properties Config**: Application configuration (`application.properties`)
- **Structured Config**: Extend `BaseConfig` for type-safe access
- **Environment Overrides**: Environment variables override file configs

**Example**:
```go
// Structured configuration extending BaseConfig
type AppConfig struct {
    *config.BaseConfig
    Workflow WorkflowConfig `config:"workflow"`
    AI       AIConfig       `config:"ai"`
}

// Load and validate
cfg, err := v.loadConfig() // Loads from application.properties
if err != nil {
    return err // Fail-fast on invalid config
}

// Type-safe access
workflowID := cfg.Workflow.ID
aiProvider := cfg.AI.Provider
```

**Configuration Files**:
```json
// config.json - Runtime config (EventBus, HTTP addresses)
{
  "nats": {
    "url": "nats://127.0.0.1:4222",
    "prefix": "myapp"
  },
  "http_addr": ":8080"
}
```

```properties
# application.properties - Application config
service.name=my-service
service.port=8080
workflow.enabled=true
ai.provider=gemini
ai.apiKey=your-key-here
```

---

## Code Quality Principles

### 1. Single Responsibility

**Principle**: Each component should have one reason to change.

**Rationale**:
- Easier to understand
- Easier to test
- Easier to maintain
- Reduces coupling

**Example**:
```go
// Single responsibility: EventBus only handles messaging
type EventBus interface {
    Publish(address string, body interface{}) error
    Send(address string, body interface{}) error
    Consumer(address string) Consumer
}
```

---

### 2. Interface Segregation

**Principle**: Clients should not depend on interfaces they don't use.

**Rationale**:
- Reduces coupling
- Easier to implement
- More flexible
- Better testability

**Example**:
```go
// Interface segregation: Small, focused interfaces
type Publisher interface {
    Publish(address string, body interface{}) error
}

type Consumer interface {
    Handler(handler func(ctx FluxorContext, msg Message) error)
}
```

---

### 3. Dependency Inversion

**Principle**: Depend on abstractions, not concretions.

**Rationale**:
- Flexible
- Testable
- Swappable implementations
- Reduces coupling

**Example**:
```go
// Dependency inversion: Depend on interface
type Service struct {
    eventBus core.EventBus // Interface, not concrete type
}
```

---

### 4. Don't Repeat Yourself (DRY)

**Principle**: Avoid code duplication.

**Rationale**:
- Easier to maintain
- Single source of truth
- Reduces bugs
- Consistent behavior

**Example**:
```go
// DRY: Extract common patterns
func validateAddress(address string) error {
    // Reusable validation
}

// Used in multiple places
func (eb *eventBus) Publish(...) error {
    return validateAddress(address)
}
```

---

## Decision-Making Framework

When making design decisions, consider these principles in order:

1. **Safety First**: Does it maintain system safety and predictability?
2. **Fail-Fast**: Does it detect and report errors early?
3. **Abstraction**: Does it hide complexity appropriately?
4. **Performance**: Does it meet performance requirements?
5. **Simplicity**: Is it the simplest solution that works?

### Example Decision Process

**Question**: Should we add automatic retry logic to EventBus?

**Analysis**:
1. **Safety**: Automatic retries might mask real issues ❌
2. **Fail-Fast**: Retries delay error detection ❌
3. **Abstraction**: Adds complexity to core abstraction ❌
4. **Performance**: Retries add latency ❌
5. **Simplicity**: Application can implement retries if needed ✅

**Decision**: ❌ **No automatic retries** - Applications can implement retry logic in handlers if needed. This keeps EventBus simple and maintains fail-fast behavior.

---

## Principles in Practice

### Code Review Checklist

When reviewing code, check:

- [ ] Does it follow fail-fast principles?
- [ ] Does it use abstractions appropriately?
- [ ] Is it message-first (no shared state)?
- [ ] Does it validate inputs early?
- [ ] Is it well-documented?
- [ ] Does it have tests?
- [ ] Is it type-safe?
- [ ] Does it maintain predictability?

### Architecture Review Checklist

When reviewing architecture:

- [ ] Are components decoupled (message-based)?
- [ ] Is concurrency structural (bounded, explicit)?
- [ ] Are error paths explicit?
- [ ] Is observability built-in?
- [ ] Can it run standalone?
- [ ] Is configuration externalized?
- [ ] Are health checks provided?

---

## Summary

Fluxor's principles guide:

1. **What we build**: Framework for building applications
2. **How we build**: Structural concurrency, fail-fast, message-first
3. **Why we build**: Predictability, safety, developer experience
4. **When we build**: Standalone, observable, production-ready

These principles ensure Fluxor remains:
- ✅ **Predictable**: Behavior is consistent and understandable
- ✅ **Safe**: Errors are caught early, state is valid
- ✅ **Performant**: Non-blocking, efficient resource usage
- ✅ **Maintainable**: Clear abstractions, well-documented
- ✅ **Scalable**: Message-based, decoupled components

---

## Related Documents

- [VISION.md](VISION.md) - Project vision and differentiators
- [ARCHITECTURE.md](ARCHITECTURE.md) - System architecture
- [FAIL_FAST_PRINCIPLES.md](FAIL_FAST_PRINCIPLES.md) - Detailed fail-fast guide
- [TECHNICAL_DEBT.md](TECHNICAL_DEBT.md) - Known issues and improvements

---

**Remember**: Principles are guidelines, not rules. Use judgment, but when in doubt, prefer safety and predictability over cleverness.

