---
name: Tách Worker Pool khỏi Event Loop
overview: Tách worker pool ra khỏi event loop để đảm bảo event loop không block quá 10–20µs. Event loop chỉ làm IO + dispatch, submit blocking work → WorkerPool, trả kết quả async qua Future pattern.
todos:
  - id: create_future
    content: Tạo Future/Promise pattern trong pkg/core/concurrency/future.go
    status: completed
  - id: add_workerpool
    content: Thêm WorkerPool vào BaseVerticle (create, start, stop)
    status: completed
  - id: add_submitblocking
    content: Thêm SubmitBlocking API vào BaseVerticle
    status: completed
  - id: add_monitoring
    content: Thêm timeout monitoring cho eventLoop (warn nếu > 20µs)
    status: completed
  - id: update_docs
    content: Update documentation và examples
    status: completed
  - id: update_example
    content: Update quadgate_io với test endpoint
    status: completed
---

# Tách Worker Pool khỏi Event Loop

## Mục tiêu

- Event loop không được block quá 10–20µs
- Event loop chỉ làm IO + dispatch
- Blocking work được submit → WorkerPool
- Kết quả trả về async qua Future pattern

## Kiến trúc

```
EventLoop (1 worker, sequential)
  ├── IO operations (non-blocking)
  ├── Dispatch messages
  └── SubmitBlocking() → WorkerPool
              └── Future<T> (async result)
```

## Implementation Plan

### 1. Tạo Future pattern trong `pkg/core/concurrency`

**File**: `pkg/core/concurrency/future.go` (mới)

- Tạo `Future[T]` interface với methods:
  - `Await(ctx context.Context) (T, error)` - chờ kết quả
  - `OnSuccess(handler func(T))` - callback khi thành công
  - `OnFailure(handler func(error))` - callback khi lỗi
- Tạo `Promise[T]` interface (writable Future)
- Implementation: `future[T]` struct với channel-based completion

**Key APIs**:

```go
type Future[T any] interface {
    Await(ctx context.Context) (T, error)
    OnSuccess(handler func(T))
    OnFailure(handler func(error))
}

type Promise[T any] interface {
    Future[T]
    Complete(result T)
    Fail(err error)
}
```

### 2. Thêm WorkerPool vào BaseVerticle

**File**: `pkg/core/base_verticle.go`

- Thêm field `workerPool concurrency.WorkerPool` vào `BaseVerticle`
- Tạo WorkerPool trong `Start()` với config:
  - Workers: `runtime.NumCPU()` (hoặc configurable)
  - QueueSize: 1000 (configurable)
- Start WorkerPool trong `Start()`
- Stop WorkerPool trong `Stop()`

**Changes**:

```go
type BaseVerticle struct {
    // ... existing fields
    workerPool concurrency.WorkerPool
}

func (bv *BaseVerticle) Start(ctx FluxorContext) error {
    // ... existing eventLoop creation
    
    // Create worker pool for blocking work
    workerPoolConfig := concurrency.WorkerPoolConfig{
        Workers:   runtime.NumCPU(),
        QueueSize: 1000,
    }
    bv.workerPool = concurrency.NewWorkerPool(gocmdCtx, workerPoolConfig)
    if err := bv.workerPool.Start(); err != nil {
        return err
    }
    
    // ... rest of Start()
}
```

### 3. Thêm SubmitBlocking API

**File**: `pkg/core/base_verticle_eventloop.go` (mở rộng)

- Thêm method `SubmitBlocking[T any](fn func() (T, error)) Future[T]`
- Method này:

  1. Tạo Promise[T]
  2. Submit task vào WorkerPool
  3. Task execute `fn()` trên worker thread
  4. Complete/Fail Promise với kết quả
  5. Trả về Future[T]

**API**:

```go
func (bv *BaseVerticle) SubmitBlocking[T any](
    fn func() (T, error),
) concurrency.Future[T] {
    promise := concurrency.NewPromise[T]()
    
    task := concurrency.TaskFunc(func(ctx context.Context) error {
        result, err := fn()
        if err != nil {
            promise.Fail(err)
            return err
        }
        promise.Complete(result)
        return nil
    })
    
    if err := bv.workerPool.Submit(task); err != nil {
        promise.Fail(err)
    }
    
    return promise.Future()
}
```

### 4. Thêm timeout monitoring cho eventLoop

**File**: `pkg/core/concurrency/executor_impl.go`

- Thêm execution time tracking trong `worker()` method
- Log warning nếu task execution > 20µs
- Metrics: track max execution time per task

**Changes**:

```go
func (e *defaultExecutor) worker(id int) {
    for {
        select {
        case task, ok := <-e.taskChan:
            startTime := time.Now()
            if err := task.Execute(e.ctx); err != nil {
                // ... error handling
            }
            duration := time.Since(startTime)
            
            // Warn if blocking too long
            if duration > 20*time.Microsecond {
                e.logger.Warnf("task %s took %v (exceeds 20µs limit)", 
                    task.Name(), duration)
            }
        }
    }
}
```

### 5. Update documentation và examples

**Files**:

- `pkg/core/README.md` - thêm section về WorkerPool pattern
- `pkg/core/base_verticle_eventloop.go` - thêm comments về SubmitBlocking
- Tạo example trong `pkg/core/base_example_test.go`

**Documentation**:

- Pattern: EventLoop (IO) + WorkerPool (blocking)
- Luật sắt: EventLoop < 20µs
- Khi nào dùng SubmitBlocking vs RunOnEventLoop

### 6. Update quadgate_io example

**File**: `cmd/quadgate_io/verticle.go`

- Thêm test endpoint `/test/worker-pool` để demo SubmitBlocking
- So sánh blocking work trên eventLoop vs WorkerPool

## Files to Modify

1. **New files**:

   - `pkg/core/concurrency/future.go` - Future/Promise implementation

2. **Modified files**:

   - `pkg/core/base_verticle.go` - thêm WorkerPool
   - `pkg/core/base_verticle_eventloop.go` - thêm SubmitBlocking
   - `pkg/core/concurrency/executor_impl.go` - thêm timeout monitoring
   - `pkg/core/README.md` - update documentation
   - `cmd/quadgate_io/verticle.go` - thêm test endpoint

## Testing

1. Unit tests cho Future/Promise
2. Integration test: EventLoop + WorkerPool
3. Performance test: verify eventLoop < 20µs
4. Test endpoint trong quadgate_io

## Migration Notes

- Existing code sử dụng `RunOnEventLoop()` vẫn hoạt động
- New code nên dùng `SubmitBlocking()` cho blocking work
- EventLoop chỉ cho IO + dispatch (non-blocking)