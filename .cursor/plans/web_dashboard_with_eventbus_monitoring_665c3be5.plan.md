---
name: ""
overview: ""
todos: []
---

# Web Dashboard with EventBus Monitoring

## Overview

Tạo web dashboard tích hợp trong ứng dụng để theo dõi hệ thống, bao gồm:

- **Concurrency Metrics**: Queue length, throughput, worker utilization từ Executor và WorkerPool
- **EventBus Monitoring**: Message rates, consumer counts, processing times, addresses
- Real-time updates qua polling
- Simple, clean UI

## Implementation Plan

### Phase 1: EventBus Stats Interface

**Files**: `pkg/core/eventbus.go`, `pkg/core/eventbus_impl.go`

1. **Add Stats Method to EventBus Interface**

- `Stats() EventBusStats` method
- Trả về metrics về consumers, messages, addresses

2. **EventBusStats Structure**
   ```go
               type EventBusStats struct {
                   TotalAddresses      int
                   TotalConsumers      int
                   MessagesPublished   int64
                   MessagesSent        int64
                   MessagesRequested   int64
                   MessagesProcessed   int64
                   MessagesFailed      int64
                   AvgProcessingTime   time.Duration
                   AddressStats        []AddressStats
               }
               
               type AddressStats struct {
                   Address         string
                   ConsumerCount   int
                   QueueLength     int
                   MessagesTotal   int64
                   MessagesRate    float64 // messages/second
               }
   ```




3. **Implement Stats in eventBus**

- Track message counts by type
- Track consumer counts per address
- Calculate message rates
- Track processing times

### Phase 2: Dashboard API Endpoints

**Files**: `pkg/core/concurrency/dashboard.go` (new), `pkg/web/dashboard_handler.go` (new)

1. **Metrics API Endpoint**

- `GET /api/dashboard/metrics` - Trả về JSON với tất cả metrics
- Bao gồm Executor, WorkerPool, và EventBus metrics
- Format JSON dễ sử dụng cho frontend

2. **EventBus API Endpoint**

- `GET /api/dashboard/eventbus` - Trả về EventBus metrics chi tiết
- Address list với consumer counts
- Message rates by address

### Phase 3: Dashboard HTML/JavaScript

**Files**: `pkg/web/dashboard.html` (new), `pkg/web/dashboard.js` (new)

1. **Dashboard UI Layout**
   ```javascript
               ┌─────────────────────────────────────────┐
               │  Fluxor System Dashboard                │
               ├─────────────────────────────────────────┤
               │  Concurrency Metrics                    │
               │  [Queue] [Throughput] [Workers]         │
               ├─────────────────────────────────────────┤
               │  EventBus Metrics                       │
               │  [Messages/sec] [Consumers] [Addresses] │
               ├─────────────────────────────────────────┤
               │  EventBus Addresses Table               │
               │  Address | Consumers | Rate | Queue     │
               ├─────────────────────────────────────────┤
               │  Charts                                 │
               │  [Throughput Chart] [Message Rate]      │
               └─────────────────────────────────────────┘
   ```




2. **EventBus Monitoring Panels**

- Total messages/sec gauge
- Consumer count gauge
- Address count gauge
- Address table với details
- Message rate chart

3. **JavaScript Client**

- Fetch metrics từ `/api/dashboard/metrics`
- Update UI với data mới
- Auto-refresh mỗi 2 giây
- Display EventBus address table

### Phase 4: Integration with Web Server

**Files**: `pkg/web/dashboard_handler.go` (new), `pkg/web/fasthttp_server.go`

1. **Dashboard Route Registration**

- Register `/dashboard` route
- Serve HTML dashboard
- Serve static assets (JS, CSS)

2. **Metrics Collection**

- Collect metrics từ Executors, WorkerPools, và EventBus
- Aggregate metrics
- Format cho dashboard

## Detailed Implementation

### 1. EventBus Stats

**File**: `pkg/core/eventbus.go`

```go
type EventBusStats struct {
    TotalAddresses      int              `json:"totalAddresses"`
    TotalConsumers       int              `json:"totalConsumers"`
    MessagesPublished   int64            `json:"messagesPublished"`
    MessagesSent        int64            `json:"messagesSent"`
    MessagesRequested   int64            `json:"messagesRequested"`
    MessagesProcessed   int64            `json:"messagesProcessed"`
    MessagesFailed      int64            `json:"messagesFailed"`
    AvgProcessingTime   time.Duration    `json:"avgProcessingTime"`
    AddressStats        []AddressStats   `json:"addressStats"`
}

type AddressStats struct {
    Address       string  `json:"address"`
    ConsumerCount int     `json:"consumerCount"`
    QueueLength   int     `json:"queueLength"`
    MessagesTotal int64   `json:"messagesTotal"`
    MessagesRate  float64 `json:"messagesRate"` // messages/second
}
```

