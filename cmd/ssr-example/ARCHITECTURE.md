# SSR Example Architecture

## Overview

SSR Example sử dụng **4-Layer Architecture** phù hợp với Fluxor reactive patterns và SSR use-case.

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                    Transport Layer                          │
│                  (HTTP Handlers)                            │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  handlers/posts_handler.go                            │  │
│  │  - Parse HTTP request                                 │  │
│  │  - Call Query Service                                 │  │
│  │  - Set HTTP headers                                   │  │
│  │  - Return JSON response                               │  │
│  └──────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│              Application Service Layer                       │
│              (Query Service)                                 │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  services/post_query_service.go                       │  │
│  │  - Aggregate data for view                            │  │
│  │  - Pagination logic                                   │  │
│  │  - Cache coordination                                 │  │
│  │  - Publish events via EventBus                        │  │
│  └──────────────────────────────────────────────────────┘  │
│                            ↓                                │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  services/post_metrics.go                            │  │
│  │  - Collect metrics from events                        │  │
│  │  - Track query performance                            │  │
│  └──────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│                    Domain Layer                              │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  domain/post.go                                       │  │
│  │  - Post entity với business rules                     │  │
│  │  - IsPublished(), IsPublic()                          │  │
│  │  - Validate()                                          │  │
│  └──────────────────────────────────────────────────────┘  │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  domain/post_query.go                                 │  │
│  │  - PostQuery value object                             │  │
│  │  - Validation logic                                   │  │
│  └──────────────────────────────────────────────────────┘  │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  domain/repository.go                                │  │
│  │  - PostRepository interface (dependency inversion)   │  │
│  └──────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│              Storage Adapter Layer                           │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  adapters/wordpress_repository.go                   │  │
│  │  - Implement PostRepository                         │  │
│  │  - Wrap WordPress client                            │  │
│  │  - Transform WordPress API → Domain entities        │  │
│  └──────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
                            ↓
                    WordPress REST API
```

## Layer Responsibilities

### 1. Transport Layer (Handlers)

**Location:** `handlers/`

**Responsibilities:**
- Parse HTTP request (query params, path params)
- Call Application Service
- Set HTTP headers (cache, CORS)
- Return JSON response
- Handle HTTP errors

**DO NOT:**
- Business logic
- Data transformation
- Database access
- Cache logic

**Example:**
```go
func (h *PostsHandler) HandleListPosts(ctx *web.FastRequestContext) error {
    opts := parseListPostsOptions(ctx)
    result, err := h.queryService.ListPosts(ctx.Context(), opts)
    if err != nil {
        return ctx.Error(err.Error(), 500)
    }
    ctx.SetHeader("Cache-Control", "public, max-age=300")
    return ctx.JSON(200, result)
}
```

### 2. Application Service Layer

**Location:** `services/`

**Responsibilities:**
- Aggregate data for view
- Pagination logic
- Sorting/filtering
- Cache coordination
- Publish events via EventBus

**Example:**
```go
func (s *PostQueryService) ListPosts(ctx context.Context, opts ListPostsOptions) (*PostsResult, error) {
    s.eventBus.Publish("post.query.started", opts)
    posts, err := s.repository.FindAll(ctx, query)
    s.eventBus.Publish("post.fetched", len(posts))
    return &PostsResult{Posts: posts}, nil
}
```

### 3. Domain Layer

**Location:** `domain/`

**Responsibilities:**
- Business rules
- Domain entities
- Value objects
- Domain validation
- Repository interfaces (dependency inversion)

**DO NOT KNOW:**
- HTTP
- Database
- Cache
- EventBus

**Example:**
```go
func (p *Post) IsPublished() bool {
    return p.Status == "publish"
}

