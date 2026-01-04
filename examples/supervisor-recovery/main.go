package main

import (
	"fmt"
	"time"

	"github.com/fluxorio/fluxor/examples/supervisor-recovery/verticles"
	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
)

func main() {
	logger := core.NewDefaultLogger()
	logger.Info("Starting Supervisor Recovery Example...")
	logger.Info("")
	logger.Info("This example demonstrates:")
	logger.Info("  - Restart frequency limits (MaxRestarts, Within)")
	logger.Info("  - Supervisor handling of excessive failures")
	logger.Info("  - How restart limits prevent restart loops")
	logger.Info("")

	// Create MainVerticle
	app, err := entrypoint.NewMainVerticle("")
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to create MainVerticle: %v", err))
		return
	}

	// Supervisor with restrictive restart limits
	logger.Info("Deploying Supervisor with restart limits (MaxRestarts: 3, Within: 10s)...")
	supervisor := core.NewSupervisor(core.SupervisorSpec{
		Strategy: core.RestartStrategyOneForOne,
		Config: core.RestartConfig{
			MaxRestarts: 3,              // Only 3 restarts allowed
			Within:      10 * time.Second, // Within 10 seconds
		},
		Children: []core.ChildSpec{
			{
				ID: "unstable-worker",
				Factory: func() core.Verticle {
					return verticles.NewUnstableWorkerVerticle("1", 2*time.Second)
				},
				Restart: core.RestartPermanent,
			},
		},
	})

	_, err = app.DeployVerticle(supervisor)
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to deploy supervisor: %v", err))
		return
	}
	logger.Info("Supervisor deployed")
	logger.Info("")

	// Start application
	logger.Info("Starting application...")
	if err := app.Start(); err != nil {
		logger.Error(fmt.Sprintf("Failed to start application: %v", err))
		return
	}

	logger.Info("✅ Supervisor Recovery Example is running")
	logger.Info("   - Supervisor with restart limits: MaxRestarts=3, Within=10s")
	logger.Info("   - Unstable worker that fails every 2 seconds")
	logger.Info("   - After 3 failures in 10 seconds, restart limit is exceeded")
	logger.Info("   - Note: Workers log simulated failures but don't actually crash")
	logger.Info("   - See README.md for details on restart limit behavior")
	logger.Info("   - Press Ctrl+C to stop")
}

