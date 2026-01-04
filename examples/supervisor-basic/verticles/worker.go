package verticles

import (
	"fmt"
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
)

// WorkerVerticle is a simple worker that runs continuously
type WorkerVerticle struct {
	*core.BaseVerticle
	id     string
	logger core.Logger
	done   chan struct{}
}

// NewWorkerVerticle creates a new worker verticle
func NewWorkerVerticle(id string) *WorkerVerticle {
	return &WorkerVerticle{
		BaseVerticle: core.NewBaseVerticle(fmt.Sprintf("worker-%s", id)),
		id:           id,
		logger:       core.NewDefaultLogger(),
		done:         make(chan struct{}),
	}
}

// Start starts the worker
func (v *WorkerVerticle) Start(ctx core.FluxorContext) error {
	if err := v.BaseVerticle.Start(ctx); err != nil {
		return err
	}

	v.logger.Info(fmt.Sprintf("Worker %s started successfully", v.id))

	// Run a simple periodic task to show the worker is alive
	go v.runPeriodicTask(ctx)

	return nil
}

// runPeriodicTask runs a periodic task to demonstrate the worker is running
func (v *WorkerVerticle) runPeriodicTask(ctx core.FluxorContext) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.GoCMD().Context().Done():
			v.logger.Info(fmt.Sprintf("Worker %s: context cancelled, stopping", v.id))
			return
		case <-v.done:
			v.logger.Info(fmt.Sprintf("Worker %s: stop signal received", v.id))
			return
		case <-ticker.C:
			v.logger.Info(fmt.Sprintf("Worker %s: heartbeat - still running", v.id))
		}
	}
}

// Stop stops the worker
func (v *WorkerVerticle) Stop(ctx core.FluxorContext) error {
	v.logger.Info(fmt.Sprintf("Worker %s: stopping...", v.id))
	close(v.done)
	return v.BaseVerticle.Stop(ctx)
}