func (p *Post) Validate() error {
    if p.ID <= 0 {
        return ErrInvalidPostID
    }
    // ...
}
```

### 4. Storage Adapter Layer

**Location:** `adapters/`

**Responsibilities:**
- Implement Repository interfaces
- Wrap external clients (WordPress, DB, etc.)
- Transform external data → Domain entities
- Handle external-specific errors

**Example:**
```go
func (r *WordPressRepository) FindAll(ctx context.Context, query *domain.PostQuery) ([]*domain.Post, error) {
    wpPosts, err := r.client.GetPosts(ctx, toWordPressOptions(query))
    return r.transformToDomain(wpPosts), nil
}
```

## EventBus Integration

### Events Published

1. **post.query.started** - Khi bắt đầu query
   ```go
   {"page": 1, "per_page": 10, "search": "..."}
   ```

2. **post.fetched** - Khi fetch posts thành công
   ```go
   {"count": 5, "page": 1}
   ```

3. **post.query.error** - Khi có lỗi
   ```go
   {"error": "failed to fetch", "id": 123}
   ```

4. **post.query.completed** - Khi query hoàn thành
   ```go
   {"count": 5, "page": 1}
   ```

### Event Consumers

1. **Metrics Collector** (`services/post_metrics.go`)
   - Track query counts
   - Track success/failure rates
   - Track posts fetched

2. **Logging Service** (in `main.go`)
   - Log errors
   - Log query performance

## Dependency Flow

```
main.go
  ├── WordPress Client (pkg/wordpress)
  ├── WordPress Repository (adapters)
  │   └── PostRepository interface (domain)
  ├── Post Query Service (services)
  │   ├── PostRepository (injected)
  │   └── EventBus (injected)
  ├── Posts Handler (handlers)
  │   └── Post Query Service (injected)
  └── EventBus Consumers
      ├── Metrics Collector
      └── Logging Service
```

## Comparison with Other Architectures

### Spring Boot
```
Controller → Service → Repository → JPA → Database
```
- **Layers:** 5-6 layers
- **Pros:** Mature, nhiều tooling
- **Cons:** Heavy, startup chậm, memory cao

### Vert.x
```
Router → Handler → Service → Repository → Database
         ↓
      EventBus
```
- **Layers:** 4 layers + EventBus
- **Pros:** Reactive, non-blocking, fast
- **Cons:** Java ecosystem, GC pauses

### Fluxor (This Implementation)
```
HTTP Handler → Query Service → Domain → Repository
                    ↓
                EventBus
```
- **Layers:** 4 layers + EventBus
- **Pros:** Go performance + Reactive patterns
- **Optimized for:** SSR use-case

## Benefits

✅ **Separation of concerns** - Mỗi layer có trách nhiệm rõ ràng
✅ **Testable** - Mock từng layer dễ dàng
✅ **Extensible** - Dễ thêm RSS, search, API versions
✅ **Reactive** - EventBus integration
✅ **Performance** - Cache ở đúng layer
✅ **Maintainable** - Code dễ đọc, dễ maintain

## Testing Strategy

- **Domain tests:** Unit tests, không cần mocks
- **Repository tests:** Integration tests với test WordPress API
- **Service tests:** Unit tests với mocked Repository + EventBus
- **Handler tests:** HTTP handler tests với mocked Service

## Migration from Old Architecture

Old architecture (2-layer):
```go
Handler → WordPress Client
```

New architecture (4-layer):
```go
Handler → Query Service → Domain → Repository → WordPress Client
```

Migration steps:
1. ✅ Create Domain layer
2. ✅ Create Repository adapter
3. ✅ Create Query Service
4. ✅ Refactor Handlers
5. ✅ Wire dependencies
6. ✅ Add EventBus consumers
7. ✅ Remove old handlers

## File Structure

```
cmd/ssr-example/
├── main.go                    # Wire dependencies
├── handlers/                  # Transport Layer
│   └── posts_handler.go
├── services/                  # Application Service Layer
│   ├── post_query_service.go
│   └── post_metrics.go
├── domain/                    # Domain Layer
│   ├── post.go
│   ├── post_query.go
│   ├── repository.go
│   ├── errors.go
│   └── *_test.go
└── adapters/                  # Storage Adapter Layer
    └── wordpress_repository.go
```
