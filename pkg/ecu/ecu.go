// Copyright (c) 2024-2028 Fluxor Framework
// All rights reserved.
//
// This source code is proprietary and confidential.
// Unauthorized copying, modification, distribution, or use of this software,
// via any medium is strictly prohibited without the express written permission
// of Fluxor Framework.
//
// This code is provided as an example for demonstration purposes only.
// Redistribution or sharing of this source code is not permitted.
//
// License: Proprietary - All Rights Reserved
// For licensing inquiries, please contact: caokhang91@gmail.com

package ecu

import (
	"fmt"
	"sync"
	"time"

	"github.com/fluxorio/fluxor/pkg/cache"
	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/observability/prometheus"
	"github.com/fluxorio/fluxor/pkg/web"
)

// ECU represents the Execution Control Unit (control plane)
type ECU struct {
	mu                  sync.RWMutex
	config              *Config
	gocmd               core.GoCMD
	eventBus            core.EventBus
	httpServer          web.Server
	heartbeatHandlers   []func(string, ComponentEvent)
	httpStartHandlers   []func(string, ComponentEvent)
	httpStopHandlers    []func(string, ComponentEvent)
	componentHandlers   map[string][]func(string, ComponentEvent)
	heartbeatTicker     *time.Ticker
	heartbeatStop       chan struct{}
	heartbeatMu         sync.RWMutex
	heartbeatStarted    bool
	componentHeartbeats map[string]time.Time
	healthChecker       *HealthChecker
	metrics             *prometheus.Metrics
	cache               cache.Cache
	logger              core.Logger
	shutdownCoordinator *ShutdownCoordinator
	serviceRegistry     *ServiceRegistry
}

// NewECUWithGoCMD creates a new ECU instance with GoCMD
func NewECUWithGoCMD(gocmd core.GoCMD, config *Config) (*ECU, error) {
	if gocmd == nil {
		return nil, fmt.Errorf("gocmd cannot be nil")
	}
	if config == nil {
		config = DefaultConfig()
	}

	ecu := &ECU{
		config:              config,
		gocmd:               gocmd,
		componentHandlers:   make(map[string][]func(string, ComponentEvent)),
		heartbeatStop:       make(chan struct{}),
		componentHeartbeats: make(map[string]time.Time),
	}

	// Get event bus from GoCMD if available
	if eventBus := gocmd.EventBus(); eventBus != nil {
		ecu.eventBus = eventBus
	}

	return ecu, nil
}

// OnHTTPServerStart registers a handler for HTTP server start events
func (e *ECU) OnHTTPServerStart(handler func(string, ComponentEvent)) {
	e.httpStartHandlers = append(e.httpStartHandlers, handler)
}

// OnHTTPServerStop registers a handler for HTTP server stop events
func (e *ECU) OnHTTPServerStop(handler func(string, ComponentEvent)) {
	e.httpStopHandlers = append(e.httpStopHandlers, handler)
}

// OnComponentEvent registers a handler for component events
func (e *ECU) OnComponentEvent(componentName string, handler func(string, ComponentEvent)) {
	e.componentHandlers[componentName] = append(e.componentHandlers[componentName], handler)
}

// OnHeartbeat registers a handler for heartbeat events
func (e *ECU) OnHeartbeat(handler func(string, ComponentEvent)) {
	e.heartbeatHandlers = append(e.heartbeatHandlers, handler)
}

// OnHeartbeatMissed registers a handler for missed heartbeat events
func (e *ECU) OnHeartbeatMissed(componentName string, handler func(string, ComponentEvent)) {
	// For now, just register as a component event handler
	e.OnComponentEvent(componentName+"-heartbeat-missed", handler)
}


// RegisterHTTPServer registers an HTTP server with ECU
func (e *ECU) RegisterHTTPServer(server web.Server) {
	e.httpServer = server
}

// Wire wires components together
func (e *ECU) Wire() error {
	// Trigger HTTP server start event if server exists
	if e.httpServer != nil {
		e.triggerEvent("http-server", ComponentStarted, e.httpStartHandlers)
		e.triggerEvent("http-server", ComponentStarted, e.componentHandlers["http-server"])
	}
	return nil
}

// StartHeartbeat starts the heartbeat system
func (e *ECU) StartHeartbeat() error {
	return e.startHeartbeat()
}

// StopHeartbeat stops the heartbeat system
func (e *ECU) StopHeartbeat() {
	e.stopHeartbeat()
}

// SendHeartbeat sends a heartbeat for a component
func (e *ECU) SendHeartbeat(componentName string) {
	e.sendHeartbeat(componentName)
}

// EventBus returns the event bus
func (e *ECU) EventBus() core.EventBus {
	return e.eventBus
}

// triggerEvent triggers event handlers
func (e *ECU) triggerEvent(componentName string, event ComponentEvent, handlers []func(string, ComponentEvent)) {
	for _, handler := range handlers {
		handler(componentName, event)
	}
}

// emitEvent emits an event to all registered handlers for a component
func (e *ECU) emitEvent(componentName string, event ComponentEvent) {
	// Emit to component-specific handlers
	if handlers, ok := e.componentHandlers[componentName]; ok {
		e.triggerEvent(componentName, event, handlers)
	}
	// Emit to heartbeat handlers if it's a heartbeat event
	if event == ComponentHeartbeat {
		e.triggerEvent(componentName, event, e.heartbeatHandlers)
	}
}

// signalHTTPServerStarted signals that the HTTP server has started
func (e *ECU) signalHTTPServerStarted() {
	e.triggerEvent("http-server", ComponentStarted, e.httpStartHandlers)
	e.triggerEvent("http-server", ComponentStarted, e.componentHandlers["http-server"])
}

// signalHTTPServerStopped signals that the HTTP server has stopped
func (e *ECU) signalHTTPServerStopped() {
	e.triggerEvent("http-server", ComponentStopped, e.httpStopHandlers)
	e.triggerEvent("http-server", ComponentStopped, e.componentHandlers["http-server"])
}

// HTTPServer returns the registered HTTP server
func (e *ECU) HTTPServer() web.Server {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.httpServer
}

// RegisterCache registers a cache instance with ECU
func (e *ECU) RegisterCache(c cache.Cache) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cache = c
}

// Cache returns the registered cache instance
func (e *ECU) Cache() cache.Cache {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.cache
}

// RegisterMetrics registers a metrics instance with ECU
func (e *ECU) RegisterMetrics(m *prometheus.Metrics) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.metrics = m
}

// wrappedServer wraps a web.Server to signal ECU on start/stop
type wrappedServer struct {
	web.Server
	ecu *ECU
}

// Start starts the server and signals ECU
func (w *wrappedServer) Start() error {
	err := w.Server.Start()
	if err == nil {
		// Signal ECU that server started
		w.ecu.triggerEvent("http-server", ComponentStarted, w.ecu.httpStartHandlers)
		w.ecu.triggerEvent("http-server", ComponentStarted, w.ecu.componentHandlers["http-server"])
	}
	return err
}

// Stop stops the server and signals ECU
func (w *wrappedServer) Stop() error {
	// Signal ECU that server is stopping
	w.ecu.triggerEvent("http-server", ComponentStopped, w.ecu.httpStopHandlers)
	w.ecu.triggerEvent("http-server", ComponentStopped, w.ecu.componentHandlers["http-server"])
	return w.Server.Stop()
}

