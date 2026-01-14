---
name: Fluxor SSR 4-Layer Architecture Refactor
overview: "Refactor SSR backend từ 2-layer (Handler → WordPress Client) sang 4-layer architecture chuẩn: Transport → Application Service → Domain → Storage Adapter, với EventBus integration cho reactive patterns."
todos:
  - id: "1"
    content: "Tạo Domain Layer: post.go, post_query.go, errors.go"
    status: completed
  - id: "2"
    content: "Tạo Storage Adapter: wordpress_repository.go với PostRepository interface"
    status: completed
  - id: "3"
    content: "Tạo Application Service: post_query_service.go với EventBus integration"
    status: completed
  - id: "4"
    content: "Refactor Handlers: tách business logic, chỉ giữ HTTP concerns"
    status: completed
  - id: "5"
    content: "Wire dependencies trong main.go: EventBus, Repository, Service, Handlers"
    status: completed
  - id: "6"
    content: "Thêm EventBus consumers: metrics collector, logging service"
    status: completed
  - id: "7"
    content: "Viết tests cho từng layer: domain (unit), repository (integration), service (unit với mocks)"
    status: completed
  - id: "8"
    content: "Update documentation: architecture diagram, migration guide"
    status: completed
---

# Fluxor SSR 4-Layer Architecture Refactor

## Mục tiêu

Refactor từ kiến trúc 2-layer hiện tại (Handler → WordPress Client) sang 4-layer architecture phù hợp với Fluxor reactive patterns và SSR use-case.

## Kiến trúc hiện tại (Vấn đề)

```
HTTP Handler (handleWordPressPosts)
  └── WordPress Client (trực tiếp)
      └── HTTP Request → WordPress API
```

**Vấn đề:**

- Handler có quá nhiều logic (parse params, transform data, set headers)
- Không tách biệt business logic
- Khó test (phải mock HTTP)
- Khó mở rộng (thêm cache, search, RSS)
- Không có Domain layer
- Không có EventBus integration

## Kiến trúc mới (4-Layer)

```
Transport Layer (HTTP Handler)
  └── Application Service (Query Service)
       └── Domain (Post, PostQuery)
            └── Storage Adapter (WordPress Repository)
```

### Layer 1: Transport (HTTP Handler)

**File:** `cmd/ssr-example/handlers/posts_handler.go`

**Nhiệm vụ:**

- Nhận HTTP request
- Parse query parameters
- Gọi Query Service
- Set HTTP headers (cache, CORS)
- Return JSON response

**Không có:**

- Business logic
- Data transformation
- Database access

### Layer 2: Application Service (Query Service)

**File:** `cmd/ssr-example/services/post_query_service.go`

**Nhiệm vụ:**

- Gom dữ liệu đúng shape cho view
- Pagination logic
- Sorting/filtering
- Cache coordination
- Publish events via EventBus (post.fetched, cache.miss, etc.)

**Interface:**

```go
type PostQueryService interface {
    ListPosts(ctx context.Context, opts ListPostsOptions) (*PostsResult, error)
    GetPost(ctx context.Context, id int) (*PostSummary, error)
    GetPostBySlug(ctx context.Context, slug string) (*PostSummary, error)
}
```

### Layer 3: Domain

**File:** `cmd/ssr-example/domain/post.go`, `cmd/ssr-example/domain/post_query.go`

**Nhiệm vụ:**

- Post entity với business rules
- PostQuery value object
- Domain validation

**Không biết:**

- HTTP
- Database
- Cache

### Layer 4: Storage Adapter

**File:** `cmd/ssr-example/adapters/wordpress_repository.go`

**Nhiệm vụ:**

- Implement PostRepository interface
- Wrap WordPress client
- Handle WordPress-specific errors
- Transform WordPress API response → Domain entities

**Interface:**

```go
type PostRepository interface {
    FindAll(ctx context.Context, opts FindOptions) ([]*Post, error)
    FindByID(ctx context.Context, id int) (*Post, error)
    FindBySlug(ctx context.Context, slug string) (*Post, error)
}
```

## So sánh với Spring vs Vert.x

### Spring Boot (Traditional)

```
Controller → Service → Repository → JPA → Database
```

- **Ưu điểm:** Mature, nhiều tooling
- **Nhược điểm:** Heavy, startup chậm, memory cao
- **Layer:** 5-6 layers (Controller, Service, Repository, Entity, DTO, Mapper)

### Vert.x (Reactive)

```
Router → Handler → Service → Repository → Database
         ↓
      EventBus (optional)
```

- **Ưu điểm:** Reactive, non-blocking, fast
- **Nhược điểm:** Java ecosystem, GC pauses
- **Layer:** 4 layers + EventBus

