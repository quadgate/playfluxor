// Copyright (c) 2024-2026 Fluxor Framework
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

package core

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/fluxorio/fluxor/pkg/core/failfast"
)

// DeploymentID is a unique identifier for a deployment
type DeploymentID string

// DeploymentState represents the lifecycle state of a deployed verticle.
//
// This acts as a state machine with the following states and valid transitions:
//
//	State Machine Diagram:
//
//	PENDING (initial state)
//	  ├─> DEPLOYING (when Start() begins)
//	  ├─> FAILED (on failed Start())
//	  └─> UNDEPLOYED (during shutdown/Close())
//
//	DEPLOYING
//	  ├─> RUNNING (on successful Start())
//	  └─> FAILED (on failed Start())
//
//	RUNNING
//	  └─> STOPPING (on UndeployVerticle())
//
//	STOPPING
//	  └─> STOPPED (after Stop() completes)
//
//	STOPPED
//	  └─> UNDEPLOYED (final cleanup)
//
//	FAILED
//	  └─> UNDEPLOYED (final cleanup)
//
// Invalid transitions are prevented by validation checks and will panic (fail-fast).
type DeploymentState string

const (
	// StatePending is the initial state when a verticle is being deployed.
	// Transitions: DEPLOYING, FAILED, or UNDEPLOYED (shutdown)
	StatePending DeploymentState = "PENDING"

	// StateDeploying indicates the verticle Start() is in progress.
	// Transitions: RUNNING (success), FAILED (failure)
	StateDeploying DeploymentState = "DEPLOYING"

	// StateRunning indicates the verticle has successfully started and is running.
	// Transitions: STOPPING (on undeploy)
	StateRunning DeploymentState = "RUNNING"

	// StateStopping indicates the verticle is being stopped.
	// Transitions: STOPPED (after Stop() completes)
	StateStopping DeploymentState = "STOPPING"

	// StateStopped indicates the verticle has been stopped.
	// Transitions: UNDEPLOYED (final cleanup)
	StateStopped DeploymentState = "STOPPED"

	// StateFailed indicates the verticle failed to start.
	// This is a terminal state.
	// Transitions: UNDEPLOYED (final cleanup)
	StateFailed DeploymentState = "FAILED"

	// StateUndeployed indicates the deployment has been fully cleaned up.
	// This is a terminal state.
	// No further transitions allowed.
	StateUndeployed DeploymentState = "UNDEPLOYED"
)

// deploymentCmd represents a command sent to the deployment event loop
type deploymentCmd struct {
	action string // "start", "stop", "undeploy"
	err    error
	reply  chan<- error    // optional reply channel
	ctx    context.Context // for cancellation
}

// Deployment represents a deployed verticle instance with a state machine.
//
// Lifecycle (State Machine):
//   - Created in PENDING state (initial state)
//   - Transitions to DEPLOYING when Start() begins
//   - Transitions to RUNNING on successful Start()
//   - Transitions to FAILED on failed Start() (terminal state)
//   - Transitions to STOPPING on UndeployVerticle() or Close()
//   - Transitions to STOPPED after Stop() completes
//   - Transitions to UNDEPLOYED during final cleanup (terminal state)
//
// State transitions are handled by a single event loop goroutine (race-free).
// State reads use atomic.Value for lock-free access.
type Deployment struct {
	ID        DeploymentID
	Verticle  Verticle
	fluxorCtx FluxorContext

	// Hybrid: Atomic for reads, channel for transitions
	state   atomic.Value       // stores DeploymentState (lock-free reads)
	cmdChan chan deploymentCmd // channel for state transitions (race-free)

	err           error
	mu            sync.RWMutex  // protects err + other fields
	done          chan struct{} // closed when event loop exits
	cmdChanClosed sync.Once     // ensures cmdChan is closed only once
}

// NewDeployment creates a new Deployment instance
func NewDeployment(id DeploymentID, verticle Verticle, fluxorCtx FluxorContext) *Deployment {
	dep := &Deployment{
		ID:        id,
		Verticle:  verticle,
		fluxorCtx: fluxorCtx,
		cmdChan:   make(chan deploymentCmd, 1),
		done:      make(chan struct{}),
	}
	dep.state.Store(StatePending) // Initialize state
	return dep
}

// State returns the current deployment state (lock-free read)
func (d *Deployment) State() DeploymentState {
	if v := d.state.Load(); v != nil {
		return v.(DeploymentState)
	}
	return StatePending
}

