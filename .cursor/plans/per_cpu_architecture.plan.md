# EventLoop per CPU Architecture Implementation

## Overview

Thêm EventLoopGroup layer trên Executor hiện tại để route events theo CPU core, tối ưu cache locality và giảm lock contention. Giữ backward compatibility với code hiện tại.

## Architecture Flow

```mermaid
graph TB
    subgraph Ingress["Ingress Layer"]
        GRPC[gRPC Handler]
        NATS[NATS Callback]
        HTTP[HTTP Handler]
    end
    
    subgraph Dispatcher["Dispatcher Layer"]
        D[Dispatcher<br/>hash key % N]
    end
    
    subgraph EventLoops["EventLoopGroup (N = GOMAXPROCS)"]
        EL0[EventLoop 0<br/>CPU 0]
        EL1[EventLoop 1<br/>CPU 1]
        EL2[EventLoop 2<br/>CPU 2]
        ELN[EventLoop N<br/>CPU N]
    end
    
    subgraph Executor["Executor Layer (Backward Compatible)"]
        EX[Executor<br/>Worker Pool]
    end
    
    subgraph Handlers["Message Handlers"]
        H1[Handler 1]
        H2[Handler 2]
        HN[Handler N]
    end
    
    GRPC -->|Extract Key| D
    NATS -->|Extract Key| D
    HTTP -->|Extract Key| D
    
    D -->|Route by key| EL0
    D -->|Route by key| EL1
    D -->|Route by key| EL2
    D -->|Route by key| ELN
    
    EL0 --> EX
    EL1 --> EX
    EL2 --> EX
    ELN --> EX
    
    EX --> H1
    EX --> H2
    EX --> HN
```



## Implementation Plan

### 1. Core Components

#### 1.1 EventLoopGroup (`pkg/core/eventloop/group.go`)

- Tạo N = `runtime.GOMAXPROCS(0)` event loops
- Mỗi loop có channel queue (bounded, configurable size)
- Optional CPU affinity (pin goroutine với `runtime.LockOSThread`)
- Metrics per loop (queue length, dropped, latency)

#### 1.2 Dispatcher (`pkg/core/eventloop/dispatcher.go`)

- Hash routing: `hash(key) % numLoops`
- Extract key từ message header: `X-Route-Key`
- Fallback: nếu không có key → round-robin
- Thread-safe: concurrent dispatch từ nhiều ingress

#### 1.3 EventLoop (`pkg/core/eventloop/loop.go`)

- Single goroutine per loop
- Bounded channel queue (default 4096)
- Backpressure policy khi queue full:
- Block (default)
- Drop (configurable)
- Coalesce (future)
- Metrics tracking

### 2. Integration Points

#### 2.1 EventBus Integration (`pkg/core/eventbus_impl.go`)

- Thêm `EventLoopGroup` field vào `eventBus` struct
- Modify `Publish/Send/Request` để dispatch qua Dispatcher
- Giữ Executor cho backward compatibility (handler execution)

#### 2.2 NATS Bridge (`pkg/core/eventbus_cluster_nats.go`)

- Modify `onMsg` callback: extract key từ NATS message header
- Dispatch vào EventLoopGroup thay vì Executor trực tiếp
- Preserve existing Executor cho handler execution

#### 2.3 JetStream Bridge (`pkg/core/eventbus_cluster_jetstream.go`)

- Tương tự NATS bridge
- Extract key từ JetStream message metadata

### 3. Configuration

#### 3.1 EventLoopConfig (`pkg/core/eventloop/config.go`)

```go
type EventLoopConfig struct {
    NumLoops      int           // Default: GOMAXPROCS(0)
    QueueSize     int           // Default: 4096
    CPUAffinity   bool          // Default: false
    Backpressure  BackpressurePolicy
    Metrics       bool          // Default: true
}
```



#### 3.2 Backpressure Policy

- `Block`: Wait khi queue full (default)
- `Drop`: Drop message khi queue full
- `DropByTopic`: Drop theo topic priority

### 4. Key Extraction Strategy

#### 4.1 Header-based (`pkg/core/eventloop/key.go`)

- Extract từ `X-Route-Key` header
- Fallback: `X-User-ID`, `X-Session-ID`, `X-Request-ID`
- Configurable extractor function

#### 4.2 Hash Function

- Sử dụng FNV-1a hash (fast, good distribution)
- Consistent hashing để đảm bảo cùng key → cùng loop

### 5. Metrics & Observability

#### 5.1 Per-Loop Metrics (`pkg/core/eventloop/metrics.go`)

- Queue length
- Dropped messages
- Handler latency (p50, p95, p99)
- Throughput (messages/sec)

#### 5.2 Integration với Prometheus

- Expose metrics qua `pkg/observability/prometheus`

### 6. Testing Strategy

#### 6.1 Unit Tests

- Dispatcher routing correctness
- Key extraction từ headers
- Backpressure behavior
- CPU affinity (nếu enabled)

#### 6.2 Integration Tests

- EventBus → EventLoopGroup → Handler flow
- NATS callback → Dispatcher → Loop
- Concurrent dispatch stress test

#### 6.3 Benchmark Tests

- Compare: Executor-only vs EventLoopGroup
- Measure: latency, throughput, CPU utilization

## File Structure

```javascript


pkg/core/
├── eventloop/
│   ├── group.go          # EventLoopGroup implementation
│   ├── loop.go           # Single EventLoop implementation
│   ├── dispatcher.go     # Hash-based routing
│   ├── config.go         # Configuration types
│   ├── key.go            # Key extraction utilities
│   ├── metrics.go        # Per-loop metrics
│   ├── group_test.go
│   ├── dispatcher_test.go
│   └── README.md
├── eventbus_impl.go      # Modified: add EventLoopGroup
├── eventbus_cluster_nats.go  # Modified: bridge to EventLoopGroup
└── eventbus_cluster_jetstream.go  # Modified: bridge to EventLoopGroup
```



## Migration Path

1. **Phase 1**: Add EventLoopGroup (disabled by default)

- New code can opt-in
- Existing code unchanged

2. **Phase 2**: Enable for new EventBus instances

- Config flag: `UseEventLoopGroup: true`
- Backward compatible

3. **Phase 3**: Make default (future)

- After validation in production

## Performance Targets

- **Latency**: < 1ms p99 for dispatch
- **Throughput**: > 100k messages/sec per loop
- **CPU**: Better utilization với CPU affinity
- **Memory**: Minimal overhead (< 1MB per loop)

## Dependencies

- Existing: `pkg/core/concurrency` (Executor)
- New: `pkg/core/eventloop` (EventLoopGroup)
- No external dependencies

## Risks & Mitigations

1. **Breaking Changes**: None - layer on top, backward compatible
2. **Performance Regression**: Benchmark before/after
3. **CPU Affinity Issues**: Optional, disabled by default
4. **Key Extraction Failure**: Fallback to round-robin

## Success Criteria

- ✅ EventLoopGroup tạo N loops = GOMAXPROCS
- ✅ Dispatcher route đúng theo key hash
- ✅ NATS callback bridge vào EventLoopGroup
- ✅ Backpressure hoạt động đúng
- ✅ Metrics exposed per loop
- ✅ Backward compatible với Executor
- ✅ Tests coverage > 80%