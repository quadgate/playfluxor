# ECU Package

The `ecu` package (Execution Control Unit) provides a **control plane** for managing core application services: HTTP server, context, queue/EventBus, logging, observability, and cache.

## Car Analogy

**Runtime (GoCMD) = Car Structure**
- Wheels, engine, chassis, transmission - the physical components
- The actual structure that makes the car work
- Manages lifecycle (start/stop the car)
- Provides infrastructure (EventBus = fuel system, Verticles = car parts)

**ECU = Car's Electronic Control Unit**
- The control system that coordinates and manages the car's systems
- Monitors and coordinates engine, transmission, wheels, etc.
- Doesn't build the car or make it move
- Receives signals from components (engine started, wheel turned, etc.)
- Coordinates systems but doesn't control physical movement
- The "brain" that manages, but the car (runtime) does the actual work

**Components (Verticles) = Car Parts**
- Engine, wheels, transmission - individual parts
- Communicate with ECU through the car structure (runtime)
- ECU coordinates them, runtime provides infrastructure

**Application = Driver**
- Uses both the car (runtime) and ECU together
- ECU coordinates systems, runtime provides the infrastructure
- Driver starts the car (runtime starts components), ECU manages coordination

## Key Design Principles

1. **Control Plane Only**: ECU coordinates and manages, but does NOT build or move the car (runtime does that)
2. **Car Analogy**: Runtime = car structure, ECU = car's control unit, Components = car parts
3. **Composition with Runtime**: ECU is composed with GoCMD (car + control unit work together)
4. **Communication via Runtime**: Components access ECU through FluxorContext (via car structure)
5. **Service Registry**: ECU registers component instances for retrieval
6. **Configuration Management**: Unified configuration for all components (car system settings)
7. **Component Wiring**: ECU wires components together (coordinates car systems)
8. **Lifecycle Awareness**: ECU receives signals when components start/stop (monitors car parts)
9. **Event Observer**: ECU can observe and react to component lifecycle events

## Architecture

```
Application (Driver)
│
├── Runtime (GoCMD) ──── Car Structure (wheels, engine, chassis)
│   ├── EventBus ─────── Fuel system
│   ├── Verticles ────── Car parts (engine, wheels, transmission)
│   └── Context ──────── Car's internal wiring
│
└── ECU ───────────────── Car's Electronic Control Unit
    ├── Monitors components (receives signals)
    ├── Coordinates systems (wires components)
    ├── Manages configuration (system settings)
    └── Observes lifecycle (engine started, wheel turned)

Communication:
Components → Runtime → ECU (via FluxorContext)
ECU → Runtime → Components (via EventBus or signals)
```

## Quick Start

### Application Setup (Driver + Car + ECU)

```go
package main

import (
	"context"
	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/ecu"
)

func main() {
	// Driver (Application) creates car (runtime) and ECU (control unit)
	ctx := context.Background()
	gocmd := core.NewGoCMD(ctx)          // Build car structure
	ecuInstance, _ := ecu.NewECUWithGoCMD(gocmd, ecu.DefaultConfig()) // Install ECU

	// Create components via ECU
	logger, _ := ecuInstance.CreateLogger()
	cache, _ := ecuInstance.CreateCache()
	httpServer, _ := ecuInstance.CreateHTTPServer(gocmd)

	// Register components with ECU
	ecuInstance.RegisterLogger(logger)
	ecuInstance.RegisterCache(cache)
	ecuInstance.RegisterHTTPServer(httpServer)

	// Wire components together
	ecuInstance.Wire()

	// Register event handlers
	ecuInstance.OnHTTPServerStart(func(componentName string, event ecu.ComponentEvent) {
		ecuInstance.Logger().Info("Engine started", "component", componentName)
	})

	// Store ECU reference in context for verticles to access
	// This is typically done when creating/deploying verticles
	// Note: FluxorContext is created internally by GoCMD when deploying verticles
	// You can store ECU reference in a way that's accessible to verticles

	// Start components externally (NOT by ECU)
	httpServer.Start() // Engine starts → ECU receives signal
	defer httpServer.Stop()
}
```

### Component Access (Car Parts → ECU)

