# Data Approach: Fluxor Data Management Guide

This guide explains how to work with data in Fluxor applications, covering database access, connection pooling, caching, JSON handling, and data patterns.

## Mental Model: What is Data in Fluxor?

Fluxor provides comprehensive data management tools that make it easy to:
- ✅ Connect to databases with connection pooling (HikariCP-like)
- ✅ Cache data efficiently (in-memory, Redis)
- ✅ Handle JSON data seamlessly
- ✅ Manage data access patterns
- ✅ Work with transactions and queries

**Think of it as**: "Production-ready data layer with built-in pooling, caching, and JSON support."

## Quick Start: Your First Database Connection

### Fluxor Approach

Create a database connection with connection pooling:

```go
package main

import (
    "github.com/fluxorio/fluxor/pkg/core"
    "github.com/fluxorio/fluxor/pkg/datanas"
    "github.com/fluxorio/fluxor/pkg/web"
)

type ApiVerticle struct {
    *core.BaseVerticle
    db *datanas.DatabaseComponent
}

func (v *ApiVerticle) doStart(ctx core.FluxorContext) error {
    // Create database component with pooling
    v.db = datanas.NewDatabaseComponent(
        datanas.DefaultPoolConfig(
            "postgres://user:pass@localhost/dbname",
            "postgres",
        ),
    )
    v.db.SetParent(v.BaseVerticle)
    
    if err := v.db.Start(ctx); err != nil {
        return err
    }
    
    // Setup HTTP server
    server := web.NewFastHTTPServer(ctx.GoCMD(), web.DefaultFastHTTPServerConfig(":8080"))
    router := server.FastRouter()
    
    router.GETFast("/users/:id", func(c *web.FastRequestContext) error {
        var name string
        err := v.db.QueryRow(
            c.Context(),
            "SELECT name FROM users WHERE id = $1",
            c.Param("id"),
        ).Scan(&name)
        
        if err != nil {
            return c.JSON(404, map[string]interface{}{"error": "not found"})
        }
        
        return c.JSON(200, map[string]interface{}{"name": name})
    })
    
    go server.Start()
    return nil
}

func (v *ApiVerticle) doStop(ctx core.FluxorContext) error {
    if v.db != nil {
        return v.db.Stop(ctx)
    }
    return nil
}
```

## Pattern Mapping: Data Access Patterns

### 1. Database Connection Pooling

**Traditional Approach:**
```go
// Manual connection management
db, err := sql.Open("postgres", dsn)
// No pooling configuration
// Manual connection handling
```

**Fluxor Approach:**
```go
// Automatic connection pooling (HikariCP-like)
config := datanas.DefaultPoolConfig(dsn, "postgres")
// MaxOpenConns: 25
// MaxIdleConns: 5
// ConnMaxLifetime: 5 minutes
// ConnMaxIdleTime: 10 minutes

component := datanas.NewDatabaseComponent(config)
component.Start(ctx)

// Pool automatically manages connections
rows, err := component.Query(ctx, "SELECT * FROM users")
```

### 2. Database Queries

**Traditional Approach:**
```go
// Manual query execution
rows, err := db.Query("SELECT * FROM users")
defer rows.Close()
for rows.Next() {
    var id int
    var name string
    rows.Scan(&id, &name)
}
```

**Fluxor Approach:**
```go
// Context-aware queries with automatic resource management
rows, err := component.Query(ctx.Context(), "SELECT * FROM users")
if err != nil {
    return err
}
defer rows.Close()

for rows.Next() {
    var user User
    if err := rows.Scan(&user.ID, &user.Name); err != nil {
        return err
    }
    // Process user
}
```

### 3. Transactions

**Traditional Approach:**
```go
// Manual transaction management
tx, err := db.Begin()
if err != nil {
    return err
}
defer tx.Rollback()

// Execute queries
_, err = tx.Exec("INSERT INTO users ...")
if err != nil {
    return err
}

err = tx.Commit()
```

**Fluxor Approach:**
```go
// Context-aware transactions
tx, err := component.Begin(ctx.Context())
if err != nil {
    return err
}
defer tx.Rollback()

// Execute queries in transaction
_, err = tx.Exec("INSERT INTO users ...")
if err != nil {
    return err
}

err = tx.Commit()
if err != nil {
    return err
}
```

### 4. Caching

**Traditional Approach:**
```go
// Manual cache management
cache := make(map[string]interface{})
cache["key"] = value
value := cache["key"]
```