// setState sets the deployment state with validation (called from event loop only)
func (d *Deployment) setState(newState DeploymentState) {
	oldState := d.State()
	if !IsValidTransition(oldState, newState) {
		failfast.If(false, "invalid state transition: %s → %s for deployment %s",
			oldState, newState, d.ID)
	}
	d.state.Store(newState)
}

// Error returns the deployment error (thread-safe)
func (d *Deployment) Error() error {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.err
}

// SetError sets the deployment error (thread-safe)
func (d *Deployment) SetError(err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.err = err
}

// IsValidTransition validates if a state transition is allowed
// This function is exported for testing purposes
func IsValidTransition(from, to DeploymentState) bool {
	// UNDEPLOYED is a terminal state - no transitions allowed from it
	if from == StateUndeployed {
		return false
	}

	valid := map[DeploymentState][]DeploymentState{
		StatePending:   {StateDeploying, StateFailed, StateUndeployed},
		StateDeploying: {StateRunning, StateFailed},
		StateRunning:   {StateStopping},
		StateStopping:  {StateStopped},
		StateStopped:   {StateUndeployed},
		StateFailed:    {StateUndeployed},
	}
	allowed, exists := valid[from]
	if !exists {
		return false
	}
	for _, s := range allowed {
		if s == to {
			return true
		}
	}
	return false
}

// startEventLoop starts the deployment event loop (single goroutine handles all transitions)
func (d *Deployment) startEventLoop() {
	go func() {
		defer close(d.done)
		for cmd := range d.cmdChan {
			// Check context cancellation before processing command
			if cmd.ctx != nil {
				select {
				case <-cmd.ctx.Done():
					if cmd.reply != nil {
						cmd.reply <- cmd.ctx.Err()
					}
					continue
				default:
				}
			}

			currentState := d.State()

			switch cmd.action {
			case "start":
				if !IsValidTransition(currentState, StateDeploying) {
					if cmd.reply != nil {
						cmd.reply <- fmt.Errorf("invalid transition: %s → DEPLOYING", currentState)
					}
					continue
				}
				d.setState(StateDeploying)
				// Reply immediately to avoid timeout for blocking Start() operations
				// Start() may block (e.g., server.Start()), so we don't wait for it
				if cmd.reply != nil {
					cmd.reply <- nil
				}
				// Start verticle in goroutine to allow blocking operations
				go func() {
					err := d.Verticle.Start(d.fluxorCtx)
					if err != nil {
						d.setState(StateFailed)
						d.SetError(err)
					} else {
						d.setState(StateRunning)
					}
				}()

			case "stop":
				if !IsValidTransition(currentState, StateStopping) {
					if cmd.reply != nil {
						cmd.reply <- fmt.Errorf("invalid transition: %s → STOPPING", currentState)
					}
					continue
				}
				d.setState(StateStopping)
				err := d.Verticle.Stop(d.fluxorCtx)
				if err != nil {
					d.SetError(err)
				}
				d.setState(StateStopped)
				if cmd.reply != nil {
					cmd.reply <- err
				}

			case "undeploy":
				// Handle different states for undeploy
				switch currentState {
				case StateRunning:
					// Must stop first before undeploying
					d.setState(StateStopping)
					err := d.Verticle.Stop(d.fluxorCtx)
					if err != nil {
						d.SetError(err)
					}
					d.setState(StateStopped)
					// Fall through to cleanup

				case StateStopped, StateFailed:
					// Can proceed directly to cleanup
					// These states are valid for undeploy

				case StateUndeployed:
					// Already undeployed, just return success
					if cmd.reply != nil {
						cmd.reply <- nil
					}
					return

				default:
					// Invalid state for undeploy (e.g., PENDING, DEPLOYING, STOPPING)
					if cmd.reply != nil {
						cmd.reply <- fmt.Errorf("cannot undeploy from state: %s", currentState)
					}
					continue
				}

				// Final cleanup - transition to UNDEPLOYED
				// At this point state should be STOPPED or FAILED
				if !IsValidTransition(d.State(), StateUndeployed) {
					if cmd.reply != nil {
						cmd.reply <- fmt.Errorf("invalid transition: %s → UNDEPLOYED", d.State())
					}
					continue
				}
				d.setState(StateUndeployed)
				// Safely close cmdChan using sync.Once to prevent race conditions
				d.cmdChanClosed.Do(func() {
					close(d.cmdChan)
				})
				if cmd.reply != nil {
					cmd.reply <- nil
				}
				return // exit event loop
			}
		}
	}()
}