### Fluxor (Proposed)

```
HTTP Handler → Query Service → Domain → Repository
                    ↓
                EventBus (reactive)
```

- **Ưu điểm:** Go performance + Reactive patterns
- **Layer:** 4 layers + EventBus (tối ưu cho SSR)

## Folder Structure Mới

```
cmd/ssr-example/
├── main.go                    # Entry point, wire dependencies
├── handlers/                  # Transport Layer
│   ├── posts_handler.go       # HTTP handlers for posts
│   └── categories_handler.go  # HTTP handlers for categories
├── services/                  # Application Service Layer
│   ├── post_query_service.go  # Query service với EventBus
│   └── category_service.go
├── domain/                    # Domain Layer
│   ├── post.go                # Post entity
│   ├── post_query.go          # PostQuery value object
│   └── errors.go              # Domain errors
├── adapters/                  # Storage Adapter Layer
│   ├── wordpress_repository.go # WordPress implementation
│   └── cache_adapter.go       # Cache wrapper
└── config/
    └── wire.go                # Dependency injection (optional)
```

## EventBus Integration

### Events được publish:

1. `post.fetched` - Khi fetch posts thành công
2. `post.cache.miss` - Khi cache miss
3. `post.cache.hit` - Khi cache hit
4. `post.query.started` - Khi bắt đầu query
5. `post.query.completed` - Khi query hoàn thành

### Consumer examples:

- Metrics collector (count queries, cache hit rate)
- Logging service
- Analytics service

## Implementation Steps

### Step 1: Tạo Domain Layer

- [ ] `domain/post.go` - Post entity với business rules
- [ ] `domain/post_query.go` - PostQuery value object
- [ ] `domain/errors.go` - Domain-specific errors

### Step 2: Tạo Storage Adapter

- [ ] `adapters/wordpress_repository.go` - Implement PostRepository
- [ ] Wrap existing WordPress client
- [ ] Transform WordPress API → Domain entities

### Step 3: Tạo Application Service

- [ ] `services/post_query_service.go` - Query service
- [ ] Integrate EventBus (publish events)
- [ ] Cache coordination
- [ ] Pagination logic

### Step 4: Refactor Handlers

- [ ] `handlers/posts_handler.go` - Thin HTTP handlers
- [ ] Remove business logic
- [ ] Call Query Service
- [ ] Set HTTP headers

### Step 5: Wire Dependencies

- [ ] Update `main.go` để wire tất cả dependencies
- [ ] Inject EventBus vào Query Service
- [ ] Test end-to-end

## Code Examples

### Handler (Transport)

```go
func (h *PostsHandler) HandleListPosts(ctx *web.FastRequestContext) error {
    opts := parseListOptions(ctx)
    result, err := h.queryService.ListPosts(ctx.Context(), opts)
    if err != nil {
        return ctx.Error(err.Error(), 500)
    }
    ctx.SetHeader("Cache-Control", "public, max-age=300")
    return ctx.JSON(200, result)
}
```

### Query Service (Application)

```go
func (s *PostQueryService) ListPosts(ctx context.Context, opts ListPostsOptions) (*PostsResult, error) {
    s.eventBus.Publish("post.query.started", opts)
    
    posts, err := s.repository.FindAll(ctx, opts)
    if err != nil {
        return nil, err
    }
    
    s.eventBus.Publish("post.fetched", len(posts))
    return &PostsResult{Posts: posts, Count: len(posts)}, nil
}
```

### Repository (Storage Adapter)

```go
func (r *WordPressRepository) FindAll(ctx context.Context, opts FindOptions) ([]*domain.Post, error) {
    wpPosts, err := r.client.GetPosts(ctx, toWordPressOptions(opts))
    if err != nil {
        return nil, err
    }
    return r.transformToDomain(wpPosts), nil
}
```

## Testing Strategy

- **Unit tests:** Domain layer (không cần mocks)
- **Integration tests:** Repository với test WordPress API
- **Service tests:** Query Service với mocked Repository + EventBus
- **Handler tests:** HTTP handlers với mocked Query Service

## Migration Path

1. **Phase 1:** Tạo layer mới song song với code cũ
2. **Phase 2:** Migrate từng handler một
3. **Phase 3:** Remove old code
4. **Phase 4:** Add EventBus consumers (metrics, logging)

## Benefits

- ✅ Separation of concerns
- ✅ Testable (mock từng layer)
- ✅ Extensible (thêm RSS, search, API versions)
- ✅ Reactive (EventBus integration)
- ✅ Performance (cache ở đúng layer)
- ✅ Maintainable (mỗi layer có trách nhiệm rõ ràng)