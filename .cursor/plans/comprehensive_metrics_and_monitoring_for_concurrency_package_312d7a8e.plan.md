---
name: Comprehensive Metrics and Monitoring for Concurrency Package
overview: Add comprehensive metrics and monitoring capabilities to the concurrency package, including execution time, wait time, throughput, latency percentiles, error rates, and backpressure events. Integrate with Prometheus and provide an optional metrics collector interface for flexibility.
todos: []
---

#Comprehensive Metrics and Monitoring for Concurrency Package

## Overview

Add comprehensive metrics and monitoring to `pkg/core/concurrency` package for Executor and WorkerPool, including:

- Task execution metrics (duration, wait time, throughput)
- Queue metrics (length, utilization, backpressure events)
- Worker metrics (utilization, idle time, active workers)
- Error metrics (error rates, error types)
- Latency percentiles (P50, P95, P99)
- Integration with Prometheus
- Optional metrics collector interface

## Implementation Plan

### Phase 1: Enhanced Stats Structures

**Files**: `executor.go`, `workerpool.go`

1. **Extend ExecutorStats**

- Add execution time metrics (average, min, max, percentiles)
- Add wait time metrics (time tasks spend in queue)
- Add throughput metrics (tasks/second)
- Add error rate metrics
- Add worker utilization percentage

2. **Extend WorkerPoolStats**

- Same enhancements as ExecutorStats
- Add worker-specific metrics

### Phase 2: Metrics Collection Infrastructure

**Files**: `metrics.go` (new), `executor_impl.go`, `workerpool_impl.go`

1. **Create Metrics Collector Interface**

- `MetricsCollector` interface for pluggable metrics collection
- Methods: `RecordTaskSubmitted()`, `RecordTaskCompleted()`, `RecordTaskFailed()`, etc.
- Support for custom collectors

2. **Internal Metrics Tracking**

- Track execution times per task
- Track wait times (queue time)
- Track error counts by type
- Use atomic operations for thread-safety
- Use efficient data structures (ring buffers for recent metrics)

3. **Metrics Calculation**

- Calculate percentiles (P50, P95, P99) for execution time
- Calculate average execution time
- Calculate throughput (tasks/second)
- Calculate worker utilization

### Phase 3: Prometheus Integration

**Files**: `prometheus_metrics.go` (new), `pkg/observability/prometheus/metrics.go`

1. **Add Concurrency Metrics to Prometheus**

- `fluxor_executor_tasks_total` - Counter with labels (status: submitted/completed/failed/rejected)
- `fluxor_executor_task_duration_seconds` - Histogram for execution time
- `fluxor_executor_task_wait_seconds` - Histogram for queue wait time
- `fluxor_executor_queue_length` - Gauge for current queue length
- `fluxor_executor_queue_utilization` - Gauge for queue utilization %
- `fluxor_executor_worker_utilization` - Gauge for worker utilization %
- `fluxor_executor_throughput_tasks_per_second` - Gauge for throughput
- Similar metrics for WorkerPool

2. **Prometheus Metrics Collector**

- Implement `MetricsCollector` interface using Prometheus metrics
- Auto-register with existing Prometheus metrics system
- Support labels for executor/pool identification

### Phase 4: Real-time Metrics Updates

**Files**: `executor_impl.go`, `workerpool_impl.go`

1. **Track Execution Times**

- Record start time when task is received from queue
- Record execution start time
- Calculate wait time (queue time)
- Calculate execution time
- Update metrics atomically

2. **Track Error Rates**

- Count errors by type
- Track error rate over time windows
- Include in stats

3. **Calculate Throughput**

- Track tasks completed per time window
- Calculate rolling average throughput
- Update periodically

### Phase 5: Metrics Collector Interface

**Files**: `metrics.go` (new)

1. **MetricsCollector Interface**
   ```go
                     type MetricsCollector interface {
                         RecordTaskSubmitted(executorID string)
                         RecordTaskCompleted(executorID string, duration, waitTime time.Duration)
                         RecordTaskFailed(executorID string, err error, duration, waitTime time.Duration)
                         RecordTaskRejected(executorID string, reason string)
                         RecordQueueLength(executorID string, length int)
                         RecordWorkerUtilization(executorID string, utilization float64)
                     }
   ```




2. **NoOpMetricsCollector**

- Default no-op implementation (zero overhead when disabled)

3. **PrometheusMetricsCollector**

- Prometheus implementation

4. **Configurable Metrics**

- Allow enabling/disabling metrics collection
- Configurable sampling rate for high-throughput scenarios
- Configurable metric retention

## Detailed Implementation

### 1. Enhanced Stats Structures

