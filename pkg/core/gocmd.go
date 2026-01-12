package core

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/fluxorio/fluxor/pkg/core/failfast"
)

// GoCMD is the main entry point for the Fluxor runtime
type GoCMD interface {
	// EventBus returns the event bus
	EventBus() EventBus

	// DeployVerticle deploys a verticle
	DeployVerticle(verticle Verticle) (string, error)

	// DeployService deploys a service (convenience method for BaseService)
	// Services are verticles, so this is equivalent to DeployVerticle but provides
	// a more semantic API for service deployment
	DeployService(service *BaseService) (string, error)

	// UndeployVerticle undeploys a verticle
	UndeployVerticle(deploymentID string) error

	// DeploymentCount returns the number of deployed verticles
	DeploymentCount() int

	// GetDeploymentState returns the state of a deployment
	GetDeploymentState(deploymentID string) (DeploymentState, error)

	// GetDeploymentDiagnostic returns detailed diagnostic info for a deployment
	GetDeploymentDiagnostic(deploymentID string) (*DeploymentDiagnostic, error)

	// GetSystemDiagnostic returns overall system diagnostic information
	GetSystemDiagnostic() *SystemDiagnostic

	// GetAllDeploymentDiagnostics returns diagnostics for all deployments
	GetAllDeploymentDiagnostics() []DeploymentDiagnostic

	// Close closes the GoCMD instance
	Close() error

	// Context returns the root context
	Context() context.Context
}

// gocmd implements GoCMD
//
// Ownership and lifecycle:
//   - gocmd owns the EventBus instance (created in constructor, closed in Close())
//   - gocmd owns all deployment records
//   - gocmd owns the root context (rootCtx) and its cancel function
//
// Note: EventBus has a back-reference to GoCMD (circular dependency) to create
// FluxorContext for message handlers. This is intentional and doesn't cause
// memory leaks since both are cleaned up together in Close().
type gocmd struct {
	eventBus     EventBus
	deployments  map[DeploymentID]*Deployment
	mu           sync.RWMutex
	rootCtx      context.Context    // renamed from 'ctx' for clarity: this is the root context.Context
	rootCancel   context.CancelFunc // renamed from 'cancel' for clarity
	logger       Logger
	closed       bool          // tracks if Close() has been called
	startTimeout time.Duration // timeout for verticle Start() method
}

// GoCMDOptions configures GoCMD construction.
type GoCMDOptions struct {
	// EventBusFactory allows swapping the default in-memory EventBus with a custom implementation
	// (e.g., a clustered EventBus backed by NATS).
	//
	// The factory is called after the GoCMD struct is created so implementations can reference GoCMD.
	EventBusFactory func(ctx context.Context, gocmd GoCMD) (EventBus, error)

	// StartTimeout is the timeout for verticle Start() method during deployment.
	// Default: 60 seconds. Must be positive.
	// If zero or negative, defaults to 60 seconds.
	StartTimeout time.Duration
}

// DeploymentState and Deployment types are now in pkg/core/deployment.go
// This file uses the new Deployment type with hybrid state machine (atomic + channel)

// NewGoCMD creates a new GoCMD instance
func NewGoCMD(ctx context.Context) GoCMD {
	gx, err := NewGoCMDWithOptions(ctx, GoCMDOptions{})
	failfast.Err(err) // Fail-fast: default construction should not fail.
	return gx
}

// NewGoCMDWithOptions creates a new GoCMD instance with configurable EventBus.
//
// The provided ctx becomes the parent of the root context. When the parent is
// cancelled, the GoCMD instance will also be cancelled.
func NewGoCMDWithOptions(ctx context.Context, opts GoCMDOptions) (GoCMD, error) {
	rootCtx, rootCancel := context.WithCancel(ctx)

	// Set default start timeout if not configured or invalid
	startTimeout := opts.StartTimeout
	if startTimeout <= 0 {
		startTimeout = 60 * time.Second
	}

	g := &gocmd{
		deployments:  make(map[DeploymentID]*Deployment),
		rootCtx:      rootCtx,
		rootCancel:   rootCancel,
		logger:       NewDefaultLogger(),
		startTimeout: startTimeout,
	}

	if opts.EventBusFactory != nil {
		bus, err := opts.EventBusFactory(rootCtx, g)
		if err != nil {
			rootCancel()
			return nil, err
		}
		g.eventBus = bus
		return g, nil
	}

	// Default: in-memory EventBus.
	g.eventBus = NewEventBus(rootCtx, g)
	return g, nil
}

func (g *gocmd) EventBus() EventBus {
	return g.eventBus
}

