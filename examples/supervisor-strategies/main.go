package main

import (
	"fmt"
	"time"

	"github.com/fluxorio/fluxor/examples/supervisor-strategies/verticles"
	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
)

func main() {
	logger := core.NewDefaultLogger()
	logger.Info("Starting Supervisor Strategies Example...")
	logger.Info("")
	logger.Info("This example demonstrates different restart strategies:")
	logger.Info("  1. One-for-one: Only the failed child is restarted")
	logger.Info("  2. One-for-all: All children are restarted when one fails")
	logger.Info("  3. Rest-for-one: Failed child + all children after it are restarted")
	logger.Info("")

	// Create MainVerticle
	app, err := entrypoint.NewMainVerticle("")
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to create MainVerticle: %v", err))
		return
	}

	// Supervisor 1: One-for-one strategy
	logger.Info("Deploying Supervisor 1: One-for-one strategy...")
	supervisor1 := core.NewSupervisor(core.SupervisorSpec{
		Strategy: core.RestartStrategyOneForOne,
		Config: core.RestartConfig{
			MaxRestarts: 10,
			Within:      30 * time.Second,
		},
		Children: []core.ChildSpec{
			{
				ID: "worker-a",
				Factory: func() core.Verticle {
					return verticles.NewFailingWorkerVerticle("a", 5*time.Second)
				},
				Restart: core.RestartPermanent,
			},
			{
				ID: "worker-b",
				Factory: func() core.Verticle {
					return verticles.NewFailingWorkerVerticle("b", 10*time.Second)
				},
				Restart: core.RestartPermanent,
			},
			{
				ID: "worker-c",
				Factory: func() core.Verticle {
					return verticles.NewFailingWorkerVerticle("c", 15*time.Second)
				},
				Restart: core.RestartPermanent,
			},
		},
	})

	_, err = app.DeployVerticle(supervisor1)
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to deploy supervisor 1: %v", err))
		return
	}
	logger.Info("Supervisor 1 deployed (one-for-one)")

	// Supervisor 2: One-for-all strategy
	logger.Info("Deploying Supervisor 2: One-for-all strategy...")
	supervisor2 := core.NewSupervisor(core.SupervisorSpec{
		Strategy: core.RestartStrategyOneForAll,
		Config: core.RestartConfig{
			MaxRestarts: 10,
			Within:      30 * time.Second,
		},
		Children: []core.ChildSpec{
			{
				ID: "worker-x",
				Factory: func() core.Verticle {
					return verticles.NewFailingWorkerVerticle("x", 5*time.Second)
				},
				Restart: core.RestartPermanent,
			},
			{
				ID: "worker-y",
				Factory: func() core.Verticle {
					return verticles.NewFailingWorkerVerticle("y", 10*time.Second)
				},
				Restart: core.RestartPermanent,
			},
			{
				ID: "worker-z",
				Factory: func() core.Verticle {
					return verticles.NewFailingWorkerVerticle("z", 15*time.Second)
				},
				Restart: core.RestartPermanent,
			},
		},
	})

	_, err = app.DeployVerticle(supervisor2)
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to deploy supervisor 2: %v", err))
		return
	}
	logger.Info("Supervisor 2 deployed (one-for-all)")

	// Supervisor 3: Rest-for-one strategy
	logger.Info("Deploying Supervisor 3: Rest-for-one strategy...")
	supervisor3 := core.NewSupervisor(core.SupervisorSpec{
		Strategy: core.RestartStrategyRestForOne,
		Config: core.RestartConfig{
			MaxRestarts: 10,
			Within:      30 * time.Second,
		},
		Children: []core.ChildSpec{
			{
				ID: "worker-1",
				Factory: func() core.Verticle {
					return verticles.NewFailingWorkerVerticle("1", 5*time.Second)
				},
				Restart: core.RestartPermanent,
			},
			{
				ID: "worker-2",
				Factory: func() core.Verticle {
					return verticles.NewFailingWorkerVerticle("2", 10*time.Second)
				},
				Restart: core.RestartPermanent,
			},
			{
				ID: "worker-3",
				Factory: func() core.Verticle {
					return verticles.NewFailingWorkerVerticle("3", 15*time.Second)
				},
				Restart: core.RestartPermanent,
			},
		},
	})

	_, err = app.DeployVerticle(supervisor3)
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to deploy supervisor 3: %v", err))
		return
	}
	logger.Info("Supervisor 3 deployed (rest-for-one)")
	logger.Info("")

	// Start application
	logger.Info("Starting application...")
	if err := app.Start(); err != nil {
		logger.Error(fmt.Sprintf("Failed to start application: %v", err))
		return
	}

	logger.Info("✅ Supervisor Strategies Example is running")
	logger.Info("   - 3 supervisors with different restart strategies")
	logger.Info("   - Each supervisor has 3 workers")
	logger.Info("   - Note: Workers log simulated failures but don't actually crash")
	logger.Info("   - See README.md for details on restart strategy behavior")
	logger.Info("   - Press Ctrl+C to stop")
}

