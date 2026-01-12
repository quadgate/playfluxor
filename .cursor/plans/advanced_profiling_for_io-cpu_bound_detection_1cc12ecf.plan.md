---
name: Advanced Profiling for IO-CPU Bound Detection
overview: Thêm advanced profiling system để detect bottleneck và phát hiện goroutine đang xử lý cả IO-Bound và CPU-Bound work. Sử dụng runtime profiling, stack trace analysis, và work classification để identify anti-patterns.
todos:
  - id: "1"
    content: Tạo work classification system để phân loại IO vs CPU work
    status: completed
  - id: "2"
    content: Implement stack trace analyzer để detect work type từ function calls
    status: completed
  - id: "3"
    content: Tạo goroutine profiler để track goroutine states và work types
    status: completed
  - id: "4"
    content: Implement bottleneck detector để identify bottlenecks
    status: completed
  - id: "5"
    content: Thêm profiling endpoints vào quadgate_io (/metrics/profiling, /metrics/goroutines, /metrics/bottlenecks)
    status: completed
  - id: "6"
    content: Instrument FastHTTPServer worker pool để track work types
    status: completed
  - id: "7"
    content: Test profiling system trong load test scenarios
    status: completed
  - id: "8"
    content: Verify anti-pattern detection (mixed work)
    status: completed
---

# Kế hoạch: Advanced Profiling cho IO/CPU-Bound Detection

## Mục tiêu

Tạo hệ thống profiling chi tiết để:

1. Phân biệt IO-Bound vs CPU-Bound workloads
2. Xác định bottleneck (worker pool, queue, goroutines)
3. Phát hiện anti-pattern: goroutine IO-Bound đang xử lý CPU-Bound work
4. Track goroutine states và stack traces

## Phân tích hiện trạng

### FastHTTPServer Architecture

- Worker pool cho request handling
- Queue cho backpressure
- Metrics cơ bản: queued, rejected, CCU, utilization

### Vấn đề cần giải quyết

1. Không biết worker đang làm IO hay CPU work
2. Không biết bottleneck ở đâu (queue full? workers busy? CPU saturated?)
3. Không detect được mixed workloads (anti-pattern)

## Giải pháp

### 1. Work Classification System

**File mới**: `pkg/web/profiling/work_classifier.go`

**Chức năng**:

- Phân loại work type: `IOBound`, `CPUBound`, `Mixed`
- Dựa trên:
  - Function names trong stack trace
  - Execution time patterns
  - Blocking vs non-blocking operations

**Implementation**:

```go
type WorkType string
const (
    WorkTypeIOBound WorkType = "io-bound"
    WorkTypeCPUBound WorkType = "cpu-bound"
    WorkTypeMixed WorkType = "mixed"
)

type WorkClassifier struct {
    // Track work types per goroutine
    goroutineWork map[int]WorkType
    // Track execution patterns
    executionPatterns map[string]WorkPattern
}
```

### 2. Goroutine Profiling System

**File mới**: `pkg/web/profiling/goroutine_profiler.go`

**Chức năng**:

- Capture goroutine stack traces
- Track goroutine states (running, waiting, blocked)
- Phân tích stack để detect work type
- Identify goroutines doing mixed work

**Implementation**:

```go
type GoroutineProfile struct {
    ID          int
    State       string // "running", "waiting", "blocked"
    StackTrace  []string
    WorkType    WorkType
    Duration    time.Duration
    CPUPercent  float64
}

type GoroutineProfiler struct {
    profiles map[int]*GoroutineProfile
    mu       sync.RWMutex
}
```

### 3. Worker Pool Instrumentation

**File cần sửa**: `pkg/web/fasthttp_server.go`

**Thay đổi**:

- Thêm work classification vào worker pool
- Track work type cho mỗi task
- Monitor worker utilization riêng biệt cho IO vs CPU

**Metrics mới**:

- `ioBoundWorkersActive`: Số workers đang xử lý IO work
- `cpuBoundWorkersActive`: Số workers đang xử lý CPU work
- `mixedWorkersActive`: Số workers đang xử lý mixed work (anti-pattern)
- `ioBoundQueueLength`: Queue length cho IO work
- `cpuBoundQueueLength`: Queue length cho CPU work

