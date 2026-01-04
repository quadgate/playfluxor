package verticles

import (
	"fmt"
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
)

// UnstableWorkerVerticle is a worker that fails repeatedly
// This is used to demonstrate restart frequency limits
type UnstableWorkerVerticle struct {
	*core.BaseVerticle
	id          string
	logger      core.Logger
	failAfter   time.Duration
	failureCount int
}

// NewUnstableWorkerVerticle creates a worker that fails repeatedly
func NewUnstableWorkerVerticle(id string, failAfter time.Duration) *UnstableWorkerVerticle {
	return &UnstableWorkerVerticle{
		BaseVerticle: core.NewBaseVerticle(fmt.Sprintf("unstable-worker-%s", id)),
		id:           id,
		logger:       core.NewDefaultLogger(),
		failAfter:    failAfter,
		failureCount: 0,
	}
}

// Start starts the worker
func (v *UnstableWorkerVerticle) Start(ctx core.FluxorContext) error {
	if err := v.BaseVerticle.Start(ctx); err != nil {
		return err
	}

	v.failureCount++
	v.logger.Info(fmt.Sprintf("UnstableWorker %s started (attempt #%d, will fail in %v)", 
		v.id, v.failureCount, v.failAfter))

	// Run a task that will log a failure after the delay
	go v.runUnstableTask(ctx)

	return nil
}

// runUnstableTask runs a task that logs failures repeatedly
func (v *UnstableWorkerVerticle) runUnstableTask(ctx core.FluxorContext) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	
	startTime := time.Now()
	failed := false

	for {
		select {
		case <-ctx.GoCMD().Context().Done():
			return
		case <-ticker.C:
			elapsed := time.Since(startTime)
			if elapsed >= v.failAfter && !failed {
				failed = true
				v.logger.Error(fmt.Sprintf("UnstableWorker %s: SIMULATED FAILURE #%d after %v", 
					v.id, v.failureCount, elapsed))
				// Note: This is a demonstration - actual failures would cause deployment state changes
				// The supervisor would detect the failure and restart
			} else if !failed {
				v.logger.Info(fmt.Sprintf("UnstableWorker %s: running (elapsed: %v, attempt: #%d)", 
					v.id, elapsed, v.failureCount))
			}
		}
	}
}

// Stop stops the worker
func (v *UnstableWorkerVerticle) Stop(ctx core.FluxorContext) error {
	v.logger.Info(fmt.Sprintf("UnstableWorker %s: stopping... (had %d start attempts)", 
		v.id, v.failureCount))
	return v.BaseVerticle.Stop(ctx)
}

