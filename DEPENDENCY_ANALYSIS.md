# Dependency Analysis: BaseComponent, BaseVerticle, and BaseServer

## Overview

This document analyzes the dependencies and relationships between the core base classes in Fluxor:
- `BaseComponent` (pkg/core/base_component.go)
- `BaseVerticle` (pkg/core/base_verticle.go)
- `BaseServer` (pkg/core/base_server.go)
- `httpServer` (pkg/web/http_server.go)
- `QueueComponent` (pkg/queue/component.go)

## Dependency Graph

```
┌─────────────────────────────────────────────────────────────┐
│                    Core Base Classes                         │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  ┌──────────────────┐      ┌──────────────────┐            │
│  │  BaseComponent   │      │  BaseVerticle    │            │
│  │                  │      │                  │            │
│  │ - name           │      │ - name           │            │
│  │ - parent         │◄─────┤ - ctx            │            │
│  │ - started        │      │ - eventBus       │            │
│  │                  │      │ - gocmd          │            │
│  │ Methods:         │      │ - eventLoop      │            │
│  │ - Start(ctx)     │      │ - consumers      │            │
│  │ - Stop(ctx)      │      │                  │            │
│  │ - SetParent()    │      │ Methods:         │            │
│  │ - EventBus()     │      │ - Start(ctx)     │            │
│  │ - GoCMD()        │      │ - Stop(ctx)      │            │
│  └──────────────────┘      │ - Consumer()     │            │
│         ▲                   │ - Publish()      │            │
│         │                   └──────────────────┘            │
│         │                            ▲                      │
│         │                            │                      │
│         │                   ┌────────┴────────┐            │
│         │                   │                 │            │
│  ┌──────┴──────────┐  ┌─────┴──────┐  ┌──────┴──────┐    │
│  │ QueueComponent  │  │ httpServer │  │ HTTPVerticle│    │
│  │                 │  │            │  │             │    │
│  │ - BaseComponent │  │ - BaseServer│  │ - BaseVerticle│  │
│  │ - config         │  │ - router    │  │ - router     │  │
│  │ - connection     │  │ - httpServer│  │              │  │
│  └─────────────────┘  └─────────────┘  └──────────────┘    │
│                                                               │
│  ┌──────────────────┐                                        │
│  │   BaseServer     │                                        │
│  │                  │                                        │
│  │ - name           │                                        │
│  │ - gocmd          │                                        │
│  │ - started        │                                        │
│  │ - logger         │                                        │
│  │ - startHook      │                                        │
│  │ - stopHook       │                                        │
│  │                  │                                        │
│  │ Methods:         │                                        │
│  │ - Start()        │                                        │
│  │ - Stop()         │                                        │
│  │ - SetHooks()     │                                        │
│  │ - EventBus()     │                                        │
│  │ - GoCMD()        │                                        │
│  └──────────────────┘                                        │
│                                                               │
└─────────────────────────────────────────────────────────────┘
```

## Detailed Dependencies

### 1. BaseComponent

**Location**: `pkg/core/base_component.go`

**Purpose**: Abstract base class for reusable components that can be embedded in verticles.

**Key Features**:
- Lifecycle management (start/stop state)
- Parent verticle reference (optional)
- Access to parent's EventBus and GoCMD

**Dependencies**:
- ✅ **No dependencies on BaseVerticle or BaseServer** (standalone)
- ✅ Uses `FluxorContext` interface (not concrete types)
- ✅ Can optionally reference a `BaseVerticle` as parent

**Methods**:
```go
- Start(ctx FluxorContext) error
- Stop(ctx FluxorContext) error
- SetParent(parent *BaseVerticle)
- EventBus() EventBus  // Gets from parent if set
- GoCMD() GoCMD        // Gets from parent if set
```

**Usage Pattern**:
```go
type QueueComponent struct {
    *core.BaseComponent  // Embedded
    config Config
    connection *Connection
}

// In verticle:
func (v *MyVerticle) Start(ctx core.FluxorContext) error {
    v.queueComp.SetParent(v.BaseVerticle)  // Set parent
    return v.queueComp.Start(ctx)           // Start component
}
```

---

### 2. BaseVerticle

**Location**: `pkg/core/base_verticle.go`

**Purpose**: Abstract base class for verticles (deployable units) with event loop support.

**Key Features**:
- Lifecycle management
- Event loop (sequential processing)
- Consumer registration and cleanup
- EventBus and GoCMD access

**Dependencies**:
- ✅ **No dependencies on BaseComponent or BaseServer** (standalone)
- ✅ Uses `FluxorContext` interface
- ✅ Uses `concurrency.Executor` for event loop

**Methods**:
```go
- Start(ctx FluxorContext) error
- Stop(ctx FluxorContext) error
- Consumer(address string) Consumer
- Publish(address string, body interface{}) error
- EventBus() EventBus
- GoCMD() GoCMD
```

**Relationship with BaseComponent**:
- BaseVerticle can be set as parent of BaseComponent
- BaseComponent can access BaseVerticle's EventBus/GoCMD via parent reference

---

### 3. BaseServer

**Location**: `pkg/core/base_server.go`

