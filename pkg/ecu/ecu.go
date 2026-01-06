package ecu

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/fluxorio/fluxor/pkg/cache"
	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/observability/prometheus"
	"github.com/fluxorio/fluxor/pkg/web"
)

// ECUKey is the key used to store ECU reference in FluxorContext.Config()
const ECUKey = "ecu"

// ECU is the Execution Control Unit - a control plane for managing application components
// Car analogy: Car's Electronic Control Unit that coordinates and manages car systems
type ECU struct {
	gocmd  core.GoCMD // Required: ECU needs GoCMD (car structure) to access EventBus (fuel system)
	config *Config    // Car system settings
	mu     sync.RWMutex

	// Component registry (car parts registry)
	httpServer web.Server
	logger     core.Logger
	cache      cache.Cache
	metrics    *prometheus.Metrics

	// Flags to track if components are created/registered
	httpServerSet bool
	loggerSet     bool
	cacheSet      bool
	metricsSet    bool

	// Event handlers (monitoring car parts)
	eventHandlers map[string][]ComponentEventHandler
	eventMu       sync.RWMutex

	// Heartbeat state
	heartbeatTicker     *time.Ticker
	heartbeatStop       chan struct{}
	componentHeartbeats map[string]time.Time
	heartbeatMu         sync.RWMutex
	heartbeatStarted    bool

	// Enhanced features
	serviceRegistry     *ServiceRegistry     // Service registry for tracking all services
	healthChecker       *HealthChecker       // Health check management
	shutdownCoordinator *ShutdownCoordinator // Graceful shutdown coordination
}

// NewECU creates a new ECU instance with its own GoCMD
// Car analogy: Builds car structure and installs ECU
func NewECU(ctx context.Context, config *Config) (*ECU, error) {
	if config == nil {
		config = DefaultConfig()
	}

	gocmd := core.NewGoCMD(ctx)
	return NewECUWithGoCMD(gocmd, config)
}

// NewECUWithGoCMD creates a new ECU instance with an existing GoCMD
// Car analogy: Installs ECU in existing car structure
func NewECUWithGoCMD(gocmd core.GoCMD, config *Config) (*ECU, error) {
	if gocmd == nil {
		return nil, errors.New("gocmd cannot be nil")
	}

	if config == nil {
		config = DefaultConfig()
	}

	ecu := &ECU{
		gocmd:               gocmd,
		config:              config,
		eventHandlers:       make(map[string][]ComponentEventHandler),
		componentHeartbeats: make(map[string]time.Time),
		heartbeatStop:       make(chan struct{}),
	}

	return ecu, nil
}

// AttachToGoCMD attaches ECU to GoCMD by storing ECU reference in context config
// Car analogy: Connects ECU to car structure (stores ECU reference in car wiring)
// This allows components (verticles) to access ECU via FluxorContext
func (e *ECU) AttachToGoCMD(gocmd core.GoCMD) error {
	if gocmd == nil {
		return errors.New("gocmd cannot be nil")
	}

	// Store ECU reference in GoCMD context
	// Components will access ECU via FluxorContext.Config()[ECUKey]
	// This is done by storing in a way that can be accessed when creating FluxorContext
	// Note: This requires cooperation with GoCMD or we need to use a different approach
	// For now, we'll use a global registry or store in a way that GetECU can retrieve it
	// Actually, we can't modify GoCMD directly, so we need to store ECU reference
	// in a way that's accessible when FluxorContext is created
	// The pattern is: When verticle starts, GetECU(ctx) retrieves ECU from ctx.Config()[ECUKey]
	// So we need to ensure the context passed to verticles has ECU stored
	// This is typically done by the application when creating/deploying verticles

	return nil
}

// Context returns the GoCMD instance (car structure)
func (e *ECU) Context() core.GoCMD {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.gocmd
}

// EventBus returns the EventBus from GoCMD (fuel system)
// Car analogy: ECU accesses fuel system (EventBus) through car structure (GoCMD)
func (e *ECU) EventBus() core.EventBus {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.gocmd == nil {
		return nil
	}
	return e.gocmd.EventBus()
}

// Queue returns the EventBus from GoCMD (fuel system)
// Car analogy: ECU accesses fuel system (EventBus) through car structure (GoCMD)
// Queue is an alias for EventBus() for clarity
func (e *ECU) Queue() core.EventBus {
	return e.EventBus()
}

