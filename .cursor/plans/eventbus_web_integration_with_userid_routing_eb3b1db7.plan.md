---
name: EventBus Web Integration with UserID Routing
overview: "Tích hợp EventBus routing vào web package: tự động extract UserID từ JWT/Context/Header với thứ tự ưu tiên, thêm helper methods cho EventBus operations với automatic routing, và cải thiện implementation để đảm bảo EventBus sử dụng routing keys cho EventLoopGroup."
todos:
  - id: add_userid_method
    content: "Thêm UserID() method vào FastRequestContext với priority: JWT → Context → Header"
    status: pending
  - id: add_routing_headers
    content: Thêm GetRoutingHeaders() method để tạo headers map cho EventBus
    status: pending
  - id: add_helper_methods
    content: "Thêm helper methods: PublishWithRouting, SendWithRouting, RequestWithRouting"
    status: pending
  - id: improve_eventbus_extraction
    content: Cải thiện EventBus để extract routing keys từ headers/context
    status: pending
  - id: add_routing_middleware
    content: Tạo routing middleware (optional) để auto-extract và set UserID
    status: pending
  - id: update_documentation
    content: Update EVENTBUS_FLOW.md với web integration examples
    status: pending
  - id: add_tests
    content: Thêm unit tests và integration tests cho UserID extraction và routing
    status: pending
---

# EventBus Web Integration với UserID Routing

## Mục tiêu

Tích hợp EventBus routing vào web package để:

1. Tự động extract UserID từ JWT claims, context, hoặc headers (theo thứ tự ưu tiên)
2. Tự động set routing headers (X-User-ID, X-Request-ID) cho EventBus
3. Thêm helper methods trong FastRequestContext cho EventBus operations
4. Đảm bảo EventBus sử dụng routing keys cho EventLoopGroup

## Architecture Flow

```mermaid
flowchart TD
    A[HTTP Request] --> B[FastRequestContext]
    B --> C{Extract UserID}
    C -->|Priority 1| D[JWT Claims]
    C -->|Priority 2| E[Request Context]
    C -->|Priority 3| F[HTTP Header X-User-ID]
    D --> G[Set Routing Headers]
    E --> G
    F --> G
    G --> H[EventBus.Publish/Send]
    H --> I[EventLoopGroup Dispatch]
    I --> J[Route by UserID hash]
    J --> K[EventLoop CPU-based]
```

## Implementation Plan

### 1. Thêm UserID extraction vào FastRequestContext

**File**: `pkg/web/fasthttp_server.go`

Thêm method `UserID()` vào `FastRequestContext`:

- Priority 1: JWT claims (sử dụng `auth.GetUserID()` nếu JWT middleware đã chạy)
- Priority 2: Request context (nếu đã được set bởi middleware)
- Priority 3: HTTP Header `X-User-ID`
- Return empty string nếu không tìm thấy

Thêm method `GetRoutingHeaders()` để tạo headers map cho EventBus:

- `X-User-ID`: từ `UserID()`
- `X-Request-ID`: từ `RequestID()`
- `X-Session-ID`: optional (nếu có trong context)

### 2. Thêm EventBus Helper Methods

**File**: `pkg/web/fasthttp_server.go`

Thêm các helper methods vào `FastRequestContext`:

- `PublishWithRouting(address, body)` - Publish với automatic routing
- `SendWithRouting(address, body, timeout)` - Send với automatic routing  
- `RequestWithRouting(address, body, timeout)` - Request với automatic routing

Các methods này sẽ:

1. Tự động extract UserID và RequestID
2. Tạo routing headers map
3. Call EventBus methods với headers được inject vào context

### 3. Cải thiện EventBus Integration

**File**: `pkg/core/eventbus_impl.go`

Đảm bảo `Publish` và `Send` extract routing keys từ:

- Headers trong message (nếu có)
- Context (nếu headers được set trong context)
- Fallback to round-robin nếu không có key

