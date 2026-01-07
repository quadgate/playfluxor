package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
	natssrv "github.com/nats-io/nats-server/v2/server"

	"github.com/quadgatefoundation/fluxor/examples/fluxor-project/api-gateway/verticles"
)

func main() {
	logger := core.NewDefaultLogger()
	logger.Info("Starting api-gateway with embedded NATS server...")

	// Start embedded NATS server
	natsServer, natsURL, err := startEmbeddedNATSServer()
	if err != nil {
		log.Fatalf("Failed to start embedded NATS server: %v", err)
	}
	defer func() {
		logger.Info("Shutting down embedded NATS server...")
		natsServer.Shutdown()
		logger.Info("Embedded NATS server stopped")
	}()

	logger.Info(fmt.Sprintf("Embedded NATS server started at: %s", natsURL))

	// Create app with EventBusFactory that uses embedded NATS server
	app, err := entrypoint.NewMainVerticleWithOptions("config.json", entrypoint.MainVerticleOptions{
		EventBusFactory: func(ctx context.Context, gocmd core.GoCMD, cfg map[string]any) (core.EventBus, error) {
			// Use embedded NATS server URL instead of config
			natsCfg, _ := cfg["nats"].(map[string]any)
			prefix, _ := natsCfg["prefix"].(string)
			if prefix == "" {
				prefix = "fluxor.demo"
			}
			return core.NewClusterEventBusJetStream(ctx, gocmd, core.ClusterJetStreamConfig{
				URL:     natsURL, // Use embedded server URL
				Prefix:  prefix,
				Service: "api-gateway",
			})
		},
	})
	if err != nil {
		log.Fatalf("Failed to create app: %v", err)
	}

	// Deploy verticle
	_, err = app.DeployVerticle(verticles.NewApiGatewayVerticle())
	if err != nil {
		log.Fatalf("Failed to deploy verticle: %v", err)
	}

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start app in goroutine
	startErr := make(chan error, 1)
	go func() {
		if err := app.Start(); err != nil {
			startErr <- err
		}
	}()

	// Wait for signal or error
	select {
	case sig := <-sigChan:
		logger.Info(fmt.Sprintf("Received signal: %v, shutting down...", sig))
		if err := app.Stop(); err != nil {
			logger.Error(fmt.Sprintf("Error stopping app: %v", err))
		}
	case err := <-startErr:
		log.Fatalf("App failed to start: %v", err)
	}
}

// startEmbeddedNATSServer starts an embedded NATS server and returns the server instance and URL
func startEmbeddedNATSServer() (*natssrv.Server, string, error) {
	// Use random port (-1) or check for NATS_PORT env var
	port := -1
	if portStr := os.Getenv("NATS_PORT"); portStr != "" {
		var p int
		if _, err := fmt.Sscanf(portStr, "%d", &p); err == nil && p > 0 {
			port = p
		}
	}

	opts := &natssrv.Options{
		Port:      port,
		Host:      "127.0.0.1",
		JetStream: true, // Enable JetStream for ClusterEventBusJetStream
	}

	server, err := natssrv.NewServer(opts)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create NATS server: %w", err)
	}

	// Start server in goroutine
	go server.Start()

	// Wait for server to be ready
	if !server.ReadyForConnections(10 * time.Second) {
		server.Shutdown()
		return nil, "", fmt.Errorf("NATS server failed to start within timeout")
	}

	// Get the actual URL (handles random port assignment)
	url := server.ClientURL()
	return server, url, nil
}