func (g *gocmd) DeployVerticle(verticle Verticle) (string, error) {
	// Fail-fast: validate verticle immediately
	if err := ValidateVerticle(verticle); err != nil {
		return "", err
	}

	deploymentID := DeploymentID(generateDeploymentID())
	fluxorCtx := newFluxorContext(g.rootCtx, g)

	dep := NewDeployment(deploymentID, verticle, fluxorCtx, g.startTimeout)

	// Start event loop
	dep.startEventLoop()

	// Add to map
	g.mu.Lock()
	g.deployments[deploymentID] = dep
	g.mu.Unlock()

	// Send start command
	reply := make(chan error, 1)
	select {
	case dep.cmdChan <- deploymentCmd{action: "start", reply: reply, ctx: g.rootCtx}:
		// Command sent
	case <-g.rootCtx.Done():
		return "", g.rootCtx.Err()
	}

	// Wait for start result
	select {
	case err := <-reply:
		if err != nil {
			// Remove from map on failure
			g.mu.Lock()
			delete(g.deployments, deploymentID)
			g.mu.Unlock()
			g.logger.Error(fmt.Sprintf("verticle start failed for deployment %s: %v", deploymentID, err))
			return string(deploymentID), err
		}
		return string(deploymentID), nil
	case <-time.After(g.startTimeout):
		// Clear error message explaining the timeout cause
		timeoutErr := fmt.Errorf("start timeout after %v for deployment %s: verticle Start() method did not complete within the timeout period. This usually means Start() is blocking on a long-running operation (e.g., network call, file I/O, or server startup). Consider moving blocking operations to background goroutines", g.startTimeout, deploymentID)
		g.logger.Error(fmt.Sprintf("Deployment timeout: %v", timeoutErr))
		// Remove from map on timeout
		g.mu.Lock()
		delete(g.deployments, deploymentID)
		g.mu.Unlock()
		return string(deploymentID), timeoutErr
	}
}

func (g *gocmd) DeployService(service *BaseService) (string, error) {
	// Fail-fast: validate service immediately
	if service == nil {
		return "", &EventBusError{Code: "INVALID_INPUT", Message: "service cannot be nil"}
	}

	// Services are verticles (BaseService extends BaseVerticle)
	// Deploy as verticle - services use the same deployment mechanism
	return g.DeployVerticle(service)
}

func (g *gocmd) UndeployVerticle(deploymentID string) error {
	// Fail-fast: validate deployment ID
	if deploymentID == "" {
		return &EventBusError{Code: "INVALID_DEPLOYMENT_ID", Message: "deployment ID cannot be empty"}
	}

	g.mu.RLock()
	dep, exists := g.deployments[DeploymentID(deploymentID)]
	g.mu.RUnlock()

	if !exists {
		return &EventBusError{Code: "DEPLOYMENT_NOT_FOUND", Message: "Deployment not found: " + deploymentID}
	}

	// Send undeploy command (will handle stop if needed)
	// The undeploy action in event loop will automatically stop if RUNNING
	undeployReply := make(chan error, 1)
	select {
	case dep.cmdChan <- deploymentCmd{action: "undeploy", reply: undeployReply, ctx: g.rootCtx}:
		// Command sent, wait for result
		select {
		case err := <-undeployReply:
			if err != nil {
				return err
			}
		case <-time.After(35 * time.Second):
			// Timeout (30s for stop + 5s buffer)
			// Continue to remove from map even on timeout
		}
	case <-g.rootCtx.Done():
		return g.rootCtx.Err()
	case <-time.After(5 * time.Second):
		// Channel might be closed or blocked, continue to cleanup
	}

	// Remove from map AFTER undeploy completes (or times out)
	g.mu.Lock()
	delete(g.deployments, DeploymentID(deploymentID))
	g.mu.Unlock()

	return nil
}

// DeploymentCount returns the number of deployed verticles
func (g *gocmd) DeploymentCount() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.deployments)
}

// GetDeploymentState returns the state of a deployment
func (g *gocmd) GetDeploymentState(deploymentID string) (DeploymentState, error) {
	if deploymentID == "" {
		return StatePending, &EventBusError{Code: "INVALID_DEPLOYMENT_ID", Message: "deployment ID cannot be empty"}
	}

	g.mu.RLock()
	dep, exists := g.deployments[DeploymentID(deploymentID)]
	g.mu.RUnlock()

	if !exists {
		return StatePending, &EventBusError{Code: "DEPLOYMENT_NOT_FOUND", Message: "Deployment not found: " + deploymentID}
	}

	return dep.State(), nil
}

