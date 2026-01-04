package main

import (
	"fmt"
	"time"

	"github.com/fluxorio/fluxor/examples/supervisor-basic/verticles"
	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
)

func main() {
	logger := core.NewDefaultLogger()
	logger.Info("Starting Supervisor Basic Example...")

	// Create MainVerticle
	app, err := entrypoint.NewMainVerticle("")
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to create MainVerticle: %v", err))
		return
	}

	// Create supervisor with 3 worker children
	supervisor := core.NewSupervisor(core.SupervisorSpec{
		Strategy: core.RestartStrategyOneForOne,
		Config: core.RestartConfig{
			MaxRestarts: 5,
			Within:      10 * time.Second,
		},
		Children: []core.ChildSpec{
			{
				ID: "worker1",
				Factory: func() core.Verticle {
					return verticles.NewWorkerVerticle("1")
				},
				Restart: core.RestartPermanent,
			},
			{
				ID: "worker2",
				Factory: func() core.Verticle {
					return verticles.NewWorkerVerticle("2")
				},
				Restart: core.RestartPermanent,
			},
			{
				ID: "worker3",
				Factory: func() core.Verticle {
					return verticles.NewWorkerVerticle("3")
				},
				Restart: core.RestartPermanent,
			},
		},
	})

	// Deploy supervisor
	logger.Info("Deploying supervisor with 3 workers...")
	_, err = app.DeployVerticle(supervisor)
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to deploy supervisor: %v", err))
		return
	}
	logger.Info("Supervisor deployed successfully")

	// Start application
	logger.Info("Starting application...")
	if err := app.Start(); err != nil {
		logger.Error(fmt.Sprintf("Failed to start application: %v", err))
		return
	}

	logger.Info("✅ Supervisor Basic Example is running")
	logger.Info("   - 3 workers are supervised")
	logger.Info("   - Workers will log heartbeats every 5 seconds")
	logger.Info("   - Press Ctrl+C to stop")
}

