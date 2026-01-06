package ecu

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// ShutdownHook represents a function to be called during shutdown
type ShutdownHook func(ctx context.Context) error

// ShutdownPhase represents the phase of shutdown
type ShutdownPhase int

const (
	// ShutdownPhasePreStop is called before stopping services
	ShutdownPhasePreStop ShutdownPhase = iota
	// ShutdownPhaseStop is the main stop phase
	ShutdownPhaseStop
	// ShutdownPhasePostStop is called after services are stopped
	ShutdownPhasePostStop
)

// ShutdownCoordinator manages graceful shutdown of all services
type ShutdownCoordinator struct {
	hooks map[ShutdownPhase][]ShutdownHook
	mu    sync.RWMutex
}

// newShutdownCoordinator creates a new shutdown coordinator
func newShutdownCoordinator() *ShutdownCoordinator {
	return &ShutdownCoordinator{
		hooks: make(map[ShutdownPhase][]ShutdownHook),
	}
}

// RegisterHook registers a shutdown hook for a specific phase
func (sc *ShutdownCoordinator) RegisterHook(phase ShutdownPhase, hook ShutdownHook) {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	sc.hooks[phase] = append(sc.hooks[phase], hook)
}

// Shutdown executes all registered shutdown hooks in phases
func (sc *ShutdownCoordinator) Shutdown(ctx context.Context) error {
	phases := []ShutdownPhase{
		ShutdownPhasePreStop,
		ShutdownPhaseStop,
		ShutdownPhasePostStop,
	}

	var collectedErrors []error
	for _, phase := range phases {
		if err := sc.executePhase(ctx, phase); err != nil {
			collectedErrors = append(collectedErrors, fmt.Errorf("phase %d: %w", phase, err))
			// Continue to next phase even if current phase has errors
		}
	}

	if len(collectedErrors) > 0 {
		return fmt.Errorf("shutdown errors: %v", collectedErrors)
	}

	return nil
}

// executePhase executes all hooks for a specific phase in parallel
func (sc *ShutdownCoordinator) executePhase(ctx context.Context, phase ShutdownPhase) error {
	sc.mu.RLock()
	hooks := sc.hooks[phase]
	sc.mu.RUnlock()

	if len(hooks) == 0 {
		return nil
	}

	// Execute hooks in parallel with WaitGroup
	var wg sync.WaitGroup
	errChan := make(chan error, len(hooks))

	for i, hook := range hooks {
		wg.Add(1)
		go func(idx int, h ShutdownHook) {
			defer wg.Done()
			if err := h(ctx); err != nil {
				errChan <- fmt.Errorf("hook %d: %w", idx, err)
			}
		}(i, hook)
	}

	// Wait for all hooks to complete or context cancellation
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		close(errChan)
	case <-ctx.Done():
		// Context cancelled, collect whatever errors we have
		close(errChan)
		return fmt.Errorf("phase cancelled: %w", ctx.Err())
	}

	// Collect all errors
	var errors []error
	for err := range errChan {
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return fmt.Errorf("phase errors: %v", errors)
	}

	return nil
}

// ECU methods for shutdown coordination

// RegisterShutdownHook registers a shutdown hook with ECU
func (e *ECU) RegisterShutdownHook(phase ShutdownPhase, hook ShutdownHook) {
	if e.shutdownCoordinator == nil {
		e.mu.Lock()
		if e.shutdownCoordinator == nil {
			e.shutdownCoordinator = newShutdownCoordinator()
		}
		e.mu.Unlock()
	}
	e.shutdownCoordinator.RegisterHook(phase, hook)
}

// Shutdown performs graceful shutdown of all ECU-managed components
func (e *ECU) Shutdown(ctx context.Context) error {
	startTime := time.Now()

	// Set timeout if not already set
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
	}

	if e.logger != nil {
		e.logger.Info("Starting ECU shutdown")
	}

	// Stop heartbeat first
	e.StopHeartbeat()

	// Execute shutdown hooks if registered
	if e.shutdownCoordinator != nil {
		if err := e.shutdownCoordinator.Shutdown(ctx); err != nil {
			if e.logger != nil {
				e.logger.Error("Shutdown hooks failed", "error", err)
			}
			// Continue with remaining shutdown steps
		}
	}

	// Stop HTTP server
	if e.httpServer != nil {
		if err := e.httpServer.Stop(); err != nil {
			if e.logger != nil {
				e.logger.Error("HTTP server stop failed", "error", err)
			}
			// Continue with remaining shutdown
		}
	}

	// Close cache
	if e.cache != nil {
		if err := e.cache.Clear(ctx); err != nil {
			if e.logger != nil {
				e.logger.Error("Cache clear failed", "error", err)
			}
		}
	}

	duration := time.Since(startTime)
	if e.logger != nil {
		e.logger.Info("ECU shutdown complete", "duration", duration)
	}

	return nil
}

// DefaultShutdownHooks registers default shutdown hooks for common patterns
func (e *ECU) DefaultShutdownHooks() {
	// PreStop: Mark services as stopping
	e.RegisterShutdownHook(ShutdownPhasePreStop, func(ctx context.Context) error {
		if e.serviceRegistry != nil {
			for _, service := range e.serviceRegistry.List() {
				e.serviceRegistry.UpdateStatus(service.Name, ServiceStatusStopping)
			}
		}
		if e.logger != nil {
			e.logger.Info("PreStop: Marking services as stopping")
		}
		return nil
	})

	// Stop: Actual service shutdown
	e.RegisterShutdownHook(ShutdownPhaseStop, func(ctx context.Context) error {
		if e.logger != nil {
			e.logger.Info("Stop: Shutting down services")
		}
		// Services are stopped by their own Stop() methods
		return nil
	})

	// PostStop: Cleanup and finalization
	e.RegisterShutdownHook(ShutdownPhasePostStop, func(ctx context.Context) error {
		if e.serviceRegistry != nil {
			for _, service := range e.serviceRegistry.List() {
				e.serviceRegistry.UpdateStatus(service.Name, ServiceStatusStopped)
			}
		}
		if e.logger != nil {
			e.logger.Info("PostStop: Services marked as stopped")
		}
		return nil
	})
}