**Fluxor Approach:**
```go
import "github.com/fluxorio/fluxor/pkg/cache"

// In-memory cache
cache := cache.NewMemoryCache()

// Set with TTL
cache.Set(ctx, "user:123", userData, 5*time.Minute)

// Get
value, err := cache.Get(ctx, "user:123")

// Redis cache
redisCache := cache.NewRedisCache(redisClient)
redisCache.Set(ctx, "user:123", userData, 10*time.Minute)
```

## Key Data Patterns

### Pattern 1: Database Component with Pooling

Use `DatabaseComponent` for automatic connection pooling:

```go
import (
    "github.com/fluxorio/fluxor/pkg/core"
    "github.com/fluxorio/fluxor/pkg/datanas"
)

type UserService struct {
    *core.BaseService
    db *datanas.DatabaseComponent
}

func NewUserService() *UserService {
    return &UserService{
        BaseService: core.NewBaseService("user-service", "user.service"),
        db: datanas.NewDatabaseComponent(
            datanas.DefaultPoolConfig(
                "postgres://user:pass@localhost/dbname",
                "postgres",
            ),
        ),
    }
}

func (s *UserService) doStart(ctx core.FluxorContext) error {
    s.db.SetParent(s.BaseVerticle)
    return s.db.Start(ctx)
}

func (s *UserService) doStop(ctx core.FluxorContext) error {
    return s.db.Stop(ctx)
}

func (s *UserService) GetUser(ctx context.Context, userID string) (*User, error) {
    var user User
    err := s.db.QueryRow(
        ctx,
        "SELECT id, name, email FROM users WHERE id = $1",
        userID,
    ).Scan(&user.ID, &user.Name, &user.Email)
    
    if err != nil {
        return nil, err
    }
    
    return &user, nil
}
```

### Pattern 2: Caching Layer

Add caching to reduce database load:

```go
import (
    "github.com/fluxorio/fluxor/pkg/cache"
    "time"
)

type UserService struct {
    *core.BaseService
    db    *datanas.DatabaseComponent
    cache cache.Cache
}

func (s *UserService) GetUser(ctx context.Context, userID string) (*User, error) {
    // Try cache first
    cacheKey := "user:" + userID
    if cached, err := s.cache.Get(ctx, cacheKey); err == nil {
        if user, ok := cached.(*User); ok {
            return user, nil
        }
    }
    
    // Cache miss - query database
    user, err := s.queryUserFromDB(ctx, userID)
    if err != nil {
        return nil, err
    }
    
    // Store in cache
    s.cache.Set(ctx, cacheKey, user, 5*time.Minute)
    
    return user, nil
}
```

### Pattern 3: JSON Data Handling

Fluxor provides seamless JSON handling:

```go
import (
    "github.com/fluxorio/fluxor/pkg/core"
    "github.com/fluxorio/fluxor/pkg/web"
)

// Automatic JSON encoding/decoding
router.POSTFast("/users", func(ctx *web.FastRequestContext) error {
    var user User
    if err := ctx.BindJSON(&user); err != nil {
        return ctx.JSON(400, map[string]interface{}{
            "error": "invalid json",
        })
    }
    
    // Save user to database
    _, err := db.Exec(ctx.Context(), 
        "INSERT INTO users (name, email) VALUES ($1, $2)",
        user.Name, user.Email,
    )
    
    if err != nil {
        return ctx.JSON(500, map[string]interface{}{
            "error": err.Error(),
        })
    }
    
    return ctx.JSON(201, user)
})

// JSON response
router.GETFast("/users/:id", func(ctx *web.FastRequestContext) error {
    user, err := getUserFromDB(ctx.Context(), ctx.Param("id"))
    if err != nil {
        return ctx.JSON(404, map[string]interface{}{
            "error": "not found",
        })
    }
    
    return ctx.JSON(200, user)
})
```

### Pattern 4: Transaction Management

Handle complex operations with transactions:

```go
func (s *UserService) CreateUserWithProfile(
    ctx context.Context,
    user *User,
    profile *Profile,
) error {
    // Start transaction
    tx, err := s.db.Begin(ctx)
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    // Insert user
    err = tx.QueryRow(
        ctx,
        "INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id",
        user.Name, user.Email,
    ).Scan(&user.ID)
    
    if err != nil {
        return err
    }
    
    // Insert profile
    _, err = tx.Exec(
        ctx,
        "INSERT INTO profiles (user_id, bio) VALUES ($1, $2)",
        user.ID, profile.Bio,
    )
    
    if err != nil {
        return err
    }
    
    // Commit transaction
    return tx.Commit()
}
```

## Data Packages

### 1. datanas Package - Database Connection Pooling

**Location**: `pkg/datanas`

**Features**:
- HikariCP-like configuration
- Built-in connection pooling
- Premium Pattern integration (`DatabaseComponent`)
- Pool statistics and monitoring
- Full context support

