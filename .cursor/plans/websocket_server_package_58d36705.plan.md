---
name: WebSocket server package
overview: Create a new pkg/ws/ package providing a general-purpose WebSocket server with EventBus integration. The package will include WebSocket server implementation, connection management, and integration with the existing EventBus WebSocket bridge from pkg/core.
todos:
  - id: create_ws_package
    content: Create pkg/ws/ directory structure and package files
    status: pending
  - id: implement_config
    content: Implement config.go with ServerConfig struct and configuration options
    status: pending
    dependencies:
      - create_ws_package
  - id: implement_connection
    content: Implement connection.go with Connection management (send/receive messages, lifecycle)
    status: pending
    dependencies:
      - create_ws_package
  - id: implement_server
    content: Implement server.go with WebSocketServer (Start/Stop, connection handling)
    status: pending
    dependencies:
      - implement_config
      - implement_connection
  - id: integrate_eventbus
    content: Add EventBus integration option using core.WebSocketEventBusBridge
    status: pending
    dependencies:
      - implement_server
  - id: create_readme
    content: Create README.md with usage examples and documentation
    status: pending
    dependencies:
      - integrate_eventbus
---

# WebSocket Server Package

## Overview

Create a new `pkg/ws/` package providing a general-purpose WebSocket server with optional EventBus integration. This will be similar to `pkg/tcp/` for TCP servers and `pkg/web/` for HTTP servers.

## Current State

- `pkg/core/eventbus_ws.go` contains `WebSocketEventBusBridge` for EventBus WebSocket integration
- `pkg/web/` has HTTP server implementations with BaseServer pattern
- `pkg/tcp/` has TCP server implementation as reference
- Examples use WebSocket bridge directly via HTTP handlers

## Implementation Plan

### 1. Package Structure (`pkg/ws/`)

Create the following files:

- **server.go** - WebSocket server interface and main implementation
- **connection.go** - WebSocket connection management
- **config.go** - Server configuration types
- **README.md** - Documentation

### 2. Core Components

#### WebSocket Server (`server.go`)

- `Server` interface with `Start()`, `Stop()`, and connection handling
- `WebSocketServer` implementation:
- Accepts WebSocket connections
- Manages connection lifecycle
- Supports custom message handlers
- Optional EventBus integration via bridge

#### Connection Management (`connection.go`)

- `Connection` interface/struct representing a WebSocket connection
- Message handling (send/receive)
- Connection state management
- Cleanup on disconnect

#### Configuration (`config.go`)

- `ServerConfig` struct:
- Address/port
- Read/Write timeouts
- Max connections
- Buffer sizes
- Optional EventBus integration flag

### 3. Integration Points

#### EventBus Integration

- Option to enable EventBus integration using existing `core.WebSocketEventBusBridge`
- When enabled, routes WebSocket messages through EventBus
- Maintains backward compatibility with existing bridge

#### BaseServer Pattern

- Consider extending `core.BaseServer` for lifecycle management (similar to HTTP servers)
- Or implement standalone server with proper Start/Stop lifecycle

### 4. Usage Pattern

```go
// General WebSocket server
server := ws.NewServer(ws.ServerConfig{
    Addr: ":8080",
    Path: "/ws",
})

// With EventBus integration
server := ws.NewServerWithEventBus(ws.ServerConfig{
    Addr: ":8080",
    Path: "/eventbus/ws",
}, eventBus)
```



### 5. Files to Create

- `pkg/ws/server.go` - Main server implementation
- `pkg/ws/connection.go` - Connection management
- `pkg/ws/config.go` - Configuration types
- `pkg/ws/README.md` - Package documentation

### 6. Dependencies

- Use `github.com/gorilla/websocket` (already used in core)
- Integrate with `pkg/core` for EventBus and BaseServer
- Follow fail-fast principles from core package

### 7. Result

- Standalone WebSocket server package reusable across the codebase
- Optional EventBus integration for backward compatibility
- Follows patterns from pkg/tcp/ and pkg/web/