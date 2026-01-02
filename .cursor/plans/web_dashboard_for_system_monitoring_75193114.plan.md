---
name: Web Dashboard for System Monitoring
overview: Tạo web dashboard tích hợp trong ứng dụng để theo dõi hệ thống, hiển thị metrics cơ bản từ concurrency package (queue length, throughput, worker utilization) với real-time updates.
todos: []
---

# Web Dashboard for System Monitoring

## Overview

Tạo web dashboard tích hợp trong ứng dụng để theo dõi hệ thống, hiển thị metrics từ concurrency package với real-time updates. Dashboard sẽ hiển thị:

- Queue length và utilization
- Throughput (tasks/second)
- Worker utilization
- Task counts (submitted, completed, rejected)
- Real-time updates qua WebSocket hoặc polling

## Implementation Plan

### Phase 1: Dashboard API Endpoints

**Files**: `pkg/core/concurrency/dashboard.go` (new), `pkg/web/dashboard.go` (new)

1. **Metrics API Endpoint**

- `GET /api/dashboard/metrics` - Trả về JSON với tất cả metrics
- Lấy metrics từ Executor và WorkerPool
- Format JSON dễ sử dụng cho frontend

2. **Health Check Endpoint**

- `GET /api/dashboard/health` - Trả về health status
- Kiểm tra executor/pool status

### Phase 2: Dashboard HTML/JavaScript

**Files**: `pkg/web/dashboard.html` (new), `pkg/web/dashboard.js` (new)

1. **Dashboard UI**

- HTML dashboard với các panels hiển thị metrics
- Responsive design
- Dark/light theme support
- Real-time updates mỗi 1-2 giây

2. **Metrics Display**

- Queue Length Gauge
- Throughput Chart (line chart)
- Worker Utilization Gauge
- Task Counts Table
- Simple, clean UI

3. **JavaScript Client**

- Fetch metrics từ API
- Update UI với data mới
- Auto-refresh
- Error handling

### Phase 3: Integration with Web Server

**Files**: `pkg/web/fasthttp_server.go` hoặc middleware mới

1. **Dashboard Route Registration**

- Register `/dashboard` route
- Serve HTML dashboard
- Serve static assets (JS, CSS)

2. **Metrics Collection**

- Collect metrics từ tất cả Executors và WorkerPools
- Aggregate metrics
- Format cho dashboard

### Phase 4: Optional Enhancements

**Files**: Extensions

1. **WebSocket Support** (Optional)

- Real-time metrics push
- Giảm polling overhead

2. **Historical Data** (Optional)

- Lưu metrics history
- Hiển thị trends

## Detailed Implementation

### 1. Dashboard API

**File**: `pkg/core/concurrency/dashboard.go` (new)

```go
type DashboardMetrics struct {
    Executors   []ExecutorMetrics   `json:"executors"`
    WorkerPools []WorkerPoolMetrics `json:"workerPools"`
    Timestamp   time.Time           `json:"timestamp"`
}

type ExecutorMetrics struct {
    ID              string  `json:"id"`
    QueuedTasks     int64   `json:"queuedTasks"`
    QueueUtilization float64 `json:"queueUtilization"`
    Throughput      float64 `json:"throughput"`
    WorkerUtilization float64 `json:"workerUtilization"`
    CompletedTasks  int64   `json:"completedTasks"`
    RejectedTasks   int64   `json:"rejectedTasks"`
}

// GetDashboardMetrics collects metrics from all executors/pools
func GetDashboardMetrics() DashboardMetrics
```



### 2. Dashboard HTML

**File**: `pkg/web/dashboard.html` (new)

- Simple HTML với:
- Header với title
- Metrics panels (cards)
- Charts area
- Auto-refresh indicator
- Responsive layout

### 3. Dashboard JavaScript

**File**: `pkg/web/dashboard.js` (new)

- Fetch metrics từ `/api/dashboard/metrics`
- Update UI elements
- Simple charts (có thể dùng Chart.js hoặc native canvas)
- Auto-refresh mỗi 2 giây

### 4. Web Server Integration

**File**: `pkg/web/dashboard_handler.go` (new)

- HTTP handler cho dashboard
- Serve HTML và static assets
- Register routes

## Dashboard Layout

```javascript
┌─────────────────────────────────────────┐
│  Fluxor System Dashboard                │
├─────────────────────────────────────────┤
│  [Queue Length]  [Throughput]  [Workers]│
│     150           250/s        75%      │
├─────────────────────────────────────────┤
│  Throughput Chart (Last 5 minutes)      │
│  [Line Chart]                            │
├─────────────────────────────────────────┤
│  Task Statistics                         │
│  Completed: 12,345                       │
│  Rejected:  23                          │
│  Queued:    150                          │
└─────────────────────────────────────────┘
```



## API Response Format

```json
{
  "executors": [
    {
      "id": "main-executor",
      "queuedTasks": 150,
      "queueUtilization": 15.0,
      "throughput": 250.5,
      "workerUtilization": 75.0,
      "completedTasks": 12345,
      "rejectedTasks": 23
    }
  ],
  "workerPools": [
    {
      "id": "worker-pool-1",
      "queuedTasks": 50,
      "queueUtilization": 5.0,
      "throughput": 100.2,
      "workerUtilization": 60.0,
      "completedTasks": 5678,
      "rejectedTasks": 5
    }
  ],
  "timestamp": "2024-01-15T10:30:00Z"
}
```



## Usage

```go
// Register dashboard
import "github.com/fluxorio/fluxor/pkg/web"

router := server.FastRouter()
web.RegisterDashboard(router, "/dashboard")

// Dashboard sẽ có sẵn tại:
// http://localhost:8080/dashboard
```



## Files to Create

1. **New Files**:

- `pkg/core/concurrency/dashboard.go` - Metrics collection API
- `pkg/web/dashboard_handler.go` - HTTP handlers
- `pkg/web/dashboard.html` - Dashboard HTML
- `pkg/web/dashboard.js` - Dashboard JavaScript
- `pkg/web/dashboard.css` - Dashboard styles (optional)

2. **Modified Files**:

- `pkg/core/concurrency/executor_impl.go` - Expose executor ID
- `pkg/core/concurrency/workerpool_impl.go` - Expose pool ID
- Integration với web server

## Features

1. **Real-time Updates**

- Auto-refresh mỗi 1-2 giây
- Smooth updates không reload page

2. **Simple UI**

- Clean, modern design
- Responsive (mobile-friendly)
- Dark theme support

3. **Basic Metrics**

- Queue length và utilization
- Throughput (tasks/second)
- Worker utilization
- Task counts

4. **Easy Integration**

- Single route registration
- No external dependencies (hoặc minimal)
- Works với existing web server