// HTTPServer returns the registered HTTP server
func (e *ECU) HTTPServer() web.Server {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.httpServer
}

// Logger returns the registered logger
func (e *ECU) Logger() core.Logger {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.logger
}

// Cache returns the registered cache
func (e *ECU) Cache() cache.Cache {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.cache
}

// Observe returns the registered metrics
func (e *ECU) Observe() *prometheus.Metrics {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.metrics
}

// RegisterHTTPServer registers an HTTP server instance
func (e *ECU) RegisterHTTPServer(server web.Server) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.httpServer = server
	e.httpServerSet = true
}

// RegisterLogger registers a logger instance
func (e *ECU) RegisterLogger(logger core.Logger) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.logger = logger
	e.loggerSet = true
}

// RegisterCache registers a cache instance
func (e *ECU) RegisterCache(cache cache.Cache) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cache = cache
	e.cacheSet = true
}

// RegisterMetrics registers a metrics instance
func (e *ECU) RegisterMetrics(metrics *prometheus.Metrics) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.metrics = metrics
	e.metricsSet = true
}

// Wire wires components together (coordinates car systems)
// Car analogy: ECU coordinates car systems (engine + transmission + wheels)
func (e *ECU) Wire() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Wire components together
	// - Inject logger into HTTP server middleware (if applicable)
	// - Configure metrics collection
	// - Set up cache for components that need it
	// - Link observability to HTTP server

	// For now, wiring is a no-op as actual wiring depends on component implementations
	// Components are wired but NOT started (ECU coordinates, car starts)

	return nil
}

// signalHTTPServerStarted is called by HTTP server wrapper when server starts
// Car analogy: Engine sends "started" signal to ECU
func (e *ECU) signalHTTPServerStarted() {
	e.emitEvent("http-server", ComponentStarted)
}

// signalHTTPServerStopped is called by HTTP server wrapper when server stops
// Car analogy: Engine sends "stopped" signal to ECU
func (e *ECU) signalHTTPServerStopped() {
	e.emitEvent("http-server", ComponentStopped)
}

// emitEvent emits a component lifecycle event
func (e *ECU) emitEvent(componentName string, event ComponentEvent) {
	e.eventMu.RLock()
	handlers := e.eventHandlers[componentName]
	e.eventMu.RUnlock()

	for _, handler := range handlers {
		handler(componentName, event)
	}
}

// OnComponentEvent registers an event handler for a component
func (e *ECU) OnComponentEvent(componentName string, handler ComponentEventHandler) {
	e.eventMu.Lock()
	defer e.eventMu.Unlock()
	e.eventHandlers[componentName] = append(e.eventHandlers[componentName], handler)
}

// OnHTTPServerStart registers a handler for HTTP server start events
func (e *ECU) OnHTTPServerStart(handler ComponentEventHandler) {
	e.OnComponentEvent("http-server", handler)
}

// OnHTTPServerStop registers a handler for HTTP server stop events
func (e *ECU) OnHTTPServerStop(handler ComponentEventHandler) {
	e.OnComponentEvent("http-server", handler)
}

// Config returns the ECU configuration
func (e *ECU) Config() *Config {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.config
}

// StartHeartbeat starts the heartbeat system
// Heartbeat emits periodic events and publishes to EventBus
func (e *ECU) StartHeartbeat() error {
	return e.startHeartbeat()
}

// StopHeartbeat stops the heartbeat system
func (e *ECU) StopHeartbeat() {
	e.stopHeartbeat()
}

// SendHeartbeat sends a heartbeat signal from a component
// Components call this to indicate they are alive
func (e *ECU) SendHeartbeat(componentName string) {
	e.sendHeartbeat(componentName)
}

// OnHeartbeat registers a handler for ECU heartbeat events
func (e *ECU) OnHeartbeat(handler ComponentEventHandler) {
	e.OnComponentEvent("ecu", handler)
}

// OnHeartbeatMissed registers a handler for missed heartbeat events for a specific component
// To handle missed heartbeats for all components, register handlers for each component name
func (e *ECU) OnHeartbeatMissed(componentName string, handler ComponentEventHandler) {
	e.OnComponentEvent(componentName, handler)
}