```go
// Car part (Verticle) accesses ECU through car wiring (FluxorContext)
type MyVerticle struct {
	*core.BaseVerticle
}

func (v *MyVerticle) Start(ctx core.FluxorContext) error {
	// Car part accesses ECU through car wiring
	ecuInstance, err := ecu.GetECU(ctx) // Access ECU via FluxorContext (car wiring)
	if err != nil {
		return err
	}
	
	// Car part uses ECU to coordinate with other parts
	ecuInstance.Logger().Info("Car part started")
	ecuInstance.Cache().Set(ctx.Context(), "key", []byte("value"), time.Hour)
	ecuInstance.Queue().Publish("events", data) // Use fuel system (EventBus)
	
	return nil
}
```

## API Reference

### Factory Functions

- `NewECU(ctx context.Context, config *Config) (*ECU, error)` - Creates ECU with new GoCMD
- `NewECUWithGoCMD(gocmd core.GoCMD, config *Config) (*ECU, error)` - Creates ECU with existing GoCMD
- `DefaultConfig() *Config` - Returns default configuration

### Component Creation

- `CreateLogger() (core.Logger, error)` - Creates logger based on config
- `CreateJSONLogger() core.Logger` - Creates JSON logger
- `CreateCache() (cache.Cache, error)` - Creates cache based on config
- `CreateMemoryCache() cache.Cache` - Creates in-memory cache
- `CreateHTTPServer(gocmd core.GoCMD) (web.Server, error)` - Creates HTTP server (wrapped to send signals)
- `CreateFastHTTPServer(gocmd core.GoCMD, config *web.FastHTTPServerConfig) (*web.FastHTTPServer, error)` - Creates FastHTTP server
- `CreateMetrics() (*prometheus.Metrics, error)` - Creates metrics collector

### Component Registration

- `RegisterHTTPServer(server web.Server)` - Register HTTP server instance
- `RegisterLogger(logger core.Logger)` - Register logger instance
- `RegisterCache(cache cache.Cache)` - Register cache instance
- `RegisterMetrics(metrics *prometheus.Metrics)` - Register metrics instance

### Component Access

- `HTTPServer() web.Server` - Get registered HTTP server
- `Logger() core.Logger` - Get registered logger
- `Queue() core.EventBus` - Get EventBus from GoCMD (fuel system)
- `EventBus() core.EventBus` - Alias for Queue()
- `Cache() cache.Cache` - Get registered cache
- `Observe() *prometheus.Metrics` - Get registered metrics
- `Metrics() *prometheus.Metrics` - Alias for Observe()
- `Context() core.GoCMD` - Get GoCMD (car structure)

### Event Handling

- `OnComponentEvent(componentName string, handler ComponentEventHandler)` - Register event handler
- `OnHTTPServerStart(handler ComponentEventHandler)` - Register HTTP server start handler
- `OnHTTPServerStop(handler ComponentEventHandler)` - Register HTTP server stop handler
- `OnHeartbeat(handler ComponentEventHandler)` - Register ECU heartbeat event handler
- `OnHeartbeatMissed(componentName string, handler ComponentEventHandler)` - Register missed heartbeat handler for a component

### Coordination

- `Wire() error` - Wires components together (coordinates car systems)
- `AttachToContext(ctx core.FluxorContext)` - Attaches ECU to FluxorContext
- `Config() *Config` - Returns ECU configuration

### Heartbeat

- `StartHeartbeat() error` - Starts the heartbeat system (emits periodic events, publishes to EventBus)
- `StopHeartbeat()` - Stops the heartbeat system
- `SendHeartbeat(componentName string)` - Component sends heartbeat signal to ECU

### Context Helpers

- `GetECU(ctx core.FluxorContext) (*ECU, error)` - Retrieves ECU from FluxorContext
- `WithECU(ctx core.FluxorContext, ecu *ECU)` - Stores ECU in FluxorContext config

## Communication Flow

```
Driver (Application) Setup:
1. Driver builds car (creates GoCMD/runtime)
2. Driver installs ECU (creates ECU with GoCMD)
3. ECU stores reference in context (for component access)
4. ECU creates car parts (components)
5. ECU registers car parts (component registry)
6. ECU coordinates car systems (Wire() connects systems)

Car Part (Component) Access:
1. Car part receives car wiring (FluxorContext) in Start()
2. Car part accesses ECU through car wiring (ecu.GetECU(ctx))
3. Car part uses ECU to coordinate with other parts

Car Part Lifecycle:
1. Driver starts car part (httpServer.Start() or gocmd.DeployVerticle())
2. Car part sends signal to ECU (via wrapper or manually)
3. ECU receives signal and coordinates (logs, updates metrics, etc.)
4. ECU monitors and coordinates, but car (runtime) does the actual work

ECU → Car Parts (Optional):
1. ECU can send control signals via fuel system (EventBus)
2. Car parts subscribe to ECU control addresses
3. ECU coordinates car systems through control signals
```

