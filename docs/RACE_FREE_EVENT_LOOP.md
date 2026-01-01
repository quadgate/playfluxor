# Race-Free Event Loop Pattern

This document explains how Fluxor achieves race-free sequential message processing using the event loop pattern, and compares the explicit channel-based implementation with the current Executor abstraction.

## Overview

The event loop pattern is a fundamental concurrency model that ensures sequential, race-free processing of messages/tasks. In Fluxor, this pattern is used in `BaseVerticle` to guarantee that all operations on a verticle's state execute sequentially, preventing race conditions without requiring explicit locks.

## Race-Free Guarantee

The race-free guarantee is achieved through three key mechanisms:

1. **Single Worker/Thread**: Only one goroutine processes tasks
2. **Channel Serialization**: Go channels guarantee only one receiver gets each message
3. **Sequential Execution**: Tasks execute one at a time in the same goroutine

## Two Equivalent Implementations

### 1. Explicit Channel-Based Pattern

This is the classic, explicit Go event loop pattern:

```go
func (v *BaseVerticle) eventLoop() {
    for {
        select {
        case msg := <-v.inbox:           // Message from EventBus
            v.handleMessage(msg)         // Process sequentially – NO concurrent access
        case <-v.ctx.Done():             // Stop signal
            v.cleanup()
            return
        }
    }
}
```

**Characteristics:**
- Direct channel operations (`<-v.inbox`)
- Explicit `select` statement
- Direct message handling (`v.handleMessage(msg)`)
- Manual context cancellation handling

**Pros:**
- Very explicit and easy to understand
- Direct control over the event loop
- Minimal abstraction overhead

**Cons:**
- More boilerplate code
- Manual channel management
- No built-in metrics/statistics
- Manual backpressure handling required

### 2. Current Executor Abstraction Pattern

This is what Fluxor currently uses (via `concurrency.Executor`):

**BaseVerticle Configuration:**
```go
// pkg/core/base_verticle.go:69-73
eventLoopConfig := concurrency.ExecutorConfig{
    Workers:   1,    // Single worker = sequential processing (event loop)
    QueueSize: 1000, // Queue size for events
}
bv.eventLoop = concurrency.NewExecutor(gocmdCtx, eventLoopConfig)
```

**Executor Worker Loop:**
```go
// pkg/core/concurrency/executor_impl.go:85-109
func (e *defaultExecutor) worker(id int) {
    defer e.wg.Done()

    for {
        select {
        case task, ok := <-e.taskChan:  // Channel receive (serializes task delivery)
            if !ok {
                return // Channel closed
            }
            // Execute task sequentially (race-free: only one worker processes tasks when Workers=1)
            task.Execute(e.ctx)
            
        case <-e.ctx.Done():
            return // Context cancelled - graceful shutdown
        }
    }
}
```

**Characteristics:**
- Abstracted channel operations (hidden in `Executor` interface)
- Same `select` statement pattern (internal implementation)
- Task-based execution (`task.Execute()`)
- Built-in context cancellation handling
- Built-in metrics and statistics
- Automatic backpressure handling (via queue size)

**Pros:**
- Clean abstraction (hides channel details)
- Built-in metrics and statistics
- Consistent API across the codebase
- Automatic backpressure handling
- Easy to test and mock
- Can switch between sequential (Workers=1) and concurrent (Workers>1) modes

**Cons:**
- Additional abstraction layer
- Less explicit about underlying mechanism

## Functional Equivalence

Both patterns achieve **identical race-free guarantees**:

1. **Single Worker Guarantee**: 
   - Explicit pattern: Only one goroutine runs `eventLoop()`
   - Executor pattern: `Workers: 1` creates only one worker goroutine

2. **Channel Serialization**:
   - Explicit pattern: `<-v.inbox` - only one receiver gets each message
   - Executor pattern: `<-e.taskChan` - same channel semantics

3. **Sequential Execution**:
   - Explicit pattern: `handleMessage()` executes in the same goroutine
   - Executor pattern: `task.Execute()` executes in the same worker goroutine

4. **Context Cancellation**:
   - Explicit pattern: `<-v.ctx.Done()` in select
   - Executor pattern: `<-e.ctx.Done()` in select

## Code Locations

### BaseVerticle Event Loop Setup
- **File**: `pkg/core/base_verticle.go`
- **Lines**: 66-73
- **Key Point**: `Workers: 1` ensures sequential processing

### Executor Worker Implementation
- **File**: `pkg/core/concurrency/executor_impl.go`
- **Lines**: 85-109
- **Key Point**: The `worker()` function implements the event loop pattern

### Consumer Message Processing
- **File**: `pkg/core/eventbus_impl.go`
- **Lines**: 323-392
- **Key Point**: Uses `Mailbox.Receive()` which internally uses channels for sequential processing

## Why Workers=1 is Critical

When `Workers: 1` is set:

1. `startWorkers()` creates only **one** goroutine (line 79: `for i := 0; i < 1; i++`)
2. Only one goroutine reads from `taskChan`
3. Tasks execute sequentially in that single goroutine
4. No concurrent access to verticle state = **race-free**

If `Workers > 1`:
- Multiple goroutines would process tasks concurrently
- Race conditions would occur if tasks access shared state
- Requires locks or other synchronization mechanisms

## Usage Example

```go
// Create a verticle
type MyVerticle struct {
    *core.BaseVerticle
    counter int  // Can be accessed without locks because of sequential processing
}

func (v *MyVerticle) Start(ctx core.FluxorContext) error {
    // Call base Start() - creates event loop with Workers=1
    if err := v.BaseVerticle.Start(ctx); err != nil {
        return err
    }
    
    // Register consumer - messages will be processed sequentially
    consumer := v.Consumer("my-address")
    consumer.Handler(func(c core.FluxorContext, msg core.Message) error {
        // This handler runs on the event loop - race-free access to v.counter
        v.counter++
        return nil
    })
    
    return nil
}

// Submit task to event loop - executes sequentially
func (v *MyVerticle) UpdateCounter() {
    task := concurrency.NewTask(func(ctx context.Context) error {
        // This executes on the event loop - race-free
        v.counter++
        return nil
    })
    v.RunOnEventLoop(task)
}
```

## Conclusion

The current Executor abstraction pattern is **functionally equivalent** to the explicit channel-based pattern. Both achieve the same race-free guarantee through:

1. Single worker goroutine (Workers=1)
2. Channel-based serialization
3. Sequential task execution

The Executor abstraction provides additional benefits (metrics, backpressure, cleaner API) while maintaining the same safety guarantees. The explicit pattern is more transparent about the underlying mechanism, but both are equally safe and correct.

## References

- Go Channels: https://go.dev/blog/pipelines
- Event Loop Pattern: Classic concurrency pattern for sequential processing
- Actor Model: Similar pattern where each actor processes messages sequentially
