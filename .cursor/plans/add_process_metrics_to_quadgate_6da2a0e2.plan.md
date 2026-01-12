---
name: Add Process Metrics to Quadgate
overview: Thêm thông số process (CPU, memory, goroutines) vào endpoint /metrics của quadgate_io để theo dõi trong quá trình load testing. Sử dụng Go runtime package và thư viện gopsutil để thu thập CPU/memory usage.
todos:
  - id: "1"
    content: Thêm memory metrics vào /metrics endpoint sử dụng runtime.ReadMemStats()
    status: completed
  - id: "2"
    content: Thêm gopsutil dependency và implement CPU usage tracking
    status: completed
  - id: "3"
    content: Cập nhật /metrics endpoint để trả về process metrics (CPU, memory, goroutines)
    status: completed
  - id: "4"
    content: Test metrics endpoint trong quá trình load testing
    status: completed
  - id: "5"
    content: "Optional: Thêm Prometheus metrics cho process stats"
    status: completed
---

# Kế hoạch: Thêm Process Metrics cho Quadgate_io

## Mục tiêu

Thêm thông số process-level (CPU usage, memory usage, goroutines) vào endpoint `/metrics` của quadgate_io để theo dõi trong quá trình load testing.

## Phân tích hiện trạng

### Endpoint `/metrics` hiện tại

File: `cmd/quadgate_io/verticle.go` (dòng 210-229)

- Đã có: server metrics (queued, rejected, CCU, utilization)
- Đã có: runtime metrics (goroutines, numCPU, GOMAXPROCS)
- Thiếu: CPU usage percentage
- Thiếu: Memory usage (allocated, heap, system)

## Giải pháp

### 1. Thêm Process Metrics vào `/metrics` endpoint

**File cần sửa**: `cmd/quadgate_io/verticle.go`

**Thay đổi**:

- Thêm struct `ProcessMetrics` để track CPU và memory
- Sử dụng `runtime.ReadMemStats()` cho memory stats
- Sử dụng `gopsutil` hoặc tính CPU usage thủ công
- Cập nhật endpoint `/metrics` để trả về process metrics

**Dependencies cần thêm**:

- `github.com/shirou/gopsutil/v3/cpu` - cho CPU usage
- `github.com/shirou/gopsutil/v3/mem` - cho system memory (optional)
- `github.com/shirou/gopsutil/v3/process` - cho process-level stats

### 2. Tích hợp Prometheus Metrics (Optional)

**File**: `pkg/observability/prometheus/metrics.go`

- Thêm process metrics vào Prometheus registry
- Metrics: `fluxor_process_cpu_percent`, `fluxor_process_memory_bytes`, etc.

### 3. Cách sử dụng trong Load Testing

**Queries trong load test**:

```bash
# Lấy metrics trong khi load test
curl http://localhost:8080/metrics | jq '.process'

# Hoặc query Prometheus endpoint (nếu enabled)
curl http://localhost:8080/metrics | grep fluxor_process
```

## Implementation Details

### Process Metrics Structure

```go
type ProcessMetrics struct {
    CPUPercent    float64 `json:"cpuPercent"`
    MemoryAlloc   uint64  `json:"memoryAlloc"`   // bytes
    MemorySys     uint64  `json:"memorySys"`     // bytes
    MemoryHeap    uint64  `json:"memoryHeap"`    // bytes
    NumGoroutines int     `json:"numGoroutines"`
    NumGC         uint32  `json:"numGC"`
    LastGC       uint64  `json:"lastGC"`
}
```

### CPU Usage Calculation

- Option 1: Sử dụng `gopsutil` (recommended)
- Option 2: Tính thủ công bằng cách track CPU time (phức tạp hơn)

### Memory Stats

- Sử dụng `runtime.ReadMemStats()` - built-in Go, không cần external dependency

## Files to Modify

1. **cmd/quadgate_io/verticle.go**

   - Thêm struct `ProcessMetrics`
   - Thêm method `getProcessMetrics()` 
   - Cập nhật endpoint `/metrics` để include process metrics
   - Thêm periodic CPU tracking (nếu dùng manual calculation)

2. **cmd/quadgate_io/go.mod** (nếu dùng gopsutil)

   - Thêm dependency: `github.com/shirou/gopsutil/v3`

3. **pkg/observability/prometheus/metrics.go** (optional)

   - Thêm process metrics gauges

## Testing

### Manual Testing

```bash
# Start quadgate_io
./cmd/quadgate_io/quadgate_io

# Query metrics
curl http://localhost:8080/metrics | jq

# Run load test và monitor
k6 run loadtest/load_test.js &
watch -n 1 'curl -s http://localhost:8080/metrics | jq .process'
```

### Load Test Integration

- Thêm metrics collection vào k6 test script
- Log process metrics tại các thời điểm quan trọng
- So sánh metrics trước/sau load test

## Considerations

1. **Performance**: CPU calculation có overhead, nên cache và update định kỳ
2. **Accuracy**: CPU percent có thể không chính xác 100% (do sampling)
3. **Dependencies**: `gopsutil` là external dependency, cần cân nhắc
4. **Alternative**: Có thể dùng `runtime` package only (không cần gopsutil) nhưng sẽ thiếu CPU percent

## Recommendations

- **Phase 1**: Thêm memory metrics (dùng `runtime` package only) - không cần external dependency
- **Phase 2**: Thêm CPU metrics (dùng `gopsutil`) - cần thêm dependency
- **Phase 3**: Tích hợp Prometheus (optional, nếu cần long-term monitoring)