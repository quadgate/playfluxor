// Copyright (c) 2024-2028 Fluxor Framework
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

package concurrency

import "context"

// NewExecutorWithMetrics creates a new Executor and automatically registers it
// with the dashboard metrics registry for metrics collection.
//
// This is a convenience function that combines executor creation with metrics registration.
// The executor will appear in dashboard metrics with the provided ID.
//
// Example:
//
//	executor := concurrency.NewExecutorWithMetrics(
//	    ctx.GoCMD().Context(),
//	    "queue-processor",  // ID for metrics
//	    concurrency.DefaultExecutorConfig(),
//	)
//	// Executor is automatically registered and will appear in dashboard metrics
func NewExecutorWithMetrics(ctx context.Context, id string, config ExecutorConfig) Executor {
	executor := NewExecutor(ctx, config)
	if id != "" && executor != nil {
		RegisterExecutor(id, executor)
	}
	return executor
}

// NewWorkerPoolWithMetrics creates a new WorkerPool and automatically registers it
// with the dashboard metrics registry for metrics collection.
//
// This is a convenience function that combines worker pool creation with metrics registration.
// The worker pool will appear in dashboard metrics with the provided ID.
//
// Example:
//
//	pool := concurrency.NewWorkerPoolWithMetrics(
//	    ctx.GoCMD().Context(),
//	    "image-processor",  // ID for metrics
//	    concurrency.DefaultWorkerPoolConfig(),
//	)
//	if err := pool.Start(); err != nil {
//	    // handle error
//	}
//	// Worker pool is automatically registered and will appear in dashboard metrics
func NewWorkerPoolWithMetrics(ctx context.Context, id string, config WorkerPoolConfig) WorkerPool {
	pool := NewWorkerPool(ctx, config)
	if id != "" && pool != nil {
		RegisterWorkerPool(id, pool)
	}
	return pool
}
