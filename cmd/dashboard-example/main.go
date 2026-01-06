// Copyright (c) 2024-2026 Fluxor Framework
// All rights reserved.
//
// This source code is proprietary and confidential.
// Unauthorized copying, modification, distribution, or use of this software,
// via any medium is strictly prohibited without the express written permission
// of Fluxor Framework.
//
// This code is provided as an example for demonstration purposes only.
// Redistribution or sharing of this source code is not permitted.
//
// License: Proprietary - All Rights Reserved
// For licensing inquiries, please contact: caokhang91@gmail.com

package main

import (
	"context"
	"log"
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/core/concurrency"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
	"github.com/fluxorio/fluxor/pkg/web/dashboard"
)

func main() {
	log.Println("Starting Dashboard Example...")

	// Create MainVerticle
	app, err := entrypoint.NewMainVerticle("")
	if err != nil {
		log.Fatalf("Failed to create main verticle: %v", err)
	}

	// Deploy a test verticle that demonstrates metrics collection
	_, err = app.DeployVerticle(NewTestMetricsVerticle())
	if err != nil {
		log.Fatalf("Failed to deploy test metrics verticle: %v", err)
	}

	// Deploy dashboard verticle (reusable component)
	_, err = app.DeployVerticle(dashboard.NewDashboardVerticle())
	if err != nil {
		log.Fatalf("Failed to deploy dashboard verticle: %v", err)
	}
	log.Println("Dashboard Example is running")
	log.Println("  Dashboard: http://localhost:8080/dashboard")
	log.Println("  API Metrics: http://localhost:8080/api/dashboard/metrics")
	log.Println("  API Health: http://localhost:8080/api/dashboard/health")
	log.Println("Press Ctrl+C to shutdown")
	// Start application
	log.Println("Starting application...")
	if err := app.Start(); err != nil {
		log.Fatalf("Failed to start application: %v", err)
	}
}

// TestMetricsVerticle demonstrates how to register executors for metrics collection
// This simulates a real application verticle that uses executors
type TestMetricsVerticle struct {
	*core.BaseVerticle
	executor concurrency.Executor
}

// NewTestMetricsVerticle creates a new test metrics verticle
func NewTestMetricsVerticle() *TestMetricsVerticle {
	return &TestMetricsVerticle{
		BaseVerticle: core.NewBaseVerticle("test-metrics"),
	}
}

// Start sets up test executor with metrics collection
func (v *TestMetricsVerticle) Start(ctx core.FluxorContext) error {
	// Start base verticle first
	if err := v.BaseVerticle.Start(ctx); err != nil {
		return err
	}

	logger := core.NewDefaultLogger()
	logger.Info("TestMetricsVerticle starting...")

	// Create executor config
	executorConfig := concurrency.DefaultExecutorConfig()
	executorConfig.Workers = 5
	executorConfig.QueueSize = 100

	// Create executor with automatic metrics registration using helper function
	v.executor = concurrency.NewExecutorWithMetrics(
		ctx.GoCMD().Context(),
		"dashboard-example-executor", // ID for metrics
		executorConfig,
	)

	logger.Info("Test executor created and registered for metrics collection")

	// Submit periodic tasks to executor (executeBlocking pattern - blocking work in worker pool)
	// This is similar to Vert.x's executeBlocking: submit blocking tasks to worker pool
	// ExecuteOn hides goroutine creation (goroutine runs behind the scenes)
	v.ExecuteOn(func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.GoCMD().Context().Done():
				return
			case <-ticker.C:
				// Submit blocking task to executor (executeBlocking pattern)
				task := concurrency.TaskFunc(func(ctx context.Context) error {
					// Simulate blocking work (e.g., I/O, CPU-intensive task)
					time.Sleep(50 * time.Millisecond)
					return nil
				})
				if err := v.executor.Submit(task); err != nil {
					logger.Error("Failed to submit task: " + err.Error())
				}
			}
		}
	})

	logger.Info("TestMetricsVerticle started successfully")
	return nil
}

// Stop stops the executor
func (v *TestMetricsVerticle) Stop(ctx core.FluxorContext) error {
	logger := core.NewDefaultLogger()
	logger.Info("TestMetricsVerticle stopping...")

	// Stop executor if it exists
	if v.executor != nil {
		logger.Info("Shutting down executor...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := v.executor.Shutdown(shutdownCtx); err != nil {
			logger.Error("Error shutting down executor: " + err.Error())
		}
		concurrency.UnregisterExecutor("dashboard-example-executor")
		v.executor = nil
	}

	return v.BaseVerticle.Stop(ctx)
}

