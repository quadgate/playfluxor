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

import (
	"sync"
	"time"
)

// ExecutorMetrics represents metrics for an executor
type ExecutorMetrics struct {
	ID                string  `json:"id"`
	QueuedTasks       int64   `json:"queuedTasks"`
	QueueUtilization  float64 `json:"queueUtilization"`
	Throughput        float64 `json:"throughput"` // Tasks per second (simplified - based on completed tasks)
	WorkerUtilization float64 `json:"workerUtilization"`
	CompletedTasks    int64   `json:"completedTasks"`
	RejectedTasks     int64   `json:"rejectedTasks"`
}

// WorkerPoolMetrics represents metrics for a worker pool
type WorkerPoolMetrics struct {
	ID                string  `json:"id"`
	QueuedTasks       int64   `json:"queuedTasks"`
	QueueUtilization  float64 `json:"queueUtilization"`
	Throughput        float64 `json:"throughput"`
	WorkerUtilization float64 `json:"workerUtilization"`
	CompletedTasks    int64   `json:"completedTasks"`
	RejectedTasks     int64   `json:"rejectedTasks"`
}

// DashboardMetrics represents all dashboard metrics
type DashboardMetrics struct {
	Executors   []ExecutorMetrics   `json:"executors"`
	WorkerPools []WorkerPoolMetrics `json:"workerPools"`
	Timestamp   time.Time           `json:"timestamp"`
}

// executorEntry represents a registered executor
type executorEntry struct {
	id       string
	executor Executor
}

// workerPoolEntry represents a registered worker pool
type workerPoolEntry struct {
	id   string
	pool WorkerPool
}

// dashboardRegistry is a global registry for tracking executors and worker pools
type dashboardRegistry struct {
	mu          sync.RWMutex
	executors   map[string]*executorEntry
	workerPools map[string]*workerPoolEntry
	startTime   time.Time // Track start time for throughput calculation
}

var (
	registry = &dashboardRegistry{
		executors:   make(map[string]*executorEntry),
		workerPools: make(map[string]*workerPoolEntry),
		startTime:   time.Now(),
	}
)

// RegisterExecutor registers an executor with the dashboard registry
func RegisterExecutor(id string, executor Executor) {
	if id == "" || executor == nil {
		return
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.executors[id] = &executorEntry{
		id:       id,
		executor: executor,
	}
}

// UnregisterExecutor removes an executor from the dashboard registry
func UnregisterExecutor(id string) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	delete(registry.executors, id)
}

// RegisterWorkerPool registers a worker pool with the dashboard registry
func RegisterWorkerPool(id string, pool WorkerPool) {
	if id == "" || pool == nil {
		return
	}
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.workerPools[id] = &workerPoolEntry{
		id:   id,
		pool: pool,
	}
}

// UnregisterWorkerPool removes a worker pool from the dashboard registry
func UnregisterWorkerPool(id string) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	delete(registry.workerPools, id)
}

// GetDashboardMetrics collects metrics from all registered executors and worker pools
func GetDashboardMetrics() DashboardMetrics {
	registry.mu.RLock()
	executorEntries := make([]*executorEntry, 0, len(registry.executors))
	for _, entry := range registry.executors {
		executorEntries = append(executorEntries, entry)
	}
	poolEntries := make([]*workerPoolEntry, 0, len(registry.workerPools))
	for _, entry := range registry.workerPools {
		poolEntries = append(poolEntries, entry)
	}
	registry.mu.RUnlock()

	executorMetrics := make([]ExecutorMetrics, 0, len(executorEntries))
	workerPoolMetrics := make([]WorkerPoolMetrics, 0, len(poolEntries))

	// Calculate elapsed time for throughput
	elapsed := time.Since(registry.startTime).Seconds()
	if elapsed < 1.0 {
		elapsed = 1.0 // Avoid division by zero
	}

	// Collect executor metrics
	for _, entry := range executorEntries {
		stats := entry.executor.Stats()
		throughput := float64(stats.CompletedTasks) / elapsed

		// Worker utilization: For executor, we assume all workers are active if queue is not empty
		// This is a simplification - real implementation would track active workers
		workerUtilization := 0.0
		if stats.QueuedTasks > 0 {
			workerUtilization = 100.0 // Simplified: assume workers are busy if queue has tasks
		} else if stats.QueueCapacity > 0 {
			workerUtilization = float64(stats.ActiveWorkers) / float64(stats.QueueCapacity) * 100.0
		}

		executorMetrics = append(executorMetrics, ExecutorMetrics{
			ID:                entry.id,
			QueuedTasks:       stats.QueuedTasks,
			QueueUtilization:  stats.QueueUtilization,
			Throughput:        throughput,
			WorkerUtilization: workerUtilization,
			CompletedTasks:    stats.CompletedTasks,
			RejectedTasks:     stats.RejectedTasks,
		})
	}

	// Collect worker pool metrics
	for _, entry := range poolEntries {
		stats := entry.pool.Stats()
		throughput := float64(stats.CompletedTasks) / elapsed

		// Worker utilization: similar calculation for worker pools
		workerUtilization := 0.0
		if stats.QueuedTasks > 0 {
			workerUtilization = 100.0 // Workers are busy if queue has tasks
		} else if stats.CompletedTasks > 0 {
			workerUtilization = 50.0 // Workers are partially utilized
		}

		workerPoolMetrics = append(workerPoolMetrics, WorkerPoolMetrics{
			ID:                entry.id,
			QueuedTasks:       stats.QueuedTasks,
			QueueUtilization:  stats.QueueUtilization,
			Throughput:        throughput,
			WorkerUtilization: workerUtilization,
			CompletedTasks:    stats.CompletedTasks,
			RejectedTasks:     stats.RejectedTasks,
		})
	}

	return DashboardMetrics{
		Executors:   executorMetrics,
		WorkerPools: workerPoolMetrics,
		Timestamp:   time.Now(),
	}
}