// GetDeploymentDiagnostic returns detailed diagnostic info for a deployment
func (g *gocmd) GetDeploymentDiagnostic(deploymentID string) (*DeploymentDiagnostic, error) {
	if deploymentID == "" {
		return nil, &EventBusError{Code: "INVALID_DEPLOYMENT_ID", Message: "deployment ID cannot be empty"}
	}

	g.mu.RLock()
	dep, exists := g.deployments[DeploymentID(deploymentID)]
	g.mu.RUnlock()

	if !exists {
		return nil, &EventBusError{Code: "DEPLOYMENT_NOT_FOUND", Message: "Deployment not found: " + deploymentID}
	}

	return dep.GetDiagnostic(), nil
}

// GetSystemDiagnostic returns overall system diagnostic information
func (g *gocmd) GetSystemDiagnostic() *SystemDiagnostic {
	g.mu.RLock()
	deployments := make([]*Deployment, 0, len(g.deployments))
	for _, dep := range g.deployments {
		deployments = append(deployments, dep)
	}
	startTimeout := g.startTimeout
	g.mu.RUnlock()

	// Collect diagnostics
	diagnostics := make([]DeploymentDiagnostic, 0, len(deployments))
	deploymentsByState := make(map[DeploymentState]int)

	for _, dep := range deployments {
		diag := dep.GetDiagnostic()
		diagnostics = append(diagnostics, *diag)

		state := dep.State()
		deploymentsByState[state]++
	}

	// Calculate health status
	healthStatus := HealthStatusHealthy
	failedCount := deploymentsByState[StateFailed]
	stoppingCount := deploymentsByState[StateStopping]

	if failedCount > 0 {
		healthStatus = HealthStatusUnhealthy
	} else if stoppingCount > 0 {
		healthStatus = HealthStatusDegraded
	}

	return &SystemDiagnostic{
		Timestamp:          time.Now(),
		TotalDeployments:   len(deployments),
		DeploymentsByState: deploymentsByState,
		StartTimeout:       startTimeout,
		HealthStatus:       healthStatus,
		DeploymentDetails:  diagnostics,
	}
}

// GetAllDeploymentDiagnostics returns diagnostics for all deployments
func (g *gocmd) GetAllDeploymentDiagnostics() []DeploymentDiagnostic {
	g.mu.RLock()
	deployments := make([]*Deployment, 0, len(g.deployments))
	for _, dep := range g.deployments {
		deployments = append(deployments, dep)
	}
	g.mu.RUnlock()

	diagnostics := make([]DeploymentDiagnostic, 0, len(deployments))
	for _, dep := range deployments {
		diag := dep.GetDiagnostic()
		diagnostics = append(diagnostics, *diag)
	}

	return diagnostics
}

// Close gracefully shuts down the GoCMD instance.
//
// Shutdown order:
//  1. Undeploy all verticles (calls Stop on each)
//  2. Cancel the root context (signals all children to stop)
//  3. Close the EventBus (which also cancels its internal context - intentionally
//     redundant as defense-in-depth since EventBus.ctx is a child of rootCtx)
func (g *gocmd) Close() error {
	g.mu.Lock()
	// Check if already closed to avoid double-close deadlock
	if g.closed {
		g.mu.Unlock()
		return nil
	}
	g.closed = true
	deployments := make([]*Deployment, 0, len(g.deployments))
	for _, dep := range g.deployments {
		deployments = append(deployments, dep)
	}
	// Remove all from map immediately
	for id := range g.deployments {
		delete(g.deployments, id)
	}
	g.mu.Unlock()

	// Undeploy all deployments BEFORE canceling context
	// The undeploy action will automatically stop if RUNNING
	var wg sync.WaitGroup
	for _, dep := range deployments {
		wg.Add(1)
		go func(d *Deployment) {
			defer wg.Done()
			// Send undeploy command (will handle stop if needed)
			undeployReply := make(chan error, 1)
			select {
			case d.cmdChan <- deploymentCmd{action: "undeploy", reply: undeployReply, ctx: g.rootCtx}:
				select {
				case <-undeployReply:
					// Wait for cleanup
				case <-time.After(35 * time.Second):
					// Timeout (30s for stop + 5s buffer)
				}
			case <-time.After(5 * time.Second):
				// Channel might be closed or blocked, continue
			}
		}(dep)
	}

	// Wait for all with timeout
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		// All undeploys completed
	case <-time.After(40 * time.Second):
		// Increased timeout to match undeploy timeout
		g.logger.Info("Some deployments did not undeploy within timeout during Close()")
	}

	// Cancel root context after undeploy attempts
	g.rootCancel()

	// Close EventBus (its internal cancel is redundant but kept for defense-in-depth)
	return g.eventBus.Close()
}

// Context returns the root context.Context for this GoCMD instance.
// This context is cancelled when Close() is called.
func (g *gocmd) Context() context.Context {
	return g.rootCtx
}

// generateDeploymentID generates a unique deployment ID
func generateDeploymentID() string {
	return fmt.Sprintf("deployment.%s", generateUUID())
}