## Key Differences from Lifecycle Manager

- **NO Start() method**: ECU doesn't start the car (runtime does)
- **NO Stop() method**: ECU doesn't stop the car (runtime does)
- **NO Wait() method**: ECU doesn't wait (runtime does)
- **YES Configuration**: ECU manages car system settings
- **YES Registry**: ECU registers car parts
- **YES Coordination**: ECU coordinates car systems
- **YES Event Observation**: ECU monitors car parts (receives signals)
- **YES Event Handling**: ECU reacts to car part events
- **YES Composition**: ECU is composed with car (runtime), driver uses both
- **YES Runtime Access**: Car parts access ECU via car wiring (FluxorContext)

## Configuration

```go
config := &ecu.Config{
	HTTPAddr:                 ":8080",
	LogLevel:                 "INFO",
	LogJSON:                  false,
	CacheType:                "memory",
	EnableMetrics:            true,
	MetricsPort:              ":9090",
	HeartbeatInterval:        10 * time.Second,
	EnableHeartbeat:          true,
	HeartbeatEventBusAddress: "ecu.heartbeat",
}
```

## Heartbeat System

ECU provides a comprehensive heartbeat system for health monitoring and coordination:

### Features

1. **Periodic Heartbeat Events**: ECU emits periodic heartbeat events (default: every 10 seconds)
2. **EventBus Integration**: Heartbeats are published to EventBus for decoupled consumption
3. **Component Tracking**: ECU tracks component heartbeats and detects missed heartbeats
4. **Health Monitoring**: Components can send heartbeats to ECU for health monitoring

### Usage

```go
// Start heartbeat system
ecuInstance.StartHeartbeat()

// Register heartbeat event handlers
ecuInstance.OnHeartbeat(func(componentName string, event ecu.ComponentEvent) {
    logger.Info("ECU heartbeat", "component", componentName)
})

// Register missed heartbeat handler for a component
ecuInstance.OnHeartbeatMissed("my-component", func(componentName string, event ecu.ComponentEvent) {
    logger.Warn("Component missed heartbeat", "component", componentName)
})

// Component sends heartbeat
ecuInstance.SendHeartbeat("my-component")

// Subscribe to heartbeat messages on EventBus
consumer := eventBus.Consumer("ecu.heartbeat")
consumer.Handler(func(ctx core.FluxorContext, msg core.Message) error {
    var heartbeatEvent ecu.HeartbeatEvent
    msg.DecodeBody(&heartbeatEvent)
    logger.Info("Heartbeat received", "alive", heartbeatEvent.ECUAlive, "timestamp", heartbeatEvent.Timestamp)
    return nil
})
```

### Configuration

- `HeartbeatInterval`: Interval between heartbeats (default: 10 seconds)
- `EnableHeartbeat`: Enable/disable heartbeat system (default: true)
- `HeartbeatEventBusAddress`: EventBus address for heartbeat messages (default: "ecu.heartbeat")

### Heartbeat Events

- `ComponentHeartbeat`: Emitted periodically by ECU (component name: "ecu")
- `ComponentHeartbeatMissed`: Emitted when a component misses its heartbeat (threshold: 3 * interval)

## Notes

- **Car Analogy**: Runtime = car structure, ECU = car's control unit, Components = car parts
- ECU is a control plane, not a lifecycle manager (doesn't build or move the car)
- ECU is composed with GoCMD (car + control unit work together)
- Components communicate with ECU through FluxorContext (car wiring)
- Components are created/configured by ECU but started/stopped externally (by car/runtime)
- ECU receives signals/events when components start/stop (monitors car parts)
- ECU can react to events (coordinate, log, update metrics)
- ECU provides unified configuration and component coordination
- Thread-safe component registry and event handling
- Fail-fast validation (invalid config returns error immediately)
- ECU requires GoCMD to access EventBus (car needs fuel system)
- HTTP server wrapper sends signals to ECU on start/stop (engine signals ECU)
- ECU reference stored in FluxorContext.Config() for component access (ECU accessible via car wiring)
- Heartbeat system provides health monitoring and coordination capabilities
- Heartbeat stops automatically when GoCMD context is cancelled

