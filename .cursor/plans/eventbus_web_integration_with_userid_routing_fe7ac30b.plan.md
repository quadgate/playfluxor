---
name: EventBus Web Integration with UserID Routing
overview: "Tích hợp EventBus routing với web package: tự động extract UserID từ JWT/Context/Header và thêm helper methods cho EventBus operations với automatic routing."
todos: []
---

# EventBus Web Integration với UserID Routing

## Mục tiêu

Tích hợp EventBus routing vào web package để:

1. Tự động extract UserID từ JWT claims, context, hoặc headers
2. Tự động set routing headers (X-User-ID, X-Request-ID) cho EventBus
3. Thêm helper methods trong FastRequestContext cho EventBus operations
4. Đảm bảo EventBus sử dụng routing keys cho EventLoopGroup

## Architecture Flow

```mermaid
flowchart TD
    A[HTTP Request] --> B[FastRequestContext]
    B --> C{Extract UserID}
    C -->|JWT Claims| D[GetUserID from JWT]
    C -->|Context| E[GetUserID from Context]
    C -->|Header| F[GetUserID from X-User-ID]
    D --> G[Set Routing Headers]
    E --> G
    F --> G
    G --> H[EventBus.Publish/Send]
    H --> I[EventLoopGroup Dispatch]
    I --> J[Route by UserID]
```

## Implementation Plan

### 1. Thêm UserID extraction vào FastRequestContext

**File**: `pkg/web/fasthttp_context.go`

- Thêm method `UserID()` để extract UserID từ nhiều nguồn:
  - JWT claims (user_id, sub, id)
  - Context (nếu đã lưu từ middleware)
  - HTTP Header (X-User-ID)
- Thêm method `GetRoutingHeaders()` để tạo headers cho EventBus routing

### 2. Tạo Routing Middleware

**File**: `pkg/web/middleware/routing.go` (new)

- Middleware tự động extract UserID và set vào context
- Set routing headers (X-User-ID, X-Request-ID) vào request context
- Optional: có thể set vào response headers cho tracing

### 3. Thêm EventBus Helper Methods

**File**: `pkg/web/fasthttp_context.go`

- `PublishWithRouting(address, body)` - Publish với automatic routing
- `SendWithRouting(address, body, timeout)` - Send với automatic routing
- `RequestWithRouting(address, body, timeout)` - Request với automatic routing
- Các methods này tự động:
  - Extract UserID và RequestID
  - Set routing headers
  - Call EventBus với headers

### 4. Cải thiện EventBus Integration

**File**: `pkg/core/eventbus_impl.go`

- Đảm bảo `Publish` và `Send` extract routing keys từ headers
- Sử dụng headers từ context nếu có
- Fallback to round-robin nếu không có key

### 5. Update Documentation

**Files**:

- `pkg/web/README.md` (nếu có)
- `pkg/core/EVENTBUS_FLOW.md`

- Document cách sử dụng routing middleware
- Document helper methods
- Examples với JWT authentication

## Files to Modify/Create

### New Files:

1. `pkg/web/middleware/routing.go` - Routing middleware
2. `pkg/web/middleware/routing_test.go` - Tests

### Modified Files:

1. `pkg/web/fasthttp_context.go` - Add UserID() và helper methods
2. `pkg/core/eventbus_impl.go` - Improve header extraction
3. `pkg/core/EVENTBUS_FLOW.md` - Update documentation

## Implementation Details

### FastRequestContext.UserID()

```go
func (c *FastRequestContext) UserID() string {
    // 1. Try JWT claims (if JWT middleware was used)
    if userID, err := auth.GetUserID(c, "user"); err == nil {
        return userID
    }
    
    // 2. Try context
    if userID := c.Get("user_id"); userID != nil {
        if id, ok := userID.(string); ok {
            return id
        }
    }
    
    // 3. Try header
    if userID := string(c.Request.Header.Peek("X-User-ID")); userID != "" {
        return userID
    }
    
    return ""
}
```

### Routing Middleware

```go
func RoutingMiddleware() FastMiddleware {
    return func(next FastRequestHandler) FastRequestHandler {
        return func(ctx *FastRequestContext) error {
            // Extract and set UserID
            userID := ctx.UserID()
            if userID != "" {
                ctx.Set("user_id", userID)
                ctx.Request.Header.Set("X-User-ID", userID)
            }
            
            // Ensure RequestID is set
            requestID := ctx.RequestID()
            if requestID != "" {
                ctx.Request.Header.Set("X-Request-ID", requestID)
            }
            
            return next(ctx)
        }
    }
}
```

### Helper Methods

```go
func (c *FastRequestContext) PublishWithRouting(address string, body interface{}) error {
    headers := c.GetRoutingHeaders()
    // Use EventBus.Publish with headers
    // EventBus will extract routing key from headers
}
```

## Testing Strategy

1. Unit tests cho UserID extraction (JWT, context, header)
2. Integration tests cho routing middleware
3. Integration tests cho helper methods với EventBus
4. Test EventLoopGroup routing với UserID

## Benefits

- ✅ Automatic routing based on UserID
- ✅ Cache locality (same user → same EventLoop)
- ✅ Easy to use (helper methods)
- ✅ Flexible (works with/without JWT)
- ✅ Backward compatible (existing code still works)