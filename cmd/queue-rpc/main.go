package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/fluxorio/fluxor/pkg/cache"
	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
	"github.com/fluxorio/fluxor/pkg/queue"
)

// QueueRPCServerVerticle listens to RPC requests from queue_ha_core
type QueueRPCServerVerticle struct {
	*core.BaseVerticle
	queueComp *queue.QueueComponent
	cache     cache.Cache
	server    *queue.RPCServer
}

func NewQueueRPCServerVerticle() *QueueRPCServerVerticle {
	return &QueueRPCServerVerticle{
		BaseVerticle: core.NewBaseVerticle("queue-rpc-server"),
	}
}

func (v *QueueRPCServerVerticle) Start(ctx core.FluxorContext) error {
	// Call base Start first to setup event loop
	if err := v.BaseVerticle.Start(ctx); err != nil {
		return err
	}

	logger := core.NewDefaultLogger()
	logger.Info("QueueRPCServerVerticle Started")

	// Setup cache
	v.cache = cache.NewMemoryCache()

	// Pre-populate cache with some test data
	testCtx := context.Background()
	testData := map[string][]byte{
		"user:123":  []byte(`{"id": 123, "name": "John Doe", "email": "john@example.com"}`),
		"config:app": []byte(`{"app_name": "fluxor", "version": "1.0.0"}`),
		"data:test": []byte(`{"key": "test", "value": "test_data"}`),
	}

	for key, data := range testData {
		if err := v.cache.Set(testCtx, key, data, 10*time.Minute); err != nil {
			logger.Error(fmt.Sprintf("Failed to set cache for %s: %v", key, err))
		} else {
			logger.Info(fmt.Sprintf("Pre-populated cache: %s", key))
		}
	}

	// Setup RabbitMQ connection
	queueConfig := queue.DefaultConfig()
	queueConfig.Host = getEnv("RABBITMQ_HOST", "localhost")
	queueConfig.Port = 5672
	queueConfig.Username = getEnv("RABBITMQ_USER", "guest")
	queueConfig.Password = getEnv("RABBITMQ_PASS", "guest")

	v.queueComp = queue.NewQueueComponent(queueConfig)
	if err := v.queueComp.Start(ctx); err != nil {
		return fmt.Errorf("failed to start queue component: %w", err)
	}

	// Create RPC server
	conn := v.queueComp.Connection()
	requestQueue := "queue_ha_core"
	server, err := queue.NewRPCServer(conn, v.cache, requestQueue)
	if err != nil {
		return fmt.Errorf("failed to create RPC server: %w", err)
	}
	v.server = server

	// Start consuming requests
	go func() {
		serverCtx := context.Background()
		if err := server.Start(serverCtx); err != nil {
			logger.Error(fmt.Sprintf("RPC server error: %v", err))
		}
	}()

	logger.Info(fmt.Sprintf("RPC Server started, consuming from queue: %s", requestQueue))
	logger.Info("QueueRPCServerVerticle ready - listening to RPC requests")
	return nil
}

func (v *QueueRPCServerVerticle) Stop(ctx core.FluxorContext) error {
	logger := core.NewDefaultLogger()
	logger.Info("QueueRPCServerVerticle Stopped")

	if v.server != nil {
		if err := v.server.Close(); err != nil {
			logger.Error(fmt.Sprintf("Error closing RPC server: %v", err))
		}
	}

	if v.queueComp != nil {
		if err := v.queueComp.Stop(ctx); err != nil {
			logger.Error(fmt.Sprintf("Error stopping queue component: %v", err))
		}
	}

	return v.BaseVerticle.Stop(ctx)
}

func main() {
	logger := core.NewDefaultLogger()
	logger.Info("Starting Queue RPC runtime...")

	// Create runtime (simple, no NATS needed for this example)
	app, err := entrypoint.NewMainVerticle("")
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to create runtime: %v", err))
		os.Exit(1)
	}

	// Deploy QueueRPCServerVerticle
	logger.Info("Deploying QueueRPCServerVerticle...")
	_, err = app.DeployVerticle(NewQueueRPCServerVerticle())
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to deploy QueueRPCServerVerticle: %v", err))
		os.Exit(1)
	}
	logger.Info("QueueRPCServerVerticle deployed successfully")

	// Start application
	logger.Info("Starting application...")
	if err := app.Start(); err != nil {
		logger.Error(fmt.Sprintf("Failed to start application: %v", err))
		os.Exit(1)
	}

	logger.Info("Queue RPC runtime started successfully - listening to RPC requests on queue_ha_core")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