**Purpose**: Abstract base class for HTTP servers with lifecycle management.

**Key Features**:
- Lifecycle management (start/stop state)
- Hook-based template method pattern
- GoCMD reference (for EventBus access)
- Logger support

**Dependencies**:
- ✅ **No dependencies on BaseComponent or BaseVerticle** (standalone)
- ✅ Requires `GoCMD` (not BaseVerticle)
- ✅ Uses hook functions (not method overrides)

**Methods**:
```go
- Start() error
- Stop() error
- SetHooks(startHook, stopHook func() error)
- EventBus() EventBus  // Gets from GoCMD
- GoCMD() GoCMD
- Logger() Logger
```

**Key Difference from BaseComponent/BaseVerticle**:
- Uses **hook functions** instead of method overrides
- Does **not** use `FluxorContext` (uses GoCMD directly)
- Designed for **blocking server operations** (ListenAndServe)

---

### 4. httpServer (Web Package)

**Location**: `pkg/web/http_server.go`

**Purpose**: HTTP server implementation using standard library.

**Dependencies**:
- ✅ **Depends on BaseServer** (embedded)
- ✅ Uses `core.GoCMD` (not BaseVerticle)
- ✅ No dependency on BaseComponent or BaseVerticle

**Structure**:
```go
type httpServer struct {
    *core.BaseServer    // Embedded BaseServer
    router *router
    httpServer *http.Server
}
```

**Usage**:
```go
s := &httpServer{
    BaseServer: core.NewBaseServer("http-server", gocmd),
    router: r,
    httpServer: &http.Server{...},
}
s.BaseServer.SetHooks(s.doStart, s.doStop)  // Set hooks
```

**Key Points**:
- Uses BaseServer for lifecycle management
- Implements `doStart()` and `doStop()` hooks
- `doStart()` calls `ListenAndServe()` (blocking)

---

### 5. QueueComponent

**Location**: `pkg/queue/component.go`

**Purpose**: RabbitMQ connection component.

**Dependencies**:
- ✅ **Depends on BaseComponent** (embedded)
- ✅ Can optionally use BaseVerticle as parent
- ✅ No dependency on BaseServer

**Structure**:
```go
type QueueComponent struct {
    *core.BaseComponent  // Embedded BaseComponent
    config Config
    connection *Connection
}
```

**Usage in Verticle**:
```go
type QueueRPCServerVerticle struct {
    *core.BaseVerticle
    queueComp *queue.QueueComponent
}

func (v *QueueRPCServerVerticle) Start(ctx core.FluxorContext) error {
    // BaseVerticle.Start() sets up event loop
    if err := v.BaseVerticle.Start(ctx); err != nil {
        return err
    }
    
    // QueueComponent can use BaseVerticle as parent
    v.queueComp.SetParent(v.BaseVerticle)  // Optional
    if err := v.queueComp.Start(ctx); err != nil {
        return err
    }
    
    return nil
}
```

---

## Dependency Summary

### No Circular Dependencies ✅

All base classes are **independent** with no circular dependencies:

1. **BaseComponent** → Standalone (can reference BaseVerticle as parent, but not required)
2. **BaseVerticle** → Standalone (no dependencies on other base classes)
3. **BaseServer** → Standalone (only requires GoCMD, not BaseVerticle)

### Usage Patterns

#### Pattern 1: Component in Verticle
```
BaseVerticle (parent)
    └── BaseComponent (child, optional parent reference)
```

#### Pattern 2: Server (Independent)
```
GoCMD
    └── BaseServer
        └── httpServer (concrete implementation)
```

#### Pattern 3: Verticle with Component
```
BaseVerticle
    ├── QueueComponent (with BaseComponent)
    └── Other components...
```

## Key Differences

| Feature | BaseComponent | BaseVerticle | BaseServer |
|---------|--------------|--------------|------------|
| **Context** | Uses `FluxorContext` | Uses `FluxorContext` | Uses `GoCMD` directly |
| **Parent** | Can have BaseVerticle parent | No parent | No parent |
| **Event Loop** | No | Yes (sequential) | No |
| **Hook Pattern** | Method override (`doStart`) | Method override (`doStart`) | Function hooks (`SetHooks`) |
| **Use Case** | Reusable components | Deployable units | HTTP servers |
| **Blocking** | Non-blocking | Non-blocking | Blocking (ListenAndServe) |

## Best Practices

1. **Components in Verticles**: Use BaseComponent with BaseVerticle as parent
2. **Servers**: Use BaseServer (independent, doesn't need BaseVerticle)
3. **Standalone Components**: BaseComponent can work without parent (just won't have EventBus/GoCMD access)
4. **No Mixing**: Don't try to use BaseServer in a BaseVerticle (different patterns)

## Conclusion

✅ **All base classes are properly decoupled**
✅ **No circular dependencies**
✅ **Clear separation of concerns**:
   - BaseComponent: Reusable components
   - BaseVerticle: Deployable units with event loops
   - BaseServer: HTTP servers with blocking operations

The architecture follows the **Premium Pattern** with proper abstraction and no tight coupling between base classes.

