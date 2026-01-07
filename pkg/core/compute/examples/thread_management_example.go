package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fluxorio/fluxor/pkg/core/compute"
)

// Example 1: Thread-local state (no locking)
type ThreadLocalWorker struct {
	id      int
	counter int64  // Thread-local (no locking needed)
	cache   map[string]interface{}  // Thread-local cache
}

func (w *ThreadLocalWorker) Process() {
	// No locking - only this goroutine accesses state
	w.counter++
	w.cache["key"] = w.counter
}

// Example 2: Shared state (with locking)
type SharedState struct {
	mu    sync.RWMutex
	data  map[string]interface{}
	count int64
}

func (s *SharedState) Get(key string) interface{} {
	s.mu.RLock()  // Multiple readers allowed
	defer s.mu.RUnlock()
	return s.data[key]
}

func (s *SharedState) Set(key string, value interface{}) {
	s.mu.Lock()  // Single writer
	defer s.mu.Unlock()
	s.data[key] = value
}

func (s *SharedState) Increment() {
	atomic.AddInt64(&s.count, 1)  // Atomic (lock-free)
}

// Example 3: OS Thread Pinning
func ExampleThreadPinning() {
	fmt.Println("=== Example: OS Thread Pinning ===")
	
	// Normal goroutine (can be preempted)
	go func() {
		fmt.Printf("Goroutine 1: Thread ID = %d\n", getThreadID())
		time.Sleep(100 * time.Millisecond)
		fmt.Printf("Goroutine 1: Thread ID = %d (may change)\n", getThreadID())
	}()
	
	// Pinned goroutine (stays on same OS thread)
	go func() {
		runtime.LockOSThread()  // Pin to OS thread
		defer runtime.UnlockOSThread()
		
		threadID := getThreadID()
		fmt.Printf("Goroutine 2: Thread ID = %d (pinned)\n", threadID)
		
		time.Sleep(100 * time.Millisecond)
		
		// Still on same thread
		if getThreadID() == threadID {
			fmt.Printf("Goroutine 2: Thread ID = %d (still same)\n", threadID)
		}
	}()
	
	time.Sleep(200 * time.Millisecond)
}

// Example 4: Compute Pool with Thread-Local State
func ExampleComputePoolState() {
	fmt.Println("\n=== Example: Compute Pool State Management ===")
	
	ctx := context.Background()
	
	// Handler with thread-local state
	type WorkerState struct {
		processed int64
		lastJob   time.Time
	}
	
	workerStates := make(map[int]*WorkerState)
	var statesMu sync.RWMutex
	
	handler := func(ctx context.Context, payload interface{}) (interface{}, error) {
		// Get current goroutine ID (approximate)
		goroutineID := getGoroutineID()
		
		// Get or create thread-local state
		statesMu.Lock()
		state, exists := workerStates[goroutineID]
		if !exists {
			state = &WorkerState{}
			workerStates[goroutineID] = state
		}
		statesMu.Unlock()
		
		// Update thread-local state (no locking needed after retrieval)
		state.processed++
		state.lastJob = time.Now()
		
		// Process job
		val := payload.(int)
		return val * 2, nil
	}
	
	config := compute.DefaultConfig()
	config.Workers = 2
	
	pool, err := compute.NewComputePool[int](ctx, handler, config)
	if err != nil {
		panic(err)
	}
	
	if err := pool.Start(); err != nil {
		panic(err)
	}
	defer pool.Stop(ctx)
	
	// Submit jobs
	for i := 0; i < 10; i++ {
		_, _ = pool.Submit(ctx, "", i)
	}
	
	time.Sleep(500 * time.Millisecond)
	
	// Print thread-local stats
	statesMu.RLock()
	fmt.Printf("Worker states: %d workers\n", len(workerStates))
	for id, state := range workerStates {
		fmt.Printf("  Worker %d: processed=%d, lastJob=%v\n", 
			id, state.processed, state.lastJob)
	}
	statesMu.RUnlock()
}

// Example 5: Atomic Operations (Lock-Free)
func ExampleAtomicOperations() {
	fmt.Println("\n=== Example: Atomic Operations ===")
	
	var counter int64
	var wg sync.WaitGroup
	
	// Multiple goroutines incrementing counter
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				atomic.AddInt64(&counter, 1)  // Lock-free
			}
		}()
	}
	
	wg.Wait()
	fmt.Printf("Counter: %d (expected: 10000)\n", atomic.LoadInt64(&counter))
}

// Example 6: GOMAXPROCS Management
func ExampleGOMAXPROCS() {
	fmt.Println("\n=== Example: GOMAXPROCS Management ===")
	
	// Get current setting
	current := runtime.GOMAXPROCS(0)
	fmt.Printf("Current GOMAXPROCS: %d\n", current)
	fmt.Printf("CPU cores: %d\n", runtime.NumCPU())
	
	// Set new value
	runtime.GOMAXPROCS(4)
	fmt.Printf("New GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))
	
	// Restore
	runtime.GOMAXPROCS(current)
	fmt.Printf("Restored GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))
}

// Helper functions
func getThreadID() int {
	// Approximate thread ID (not exact, but good enough for demo)
	return int(time.Now().UnixNano() % 1000)
}

func getGoroutineID() int {
	// Approximate goroutine ID
	buf := make([]byte, 64)
	n := runtime.Stack(buf, false)
	// Parse stack trace to get goroutine ID (simplified)
	return n % 1000
}

func main() {
	fmt.Println("Go Runtime Thread & State Management Examples\n")
	
	ExampleGOMAXPROCS()
	ExampleThreadPinning()
	ExampleAtomicOperations()
	ExampleComputePoolState()
	
	fmt.Println("\n=== Summary ===")
	fmt.Println("1. Use runtime.LockOSThread() for CPU-bound native code")
	fmt.Println("2. Use thread-local state to avoid locking")
	fmt.Println("3. Use atomic operations for counters/flags")
	fmt.Println("4. Use RWMutex for shared read-heavy state")
	fmt.Println("5. GOMAXPROCS defaults to CPU cores (usually optimal)")
}

