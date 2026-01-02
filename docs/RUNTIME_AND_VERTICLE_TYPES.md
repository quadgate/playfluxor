# Runtime and Verticle Types in Fluxor

This document provides a comprehensive guide to the different Runtime implementations and Verticle types available in the Fluxor framework, their differences, use cases, and when to choose each.

## Table of Contents

1. [Runtime Types](#runtime-types)
2. [Verticle Types](#verticle-types)
3. [Architecture Diagrams](#architecture-diagrams)
4. [Code Examples](#code-examples)
5. [When to Use](#when-to-use)

---

## Runtime Types

Fluxor provides three main Runtime implementations, each designed for different use cases and complexity levels.

### 1. Runtime (pkg/entrypoint/runtime.go)

**Purpose**: Full-featured reactive runtime abstraction with task/workflow execution capabilities.

**Key Features**:
- Verticle deployment via `Deploy(verticle core.Verticle)`
- Task execution via `Execute(task Task)` for reactive workflows
- Stack-based workflow execution (abstraction over gostacks)
- Full integration with GoCMD and EventBus
- State machine-based deployment lifecycle

**API**:
```go
type Runtime interface {
    Start(ctx context.Context) error
    Stop() error
    Execute(task Task) error
    Deploy(verticle core.Verticle) (string, error)
    GoCMD() core.GoCMD
}
```

**Creation**:
```go
// With custom context
rt := entrypoint.NewRuntime(ctx)

// Convenience function with background context
rt := entrypoint.NewVerticleRuntime()
```

**Use Case**: Full-featured runtime for verticle-based applications that need workflow execution, task management, and comprehensive lifecycle control.

---

### 2. ReactorRuntime (pkg/entrypoint/fluxor.go)

**Purpose**: Experimental reactor-based runtime as an alternative to Verticle-based deployment.

**Key Features**:
- Reactor deployment via `Deploy(reactor Reactor, config map[string]any)`
- Simpler API: `OnStart(ctx)` and `OnStop()` (no context parameter in Stop)
- Direct goroutine-based deployment (no state machine)
- Config injection during deployment
- Lighter weight than full Runtime

**API**:
```go
type ReactorRuntime struct {
    // ...
}

type Reactor interface {
    OnStart(ctx core.FluxorContext) error
    OnStop() error
}
```

**Creation**:
```go
rt := entrypoint.New()
```

**Use Case**: Simpler, more lightweight alternative for reactor-style components. Good for applications that don't need the full verticle lifecycle management or workflow execution.

**Note**: This is marked as experimental and uses a different API pattern than the standard Verticle-based approach.

---

### 3. Lite App (pkg/lite/fluxor/runtime.go)

**Purpose**: Minimal lightweight runtime with smaller dependency graph.

**Key Features**:
- Component deployment via `Deploy(c Component)`
- Uses `pkg/lite/core` instead of `pkg/core` (smaller surface area)
- Simpler Bus and WorkerPool implementations
- Minimal dependencies
- Direct component lifecycle (no state machine)

**API**:
```go
type App struct {
    // ...
}

type Component interface {
    OnStart(ctx *core.FluxorContext) error
    OnStop() error
}
```

**Creation**:
```go
app := fluxor.New() // from pkg/lite/fluxor
```

**Use Case**: When you need a smaller surface area and fewer dependencies. Ideal for simple applications that don't require the full feature set of the core runtime.

---

## Runtime Comparison Table

| Feature | Runtime | ReactorRuntime | Lite App |
|---------|---------|----------------|----------|
| **Package** | `pkg/entrypoint` | `pkg/entrypoint` | `pkg/lite/fluxor` |
| **Core Package** | `pkg/core` | `pkg/core` | `pkg/lite/core` |
| **Deployment Type** | Verticle | Reactor | Component |
| **State Machine** | Yes | No | No |
| **Task Execution** | Yes | No | No |
| **Workflow Support** | Yes | No | No |
| **Lifecycle Management** | Full (state machine) | Simple (goroutine) | Simple (direct) |
| **Config Injection** | Via FluxorContext | Via Deploy() | Via FluxorContext |
| **EventBus** | Full EventBus | Full EventBus | Lite Bus |
| **Dependencies** | Full | Full | Minimal |
| **Use Case** | Production apps | Experimental/simple | Minimal apps |

---

## Verticle Types

Fluxor provides several Verticle types, from basic interfaces to specialized implementations.

### 1. Verticle (pkg/core/verticle.go)

**Purpose**: Basic interface for deployable units.

**Interface**:
```go
type Verticle interface {
    Start(ctx FluxorContext) error
    Stop(ctx FluxorContext) error
}
```

**Characteristics**:
- Synchronous start and stop
- Minimal interface - implement everything yourself
- Full control over lifecycle
- No built-in helpers

**Use Case**: When you need complete control over the verticle implementation and don't want any base class overhead.

---

### 2. AsyncVerticle (pkg/core/verticle.go)

**Purpose**: Extends Verticle with asynchronous initialization and cleanup capabilities.

**Interface**:
```go
type AsyncVerticle interface {
    Verticle
    
    AsyncStart(ctx FluxorContext, resultHandler func(error))
    AsyncStop(ctx FluxorContext, resultHandler func(error))
}
```

**Characteristics**:
- Supports asynchronous start/stop operations
- Non-blocking deployment
- Useful for long-running initialization
- Framework handles async coordination

**Use Case**: When initialization or cleanup operations are long-running or need to be asynchronous (e.g., connecting to external services, starting servers).

---

### 3. BaseVerticle (pkg/core/base_verticle.go)

**Purpose**: Java-style abstract base class with Template Method pattern providing common functionality.

**Key Features**:
- Lifecycle management (started/stopped state tracking)
- Automatic consumer registration and cleanup
- Per-verticle event loop (sequential processing)
- Convenience methods for EventBus operations
- Context and reference caching
- Template Method pattern for customization

**API Highlights**:
```go
type BaseVerticle struct {
    // Embedded in your verticle
}

// Convenience methods
func (bv *BaseVerticle) Consumer(address string) Consumer
func (bv *BaseVerticle) Publish(address string, body interface{}) error
func (bv *BaseVerticle) Send(address string, body interface{}) error
func (bv *BaseVerticle) EventLoop() concurrency.Executor
func (bv *BaseVerticle) RunOnEventLoop(task concurrency.Task) error
```

**Use Case**: When you want default implementations, common functionality, and the convenience of built-in lifecycle management. Most common choice for production applications.

---

### 4. Specialized Verticles

#### HttpVerticle (pkg/web/verticle.go)

**Purpose**: HTTP server verticle using standard Go `net/http`.

**Features**:
- Extends BaseVerticle
- Runs HTTP server on specified port
- Integrates with Router interface
- Automatic lifecycle management

**Use Case**: When you need a standard HTTP server with Go's net/http package.

---

#### FastHTTPVerticle (pkg/web/fasthttp_verticle.go)

**Purpose**: High-performance HTTP server verticle using FastHTTP.

**Features**:
- Extends BaseVerticle
- Implements AsyncVerticle for server lifecycle
- High-performance FastHTTP server
- CCU-based backpressure
- Request queue and worker pool

**Use Case**: When you need high-performance HTTP serving with backpressure handling and advanced features.

---

#### WorkflowVerticle (pkg/workflow/verticle.go)

**Purpose**: Workflow engine deployed as a verticle.

**Features**:
- Implements core.Verticle
- Workflow engine with EventBus integration
- HTTP API for workflow management (optional)
- Node handler registration
- Function registry

**Use Case**: When you need to deploy a workflow engine as part of your application.

---

## Verticle Comparison Table

| Feature | Verticle | AsyncVerticle | BaseVerticle | Specialized |
|---------|----------|---------------|--------------|-------------|
| **Base Interface** | Yes | Extends Verticle | Implements Verticle | Extends BaseVerticle |
| **Lifecycle Management** | Manual | Manual | Automatic | Automatic |
| **Consumer Cleanup** | Manual | Manual | Automatic | Automatic |
| **Event Loop** | Manual | Manual | Built-in | Built-in |
| **Convenience Methods** | No | No | Yes | Yes |
| **Async Start/Stop** | No | Yes | No | Varies |
| **State Tracking** | Manual | Manual | Automatic | Automatic |
| **Complexity** | Low (interface) | Medium | Medium | High (specialized) |
| **Use Case** | Full control | Async ops | Common case | Specific needs |

---

## Architecture Diagrams

### Runtime Architecture

```mermaid
flowchart TD
    subgraph Main[Application Entry Point]
        M1[main.go]
    end
    
    subgraph RuntimeTypes[Runtime Types]
        RT[Runtime<br/>pkg/entrypoint/runtime.go]
        RR[ReactorRuntime<br/>pkg/entrypoint/fluxor.go]
        LA[Lite App<br/>pkg/lite/fluxor/runtime.go]
    end
    
    subgraph Core[Core Components]
        GC[GoCMD<br/>pkg/core/gocmd.go]
        EB[EventBus<br/>pkg/core/eventbus.go]
        FC[FluxorContext<br/>pkg/core/context.go]
    end
    
    subgraph VerticleTypes[Verticle Types]
        V[Verticle Interface]
        AV[AsyncVerticle]
        BV[BaseVerticle]
        SV[Specialized Verticles]
    end
    
    M1 -->|NewVerticleRuntime| RT
    M1 -->|entrypoint.New| RR
    M1 -->|fluxor.New lite| LA
    
    RT -->|Deploy| V
    RT -->|Deploy| AV
    RT -->|Deploy| BV
    RT -->|Deploy| SV
    
    RR -->|Deploy| RR2[Reactor]
    
    LA -->|Deploy| LC[Component]
    
    RT --> GC
    RR --> GC
    LA --> LC2[Lite Core]
    
    GC --> EB
    GC --> FC
    
    V --> FC
    AV --> FC
    BV --> FC
    SV --> FC
```

### Verticle Lifecycle

```mermaid
stateDiagram-v2
    [*] --> PENDING: DeployVerticle()
    PENDING --> DEPLOYING: Start command
    DEPLOYING --> RUNNING: Start() success
    DEPLOYING --> FAILED: Start() error
    RUNNING --> STOPPING: UndeployVerticle()
    STOPPING --> STOPPED: Stop() complete
    STOPPED --> UNDEPLOYED: Cleanup
    FAILED --> UNDEPLOYED: Cleanup
    UNDEPLOYED --> [*]
    
    note right of RUNNING
        Verticle is active
        Processing events
        Handling requests
    end note
```

### BaseVerticle Architecture

```mermaid
classDiagram
    class Verticle {
        <<interface>>
        +Start(ctx) error
        +Stop(ctx) error
    }
    
    class BaseVerticle {
        -name string
        -ctx FluxorContext
        -eventBus EventBus
        -eventLoop Executor
        -consumers []Consumer
        +Start(ctx) error
        +Stop(ctx) error
        +Consumer(address) Consumer
        +Publish(address, body) error
        +Send(address, body) error
        +EventLoop() Executor
    }
    
    class HelloVerticle {
        +Start(ctx) error
        +Stop(ctx) error
    }
    
    class HttpVerticle {
        +doStart(ctx) error
        +doStop(ctx) error
    }
    
    Verticle <|.. BaseVerticle
    BaseVerticle <|-- HelloVerticle
    BaseVerticle <|-- HttpVerticle
```

---

## Code Examples

### Example 1: Using Runtime with BaseVerticle

From `cmd/hellowork/main.go`:

```go
package main

import (
    "os"
    "os/signal"
    "syscall"

    "github.com/fluxorio/fluxor/pkg/core"
    "github.com/fluxorio/fluxor/pkg/fluxor"
)

type HelloVerticle struct {
    *core.BaseVerticle
}

func (v *HelloVerticle) Start(ctx core.FluxorContext) error {
    // Call base Start() first to initialize the verticle
    if err := v.BaseVerticle.Start(ctx); err != nil {
        return err
    }

    logger := core.NewDefaultLogger()
    logger.Info("HelloVerticle Started")

    // Register event bus consumer using convenience method
    consumer := v.Consumer("hello.address")
    consumer.Handler(func(ctx core.FluxorContext, msg core.Message) error {
        logger.Info("HelloVerticle received message", "body", msg.Body())
        return msg.Reply("Hello from HelloVerticle!")
    })

    return nil
}

func (v *HelloVerticle) Stop(ctx core.FluxorContext) error {
    logger := core.NewDefaultLogger()
    logger.Info("HelloVerticle Stopped")
    return v.BaseVerticle.Stop(ctx)
}

func main() {
    rt := entrypoint.NewVerticleRuntime()

    // Deploy HelloVerticle
    verticle := &HelloVerticle{
        BaseVerticle: core.NewBaseVerticle("hello-verticle"),
    }
    _, err := rt.Deploy(verticle)
    if err != nil {
        panic(err)
    }

    // Wait for Ctrl+C
    sig := make(chan os.Signal, 1)
    signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
    <-sig

    rt.Stop()
}
```

**Key Points**:
- Uses `NewVerticleRuntime()` for convenience
- Extends `BaseVerticle` for lifecycle management
- Uses `Consumer()` convenience method
- Automatic cleanup handled by BaseVerticle

---

### Example 2: Using ReactorRuntime

From `cmd/example/main.go`:

```go
package main

import (
    "fmt"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/fluxorio/fluxor/pkg/core"
    "github.com/fluxorio/fluxor/pkg/fluxor"
)

type PingReactor struct{}

func (p *PingReactor) OnStart(ctx core.FluxorContext) error {
    logger := core.NewDefaultLogger()
    logger.Info("PingReactor Started")

    go func() {
        ticker := time.NewTicker(1 * time.Second)
        defer ticker.Stop()

        for {
            select {
            case <-ctx.Context().Done():
                return
            case <-ticker.C:
                msg := fmt.Sprintf("PING")
                if err := ctx.EventBus().Publish("ping-topic", msg); err != nil {
                    logger.Error("Failed to publish ping", "err", err)
                }
            }
        }
    }()
    return nil
}

func (p *PingReactor) OnStop() error { return nil }

type PongReactor struct{}

func (p *PongReactor) OnStart(ctx core.FluxorContext) error {
    logger := core.NewDefaultLogger()

    // Subscribe to ping-topic
    consumer := ctx.EventBus().Consumer("ping-topic")
    consumer.Handler(func(ctx core.FluxorContext, msg core.Message) error {
        logger.Info("Received ping", "payload", msg.Body())
        return nil
    })

    return nil
}

func (p *PongReactor) OnStop() error { return nil }

func main() {
    rt := fluxor.New()

    // Deploy Ping
    rt.Deploy(&PingReactor{}, nil)

    // Deploy Pong (Scale 2 workers)
    rt.Deploy(&PongReactor{}, nil)
    rt.Deploy(&PongReactor{}, nil)

    // Wait for Ctrl+C
    sig := make(chan os.Signal, 1)
    signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
    <-sig

    rt.Shutdown()
}
```

**Key Points**:
- Uses `entrypoint.New()` for ReactorRuntime
- Simpler API: `OnStart(ctx)` and `OnStop()` (no context in Stop)
- Direct deployment with config map
- No state machine overhead

---

### Example 3: Using AsyncVerticle

```go
type DatabaseVerticle struct {
    *core.BaseVerticle
    db *sql.DB
}

func (v *DatabaseVerticle) Start(ctx core.FluxorContext) error {
    // Base initialization
    if err := v.BaseVerticle.Start(ctx); err != nil {
        return err
    }
    return nil
}

func (v *DatabaseVerticle) AsyncStart(ctx core.FluxorContext, resultHandler func(error)) {
    // Async database connection
    go func() {
        db, err := sql.Open("postgres", "connection-string")
        if err != nil {
            resultHandler(err)
            return
        }
        
        // Test connection
        if err := db.Ping(); err != nil {
            resultHandler(err)
            return
        }
        
        v.db = db
        resultHandler(nil)
    }()
}

func (v *DatabaseVerticle) Stop(ctx core.FluxorContext) error {
    return v.BaseVerticle.Stop(ctx)
}

func (v *DatabaseVerticle) AsyncStop(ctx core.FluxorContext, resultHandler func(error)) {
    go func() {
        if v.db != nil {
            resultHandler(v.db.Close())
        } else {
            resultHandler(nil)
        }
    }()
}
```

**Key Points**:
- Implements both `Verticle` and `AsyncVerticle`
- Uses async methods for long-running operations
- Framework handles async coordination

---

### Example 4: Using FastHTTPVerticle

```go
import (
    "github.com/fluxorio/fluxor/pkg/core"
    "github.com/fluxorio/fluxor/pkg/web"
)

func main() {
    rt := entrypoint.NewVerticleRuntime()

    // Create FastHTTP server verticle
    config := web.DefaultFastHTTPServerConfig(":8080")
    verticle := web.NewFastHTTPVerticle(config)
    
    // Register routes
    router := verticle.FastRouter()
    router.GETFast("/api/hello", func(ctx *web.FastRequestContext) error {
        return ctx.JSON(200, map[string]string{"message": "Hello"})
    })

    // Deploy verticle
    _, err := rt.Deploy(verticle)
    if err != nil {
        panic(err)
    }

    // Wait for shutdown
    sig := make(chan os.Signal, 1)
    signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
    <-sig

    rt.Stop()
}
```

**Key Points**:
- Specialized verticle for HTTP serving
- Implements AsyncVerticle for server lifecycle
- High-performance FastHTTP backend
- Built-in backpressure handling

---

### Example 5: Plain Verticle (No Base Class)

```go
type SimpleVerticle struct {
    eventBus core.EventBus
}

func (v *SimpleVerticle) Start(ctx core.FluxorContext) error {
    v.eventBus = ctx.EventBus()
    
    consumer := v.eventBus.Consumer("simple.address")
    consumer.Handler(func(ctx core.FluxorContext, msg core.Message) error {
        // Handle message
        return nil
    })
    
    return nil
}

func (v *SimpleVerticle) Stop(ctx core.FluxorContext) error {
    // Manual cleanup
    return nil
}
```

**Key Points**:
- Implements `core.Verticle` directly
- No base class overhead
- Full manual control
- Must handle all lifecycle management yourself

---

## When to Use

### Choosing a Runtime

**Use Runtime (NewVerticleRuntime)** when:
- Building production applications
- Need workflow/task execution
- Want full lifecycle management
- Need state machine-based deployment
- Building complex, multi-verticle applications

**Use ReactorRuntime (entrypoint.New)** when:
- Building simpler applications
- Don't need workflow execution
- Prefer simpler API
- Experimental features are acceptable
- Want lighter weight than full Runtime

**Use Lite App** when:
- Building minimal applications
- Want smallest dependency footprint
- Don't need full EventBus features
- Simple component-based architecture is sufficient

### Choosing a Verticle Type

**Use Verticle interface** when:
- Need complete control
- Minimal overhead is critical
- Implementing custom lifecycle
- Building specialized implementations

**Use AsyncVerticle** when:
- Initialization is long-running
- Need async startup/cleanup
- Connecting to external services
- Starting servers or long-lived connections

**Use BaseVerticle** when:
- Building standard verticles (most common)
- Want convenience methods
- Need automatic lifecycle management
- Want consumer cleanup handled automatically
- Need per-verticle event loop

**Use Specialized Verticles** when:
- Need HTTP server (HttpVerticle or FastHTTPVerticle)
- Need workflow engine (WorkflowVerticle)
- Building domain-specific components

---

## Summary

- **Runtime**: Full-featured, production-ready runtime with workflow support
- **ReactorRuntime**: Simpler, experimental alternative for reactor-style components
- **Lite App**: Minimal runtime with smaller dependency graph
- **Verticle**: Basic interface for full control
- **AsyncVerticle**: For async initialization/cleanup
- **BaseVerticle**: Most common choice with built-in conveniences
- **Specialized**: Domain-specific implementations (HTTP, workflows, etc.)

Choose based on your application's complexity, feature requirements, and dependency constraints.

