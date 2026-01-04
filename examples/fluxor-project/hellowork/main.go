package main

import (
	"context"
	"fmt"
	"os"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
)

func main() {
	logger := core.NewLoggerWithFileName()
	logger.Info("Starting fluxor runtime...")

	// Create runtime with NATS EventBus (same as all-in-one)
	app, err := entrypoint.NewMainVerticleWithOptions("config.json", entrypoint.MainVerticleOptions{
		EventBusFactory: func(ctx context.Context, gocmd core.GoCMD, cfg map[string]any) (core.EventBus, error) {
			natsCfg, _ := cfg["nats"].(map[string]any)
			url, _ := natsCfg["url"].(string)
			prefix, _ := natsCfg["prefix"].(string)
			eventBus, err := core.NewClusterEventBusJetStream(ctx, gocmd, core.ClusterJetStreamConfig{
				URL:     url,
				Prefix:  prefix,
				Service: "fluxor",
			})
			if err == nil {
				core.Info(fmt.Sprintf("Connecting to NATS: %s (prefix: %s)", url, prefix))
			}
			return eventBus, err
		},
	})
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to create runtime: %v", err))
		os.Exit(1)
	}

	// Deploy FlowListenerVerticle
	logger.Info("Deploying FlowListenerVerticle...")
	_, err = app.DeployVerticle(NewFlowListenerVerticle())
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to deploy FlowListenerVerticle: %v", err))
		os.Exit(1)
	}
	logger.Info("FlowListenerVerticle deployed successfully")

	// Start application
	logger.Info("Starting application...")
	if err := app.Start(); err != nil {
		logger.Error(fmt.Sprintf("Failed to start application: %v", err))
		os.Exit(1)
	}

	logger.Info("Fluxor runtime started successfully - listening to flow events")
}
