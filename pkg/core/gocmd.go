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

	// UndeployVerticle undeploys a verticle
	UndeployVerticle(deploymentID string) error

	// DeploymentCount returns the number of deployed verticles
	DeploymentCount() int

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
	eventBus    EventBus
	deployments map[DeploymentID]*Deployment
	mu          sync.RWMutex
	rootCtx     context.Context    // renamed from 'ctx' for clarity: this is the root context.Context
	rootCancel  context.CancelFunc // renamed from 'cancel' for clarity
	logger      Logger
	closed      bool // tracks if Close() has been called
}

// GoCMDOptions configures GoCMD construction.
type GoCMDOptions struct {
	// EventBusFactory allows swapping the default in-memory EventBus with a custom implementation
	// (e.g., a clustered EventBus backed by NATS).
	//
	// The factory is called after the GoCMD struct is created so implementations can reference GoCMD.
	EventBusFactory func(ctx context.Context, gocmd GoCMD) (EventBus, error)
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
	g := &gocmd{
		deployments: make(map[DeploymentID]*Deployment),
		rootCtx:     rootCtx,
		rootCancel:  rootCancel,
		logger:      NewDefaultLogger(),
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

	dep := NewDeployment(deploymentID, verticle, fluxorCtx)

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
	case <-time.After(30 * time.Second):
		return string(deploymentID), fmt.Errorf("start timeout for deployment %s", deploymentID)
	}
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

	// Send stop command
	reply := make(chan error, 1)
	select {
	case dep.cmdChan <- deploymentCmd{action: "stop", reply: reply, ctx: g.rootCtx}:
		// Command sent
	case <-g.rootCtx.Done():
		return g.rootCtx.Err()
	}

	// Wait for stop result
	select {
	case err := <-reply:
		if err != nil {
			return err
		}
	case <-time.After(30 * time.Second):
		return fmt.Errorf("stop timeout for deployment %s", deploymentID)
	}

	// Remove from map
	g.mu.Lock()
	delete(g.deployments, DeploymentID(deploymentID))
	g.mu.Unlock()

	// Send undeploy command (cleanup)
	undeployReply := make(chan error, 1)
	select {
	case dep.cmdChan <- deploymentCmd{action: "undeploy", reply: undeployReply, ctx: g.rootCtx}:
		select {
		case <-undeployReply:
			// Wait for cleanup
		case <-time.After(5 * time.Second):
			// Timeout, but continue
		}
	case <-time.After(5 * time.Second):
		// Timeout, but continue
	}

	return nil
}

// DeploymentCount returns the number of deployed verticles
func (g *gocmd) DeploymentCount() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.deployments)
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

	g.rootCancel()

	// Stop all deployments
	var wg sync.WaitGroup
	for _, dep := range deployments {
		wg.Add(1)
		go func(d *Deployment) {
			defer wg.Done()
			// Send stop command
			reply := make(chan error, 1)
			select {
			case d.cmdChan <- deploymentCmd{action: "stop", reply: reply, ctx: g.rootCtx}:
				select {
				case <-reply:
					// Wait for stop
				case <-time.After(5 * time.Second):
					// Timeout
				}
			case <-time.After(5 * time.Second):
				// Timeout
			}

			// Send undeploy command
			undeployReply := make(chan error, 1)
			select {
			case d.cmdChan <- deploymentCmd{action: "undeploy", reply: undeployReply, ctx: g.rootCtx}:
				select {
				case <-undeployReply:
					// Wait for cleanup
				case <-time.After(5 * time.Second):
					// Timeout
				}
			case <-time.After(5 * time.Second):
				// Timeout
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
		// All stops completed
	case <-time.After(10 * time.Second):
		g.logger.Info("Some deployments did not stop within timeout during Close()")
	}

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