### 4. Bottleneck Detection

**File mới**: `pkg/web/profiling/bottleneck_detector.go`

**Chức năng**:

- Phân tích metrics để identify bottleneck
- Detect patterns:
  - Queue full → backpressure bottleneck
  - Workers busy + CPU low → IO-bound bottleneck
  - Workers busy + CPU high → CPU-bound bottleneck
  - Mixed workers → anti-pattern detected

**Implementation**:

```go
type BottleneckType string
const (
    BottleneckQueueFull BottleneckType = "queue_full"
    BottleneckIOBound   BottleneckType = "io_bound"
    BottleneckCPUBound  BottleneckType = "cpu_bound"
    BottleneckMixedWork BottleneckType = "mixed_work" // Anti-pattern
)

type BottleneckDetector struct {
    // Analyze metrics to detect bottlenecks
    Detect(metrics *ServerMetrics) []BottleneckType
}
```

### 5. Advanced Metrics Endpoint

**File cần sửa**: `cmd/quadgate_io/verticle.go`

**Thay đổi**:

- Thêm endpoint `/metrics/profiling` với chi tiết profiling
- Thêm endpoint `/metrics/goroutines` với goroutine profiles
- Thêm endpoint `/metrics/bottlenecks` với bottleneck analysis

**Response format**:

```json
{
  "workClassification": {
    "ioBound": { "active": 150, "queued": 500 },
    "cpuBound": { "active": 0, "queued": 0 },
    "mixed": { "active": 5, "queued": 0 }  // Anti-pattern!
  },
  "bottlenecks": [
    {
      "type": "io_bound",
      "severity": "high",
      "description": "IO-bound workers saturated, queue filling up"
    },
    {
      "type": "mixed_work",
      "severity": "warning",
      "description": "5 workers detected doing both IO and CPU work"
    }
  ],
  "goroutines": {
    "total": 200,
    "running": 150,
    "waiting": 30,
    "blocked": 20,
    "mixedWork": 5  // Anti-pattern count
  }
}
```

### 6. Runtime Profiling Integration

**File mới**: `pkg/web/profiling/runtime_profiler.go`

**Chức năng**:

- Sử dụng `runtime.Stack()` để capture stack traces
- Phân tích stack để detect work type
- Track CPU time per goroutine (nếu có thể)
- Periodic profiling (mỗi N seconds)

**Implementation**:

```go
type RuntimeProfiler struct {
    interval time.Duration
    classifier *WorkClassifier
    profiler *GoroutineProfiler
}

func (rp *RuntimeProfiler) Profile() error {
    // Capture all goroutine stacks
    buf := make([]byte, 64*1024)
    n := runtime.Stack(buf, true)
    
    // Parse and classify
    goroutines := parseStackTraces(buf[:n])
    for _, g := range goroutines {
        workType := rp.classifier.Classify(g.StackTrace)
        rp.profiler.Update(g.ID, workType)
    }
    
    return nil
}
```

### 7. Stack Trace Analysis

**File mới**: `pkg/web/profiling/stack_analyzer.go`

**Chức năng**:

- Parse stack traces từ `runtime.Stack()`
- Identify function calls
- Classify based on function names:
  - IO: `net.`, `syscall.`, `io.`, `Read`, `Write`, `Accept`
  - CPU: computation, crypto, encoding, processing
  - Mixed: cả 2 loại trong cùng stack

**Implementation**:

```go
type StackAnalyzer struct {
    ioPatterns    []string
    cpuPatterns   []string
}

func (sa *StackAnalyzer) Analyze(stack []string) WorkType {
    hasIO := false
    hasCPU := false
    
    for _, frame := range stack {
        if sa.isIOFrame(frame) {
            hasIO = true
        }
        if sa.isCPUFrame(frame) {
            hasCPU = true
        }
    }
    
    if hasIO && hasCPU {
        return WorkTypeMixed
    }
    if hasIO {
        return WorkTypeIOBound
    }
    if hasCPU {
        return WorkTypeCPUBound
    }
    return WorkTypeIOBound // Default
}
```

