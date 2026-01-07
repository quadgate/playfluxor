# Thread & State Management in Go Runtime

Hướng dẫn chi tiết về quản lý threads và state trong Go runtime, đặc biệt cho CPU-bound workloads (LLM, crypto, ML).

## 1. Go Runtime Scheduler Overview

### Goroutines vs OS Threads

```
┌─────────────────────────────────────────┐
│  Go Runtime Scheduler (M:N Model)       │
│                                          │
│  ┌──────────┐  ┌──────────┐            │
│  │ Goroutine│  │ Goroutine│  ...        │
│  └────┬─────┘  └────┬─────┘            │
│       │             │                   │
│       └─────┬───────┘                   │
│             │                           │
│       ┌─────▼─────┐                     │
│       │ OS Thread │  (GOMAXPROCS)       │
│       └───────────┘                     │
└─────────────────────────────────────────┘
```

**Key Points:**
- **Goroutines**: Lightweight (2KB stack), managed by Go scheduler
- **OS Threads**: Heavyweight (1-2MB stack), managed by OS
- **M:N Model**: M goroutines mapped to N OS threads (N = GOMAXPROCS)
- **Preemption**: Go scheduler can preempt goroutines at safe points

### GOMAXPROCS

```go
// Get current value
numCPU := runtime.GOMAXPROCS(0)  // Returns current setting

// Set value (affects number of OS threads)
runtime.GOMAXPROCS(8)  // Use 8 OS threads

// Default: Number of CPU cores
```

**Rule of Thumb:**
- **IO-bound**: GOMAXPROCS = CPU cores (default)
- **CPU-bound**: GOMAXPROCS = CPU cores (default)
- **Mixed**: GOMAXPROCS = CPU cores (default)

## 2. Thread Management Strategies

### 2.1 Default (Cooperative Scheduling)

```go
// Normal goroutine - can be preempted
go func() {
    for i := 0; i < 1000000; i++ {
        // CPU-bound work
        // Go scheduler can preempt at function calls, channel ops
    }
}()
```

**Pros:**
- Efficient context switching
- Low overhead
- Good for most workloads

**Cons:**
- Can be preempted (not ideal for CPU-bound with native threads)
- No CPU affinity guarantee

### 2.2 OS Thread Pinning (runtime.LockOSThread)

```go
// Pin goroutine to OS thread (no preemption)
go func() {
    runtime.LockOSThread()  // Pin to current OS thread
    defer runtime.UnlockOSThread()
    
    // This goroutine will run on dedicated OS thread
    // Go scheduler cannot move it to another thread
    // Critical for native code (CGO, llama.cpp)
    
    // CPU-bound work with native threads
    nativeFunction()  // llama.cpp spawns native threads
}()
```

**When to Use:**
- **CGO calls** that spawn native threads (llama.cpp, FFmpeg)
- **CPU affinity** required (NUMA, cache locality)
- **Real-time** constraints (low latency)

**Example from Compute Framework:**

```go
// pkg/core/compute/pool.go
func (w *Worker[T]) Start() error {
    w.wg.Add(1)
    go func() {
        // Pin OS thread for CPU-bound work
        runtime.LockOSThread()
        defer runtime.UnlockOSThread()
        defer w.wg.Done()
        
        // Load model in this thread
        client, err := NewClient(w.config)
        // ... process jobs
    }()
}
```

### 2.3 Thread Affinity (Advanced)

```go
import (
    "runtime"
    "syscall"
)

// Set CPU affinity for current thread (Linux/Mac)
func setCPUAffinity(cpuID int) error {
    var mask syscall.CPUSet
    mask.Set(cpuID)
    return syscall.SchedSetaffinity(0, &mask)
}

// Use in pinned goroutine
go func() {
    runtime.LockOSThread()
    defer runtime.UnlockOSThread()
    
    setCPUAffinity(0)  // Pin to CPU 0
    // Work on CPU 0
}()
```

## 3. State Management Patterns

### 3.1 Thread-Local State (Per-Worker State)

```go
// Each worker has its own state
type Worker struct {
    id      int
    state   *WorkerState  // Thread-local state
    mu      sync.RWMutex
}

type WorkerState struct {
    model   *Model       // Loaded model
    cache   *Cache       // KV cache
    counter int64        // Per-worker counter
}

// Access pattern: Only from worker's goroutine
func (w *Worker) processJob(job Job) {
    // No locking needed - only this goroutine accesses state
    w.state.cache.Get(key)
    w.state.counter++
}
```

**Benefits:**
- **No contention**: Each worker has isolated state
- **No locking**: Single goroutine access
- **Cache locality**: State stays in CPU cache

