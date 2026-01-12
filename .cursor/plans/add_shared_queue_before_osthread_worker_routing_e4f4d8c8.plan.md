---
name: Add small shared queue before osthread with thread reuse
overview: "Add a small shared queue before worker assignment in the osthread ThreadPool. Tasks wait in queue until a thread is available, then dispatcher assigns to first available worker (thread reuse). Example: 3 tasks can be assigned to same thread if it's available."
todos: []
---

# Add Small Shared Queue Before OS Thread Pool with Thread Reuse

## Overview

Add a small shared queue before worker assignment in the `osthread` ThreadPool. This provides:

- **Small queue buffer** - tasks wait for available threads
- **Thread reuse** - dispatcher assigns to first available worker (not round-robin)
- **Better load balancing** - available workers get tasks first
- **Example**: 3 tasks can be assigned to the same thread if it's available

## Architecture Flow

```
Current:
Submit() → Round-robin → Worker Channel → Worker

New:
Submit() → Small Queue → Dispatcher (waits for available worker) → Worker Channel → Worker
```

**Key Change**: Dispatcher checks worker availability and assigns to first available worker (thread reuse), not round-robin.

## Implementation Plan

### 1. Update Config Structure

**File**: `pkg/core/osthread/osthread.go`

Add `SharedQueueSize` to `Config`:

- Default: Same as worker channel size (small queue)
- Configurable via `Config` struct
- Small queue - tasks wait for available threads
```go
type Config struct {
    Workers int
    QueueSize int        // Per-worker channel size
    SharedQueueSize int  // NEW: Shared queue size (default: same as QueueSize)
    Timeout time.Duration
}
```


### 2. Add Shared Queue to defaultThreadPool

**File**: `pkg/core/osthread/osthread.go`

Add fields to `defaultThreadPool` struct:

- `sharedQueue chan *taskWrapper` - Shared queue for all tasks
- `dispatcherWg sync.WaitGroup` - WaitGroup for dispatcher goroutine
- Update `QueueLength` in stats to track shared queue length
```go
type defaultThreadPool struct {
    config      Config
    workers     []*worker
    sharedQueue chan *taskWrapper  // NEW: Shared queue before routing
    ctx         context.Context
    cancel      context.CancelFunc
    running     int32
    wg          sync.WaitGroup
    dispatcherWg sync.WaitGroup    // NEW: For dispatcher goroutine
    mu          sync.RWMutex
    stats       PoolStats
    processed   int64
    failed      int64
    activeTasks int64
    roundRobin  int64
}
```


### 3. Initialize Shared Queue in NewThreadPool

**File**: `pkg/core/osthread/osthread.go`

In `NewThreadPool()`:

- Calculate `SharedQueueSize` (default: same as `QueueSize` if not specified - small queue)
- Create `sharedQueue` channel
- Keep existing worker channel creation
```go
// Calculate shared queue size (default: same as worker queue size - small queue)
sharedQueueSize := config.SharedQueueSize
if sharedQueueSize < 1 {
    sharedQueueSize = queueSize  // Same size - small queue
}

pool := &defaultThreadPool{
    // ... existing fields
    sharedQueue: make(chan *taskWrapper, sharedQueueSize),
}
```


### 4. Add Dispatcher Goroutine with Thread Reuse

**File**: `pkg/core/osthread/osthread.go`

Create `startDispatcher()` method that:

- Pulls tasks from `sharedQueue`
- **Waits for available worker** (checks worker queue length)
- Assigns to **first available worker** (thread reuse, not round-robin)
- Handles context cancellation
- Runs in separate goroutine

**Key**: Dispatcher finds first worker with available capacity, allowing thread reuse.

```go
func (p *defaultThreadPool) startDispatcher() {
    p.dispatcherWg.Add(1)
    go func() {
        defer p.dispatcherWg.Done()
        
        for {
            select {
            case wrapper, ok := <-p.sharedQueue:
                if !ok {
                    return // Queue closed
                }
                
                // Find first available worker (thread reuse)
                p.mu.RLock()
                workers := p.workers
                p.mu.RUnlock()
                
                if len(workers) == 0 {
                    // No workers - send error result
                    select {
                    case wrapper.result <- fmt.Errorf("no workers available"):
                    default:
                    }
                    continue
                }
                
                // Try to find available worker (not round-robin)
                assigned := false
                for _, worker := range workers {
                    // Check if worker has capacity (queue not full)
                    if worker.queueLength() < p.config.QueueSize {
                        if worker.submit(wrapper) {
                            assigned = true
                            break // Thread reuse: assign to first available
                        }
                    }
                }
                
                // If no worker available, try round-robin as fallback
                if !assigned {
                    workerIdx := int(atomic.AddInt64(&p.roundRobin, 1) % int64(len(workers)))
                    worker := workers[workerIdx]
                    if !worker.submit(wrapper) {
                        // All workers full - send error
                        select {
                        case wrapper.result <- fmt.Errorf("all workers busy"):
                        default:
                        }
                    }
                }
                
            case <-p.ctx.Done():
                return
            }
        }
    }()
}
```