Cải thiện `publishViaEventLoop` và `sendViaEventLoop` để:

- Extract routing key từ headers trước khi dispatch
- Set routing key vào Event để Dispatcher có thể route đúng

### 4. Tạo Routing Middleware (Optional)

**File**: `pkg/web/middleware/routing.go` (new)

Middleware tự động:

- Extract UserID từ JWT/Header
- Set vào request context để reuse
- Set routing headers vào request (cho tracing)

### 5. Update Documentation

**Files**:

- `pkg/core/EVENTBUS_FLOW.md` - Update với web integration examples
- `pkg/web/README.md` (nếu có) - Document helper methods

## Files to Modify/Create

### New Files:

1. `pkg/web/middleware/routing.go` - Routing middleware (optional)
2. `pkg/web/middleware/routing_test.go` - Tests

### Modified Files:

1. `pkg/web/fasthttp_server.go` - Add UserID() và helper methods
2. `pkg/core/eventbus_impl.go` - Improve header extraction và routing
3. `pkg/core/EVENTBUS_FLOW.md` - Update documentation với web examples

## Implementation Details

### FastRequestContext.UserID()

```go
func (c *FastRequestContext) UserID() string {
    // Priority 1: JWT Claims (if JWT middleware was used)
    if userID, err := auth.GetUserID(c, "user"); err == nil && userID != "" {
        return userID
    }
    
    // Priority 2: Request Context (if set by middleware)
    if userID, ok := c.Get("user_id").(string); ok && userID != "" {
        return userID
    }
    
    // Priority 3: HTTP Header
    if userID := string(c.RequestCtx.Request.Header.Peek("X-User-ID")); userID != "" {
        return userID
    }
    
    return ""
}
```

### FastRequestContext.GetRoutingHeaders()

```go
func (c *FastRequestContext) GetRoutingHeaders() map[string]string {
    headers := make(map[string]string)
    
    if userID := c.UserID(); userID != "" {
        headers["X-User-ID"] = userID
    }
    
    if requestID := c.RequestID(); requestID != "" {
        headers["X-Request-ID"] = requestID
    }
    
    if sessionID, ok := c.Get("session_id").(string); ok && sessionID != "" {
        headers["X-Session-ID"] = sessionID
    }
    
    return headers
}
```

### FastRequestContext.PublishWithRouting()

```go
func (c *FastRequestContext) PublishWithRouting(address string, body interface{}) error {
    // Get routing headers
    headers := c.GetRoutingHeaders()
    
    // Create context with headers
    ctx := c.Context()
    if len(headers) > 0 {
        // Store headers in context for EventBus to extract
        for k, v := range headers {
            ctx = context.WithValue(ctx, "header_"+k, v)
        }
    }
    
    // Publish with context that has routing headers
    return c.EventBus.Publish(address, body)
}
```

### EventBus Header Extraction

Cải thiện `publishViaEventLoop` để extract routing key từ headers:

- Check message headers trước
- Check context nếu headers không có trong message
- Set routing key vào Event để Dispatcher route đúng

## Testing Strategy

1. Unit tests cho `UserID()` extraction với các nguồn khác nhau
2. Unit tests cho helper methods
3. Integration tests với JWT middleware
4. Integration tests với EventLoopGroup routing

## Migration Guide

### Before:

```go
// Manual header extraction
userID := string(ctx.RequestCtx.Request.Header.Peek("X-User-ID"))
headers := map[string]string{"X-User-ID": userID}
// Manual EventBus call with headers
```

### After:

```go
// Automatic routing
err := ctx.PublishWithRouting("user.events", payload)
// UserID automatically extracted and used for routing
```

## Benefits

- ✅ Automatic UserID extraction từ multiple sources
- ✅ Consistent routing headers cho EventBus
- ✅ Simplified API cho developers
- ✅ Better integration với EventLoopGroup
- ✅ Cache locality (same user → same EventLoop)