**Usage**:
```go
import "github.com/fluxorio/fluxor/pkg/datanas"

// Create pool
config := datanas.DefaultPoolConfig(dsn, "postgres")
component := datanas.NewDatabaseComponent(config)

// Use in verticle
component.Start(ctx)
rows, err := component.Query(ctx, "SELECT * FROM users")
```

**See**: [pkg/datanas/README.md](pkg/datanas/README.md)

### 2. cache Package - Caching Layer

**Location**: `pkg/cache`

**Features**:
- In-memory cache
- Redis cache support
- Multi-cache support
- TTL (Time To Live) support
- Context-aware operations

**Usage**:
```go
import "github.com/fluxorio/fluxor/pkg/cache"

// In-memory cache
cache := cache.NewMemoryCache()
cache.Set(ctx, "key", value, 5*time.Minute)

// Redis cache
redisCache := cache.NewRedisCache(redisClient)
redisCache.Set(ctx, "key", value, 10*time.Minute)
```

**See**: [pkg/cache/README.md](pkg/cache/README.md)

### 3. core.JSON - JSON Handling

**Location**: `pkg/core/json.go`

**Features**:
- Automatic JSON encoding/decoding
- Type aliases for convenience
- Fast JSON operations
- Request/Response JSON support

**Usage**:
```go
import "github.com/fluxorio/fluxor/pkg/core"

// JSON is automatically handled in web handlers
type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

// Automatic JSON encoding
ctx.JSON(200, user)

// Automatic JSON decoding
var user User
ctx.BindJSON(&user)
```

## Configuration

### Database Pool Configuration

```go
config := datanas.PoolConfig{
    DSN:             "postgres://user:pass@localhost/dbname",
    DriverName:      "postgres",
    MaxOpenConns:    25,              // Maximum open connections
    MaxIdleConns:    5,               // Maximum idle connections
    ConnMaxLifetime: 5 * time.Minute, // Connection max lifetime
    ConnMaxIdleTime: 10 * time.Minute, // Connection max idle time
}

// Or use defaults (HikariCP-like)
config := datanas.DefaultPoolConfig(dsn, "postgres")
```

### Cache Configuration

```go
// In-memory cache (no configuration needed)
cache := cache.NewMemoryCache()

// Redis cache
redisCache := cache.NewRedisCache(redisClient)

// Multi-cache (fallback chain)
multiCache := cache.NewMultiCache(
    cache.NewMemoryCache(),
    cache.NewRedisCache(redisClient),
)
```

## Best Practices

### 1. Connection Pooling

- **Configure pool size** based on database `max_connections`
- **Use context** for all database operations (timeout, cancellation)
- **Monitor pool statistics** regularly
- **Close resources** properly (rows, transactions)

```go
// ✅ Good: Context-aware query
rows, err := component.Query(ctx.Context(), "SELECT * FROM users")

// ❌ Bad: No context
rows, err := component.Query(context.Background(), "SELECT * FROM users")
```

### 2. Caching Strategy

- **Cache frequently accessed data** (user profiles, configurations)
- **Use appropriate TTL** (5-10 minutes for user data)
- **Invalidate cache** on updates
- **Use multi-level caching** (memory + Redis)

```go
// ✅ Good: Cache with TTL
cache.Set(ctx, "user:123", userData, 5*time.Minute)

// ❌ Bad: Cache forever
cache.Set(ctx, "user:123", userData, 0)
```

### 3. Transaction Management

- **Use transactions** for multi-step operations
- **Always defer Rollback** (handles errors automatically)
- **Keep transactions short** (reduce lock time)
- **Handle errors properly**

```go
// ✅ Good: Proper transaction handling
tx, err := component.Begin(ctx)
if err != nil {
    return err
}
defer tx.Rollback()

// ... operations ...

return tx.Commit()
```

### 4. JSON Handling

- **Use struct tags** for JSON mapping
- **Validate input** before processing
- **Handle errors** gracefully
- **Use appropriate status codes**

```go
// ✅ Good: Struct with JSON tags
type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

// ✅ Good: Validate input
var user User
if err := ctx.BindJSON(&user); err != nil {
    return ctx.JSON(400, map[string]interface{}{
        "error": "invalid json",
    })
}
```

## Comparison with Other Frameworks

### Database Pooling

| Framework | Pool Management | Configuration |
|-----------|----------------|---------------|
| **Java HikariCP** | Manual | `HikariConfig` |
| **Go database/sql** | Automatic | `SetMaxOpenConns()` |
| **Fluxor datanas** | Automatic + Component | `PoolConfig` |

### Caching

