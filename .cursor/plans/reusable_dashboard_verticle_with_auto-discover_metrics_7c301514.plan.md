---
name: Reusable Dashboard Verticle with Auto-Discover Metrics
overview: Tạo một reusable DashboardVerticle có thể deploy vào bất kỳ app nào, kèm helper functions để auto-register executors/worker pools cho metrics collection.
todos:
  - id: create_dashboard_verticle
    content: Create pkg/web/dashboard/verticle.go với reusable DashboardVerticle struct và methods
    status: completed
  - id: create_metrics_helpers
    content: Create pkg/core/concurrency/metrics_helpers.go với NewExecutorWithMetrics và NewWorkerPoolWithMetrics helper functions
    status: completed
  - id: update_dashboard_readme
    content: Update pkg/web/dashboard/README.md với DashboardVerticle usage và examples
    status: completed
    dependencies:
      - create_dashboard_verticle
  - id: refactor_dashboard_example
    content: Refactor cmd/dashboard-example/main.go để sử dụng DashboardVerticle từ package
    status: completed
    dependencies:
      - create_dashboard_verticle
      - create_metrics_helpers
  - id: update_example_readme
    content: Update cmd/dashboard-example/README.md với pattern mới và usage examples
    status: completed
    dependencies:
      - refactor_dashboard_example
---

#Reusable Dashboard Verticle với Auto-Discover Metrics

## Mục tiêu

Tạo một reusable `DashboardVerticle` có thể deploy vào bất kỳ app nào để hiển thị metrics, kèm helper functions để dễ dàng auto-register executors/worker pools cho metrics collection.

## Kiến trúc

```javascript
┌─────────────────────────────────────┐
│   Application (e.g., queue-rpc)     │
│                                     │
│  ┌──────────────────────────────┐  │
│  │  Main Verticles              │  │
│  │  - QueueRPCServerVerticle    │  │
│  │  - OtherVerticle             │  │
│  └──────────────────────────────┘  │
│           │                         │
│           │ Deploy                  │
│           ▼                         │
│  ┌──────────────────────────────┐  │
│  │  DashboardVerticle           │  │
│  │  - HTTP Server (:8080)       │  │
│  │  - Dashboard Routes          │  │
│  │  - Metrics Collection        │  │
│  └──────────────────────────────┘  │
│           │                         │
│           │ Read Metrics            │
│           ▼                         │
│  ┌──────────────────────────────┐  │
│  │  Metrics Registry            │  │
│  │  - Registered Executors      │  │
│  │  - Registered Worker Pools   │  │
│  └──────────────────────────────┘  │
└─────────────────────────────────────┘
```



## Implementation Plan

### Phase 1: Tạo Reusable DashboardVerticle

**File**: `pkg/web/dashboard/verticle.go`

- Tạo `DashboardVerticle` struct embedding `BaseVerticle`
- `Start()` method:
- Setup HTTP server với config từ context (port từ config hoặc default)
- Register dashboard routes sử dụng `dashboard.Register()`
- Không tạo test executor (app sẽ tự register executors/worker pools)
- `Stop()` method:
- Stop HTTP server gracefully
- Constructor: `NewDashboardVerticle()` với optional config (address, prefix)

### Phase 2: Helper Functions cho Auto-Registration

**File**: `pkg/core/concurrency/metrics_helpers.go` (NEW)Tạo helper functions để dễ dàng tạo và auto-register executors/worker pools:

- `NewExecutorWithMetrics(ctx, id, config)` - Tạo executor và tự động register với ID
- `NewWorkerPoolWithMetrics(ctx, id, config)` - Tạo worker pool và tự động register với ID
- Helper này sẽ:

1. Tạo executor/worker pool bằng `NewExecutor()`/`NewWorkerPool()`
2. Tự động register với `RegisterExecutor()`/`RegisterWorkerPool()`
3. Return executor/worker pool để app sử dụng

Lưu ý: "Auto-discover" ở đây có nghĩa là tự động register khi tạo, không phải thực sự auto-discover tất cả instances (vì không thể track được mà không modify core).

### Phase 3: Example Integration

**File**: `cmd/dashboard-example/main.go` (UPDATE)

- Refactor để sử dụng `DashboardVerticle` từ `pkg/web/dashboard`
- Remove test executor setup (hoặc giữ lại làm example)
- Show cách deploy dashboard verticle

**Option**: Tạo example mới hoặc update existing example để show cách tích hợp dashboard vào app thực tế.

## Files to Create/Modify

### New Files:

1. `pkg/web/dashboard/verticle.go` - Reusable DashboardVerticle
2. `pkg/core/concurrency/metrics_helpers.go` - Helper functions cho auto-registration

### Modified Files:

1. `pkg/web/dashboard/README.md` - Update documentation với DashboardVerticle usage
2. `cmd/dashboard-example/main.go` - Refactor để sử dụng DashboardVerticle
3. `cmd/dashboard-example/README.md` - Update với pattern mới

## Usage Pattern

```go
// In any application's main.go:
func main() {
    app, err := entrypoint.NewMainVerticle("")
    
    // Deploy application verticles
    app.DeployVerticle(NewQueueRPCServerVerticle())
    
    // Deploy dashboard (add-on)
    app.DeployVerticle(dashboard.NewDashboardVerticle())
    
    app.Start()
}

// In application verticles, use helpers:
executor := concurrency.NewExecutorWithMetrics(
    ctx.GoCMD().Context(),
    "queue-processor",  // ID for metrics
    config,
)
// Executor is automatically registered for metrics collection
```



## Design Decisions

1. **DashboardVerticle là reusable**: Có thể deploy vào bất kỳ app nào, không cần modify app code nhiều
2. **Helper functions**: Để dễ dàng auto-register, nhưng vẫn cần provide ID (vì metrics cần identify từng executor/worker pool)
3. **No breaking changes**: Không modify `NewExecutor()`/`NewWorkerPool()` existing, chỉ thêm helper functions
4. **Optional**: Dashboard là optional add-on, app vẫn chạy được nếu không deploy dashboard

## Testing

- Test DashboardVerticle start/stop