### 5. Update Start() Method

**File**: `pkg/core/osthread/osthread.go`

In `Start()`:

- Start dispatcher goroutine before starting workers
- Ensure dispatcher is running before workers start processing
```go
func (p *defaultThreadPool) Start() error {
    // ... existing checks
    
    // Start dispatcher first
    p.startDispatcher()
    
    // Then start workers
    for i, w := range p.workers {
        // ... existing worker start logic
    }
    
    return nil
}
```


### 6. Update Submit() Method

**File**: `pkg/core/osthread/osthread.go`

Change `Submit()` to:

- Send to `sharedQueue` instead of directly to worker
- Handle backpressure from shared queue
- Return error if shared queue is full
```go
func (p *defaultThreadPool) Submit(ctx context.Context, task Task) error {
    // ... existing validation
    
    wrapper := &taskWrapper{
        task:      task,
        ctx:       ctx,
        result:    make(chan error, 1),
        startTime: time.Now(),
    }
    
    // Submit to shared queue (non-blocking for backpressure)
    select {
    case p.sharedQueue <- wrapper:
        return nil
    case <-p.ctx.Done():
        return p.ctx.Err()
    case <-ctx.Done():
        return ctx.Err()
    default:
        // Shared queue full - backpressure
        return fmt.Errorf("thread pool queue full")
    }
}
```


### 7. Update Stop() Method

**File**: `pkg/core/osthread/osthread.go`

In `Stop()`:

- Close `sharedQueue` to stop dispatcher
- Wait for dispatcher to finish
- Then close worker channels (existing logic)
```go
func (p *defaultThreadPool) Stop(ctx context.Context) error {
    // ... existing checks
    
    p.cancel()
    
    // Close shared queue first (stops dispatcher)
    close(p.sharedQueue)
    
    // Wait for dispatcher to finish
    done := make(chan struct{})
    go func() {
        p.dispatcherWg.Wait()
        close(done)
    }()
    
    select {
    case <-done:
    case <-ctx.Done():
        return fmt.Errorf("dispatcher stop timeout: %w", ctx.Err())
    }
    
    // Then close worker channels (existing logic)
    for _, w := range p.workers {
        w.close()
    }
    
    // ... existing worker wait logic
}
```


### 8. Update Stats() Method

**File**: `pkg/core/osthread/osthread.go`

Update `Stats()` to:

- Track `sharedQueue` length instead of individual worker queues
- Or track both (shared queue + sum of worker queues)
```go
func (p *defaultThreadPool) Stats() PoolStats {
    p.mu.RLock()
    defer p.mu.RUnlock()
    
    // Track shared queue length
    queueLength := len(p.sharedQueue)
    
    return PoolStats{
        Workers:     len(p.workers),
        Running:     atomic.LoadInt32(&p.running) == 1,
        QueueLength: queueLength,  // Shared queue length
        Processed:   atomic.LoadInt64(&p.processed),
        Failed:      atomic.LoadInt64(&p.failed),
        ActiveTasks: atomic.LoadInt64(&p.activeTasks),
        // ... calculate AvgLatency
    }
}
```


### 9. Update DefaultConfig()

**File**: `pkg/core/osthread/osthread.go`

Update `DefaultConfig()` to set default `SharedQueueSize`:

- Default: Same as `QueueSize` (small queue - tasks wait for threads)
```go
func DefaultConfig() Config {
    // ... existing logic
    
    queueSize := 1000
    
    return Config{
        Workers:        workers,
        QueueSize:      queueSize,
        SharedQueueSize: queueSize,  // NEW: Same size - small queue
        Timeout:        30 * time.Second,
    }
}
```


### 10. Update Tests

**File**: `pkg/core/osthread/osthread_test.go`

Update existing tests:

- `TestThreadPool_Concurrent` - verify queue behavior
- `TestThreadPool_Backpressure` - test shared queue backpressure
- Add new test: `TestThreadPool_SharedQueue` - verify queue → dispatcher → worker flow

## Benefits

- **Thread reuse** - Tasks assigned to first available worker (better utilization)
- **Small queue buffer** - Tasks wait for available threads
- **Better load balancing** - Available workers get tasks first
- **Example**: 3 tasks can be assigned to same thread if it's available
- **Backward compatible** - Same API, internal change only

## Example Behavior

With 3 workers and 3 tasks:

- Task 1 → Worker 0 (available)
- Task 2 → Worker 0 (still available, thread reuse)
- Task 3 → Worker 0 (still available, thread reuse)

Instead of round-robin:

- Task 1 → Worker 0
- Task 2 → Worker 1
- Task 3 → Worker 2

## Migration

No API changes required - existing code continues to work:

- `Submit()` still works the same way
- `Config` gains optional `SharedQueueSize` field
- Default behavior: Same size as worker queue (small queue)