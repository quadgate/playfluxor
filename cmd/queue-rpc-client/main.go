package main

import (
	"fmt"
	"os"
	"time"

	"github.com/fluxorio/fluxor/pkg/cache"
	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
	"github.com/fluxorio/fluxor/pkg/queue"
)

// QueueRPCClientVerticle demonstrates RPC client usage
type QueueRPCClientVerticle struct {
	*core.BaseVerticle
	queueComp *queue.QueueComponent
	cache     cache.Cache
	client    *queue.RPCClient
}

func NewQueueRPCClientVerticle() *QueueRPCClientVerticle {
	return &QueueRPCClientVerticle{
		BaseVerticle: core.NewBaseVerticle("queue-rpc-client"),
	}
}

func (v *QueueRPCClientVerticle) Start(ctx core.FluxorContext) error {
	// Call base Start first to setup event loop
	if err := v.BaseVerticle.Start(ctx); err != nil {
		return err
	}

	logger := core.NewDefaultLogger()
	logger.Info("QueueRPCClientVerticle Started")

	// Setup cache (not used for client, but required by RPCClient)
	v.cache = cache.NewMemoryCache()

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

	// Create RPC client
	conn := v.queueComp.Connection()
	replyQueue := "queue_reply"
	client, err := queue.NewRPCClient(conn, v.cache, replyQueue, 30*time.Second)
	if err != nil {
		return fmt.Errorf("failed to create RPC client: %w", err)
	}
	v.client = client

	logger.Info(fmt.Sprintf("RPC Client started, reply queue: %s", replyQueue))

	// Make test RPC calls
	go v.makeTestRPCCalls(ctx)

	return nil
}

func (v *QueueRPCClientVerticle) makeTestRPCCalls(ctx core.FluxorContext) {
	logger := core.NewDefaultLogger()

	// Wait a bit for server to be ready
	time.Sleep(2 * time.Second)

	// Test cache keys
	testKeys := []string{"user:123", "config:app", "data:test", "not:found"}

	for _, cacheKey := range testKeys {
		logger.Info(fmt.Sprintf("Making RPC call for cache key: %s", cacheKey))

		req := queue.RPCRequest{
			CacheKey: cacheKey,
			Data: map[string]interface{}{
				"action": "get_info",
			},
		}

		response, err := v.client.Call(ctx.Context(), "queue_ha_core", req)
		if err != nil {
			logger.Error(fmt.Sprintf("RPC call failed for %s: %v", cacheKey, err))
			continue
		}

		if response.Success {
			logger.Info(fmt.Sprintf("✅ RPC Success for %s: %s", cacheKey, string(response.Data)))
		} else {
			logger.Info(fmt.Sprintf("❌ RPC Error for %s: %s", cacheKey, response.Error))
		}

		// Wait between calls
		time.Sleep(1 * time.Second)
	}

	logger.Info("Test RPC calls completed")
}

func (v *QueueRPCClientVerticle) Stop(ctx core.FluxorContext) error {
	logger := core.NewDefaultLogger()
	logger.Info("QueueRPCClientVerticle Stopped")

	if v.client != nil {
		if err := v.client.Close(); err != nil {
			logger.Error(fmt.Sprintf("Error closing RPC client: %v", err))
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
	logger.Info("Starting Queue RPC Client...")

	// Create runtime
	app, err := entrypoint.NewMainVerticle("")
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to create runtime: %v", err))
		os.Exit(1)
	}

	// Deploy QueueRPCClientVerticle
	logger.Info("Deploying QueueRPCClientVerticle...")
	_, err = app.DeployVerticle(NewQueueRPCClientVerticle())
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to deploy QueueRPCClientVerticle: %v", err))
		os.Exit(1)
	}
	logger.Info("QueueRPCClientVerticle deployed successfully")

	// Start application
	logger.Info("Starting application...")
	if err := app.Start(); err != nil {
		logger.Error(fmt.Sprintf("Failed to start application: %v", err))
		os.Exit(1)
	}

	logger.Info("Queue RPC Client started successfully")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