## Files to Create/Modify

### New Files

1. `pkg/web/profiling/work_classifier.go` - Work classification logic
2. `pkg/web/profiling/goroutine_profiler.go` - Goroutine profiling
3. `pkg/web/profiling/bottleneck_detector.go` - Bottleneck detection
4. `pkg/web/profiling/runtime_profiler.go` - Runtime profiling integration
5. `pkg/web/profiling/stack_analyzer.go` - Stack trace analysis

### Modified Files

1. `pkg/web/fasthttp_server.go` - Add profiling instrumentation
2. `cmd/quadgate_io/verticle.go` - Add profiling endpoints
3. `pkg/web/fasthttp_server.go` - Track work types in workers

## Implementation Strategy

### Phase 1: Basic Profiling

1. Implement stack trace capture
2. Basic work classification (IO vs CPU)
3. Add profiling endpoint

### Phase 2: Advanced Analysis

1. Goroutine state tracking
2. Bottleneck detection
3. Mixed work detection

### Phase 3: Integration

1. Integrate với existing metrics
2. Real-time profiling
3. Alerting on anti-patterns

## Usage Examples

### Query Profiling Metrics

```bash
# Get profiling data
curl http://localhost:8080/metrics/profiling | jq

# Get goroutine details
curl http://localhost:8080/metrics/goroutines | jq

# Get bottleneck analysis
curl http://localhost:8080/metrics/bottlenecks | jq
```

### During Load Test

```bash
# Monitor trong khi load test
watch -n 1 'curl -s http://localhost:8080/metrics/profiling | jq .bottlenecks'

# Check for mixed work (anti-pattern)
curl -s http://localhost:8080/metrics/profiling | jq '.workClassification.mixed'
```

## Performance Considerations

1. **Stack trace capture**: Có overhead, nên sample định kỳ (mỗi 5-10s)
2. **Stack analysis**: Parse có thể tốn CPU, cache kết quả
3. **Goroutine tracking**: Map lookups cần optimize
4. **Memory**: Store stack traces có thể tốn memory

## Anti-Pattern Detection

Hệ thống sẽ detect và alert khi:

1. **Mixed Work**: Goroutine đang làm cả IO và CPU work
2. **IO Workers Blocked**: IO workers bị block bởi CPU work
3. **CPU Saturation**: CPU-bound work trong IO workers
4. **Queue Imbalance**: IO queue full nhưng CPU queue empty (hoặc ngược lại)

## Output Format

### Profiling Metrics

```json
{
  "timestamp": "2025-01-15T10:30:00Z",
  "workClassification": {
    "ioBound": {
      "activeWorkers": 150,
      "queuedTasks": 500,
      "utilization": 75.5
    },
    "cpuBound": {
      "activeWorkers": 0,
      "queuedTasks": 0,
      "utilization": 0.0
    },
    "mixed": {
      "activeWorkers": 5,
      "queuedTasks": 0,
      "utilization": 2.5,
      "warning": "Anti-pattern detected: IO workers doing CPU work"
    }
  },
  "bottlenecks": [
    {
      "type": "io_bound",
      "severity": "high",
      "description": "IO-bound workers saturated",
      "recommendation": "Increase IO-bound workers or optimize IO operations"
    },
    {
      "type": "mixed_work",
      "severity": "warning",
      "description": "5 workers detected doing both IO and CPU work",
      "recommendation": "Offload CPU work to dedicated CPU-bound worker pool"
    }
  ],
  "goroutines": {
    "total": 200,
    "byState": {
      "running": 150,
      "waiting": 30,
      "blocked": 20
    },
    "byWorkType": {
      "ioBound": 145,
      "cpuBound": 0,
      "mixed": 5
    }
  }
}
```

## Testing

### Unit Tests

- Test work classification
- Test stack analysis
- Test bottleneck detection

### Integration Tests

- Test profiling endpoints
- Test trong load test scenarios
- Verify anti-pattern detection

### Load Test Integration

```bash
# Run load test và monitor profiling
k6 run loadtest/load_test.js &
watch -n 2 'curl -s http://localhost:8080/metrics/profiling | jq'
```