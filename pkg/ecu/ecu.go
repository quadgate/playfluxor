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
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/web"
)

// ComponentEvent represents an event type for components
type ComponentEvent string

const (
	ComponentEventStarted ComponentEvent = "started"
	ComponentEventStopped ComponentEvent = "stopped"
)

// Config holds ECU configuration
type Config struct {
	HTTPAddr                string
	HeartbeatEventBusAddress string
	HeartbeatInterval       time.Duration
}

// DefaultConfig returns default ECU configuration
func DefaultConfig() *Config {
	return &Config{
		HTTPAddr:                ":8080",
		HeartbeatEventBusAddress: "ecu.heartbeat",
		HeartbeatInterval:       5 * time.Second,
	}
}

// HeartbeatEvent represents a heartbeat event
type HeartbeatEvent struct {
	ECUAlive  bool
	Timestamp time.Time
}

// ECU represents the Execution Control Unit (control plane)
type ECU struct {
	config            *Config
	gocmd             core.GoCMD
	eventBus          core.EventBus
	httpServer        web.Server
	heartbeatHandlers []func(string, ComponentEvent)
	httpStartHandlers []func(string, ComponentEvent)
	httpStopHandlers  []func(string, ComponentEvent)
	componentHandlers map[string][]func(string, ComponentEvent)
	heartbeatTicker   *time.Ticker
	stopHeartbeat     chan struct{}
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
		config:            config,
		gocmd:             gocmd,
		componentHandlers: make(map[string][]func(string, ComponentEvent)),
		stopHeartbeat:     make(chan struct{}),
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

// CreateHTTPServer creates an HTTP server wrapped to signal ECU
func (e *ECU) CreateHTTPServer(gocmd core.GoCMD) (web.Server, error) {
	server := web.NewServer(gocmd, e.config.HTTPAddr)

	// Wrap the server to signal ECU on start/stop
	wrappedServer := &wrappedServer{
		Server: server,
		ecu:    e,
	}

	return wrappedServer, nil
}

// RegisterHTTPServer registers an HTTP server with ECU
func (e *ECU) RegisterHTTPServer(server web.Server) {
	e.httpServer = server
}

// Wire wires components together
func (e *ECU) Wire() error {
	// Trigger HTTP server start event if server exists
	if e.httpServer != nil {
		e.triggerEvent("http-server", ComponentEventStarted, e.httpStartHandlers)
		e.triggerEvent("http-server", ComponentEventStarted, e.componentHandlers["http-server"])
	}
	return nil
}

// StartHeartbeat starts the heartbeat system
func (e *ECU) StartHeartbeat() error {
	e.heartbeatTicker = time.NewTicker(e.config.HeartbeatInterval)
	go func() {
		for {
			select {
			case <-e.heartbeatTicker.C:
				// Send heartbeat event
				event := HeartbeatEvent{
					ECUAlive:  true,
					Timestamp: time.Now(),
				}
				if e.eventBus != nil {
					// Send via event bus if available
					_ = e.eventBus.Send(e.config.HeartbeatEventBusAddress, event)
				}
				// Trigger heartbeat handlers
				for _, handler := range e.heartbeatHandlers {
					handler("ecu", ComponentEventStarted)
				}
			case <-e.stopHeartbeat:
				return
			}
		}
	}()
	return nil
}

// StopHeartbeat stops the heartbeat system
func (e *ECU) StopHeartbeat() {
	if e.heartbeatTicker != nil {
		e.heartbeatTicker.Stop()
		close(e.stopHeartbeat)
	}
}

// SendHeartbeat sends a heartbeat for a component
func (e *ECU) SendHeartbeat(componentName string) {
	event := HeartbeatEvent{
		ECUAlive:  true,
		Timestamp: time.Now(),
	}
	if e.eventBus != nil {
		_ = e.eventBus.Send(e.config.HeartbeatEventBusAddress, event)
	}
	for _, handler := range e.heartbeatHandlers {
		handler(componentName, ComponentEventStarted)
	}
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
		w.ecu.triggerEvent("http-server", ComponentEventStarted, w.ecu.httpStartHandlers)
		w.ecu.triggerEvent("http-server", ComponentEventStarted, w.ecu.componentHandlers["http-server"])
	}
	return err
}

// Stop stops the server and signals ECU
func (w *wrappedServer) Stop() error {
	// Signal ECU that server is stopping
	w.ecu.triggerEvent("http-server", ComponentEventStopped, w.ecu.httpStopHandlers)
	w.ecu.triggerEvent("http-server", ComponentEventStopped, w.ecu.componentHandlers["http-server"])
	return w.Server.Stop()
}

