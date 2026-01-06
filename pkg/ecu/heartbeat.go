package ecu

import (
	"time"
)

// startHeartbeat starts the heartbeat ticker
// Internal method - use StartHeartbeat() for public API
func (e *ECU) startHeartbeat() error {
	e.heartbeatMu.Lock()
	defer e.heartbeatMu.Unlock()

	if e.heartbeatStarted {
		return nil // Already started
	}

	// Check if heartbeat is enabled
	e.mu.RLock()
	enabled := e.config.EnableHeartbeat
	interval := e.config.HeartbeatInterval
	e.mu.RUnlock()

	if !enabled {
		return nil // Heartbeat disabled
	}

	if interval <= 0 {
		interval = 10 * time.Second // Default interval
	}

	// Create ticker
	e.heartbeatTicker = time.NewTicker(interval)
	e.heartbeatStarted = true

	// Get GoCMD context for cancellation
	ctx := e.gocmd.Context()

	// Start heartbeat goroutine
	go func() {
		for {
			select {
			case <-e.heartbeatTicker.C:
				// Emit heartbeat event to handlers
				e.emitHeartbeatEvent()
				// Publish heartbeat to EventBus
				e.publishHeartbeatToEventBus()
				// Check for missed component heartbeats
				e.checkMissedHeartbeats()
			case <-e.heartbeatStop:
				return
			case <-ctx.Done():
				// Stop heartbeat when context is cancelled
				e.stopHeartbeat()
				return
			}
		}
	}()

	return nil
}

// stopHeartbeat stops the heartbeat ticker
// Internal method - use StopHeartbeat() for public API
func (e *ECU) stopHeartbeat() {
	e.heartbeatMu.Lock()
	defer e.heartbeatMu.Unlock()

	if !e.heartbeatStarted {
		return // Already stopped
	}

	if e.heartbeatTicker != nil {
		e.heartbeatTicker.Stop()
		e.heartbeatTicker = nil
	}

	close(e.heartbeatStop)
	e.heartbeatStop = make(chan struct{})
	e.heartbeatStarted = false
}

// sendHeartbeat updates the last heartbeat timestamp for a component
// Internal method - use SendHeartbeat() for public API
func (e *ECU) sendHeartbeat(componentName string) {
	e.heartbeatMu.Lock()
	defer e.heartbeatMu.Unlock()

	e.componentHeartbeats[componentName] = time.Now()
}

// checkMissedHeartbeats checks for components that missed their heartbeats
func (e *ECU) checkMissedHeartbeats() {
	e.heartbeatMu.RLock()
	componentHeartbeats := make(map[string]time.Time)
	for k, v := range e.componentHeartbeats {
		componentHeartbeats[k] = v
	}

	e.mu.RLock()
	interval := e.config.HeartbeatInterval
	e.mu.RUnlock()

	if interval <= 0 {
		interval = 10 * time.Second
	}

	threshold := 3 * interval // Miss heartbeat if no heartbeat for 3 intervals
	now := time.Now()
	e.heartbeatMu.RUnlock()

	// Check each component
	for componentName, lastHeartbeat := range componentHeartbeats {
		if now.Sub(lastHeartbeat) > threshold {
			// Component missed heartbeat
			e.emitEvent(componentName, ComponentHeartbeatMissed)
		}
	}
}

// emitHeartbeatEvent emits a heartbeat event to registered handlers
func (e *ECU) emitHeartbeatEvent() {
	// Emit heartbeat event for ECU itself (component name "ecu")
	e.emitEvent("ecu", ComponentHeartbeat)
}

// publishHeartbeatToEventBus publishes a heartbeat message to EventBus
func (e *ECU) publishHeartbeatToEventBus() {
	e.mu.RLock()
	address := e.config.HeartbeatEventBusAddress
	e.mu.RUnlock()

	if address == "" {
		address = "ecu.heartbeat" // Default address
	}

	eventBus := e.EventBus()
	if eventBus == nil {
		return // No EventBus available
	}

	// Create heartbeat event
	event := HeartbeatEvent{
		Timestamp:     time.Now(),
		ComponentName: "", // Empty for ECU heartbeat
		ECUAlive:      true,
	}

	// Publish to EventBus (EventBus will auto-encode to JSON)
	_ = eventBus.Publish(address, event)
}