**File**: `pkg/core/concurrency/executor.go`

```go
type ExecutorStats struct {
    // Existing fields
    QueuedTasks      int64
    ActiveWorkers    int
    CompletedTasks   int64
    RejectedTasks    int64
    QueueCapacity    int
    QueueUtilization float64
    
    // New fields
    ExecutionTimeAvg    time.Duration
    ExecutionTimeMin    time.Duration
    ExecutionTimeMax    time.Duration
    ExecutionTimeP50    time.Duration
    ExecutionTimeP95    time.Duration
    ExecutionTimeP99    time.Duration
    WaitTimeAvg         time.Duration
    WaitTimeMax         time.Duration
    Throughput          float64 // tasks/second
    ErrorRate           float64 // errors per task
    WorkerUtilization   float64 // percentage
    LastUpdated         time.Time
}
```



### 2. Metrics Collection

**File**: `pkg/core/concurrency/metrics.go` (new)

- MetricsCollector interface
- NoOpMetricsCollector implementation
- Internal metrics tracking structures
- Percentile calculation utilities

### 3. Prometheus Integration

**File**: `pkg/core/concurrency/prometheus_metrics.go` (new)

- PrometheusMetricsCollector implementation
- Metric registration with Prometheus
- Integration with existing metrics system

**File**: `pkg/observability/prometheus/metrics.go`

- Add concurrency metrics to existing Metrics struct
- Register new metrics

### 4. Executor/WorkerPool Updates

**Files**: `executor_impl.go`, `workerpool_impl.go`

- Add metrics collector field
- Track execution times in worker loops
- Calculate and update stats
- Integrate metrics collection calls

## Metrics to Track

### Executor Metrics

1. **Task Metrics**

- Tasks submitted (counter)
- Tasks completed (counter)
- Tasks failed (counter with error type)
- Tasks rejected (counter with reason)

2. **Performance Metrics**

- Execution time (histogram: avg, min, max, P50, P95, P99)
- Wait time (histogram: time in queue)
- Throughput (gauge: tasks/second)

3. **Queue Metrics**

- Queue length (gauge)
- Queue utilization (gauge: percentage)
- Backpressure events (counter)

4. **Worker Metrics**

- Active workers (gauge)
- Worker utilization (gauge: percentage)
- Worker idle time (histogram)

### WorkerPool Metrics

- Same as Executor metrics
- Additional pool-specific labels

## Prometheus Metric Names

- `fluxor_executor_tasks_total{executor_id, status}`
- `fluxor_executor_task_duration_seconds{executor_id, percentile}`
- `fluxor_executor_task_wait_seconds{executor_id}`
- `fluxor_executor_queue_length{executor_id}`
- `fluxor_executor_queue_utilization{executor_id}`
- `fluxor_executor_worker_utilization{executor_id}`
- `fluxor_executor_throughput_tasks_per_second{executor_id}`
- `fluxor_workerpool_*` (same pattern for WorkerPool)

## Configuration

**File**: `executor.go`, `workerpool.go`

```go
type ExecutorConfig struct {
    Workers   int
    QueueSize int
    Metrics   *MetricsConfig // Optional metrics configuration
}

type MetricsConfig struct {
    Enabled      bool
    Collector    MetricsCollector
    SampleRate   float64 // 0.0-1.0, for high-throughput scenarios
    Percentiles  []float64 // e.g., []float64{0.5, 0.95, 0.99}
}
```



## Usage Example

```go
// Create executor with metrics
config := ExecutorConfig{
    Workers:   10,
    QueueSize: 1000,
    Metrics: &MetricsConfig{
        Enabled: true,
        Collector: prometheus.NewExecutorMetricsCollector("my-executor"),
    },
}
executor := NewExecutor(ctx, config)

// Stats now include comprehensive metrics
stats := executor.Stats()
fmt.Printf("P95 latency: %v\n", stats.ExecutionTimeP95)
fmt.Printf("Throughput: %.2f tasks/sec\n", stats.Throughput)
fmt.Printf("Error rate: %.2f%%\n", stats.ErrorRate*100)
```



## Performance Considerations

1. **Low Overhead**

- Metrics collection uses atomic operations
- Optional sampling for high-throughput scenarios
- No-op collector when metrics disabled

2. **Efficient Storage**

- Use ring buffers for recent execution times
- Calculate percentiles on-demand or periodically
- Limit metric history to recent window

3. **Thread Safety**

- All metrics use atomic operations
- No locks in hot paths
- Safe concurrent access

## Testing

1. **Unit Tests**

- Test metrics collection
- Test percentile calculations
- Test Prometheus integration