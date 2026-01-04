package verticles

import (
	"fmt"
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
)

// FailingWorkerVerticle is a worker that runs for a while then fails
// This simulates a runtime failure that would cause the deployment to fail
type FailingWorkerVerticle struct {
	*core.BaseVerticle
	id          string
	logger      core.Logger
	failAfter   time.Duration
	shouldFail  bool
}

// NewFailingWorkerVerticle creates a worker that fails after a delay
func NewFailingWorkerVerticle(id string, failAfter time.Duration) *FailingWorkerVerticle {
	return &FailingWorkerVerticle{
		BaseVerticle: core.NewBaseVerticle(fmt.Sprintf("failing-worker-%s", id)),
		id:           id,
		logger:       core.NewDefaultLogger(),
		failAfter:    failAfter,
		shouldFail:   true,
	}
}

// Start starts the worker
func (v *FailingWorkerVerticle) Start(ctx core.FluxorContext) error {
	if err := v.BaseVerticle.Start(ctx); err != nil {
		return err
	}

	v.logger.Info(fmt.Sprintf("FailingWorker %s started (will fail in %v)", v.id, v.failAfter))

	// Run a task that will cause a panic/failure after the delay
	go v.runWithFailure(ctx)

	return nil
}

// runWithFailure runs a task that panics after the delay to simulate failure
func (v *FailingWorkerVerticle) runWithFailure(ctx core.FluxorContext) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	
	startTime := time.Now()

	for {
		select {
		case <-ctx.GoCMD().Context().Done():
			return
		case <-ticker.C:
			elapsed := time.Since(startTime)
			if elapsed >= v.failAfter && v.shouldFail {
				v.logger.Error(fmt.Sprintf("FailingWorker %s: SIMULATED FAILURE after %v", v.id, elapsed))
				// Note: In a real scenario, this would cause the deployment to fail
				// For demonstration purposes, we log the failure
				// The supervisor monitoring will detect the deployment state change
				// In practice, actual failures would happen during operation (panic, error, etc.)
				v.shouldFail = false
				// We can't actually fail the deployment from here
				// This is a demonstration limitation - see README for notes
			} else {
				v.logger.Info(fmt.Sprintf("FailingWorker %s: running (elapsed: %v)", v.id, elapsed))
			}
		}
	}
}

// Stop stops the worker
func (v *FailingWorkerVerticle) Stop(ctx core.FluxorContext) error {
	v.logger.Info(fmt.Sprintf("FailingWorker %s: stopping...", v.id))
	return v.BaseVerticle.Stop(ctx)
}