**File**: `pkg/core/eventbus_impl.go`

- Add metrics tracking (atomic counters)
- Implement Stats() method
- Track message counts by type
- Track consumer counts per address
- Calculate message rates

### 2. Dashboard API

**File**: `pkg/core/concurrency/dashboard.go` (new)

```go
type DashboardMetrics struct {
    Executors   []ExecutorMetrics   `json:"executors"`
    WorkerPools []WorkerPoolMetrics `json:"workerPools"`
    EventBus    EventBusMetrics     `json:"eventbus"`
    Timestamp   time.Time           `json:"timestamp"`
}

type EventBusMetrics struct {
    TotalAddresses      int              `json:"totalAddresses"`
    TotalConsumers      int              `json:"totalConsumers"`
    MessagesPublished   int64            `json:"messagesPublished"`
    MessagesSent        int64            `json:"messagesSent"`
    MessagesRequested   int64            `json:"messagesRequested"`
    MessagesProcessed   int64            `json:"messagesProcessed"`
    MessagesRate         float64          `json:"messagesRate"` // total messages/sec
    AddressStats        []AddressStats   `json:"addressStats"`
}
```



### 3. Dashboard HTML

**File**: `pkg/web/dashboard.html` (new)

- HTML với sections:
- Concurrency Metrics section
- EventBus Metrics section
- EventBus Addresses table
- Charts section
- Auto-refresh indicator

### 4. Dashboard JavaScript

**File**: `pkg/web/dashboard.js` (new)

- Fetch metrics từ `/api/dashboard/metrics`
- Update concurrency panels
- Update EventBus panels
- Update EventBus addresses table
- Simple charts (Chart.js hoặc native)
- Auto-refresh mỗi 2 giây

### 5. Web Server Integration

**File**: `pkg/web/dashboard_handler.go` (new)

- HTTP handler cho dashboard
- Serve HTML và static assets
- Register routes
- Collect metrics từ EventBus

## API Response Format

```json
{
  "executors": [...],
  "workerPools": [...],
  "eventbus": {
    "totalAddresses": 5,
    "totalConsumers": 12,
    "messagesPublished": 12345,
    "messagesSent": 5678,
    "messagesRequested": 234,
    "messagesProcessed": 18257,
    "messagesRate": 250.5,
    "addressStats": [
      {
        "address": "user.events",
        "consumerCount": 3,
        "queueLength": 15,
        "messagesTotal": 5000,
        "messagesRate": 100.2
      },
      {
        "address": "order.events",
        "consumerCount": 2,
        "queueLength": 8,
        "messagesTotal": 3000,
        "messagesRate": 75.5
      }
    ]
  },
  "timestamp": "2024-01-15T10:30:00Z"
}
```



## Dashboard Features

### Concurrency Section

- Queue Length và Utilization
- Throughput (tasks/second)
- Worker Utilization
- Task Counts (completed, rejected)

### EventBus Section

- Total Messages/sec
- Consumer Count
- Address Count
- Messages by Type (publish/send/request)
- Address Table với:
- Address name
- Consumer count
- Queue length
- Message rate
- Total messages

### Charts

- Throughput Chart (concurrency)
- Message Rate Chart (EventBus)
- Time series data (last 5 minutes)

## Files to Create

1. **New Files**:

- `pkg/core/concurrency/dashboard.go` - Metrics collection API
- `pkg/web/dashboard_handler.go` - HTTP handlers
- `pkg/web/dashboard.html` - Dashboard HTML
- `pkg/web/dashboard.js` - Dashboard JavaScript
- `pkg/web/dashboard.css` - Dashboard styles (optional)

2. **Modified Files**:

- `pkg/core/eventbus.go` - Add Stats() method
- `pkg/core/eventbus_impl.go` - Implement Stats() và metrics tracking
- `pkg/core/concurrency/executor_impl.go` - Expose executor ID
- `pkg/core/concurrency/workerpool_impl.go` - Expose pool ID

## Usage

```go
// Register dashboard
import "github.com/fluxorio/fluxor/pkg/web"

router := server.FastRouter()
web.RegisterDashboard(router, "/dashboard")

// Dashboard sẽ có sẵn tại:
// http://localhost:8080/dashboard
```



## Performance