| Framework | Cache Types | Features |
|-----------|-------------|----------|
| **Node.js node-cache** | In-memory | TTL support |
| **Go Fluxor cache** | In-memory, Redis, Multi | TTL, Context-aware |
| **Java Caffeine** | In-memory | Advanced features |

## Common Data Patterns

### Pattern 1: CRUD Operations

```go
type UserRepository struct {
    db *datanas.DatabaseComponent
}

func (r *UserRepository) Create(ctx context.Context, user *User) error {
    return r.db.QueryRow(
        ctx,
        "INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id",
        user.Name, user.Email,
    ).Scan(&user.ID)
}

func (r *UserRepository) Get(ctx context.Context, id int) (*User, error) {
    var user User
    err := r.db.QueryRow(
        ctx,
        "SELECT id, name, email FROM users WHERE id = $1",
        id,
    ).Scan(&user.ID, &user.Name, &user.Email)
    
    return &user, err
}

func (r *UserRepository) Update(ctx context.Context, user *User) error {
    _, err := r.db.Exec(
        ctx,
        "UPDATE users SET name = $1, email = $2 WHERE id = $3",
        user.Name, user.Email, user.ID,
    )
    return err
}

func (r *UserRepository) Delete(ctx context.Context, id int) error {
    _, err := r.db.Exec(ctx, "DELETE FROM users WHERE id = $1", id)
    return err
}
```

### Pattern 2: Repository with Caching

```go
type CachedUserRepository struct {
    db    *datanas.DatabaseComponent
    cache cache.Cache
}

func (r *CachedUserRepository) Get(ctx context.Context, id int) (*User, error) {
    cacheKey := fmt.Sprintf("user:%d", id)
    
    // Try cache
    if cached, err := r.cache.Get(ctx, cacheKey); err == nil {
        if user, ok := cached.(*User); ok {
            return user, nil
        }
    }
    
    // Cache miss - query database
    user, err := r.queryUserFromDB(ctx, id)
    if err != nil {
        return nil, err
    }
    
    // Store in cache
    r.cache.Set(ctx, cacheKey, user, 5*time.Minute)
    
    return user, nil
}

func (r *CachedUserRepository) Update(ctx context.Context, user *User) error {
    // Update database
    if err := r.updateUserInDB(ctx, user); err != nil {
        return err
    }
    
    // Invalidate cache
    cacheKey := fmt.Sprintf("user:%d", user.ID)
    r.cache.Delete(ctx, cacheKey)
    
    return nil
}
```

## Migration Guide

### From database/sql to datanas

**Before (database/sql):**
```go
db, err := sql.Open("postgres", dsn)
db.SetMaxOpenConns(25)
rows, err := db.Query("SELECT * FROM users")
```

**After (datanas):**
```go
config := datanas.DefaultPoolConfig(dsn, "postgres")
component := datanas.NewDatabaseComponent(config)
component.Start(ctx)
rows, err := component.Query(ctx.Context(), "SELECT * FROM users")
```

### From manual caching to cache package

**Before:**
```go
cache := make(map[string]interface{})
cache["key"] = value
```

**After:**
```go
cache := cache.NewMemoryCache()
cache.Set(ctx, "key", value, 5*time.Minute)
value, err := cache.Get(ctx, "key")
```

## Summary

Fluxor data management provides:

- ✅ **Database connection pooling** - HikariCP-like automatic pooling
- ✅ **Caching layer** - In-memory, Redis, and multi-cache support
- ✅ **JSON handling** - Automatic encoding/decoding
- ✅ **Premium Pattern integration** - `DatabaseComponent` for Fluxor
- ✅ **Transaction support** - Full transaction management
- ✅ **Context-aware** - All operations support context

**Think of it as**: "Production-ready data layer with built-in pooling, caching, and JSON support, making data access easy and efficient."

## Next Steps

1. **Set up database connection**: Create a `DatabaseComponent` with pooling
2. **Add caching layer**: Use `cache` package for frequently accessed data
3. **Implement repositories**: Create data access layer with caching
4. **Handle transactions**: Use transactions for complex operations
5. **Read documentation**: See [pkg/datanas/README.md](pkg/datanas/README.md) and [pkg/cache/README.md](pkg/cache/README.md)

## Resources

- [Database Package Documentation](pkg/datanas/README.md) - Database connection pooling
- [Cache Package Documentation](pkg/cache/README.md) - Caching layer
- [DATABASE_POOLING.md](DATABASE_POOLING.md) - Complete database pooling guide
- [Core JSON Package](pkg/core/json.go) - JSON handling
- [Premium Pattern Documentation](pkg/core/BASE_CLASSES.md) - Component patterns