### 3.2 Shared State (With Synchronization)

```go
type SharedState struct {
    mu      sync.RWMutex
    data    map[string]interface{}
    counter int64
}

// Read (multiple readers)
func (s *SharedState) Get(key string) interface{} {
    s.mu.RLock()
    defer s.mu.RUnlock()
    return s.data[key]
}

// Write (single writer)
func (s *SharedState) Set(key string, value interface{}) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.data[key] = value
}

// Atomic operations
func (s *SharedState) Increment() {
    atomic.AddInt64(&s.counter, 1)
}
```

**When to Use:**
- **Shared resources**: Database connections, global cache
- **Coordination**: Worker coordination, statistics

### 3.3 Immutable State (Functional Style)

```go
type State struct {
    config  Config       // Immutable
    version int64        // Version number
}

// Create new state (immutable update)
func (s *State) UpdateConfig(newConfig Config) *State {
    return &State{
        config:  newConfig,
        version: s.version + 1,
    }
}

// No locking needed - read-only access
func (s *State) GetConfig() Config {
    return s.config  // Safe concurrent read
}
```

**Benefits:**
- **Lock-free reads**: No synchronization needed
- **Thread-safe**: Immutable = safe for concurrent access

## 4. Compute Framework Pattern

### 4.1 Worker Pool Architecture

```go
// pkg/core/compute/pool.go

type Worker[T any] struct {
    id      int
    jobChan chan *Job[T]
    handler func(context.Context, interface{}) (interface{}, error)
    
    // Thread-local state (no locking needed)
    stats   WorkerStats  // Per-worker statistics
    
    // Shared state (with locking)
    mu      sync.RWMutex
    running int32        // Atomic flag
}

type ComputePool[T any] struct {
    workers []*Worker[T]  // Each worker = 1 OS thread (pinned)
    jobChan chan *Job[T]  // Shared job queue
    
    // Shared state (with locking)
    mu      sync.RWMutex
    running int32         // Atomic flag
    stats   PoolStats     // Aggregated stats
}
```

### 4.2 State Access Patterns

```go
// Pattern 1: Thread-local (no locking)
func (w *Worker[T]) processJob(job *Job[T]) {
    // Access thread-local state (no lock)
    startTime := time.Now()
    result, err := w.handler(job.Context, job.Payload)
    
    // Update thread-local stats (no lock)
    w.stats.ProcessedJobs++
    w.stats.TotalLatency += time.Since(startTime)
}

// Pattern 2: Shared read (RWMutex)
func (p *ComputePool[T]) Stats() PoolStats {
    p.mu.RLock()  // Multiple readers allowed
    defer p.mu.RUnlock()
    
    // Aggregate from workers
    for _, worker := range p.workers {
        // Read worker stats (thread-safe)
        stats := worker.Stats()  // Worker has its own lock
        // Aggregate...
    }
}

// Pattern 3: Atomic operations
func (p *ComputePool[T]) Submit(ctx context.Context, key string, payload T) (*Future[T], error) {
    if atomic.LoadInt32(&p.running) == 0 {  // Lock-free read
        return nil, fmt.Errorf("pool not started")
    }
    
    jobID := fmt.Sprintf("job-%d", atomic.AddInt64(&p.jobIDGen, 1))  // Atomic increment
    // ...
}
```

## 5. Best Practices

### 5.1 Thread Management

```go
// ✅ DO: Pin OS threads for CPU-bound native code
go func() {
    runtime.LockOSThread()
    defer runtime.UnlockOSThread()
    nativeCPUWork()
}()

// ❌ DON'T: Pin threads for IO-bound work
go func() {
    runtime.LockOSThread()  // Wasteful - blocks thread during IO
    defer runtime.UnlockOSThread()
    http.Get("...")  // Thread blocked during IO
}()

// ✅ DO: Use default scheduling for IO-bound
go func() {
    http.Get("...")  // Go scheduler can preempt during IO
}()
```

### 5.2 State Management

```go
// ✅ DO: Thread-local state for per-worker data
type Worker struct {
    cache *Cache  // Each worker has its own cache
}

// ❌ DON'T: Shared mutable state without locking
type Worker struct {
    cache *Cache  // Shared - needs locking!
}

// ✅ DO: Immutable shared state
type Config struct {
    ModelPath string  // Immutable - safe concurrent read
}

// ✅ DO: Atomic operations for counters/flags
var counter int64
atomic.AddInt64(&counter, 1)  // Lock-free
```

### 5.3 Lock Granularity

```go
// ✅ DO: Fine-grained locking
type Pool struct {
    mu      sync.RWMutex
    workers []*Worker
    stats   Stats
}

func (p *Pool) GetStats() Stats {
    p.mu.RLock()  // Only lock what you need
    defer p.mu.RUnlock()
    return p.stats
}

// ❌ DON'T: Coarse-grained locking
type Pool struct {
    mu sync.Mutex  // Locks everything
    // ...
}

func (p *Pool) GetStats() Stats {
    p.mu.Lock()  // Blocks all operations
    defer p.mu.Unlock()
    return p.stats
}
```

## 6. LLM-Specific Considerations

### 6.1 Model Loading (Per-Worker)

```go
// Each worker loads its own model instance
type LLMWorker struct {
    client *LlamaClient  // Thread-local (no sharing)
}

func (w *LLMWorker) Start() {
    go func() {
        runtime.LockOSThread()  // Pin thread
        
        // Load model in this thread
        w.client = NewClient(config)  // Thread-local
        
        // Process jobs (no locking needed)
        for job := range w.jobChan {
            w.client.Chat(job.Context, job.Request)  // Uses thread-local client
        }
    }()
}
```

**Why:**
- **Memory isolation**: Each model instance in separate memory
- **No contention**: No shared model access
- **Cache locality**: Model weights stay in CPU cache

### 6.2 KV Cache (Session Affinity)

```go
// Route jobs by session key to same worker
func (p *ComputePool[T]) Submit(ctx context.Context, key string, payload T) {
    // Hash key to worker index
    workerIdx := hash(key) % len(p.workers)
    worker := p.workers[workerIdx]
    
    // Job goes to same worker (session affinity)
    worker.jobChan <- job
}

// Worker maintains KV cache for its sessions
type LLMWorker struct {
    kvCache map[string]*KVCache  // Thread-local cache
}

func (w *LLMWorker) processJob(job *Job) {
    // Get cache for session (thread-local, no lock)
    cache := w.kvCache[job.Key]
    result := w.client.Chat(job.Context, job.Request, cache)
}
```

**Benefits:**
- **KV cache reuse**: Same session = same worker = cache hit
- **Lower latency**: No cache miss
- **No locking**: Thread-local cache access

## 7. Monitoring & Debugging

### 7.1 Thread Count

```go
import "runtime"

// Get number of OS threads
numThreads := runtime.GOMAXPROCS(0)

// Get number of goroutines
numGoroutines := runtime.NumGoroutine()

// Get thread creation stats
var m runtime.MemStats
runtime.ReadMemStats(&m)
// m.NumGC, m.NumForcedGC, etc.
```

### 7.2 State Inspection

```go
// Thread-local state (per worker)
func (w *Worker) Stats() WorkerStats {
    w.mu.RLock()
    defer w.mu.RUnlock()
    return w.stats  // Copy (safe)
}

// Shared state (pool-level)
func (p *ComputePool) Stats() PoolStats {
    p.mu.RLock()
    defer p.mu.RUnlock()
    
    // Aggregate from all workers
    workersStats := make([]WorkerStats, len(p.workers))
    for i, w := range p.workers {
        workersStats[i] = w.Stats()  // Each worker has its own lock
    }
    
    return PoolStats{
        Workers:      len(p.workers),
        QueueLength:  len(p.jobChan),
        WorkersStats: workersStats,
    }
}
```

### 7.3 Debugging Tools

```bash
# Go runtime trace
go tool trace trace.out

# CPU profiling
go tool pprof cpu.prof

# Memory profiling
go tool pprof mem.prof

# Goroutine dump
kill -QUIT <pid>  # Dumps all goroutines to stderr
```

## 8. Summary

### Thread Management Rules

1. **Default**: Use Go scheduler (no LockOSThread) for most cases
2. **CPU-bound native**: Use `runtime.LockOSThread()` for CGO/native threads
3. **GOMAXPROCS**: Default (CPU cores) is usually optimal
4. **Thread count**: Workers ≤ GOMAXPROCS for CPU-bound work

### State Management Rules

1. **Thread-local**: Per-worker state (no locking)
2. **Shared read-only**: Immutable state (no locking)
3. **Shared mutable**: Use locks (RWMutex for read-heavy)
4. **Counters/flags**: Use atomic operations (lock-free)

### Compute Framework Pattern

```
EventLoop (goroutine, can be preempted)
   |
   | Submit job
   v
ComputePool (shared job queue)
   |
   | Route by key
   v
Workers (pinned OS threads, thread-local state)
   |
   | Process job
   v
Result → Future → EventLoop
```

**Key Principles:**
- EventLoop: Cooperative scheduling (preemptible)
- Workers: OS thread pinning (non-preemptible)
- State: Thread-local per worker (no contention)
- Routing: Key-based for locality (KV cache)

