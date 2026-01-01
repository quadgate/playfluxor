# Python Developer's Guide to Fluxor Data

If you're a Python developer, this guide shows you how to approach Fluxor data management using familiar patterns from SQLAlchemy, Django ORM, Flask, and FastAPI.

## Mental Model: What is Fluxor Data?

**Think of Fluxor Data as:**
- **SQLAlchemy** + **Django ORM** → `datanas.DatabaseComponent` (connection pooling)
- **Flask/FastAPI routes** → `web.FastRouter` (API endpoints)
- **Python dict/list** → Go structs/slices (type-safe)
- **async/await** → Context-aware queries with goroutines

**Key Benefits:**
- ✅ Type safety (compile-time checks)
- ✅ High performance (native Go, no GIL)
- ✅ Built-in connection pooling (like SQLAlchemy)
- ✅ Simple query API (like Django ORM)

## Quick Start: Your First Database Connection

### Python Approach (SQLAlchemy)

```python
# Python with SQLAlchemy
from sqlalchemy import create_engine, Column, Integer, String
from sqlalchemy.orm import sessionmaker
from sqlalchemy.ext.declarative import declarative_base

# Create engine (connection pool)
engine = create_engine(
    'postgresql://user:pass@localhost/db',
    pool_size=25,
    max_overflow=0,
    pool_recycle=300
)

Session = sessionmaker(bind=engine)
Base = declarative_base()

class User(Base):
    __tablename__ = 'users'
    id = Column(Integer, primary_key=True)
    name = Column(String(100))

# Usage
session = Session()
user = session.query(User).filter(User.id == 1).first()
print(user.name)
```

### Fluxor Approach

```go
// Go with Fluxor datanas
package main

import (
    "context"
    "github.com/fluxorio/fluxor/pkg/core"
    "github.com/fluxorio/fluxor/pkg/datanas"
    "github.com/fluxorio/fluxor/pkg/web"
)

// Define model (like SQLAlchemy model)
type User struct {
    ID   int    `db:"id" json:"id"`
    Name string `db:"name" json:"name"`
}

type ApiVerticle struct {
    *core.BaseVerticle
    db *datanas.DatabaseComponent
}

func (v *ApiVerticle) doStart(ctx core.FluxorContext) error {
    // Create database component (like SQLAlchemy engine)
    v.db = datanas.NewDatabaseComponent(
        datanas.DefaultPoolConfig(
            "postgres://user:pass@localhost/db",
            "postgres",
        ),
    )
    v.db.SetParent(v.BaseVerticle)
    
    if err := v.db.Start(ctx); err != nil {
        return err
    }
    
    // Setup routes
    server := web.NewFastHTTPServer(ctx.GoCMD(), web.DefaultFastHTTPServerConfig(":8080"))
    router := server.FastRouter()
    
    router.GETFast("/users/:id", func(c *web.FastRequestContext) error {
        var user User
        err := v.db.QueryRow(
            c.Context(),
            "SELECT id, name FROM users WHERE id = $1",
            c.Param("id"),
        ).Scan(&user.ID, &user.Name)
        
        if err != nil {
            return c.JSON(404, map[string]interface{}{"error": "not found"})
        }
        
        return c.JSON(200, user)
    })
    
    go server.Start()
    return nil
}
```

## Pattern Mapping: Python → Fluxor

### 1. Database Connection Pooling

#### Python (SQLAlchemy)

```python
from sqlalchemy import create_engine

engine = create_engine(
    'postgresql://user:pass@localhost/db',
    pool_size=25,        # Max connections
    max_overflow=0,      # No overflow
    pool_recycle=300,    # Recycle after 5 minutes
    pool_pre_ping=True   # Test connections
)
```

#### Fluxor

```go
import "github.com/fluxorio/fluxor/pkg/datanas"

// Pool configuration (like SQLAlchemy engine config)
config := datanas.PoolConfig{
    DSN:             "postgres://user:pass@localhost/db",
    DriverName:      "postgres",
    MaxOpenConns:    25,              // pool_size
    MaxIdleConns:    5,               // min idle connections
    ConnMaxLifetime: 5 * time.Minute, // pool_recycle
    ConnMaxIdleTime: 10 * time.Minute,
}

component := datanas.NewDatabaseComponent(config)

// Or use defaults (HikariCP-like)
component := datanas.NewDatabaseComponent(
    datanas.DefaultPoolConfig(dsn, "postgres"),
)
```

### 2. Query Execution

#### Python (SQLAlchemy ORM)

```python
# ORM query (lazy loading)
user = session.query(User).filter(User.id == user_id).first()

# Raw SQL
result = session.execute(
    text("SELECT * FROM users WHERE id = :id"),
    {"id": user_id}
)
row = result.fetchone()
```

#### Python (Django ORM)

```python
# Django ORM
user = User.objects.get(id=user_id)
users = User.objects.filter(name__contains="John")
```

#### Fluxor

```go
// QueryRow (single row - like .first() or .get())
var user User
err := db.QueryRow(
    ctx,
    "SELECT id, name, email FROM users WHERE id = $1",
    userID,
).Scan(&user.ID, &user.Name, &user.Email)

// Query (multiple rows - like .filter())
rows, err := db.Query(ctx, "SELECT id, name FROM users WHERE name LIKE $1", "%John%")
if err != nil {
    return err
}
defer rows.Close()

var users []User
for rows.Next() {
    var user User
    if err := rows.Scan(&user.ID, &user.Name); err != nil {
        return err
    }
    users = append(users, user)
}
```

### 3. Transactions

#### Python (SQLAlchemy)

```python
# Context manager
with session.begin():
    user = User(name="John", email="john@example.com")
    session.add(user)
    # Auto-commit on exit, auto-rollback on exception

# Manual transaction
transaction = session.begin()
try:
    user = User(name="John")
    session.add(user)
    transaction.commit()
except:
    transaction.rollback()
    raise
```

#### Fluxor

```go
// Begin transaction
tx, err := db.Begin(ctx)
if err != nil {
    return err
}
defer tx.Rollback() // Auto-rollback if not committed

// Execute queries in transaction
_, err = tx.Exec(ctx, "INSERT INTO users (name, email) VALUES ($1, $2)", 
    "John", "john@example.com")
if err != nil {
    return err // Rollback happens in defer
}

// Commit transaction
return tx.Commit()
```

### 4. Flask/FastAPI Routes → Fluxor Routes

#### Python (Flask)

```python
from flask import Flask, jsonify, request

app = Flask(__name__)

@app.route('/users/<int:user_id>', methods=['GET'])
def get_user(user_id):
    user = db.session.query(User).filter(User.id == user_id).first()
    if not user:
        return jsonify({'error': 'not found'}), 404
    return jsonify({'id': user.id, 'name': user.name})

@app.route('/users', methods=['POST'])
def create_user():
    data = request.get_json()
    user = User(name=data['name'], email=data['email'])
    db.session.add(user)
    db.session.commit()
    return jsonify({'id': user.id, 'name': user.name}), 201
```

#### Python (FastAPI)

```python
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

app = FastAPI()

class UserCreate(BaseModel):
    name: str
    email: str

@app.get("/users/{user_id}")
async def get_user(user_id: int):
    user = await db.fetch_one("SELECT * FROM users WHERE id = $1", user_id)
    if not user:
        raise HTTPException(status_code=404, detail="User not found")
    return user

@app.post("/users")
async def create_user(user_data: UserCreate):
    user_id = await db.fetchval(
        "INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id",
        user_data.name, user_data.email
    )
    return {"id": user_id, **user_data.dict()}
```

#### Fluxor

```go
import "github.com/fluxorio/fluxor/pkg/web"

// GET endpoint
router.GETFast("/users/:id", func(ctx *web.FastRequestContext) error {
    userID := ctx.Param("id")
    
    var user User
    err := db.QueryRow(
        ctx.Context(),
        "SELECT id, name, email FROM users WHERE id = $1",
        userID,
    ).Scan(&user.ID, &user.Name, &user.Email)
    
    if err != nil {
        return ctx.JSON(404, map[string]interface{}{"error": "not found"})
    }
    
    return ctx.JSON(200, user)
})

// POST endpoint
router.POSTFast("/users", func(ctx *web.FastRequestContext) error {
    var req struct {
        Name  string `json:"name"`
        Email string `json:"email"`
    }
    
    if err := ctx.BindJSON(&req); err != nil {
        return ctx.JSON(400, map[string]interface{}{"error": "invalid json"})
    }
    
    var userID int
    err := db.QueryRow(
        ctx.Context(),
        "INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id",
        req.Name, req.Email,
    ).Scan(&userID)
    
    if err != nil {
        return ctx.JSON(500, map[string]interface{}{"error": err.Error()})
    }
    
    return ctx.JSON(201, map[string]interface{}{
        "id": userID,
        "name": req.Name,
        "email": req.Email,
    })
})
```

### 5. Django Models → Go Structs

#### Python (Django)

```python
from django.db import models

class User(models.Model):
    name = models.CharField(max_length=100)
    email = models.EmailField()
    is_active = models.BooleanField(default=True)
    created_at = models.DateTimeField(auto_now_add=True)
    updated_at = models.DateTimeField(auto_now=True)
    
    class Meta:
        db_table = 'users'
```

#### Fluxor

```go
import "time"

type User struct {
    ID        int       `db:"id" json:"id"`
    Name      string    `db:"name" json:"name"`
    Email     string    `db:"email" json:"email"`
    IsActive  bool      `db:"is_active" json:"is_active"`
    CreatedAt time.Time `db:"created_at" json:"created_at"`
    UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
```

### 6. Caching (Redis)

#### Python (Flask-Caching)

```python
from flask_caching import Cache

cache = Cache(app, config={
    'CACHE_TYPE': 'redis',
    'CACHE_REDIS_URL': 'redis://localhost:6379/0'
})

@app.route('/users/<int:user_id>')
@cache.cached(timeout=300)
def get_user(user_id):
    return db.session.query(User).filter(User.id == user_id).first()
```

#### Python (Django Cache)

```python
from django.core.cache import cache

def get_user(user_id):
    cache_key = f"user:{user_id}"
    user = cache.get(cache_key)
    if user is None:
        user = User.objects.get(id=user_id)
        cache.set(cache_key, user, 300)  # 5 minutes
    return user
```

#### Fluxor

```go
import "github.com/fluxorio/fluxor/pkg/cache"

cache := cache.NewRedisCache(redisClient)

func (s *UserService) GetUser(ctx context.Context, userID int) (*User, error) {
    cacheKey := fmt.Sprintf("user:%d", userID)
    
    // Try cache first
    if cached, err := cache.Get(ctx, cacheKey); err == nil {
        if user, ok := cached.(*User); ok {
            return user, nil
        }
    }
    
    // Cache miss - query database
    user, err := s.repo.GetByID(ctx, userID)
    if err != nil {
        return nil, err
    }
    
    // Store in cache
    cache.Set(ctx, cacheKey, user, 5*time.Minute)
    return user, nil
}
```

## Key Differences to Remember

### 1. Type System

**Python (Dynamic):**
```python
# Dict-based data
user = {"id": 1, "name": "John", "email": "john@example.com"}
user_id = user["id"]  # Runtime access, no type checking

# List
users = [{"id": 1, "name": "John"}, {"id": 2, "name": "Jane"}]
```

**Fluxor (Static):**
```go
// Struct-based data (type-safe)
type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

user := User{ID: 1, Name: "John", Email: "john@example.com"}
userID := user.ID  // Compile-time checked

// Slice
users := []User{
    {ID: 1, Name: "John"},
    {ID: 2, Name: "Jane"},
}
```

### 2. Error Handling

**Python:**
```python
try:
    user = db.session.query(User).filter(User.id == user_id).first()
    if not user:
        raise ValueError("User not found")
    return user
except Exception as e:
    logger.error(f"Error getting user: {e}")
    return None
```

**Fluxor:**
```go
user, err := getUserFromDB(userID)
if err != nil {
    // Explicit error handling required
    if err == sql.ErrNoRows {
        return ctx.JSON(404, map[string]interface{}{"error": "not found"})
    }
    log.Printf("Error getting user: %v", err)
    return ctx.JSON(500, map[string]interface{}{"error": "internal error"})
}
return ctx.JSON(200, user)
```

### 3. Async/Await → Context-Aware Operations

**Python (async/await):**
```python
import asyncio
import asyncpg

async def get_user(user_id):
    async with db.transaction():
        user = await db.fetch_one(
            "SELECT * FROM users WHERE id = $1",
            user_id
        )
    return user

# Usage
user = await get_user(1)
```

**Fluxor (Context-aware):**
```go
// Context provides timeout and cancellation
func (v *ApiVerticle) GetUser(userID int) (*User, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    var user User
    err := v.db.QueryRow(
        ctx,
        "SELECT * FROM users WHERE id = $1",
        userID,
    ).Scan(&user.ID, &user.Name, &user.Email)
    
    return &user, err
}

// Usage (blocking, but can be in goroutine)
user, err := verticle.GetUser(1)
```

### 4. Null Handling

**Python:**
```python
# Optional fields
user = db.session.query(User).filter(User.id == user_id).first()
email = user.email if user else None
```

**Fluxor:**
```go
// Use sql.NullString for optional fields
import "database/sql"

type User struct {
    ID    int            `db:"id"`
    Name  string         `db:"name"`
    Email sql.NullString `db:"email"` // Optional
}

var user User
err := db.QueryRow(ctx, "SELECT id, name, email FROM users WHERE id = $1", userID).
    Scan(&user.ID, &user.Name, &user.Email)

if user.Email.Valid {
    email := user.Email.String
}
```

## Common Patterns

### Pattern 1: Repository Pattern

#### Python

```python
class UserRepository:
    def __init__(self, db_session):
        self.db = db_session
    
    def get_by_id(self, user_id):
        return self.db.query(User).filter(User.id == user_id).first()
    
    def get_by_email(self, email):
        return self.db.query(User).filter(User.email == email).first()
    
    def create(self, user_data):
        user = User(**user_data)
        self.db.add(user)
        self.db.commit()
        return user
    
    def update(self, user_id, user_data):
        user = self.get_by_id(user_id)
        for key, value in user_data.items():
            setattr(user, key, value)
        self.db.commit()
        return user
    
    def delete(self, user_id):
        user = self.get_by_id(user_id)
        self.db.delete(user)
        self.db.commit()
```

#### Fluxor

```go
type UserRepository struct {
    db *datanas.DatabaseComponent
}

func (r *UserRepository) GetByID(ctx context.Context, userID int) (*User, error) {
    var user User
    err := r.db.QueryRow(
        ctx,
        "SELECT id, name, email FROM users WHERE id = $1",
        userID,
    ).Scan(&user.ID, &user.Name, &user.Email)
    
    if err == sql.ErrNoRows {
        return nil, fmt.Errorf("user not found")
    }
    return &user, err
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
    var user User
    err := r.db.QueryRow(
        ctx,
        "SELECT id, name, email FROM users WHERE email = $1",
        email,
    ).Scan(&user.ID, &user.Name, &user.Email)
    
    return &user, err
}

func (r *UserRepository) Create(ctx context.Context, user *User) error {
    return r.db.QueryRow(
        ctx,
        "INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id",
        user.Name, user.Email,
    ).Scan(&user.ID)
}

func (r *UserRepository) Update(ctx context.Context, userID int, user *User) error {
    _, err := r.db.Exec(
        ctx,
        "UPDATE users SET name = $1, email = $2 WHERE id = $3",
        user.Name, user.Email, userID,
    )
    return err
}

func (r *UserRepository) Delete(ctx context.Context, userID int) error {
    _, err := r.db.Exec(ctx, "DELETE FROM users WHERE id = $1", userID)
    return err
}
```

### Pattern 2: Service Layer with Caching

#### Python

```python
class UserService:
    def __init__(self, repo, cache):
        self.repo = repo
        self.cache = cache
    
    def get_user(self, user_id):
        # Check cache
        cache_key = f"user:{user_id}"
        cached = self.cache.get(cache_key)
        if cached:
            return cached
        
        # Get from DB
        user = self.repo.get_by_id(user_id)
        if user:
            self.cache.set(cache_key, user, timeout=300)
        return user
    
    def update_user(self, user_id, user_data):
        user = self.repo.update(user_id, user_data)
        # Invalidate cache
        self.cache.delete(f"user:{user_id}")
        return user
```

#### Fluxor

```go
type UserService struct {
    repo  *UserRepository
    cache cache.Cache
}

func (s *UserService) GetUser(ctx context.Context, userID int) (*User, error) {
    cacheKey := fmt.Sprintf("user:%d", userID)
    
    // Try cache first
    if cached, err := s.cache.Get(ctx, cacheKey); err == nil {
        if user, ok := cached.(*User); ok {
            return user, nil
        }
    }
    
    // Cache miss - get from DB
    user, err := s.repo.GetByID(ctx, userID)
    if err != nil {
        return nil, err
    }
    
    // Store in cache
    s.cache.Set(ctx, cacheKey, user, 5*time.Minute)
    return user, nil
}

func (s *UserService) UpdateUser(ctx context.Context, userID int, user *User) error {
    // Update in DB
    if err := s.repo.Update(ctx, userID, user); err != nil {
        return err
    }
    
    // Invalidate cache
    cacheKey := fmt.Sprintf("user:%d", userID)
    s.cache.Delete(ctx, cacheKey)
    
    return nil
}
```

### Pattern 3: Pagination

#### Python (Django)

```python
from django.core.paginator import Paginator

def list_users(page=1, page_size=20):
    paginator = Paginator(User.objects.all(), page_size)
    page_obj = paginator.get_page(page)
    return {
        'items': [user.to_dict() for user in page_obj],
        'total': paginator.count,
        'page': page,
        'page_size': page_size,
        'total_pages': paginator.num_pages
    }
```

#### Fluxor

```go
type PaginatedResponse struct {
    Items      []User `json:"items"`
    Total      int    `json:"total"`
    Page       int    `json:"page"`
    PageSize   int    `json:"page_size"`
    TotalPages int    `json:"total_pages"`
}

func (r *UserRepository) List(ctx context.Context, page, pageSize int) (*PaginatedResponse, error) {
    offset := (page - 1) * pageSize
    
    // Get total count
    var total int
    err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&total)
    if err != nil {
        return nil, err
    }
    
    // Get paginated results
    rows, err := r.db.Query(
        ctx,
        "SELECT id, name, email FROM users ORDER BY id LIMIT $1 OFFSET $2",
        pageSize, offset,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var users []User
    for rows.Next() {
        var user User
        if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
            return nil, err
        }
        users = append(users, user)
    }
    
    totalPages := (total + pageSize - 1) / pageSize
    
    return &PaginatedResponse{
        Items:      users,
        Total:      total,
        Page:       page,
        PageSize:   pageSize,
        TotalPages: totalPages,
    }, nil
}
```

## Handling Large Datasets (1M+ Records)

When working with large datasets (1 million+ records), you need efficient processing patterns to avoid memory issues and ensure good performance.

### The Problem

**Python Issues:**
- Loading all records into memory causes memory explosion
- GIL limits true concurrency
- Iterator overhead for large datasets
- Difficult to parallelize effectively

**Fluxor Advantages:**
- Streaming processing (low memory)
- True concurrency with goroutines (no GIL)
- Efficient batch processing
- Easy parallel processing

### Pattern 1: Batch Processing with Pagination

#### Python (Django ORM)

```python
# ✅ Good: Batch processing
page_size = 1000
page = 1

while True:
    users = User.objects.all()[page*page_size:(page+1)*page_size]
    if not users:
        break
    
    for user in users:
        process_user(user)
    
    page += 1

# ❌ Bad: Load all into memory
users = list(User.objects.all())  # 1M records = memory explosion!
for user in users:
    process_user(user)
```

#### Fluxor

```go
func (r *UserRepository) ProcessAllUsers(ctx context.Context, processor func(*User) error) error {
    batchSize := 1000
    offset := 0
    
    for {
        // Query batch
        rows, err := r.db.Query(
            ctx,
            "SELECT id, name, email FROM users ORDER BY id LIMIT $1 OFFSET $2",
            batchSize, offset,
        )
        if err != nil {
            return err
        }
        
        var batch []User
        for rows.Next() {
            var user User
            if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
                rows.Close()
                return err
            }
            batch = append(batch, user)
        }
        rows.Close()
        
        if len(batch) == 0 {
            break
        }
        
        // Process batch
        for i := range batch {
            if err := processor(&batch[i]); err != nil {
                return err
            }
        }
        
        offset += batchSize
        
        // Check context cancellation
        if ctx.Err() != nil {
            return ctx.Err()
        }
    }
    
    return nil
}

// Usage
repo.ProcessAllUsers(ctx, func(user *User) error {
    // Process each user
    return processUser(user)
})
```

### Pattern 2: Cursor-Based Streaming (Better for Large Datasets)

#### Python (Cursor-based)

```python
# Cursor-based pagination (better than offset-based)
last_id = 0
batch_size = 1000

while True:
    users = User.objects.filter(id__gt=last_id).order_by('id')[:batch_size]
    if not users:
        break
    
    for user in users:
        process_user(user)
        last_id = user.id
```

#### Fluxor

```go
func (r *UserRepository) ProcessAllUsersStream(ctx context.Context, processor func(*User) error) error {
    batchSize := 1000
    lastID := 0
    
    for {
        rows, err := r.db.Query(
            ctx,
            "SELECT id, name, email FROM users WHERE id > $1 ORDER BY id LIMIT $2",
            lastID, batchSize,
        )
        if err != nil {
            return err
        }
        
        batchCount := 0
        for rows.Next() {
            var user User
            if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
                rows.Close()
                return err
            }
            
            if err := processor(&user); err != nil {
                rows.Close()
                return err
            }
            
            lastID = user.ID
            batchCount++
        }
        rows.Close()
        
        if batchCount == 0 {
            break
        }
        
        // Check context cancellation
        if ctx.Err() != nil {
            return ctx.Err()
        }
    }
    
    return nil
}
```

**Why Cursor-Based is Better:**
- No offset calculation overhead (O(1) vs O(n))
- Consistent results even if data changes
- Better performance for large datasets
- No duplicate or missing records

### Pattern 3: Parallel Processing with Worker Pool

#### Python (ThreadPoolExecutor - GIL Limited)

```python
from concurrent.futures import ThreadPoolExecutor

def process_batch(batch):
    results = []
    for user in batch:
        results.append(process_user(user))
    return results

batches = [users[i:i+1000] for i in range(0, len(users), 1000)]

# ThreadPoolExecutor (limited by GIL)
with ThreadPoolExecutor(max_workers=4) as executor:
    futures = [executor.submit(process_batch, batch) for batch in batches]
    results = [f.result() for f in futures]
```

#### Python (ProcessPoolExecutor - No GIL, but overhead)

```python
from concurrent.futures import ProcessPoolExecutor

# ProcessPoolExecutor (no GIL, but process overhead)
with ProcessPoolExecutor(max_workers=8) as executor:
    futures = [executor.submit(process_batch, batch) for batch in batches]
    results = [f.result() for f in futures]
```

#### Fluxor (Goroutines - True Concurrency)

```go
import "github.com/fluxorio/fluxor/pkg/core/concurrency"

func (s *UserService) ProcessAllUsersParallel(ctx context.Context) error {
    // Create executor with worker pool
    executor := concurrency.NewExecutor(ctx, concurrency.ExecutorConfig{
        Workers:   10,    // 10 concurrent workers
        QueueSize: 1000,  // Queue size
    })
    defer executor.Shutdown()
    
    batchSize := 1000
    offset := 0
    
    for {
        batch, err := s.repo.GetBatch(ctx, offset, batchSize)
        if err != nil {
            return err
        }
        if len(batch) == 0 {
            break
        }
        
        // Submit batch to worker pool
        task := concurrency.NewNamedTask("process-batch", func(taskCtx context.Context) error {
            for i := range batch {
                if err := s.processUser(taskCtx, &batch[i]); err != nil {
                    return err
                }
            }
            return nil
        })
        
        if err := executor.Submit(task); err != nil {
            return err
        }
        
        offset += batchSize
        
        // Check context
        if ctx.Err() != nil {
            return ctx.Err()
        }
    }
    
    // Wait for all tasks to complete
    executor.Shutdown()
    return nil
}
```

### Pattern 4: Event-Driven Processing

#### Python (Celery)

```python
from celery import Celery

app = Celery('tasks')

@app.task
def process_user_batch(batch_ids):
    users = User.objects.filter(id__in=batch_ids)
    for user in users:
        process_user(user)

# Queue batches
batch_size = 1000
for i in range(0, total_users, batch_size):
    batch_ids = list(range(i, min(i+batch_size, total_users)))
    process_user_batch.delay(batch_ids)
```

#### Fluxor (EventBus)

```go
// Event-driven processing with EventBus
func (s *UserService) ProcessAllUsersAsync(ctx context.Context) error {
    batchSize := 1000
    offset := 0
    
    for {
        batch, err := s.repo.GetBatch(ctx, offset, batchSize)
        if err != nil {
            return err
        }
        if len(batch) == 0 {
            break
        }
        
        // Send batch to event bus for async processing
        batchData := make([]map[string]interface{}, len(batch))
        for i := range batch {
            batchData[i] = map[string]interface{}{
                "id":    batch[i].ID,
                "name":  batch[i].Name,
                "email": batch[i].Email,
            }
        }
        
        ctx.EventBus().Send("user.batch.process", batchData)
        offset += batchSize
    }
    
    return nil
}

// Worker verticle to process batches
type UserProcessor struct {
    *core.BaseVerticle
}

func (p *UserProcessor) Start(ctx core.FluxorContext) error {
    consumer := ctx.EventBus().Consumer("user.batch.process")
    consumer.Handler(func(ctx core.FluxorContext, msg core.Message) error {
        var batch []map[string]interface{}
        if err := msg.DecodeBody(&batch); err != nil {
            return err
        }
        
        for _, userData := range batch {
            // Process each user in batch
            if err := processUser(userData); err != nil {
                return err
            }
        }
        return nil
    })
    return nil
}
```

### Pattern 5: Database-Side Processing

For very large datasets, sometimes it's better to process at the database level:

#### Python (Raw SQL)

```python
from django.db import connection

# Process in database (aggregation, filtering)
with connection.cursor() as cursor:
    cursor.execute("""
        UPDATE users 
        SET status = 'processed' 
        WHERE id IN (
            SELECT id FROM users 
            WHERE status = 'pending' 
            LIMIT 10000
        )
    """)
```

#### Fluxor

```go
// Database-side batch update
func (r *UserRepository) ProcessBatchInDB(ctx context.Context, batchSize int) error {
    _, err := r.db.Exec(
        ctx,
        `
        UPDATE users 
        SET status = 'processed' 
        WHERE id IN (
            SELECT id FROM users 
            WHERE status = 'pending' 
            ORDER BY id 
            LIMIT $1
        )
        `,
        batchSize,
    )
    return err
}

// Or use stored procedures for complex logic
func (r *UserRepository) ProcessUsersWithProcedure(ctx context.Context) error {
    _, err := r.db.Exec(ctx, "CALL process_users_batch()")
    return err
}
```

### Performance Comparison

| Approach | Python (ThreadPool) | Python (ProcessPool) | Fluxor (Goroutines) |
|----------|---------------------|----------------------|---------------------|
| **Memory** | High | Medium | Low |
| **Speed** | Slow (GIL) | Medium | Fast |
| **Concurrency** | Limited (4-8) | Medium (8-16) | High (100+) |
| **Overhead** | Low | High | Low |
| **Complexity** | Medium | High | Low |

### Best Practices for Large Datasets

1. **Use Cursor-Based Pagination**
   ```go
   // ✅ Good: Cursor-based
   "SELECT * FROM users WHERE id > $1 ORDER BY id LIMIT $2"
   
   // ❌ Bad: Offset-based (slow for large offsets)
   "SELECT * FROM users ORDER BY id LIMIT $1 OFFSET $2"
   ```

2. **Process in Batches**
   ```go
   // ✅ Good: Batch size 1000-5000
   batchSize := 1000
   
   // ❌ Bad: Too small (overhead) or too large (memory)
   batchSize := 10      // Too small
   batchSize := 100000  // Too large
   ```

3. **Use Context for Cancellation**
   ```go
   // ✅ Good: Check context
   if ctx.Err() != nil {
       return ctx.Err()
   }
   ```

4. **Close Resources Properly**
   ```go
   // ✅ Good: Always close rows
   rows, err := db.Query(ctx, "SELECT ...")
   defer rows.Close()
   ```

5. **Monitor Progress**
   ```go
   processed := 0
   for {
       // Process batch
       processed += len(batch)
       log.Printf("Processed %d records", processed)
   }
   ```

### Example: Complete Large Dataset Processor

```go
type LargeDatasetProcessor struct {
    repo     *UserRepository
    executor concurrency.Executor
    cache    cache.Cache
}

func (p *LargeDatasetProcessor) ProcessAll(ctx context.Context) error {
    batchSize := 1000
    lastID := 0
    processed := 0
    
    for {
        // Get batch
        rows, err := p.repo.db.Query(
            ctx,
            "SELECT id, name, email FROM users WHERE id > $1 ORDER BY id LIMIT $2",
            lastID, batchSize,
        )
        if err != nil {
            return err
        }
        
        var batch []User
        for rows.Next() {
            var user User
            if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
                rows.Close()
                return err
            }
            batch = append(batch, user)
        }
        rows.Close()
        
        if len(batch) == 0 {
            break
        }
        
        // Process batch in parallel
        for i := range batch {
            user := &batch[i]
            task := concurrency.NewNamedTask(fmt.Sprintf("process-user-%d", user.ID), 
                func(taskCtx context.Context) error {
                    return p.processUser(taskCtx, user)
                })
            
            if err := p.executor.Submit(task); err != nil {
                return err
            }
            
            lastID = user.ID
        }
        
        processed += len(batch)
        log.Printf("Processed %d users (last ID: %d)", processed, lastID)
        
        // Check context
        if ctx.Err() != nil {
            return ctx.Err()
        }
    }
    
    return nil
}

func (p *LargeDatasetProcessor) processUser(ctx context.Context, user *User) error {
    // Check cache first
    cacheKey := fmt.Sprintf("user:processed:%d", user.ID)
    if exists, _ := p.cache.Exists(ctx, cacheKey); exists {
        return nil // Already processed
    }
    
    // Process user
    if err := doProcess(user); err != nil {
        return err
    }
    
    // Mark as processed
    p.cache.Set(ctx, cacheKey, "1", 24*time.Hour)
    return nil
}
```

## Event-Driven Workflows: The Power Combo (EventBus + Verticles + Workflow Engine)

Kết hợp EventBus, Verticles, và Workflow Engine tạo ra một pattern cực mạnh cho data processing - như "bom hạt nhân" của data pipelines! 🚀💥

### Why This Combination is Powerful

**The Power Combo:**
- **EventBus** - Distributed messaging (scalable, decoupled)
- **Verticles** - Isolated consumers (scalable, resilient)
- **Workflow Engine** - Complex orchestration (visual, flexible)

**Together they enable:**
- ✅ Process 1M+ records with complex logic
- ✅ Visual workflow definitions (JSON-based)
- ✅ Easy scaling (deploy more verticles)
- ✅ Error handling and retries
- ✅ Parallel processing
- ✅ No external dependencies (built-in EventBus)

### Architecture Pattern

```
Producer Verticle (fetches data)
    ↓ EventBus.Send/Publish
EventBus (distributes messages)
    ↓
Consumer Verticle (triggers workflow)
    ↓ ExecuteWorkflow
Workflow Engine (orchestrates)
    ↓ Nodes execute (function, http, database, etc.)
Results (database, cache, API)
```

### Pattern 1: Producer → EventBus → Workflow

#### Producer Verticle

```go
type DataProducerVerticle struct {
    *core.BaseVerticle
    db *datanas.DatabaseComponent
}

func (v *DataProducerVerticle) Start(ctx core.FluxorContext) error {
    v.db = datanas.NewDatabaseComponent(datanas.DefaultPoolConfig(dsn, "postgres"))
    v.db.SetParent(v.BaseVerticle)
    if err := v.db.Start(ctx); err != nil {
        return err
    }
    
    // Produce batches and send to EventBus
    go v.produceBatches(ctx)
    return nil
}

func (v *DataProducerVerticle) produceBatches(ctx core.FluxorContext) {
    batchSize := 1000
    lastID := 0
    
    for {
        rows, err := v.db.Query(
            ctx.Context(),
            "SELECT id, name, email FROM users WHERE id > $1 ORDER BY id LIMIT $2",
            lastID, batchSize,
        )
        if err != nil {
            break
        }
        
        var batch []User
        for rows.Next() {
            var user User
            rows.Scan(&user.ID, &user.Name, &user.Email)
            batch = append(batch, user)
            lastID = user.ID
        }
        rows.Close()
        
        if len(batch) == 0 {
            break
        }
        
        // Send batch to EventBus for workflow processing
        v.EventBus().Send("data.batch.process", batch)
    }
}
```

#### Consumer Verticle (Triggers Workflow)

```go
type WorkflowTriggerVerticle struct {
    *core.BaseVerticle
    workflowEngine *workflow.Engine
}

func (v *WorkflowTriggerVerticle) Start(ctx core.FluxorContext) error {
    // Consumer to trigger workflow on EventBus messages
    consumer := v.Consumer("data.batch.process")
    consumer.Handler(func(ctx core.FluxorContext, msg core.Message) error {
        var batch []User
        if err := msg.DecodeBody(&batch); err != nil {
            return err
        }
        
        // Execute workflow with batch data
        execID, err := v.workflowEngine.ExecuteWorkflow(
            ctx.Context(),
            "data-processing",
            map[string]interface{}{
                "batch": batch,
            },
        )
        if err != nil {
            return err
        }
        
        return msg.Reply(map[string]interface{}{
            "executionId": execID,
            "status": "started",
        })
    })
    
    return nil
}
```

#### Workflow Definition (JSON)

```json
{
  "id": "data-processing",
  "name": "Data Processing Workflow",
  "nodes": [
    {
      "id": "start",
      "type": "manual",
      "next": ["validate"]
    },
    {
      "id": "validate",
      "type": "condition",
      "config": {
        "field": "batch",
        "operator": "notEmpty"
      },
      "trueNext": ["transform"],
      "falseNext": ["error"]
    },
    {
      "id": "transform",
      "type": "function",
      "config": {
        "function": "transformBatch"
      },
      "next": ["enrich"]
    },
    {
      "id": "enrich",
      "type": "http",
      "config": {
        "url": "https://api.example.com/enrich",
        "method": "POST"
      },
      "next": ["save"]
    },
    {
      "id": "save",
      "type": "function",
      "config": {
        "function": "saveBatch"
      },
      "next": []
    },
    {
      "id": "error",
      "type": "error",
      "config": {
        "message": "Invalid batch"
      }
    }
  ]
}
```

#### Workflow Verticle với Custom Functions

```go
type DataProcessingWorkflowVerticle struct {
    *workflow.WorkflowVerticle
    db *datanas.DatabaseComponent
}

func NewDataProcessingWorkflowVerticle() *DataProcessingWorkflowVerticle {
    wfVerticle := workflow.NewWorkflowVerticle(&workflow.WorkflowVerticleConfig{
        HTTPAddr: ":8081",
    })
    
    dp := &DataProcessingWorkflowVerticle{
        WorkflowVerticle: wfVerticle,
    }
    
    dp.registerFunctions()
    return dp
}

func (v *DataProcessingWorkflowVerticle) Start(ctx core.FluxorContext) error {
    v.db = datanas.NewDatabaseComponent(datanas.DefaultPoolConfig(dsn, "postgres"))
    v.db.SetParent(v.BaseVerticle)
    if err := v.db.Start(ctx); err != nil {
        return err
    }
    
    return v.WorkflowVerticle.Start(ctx)
}

func (v *DataProcessingWorkflowVerticle) registerFunctions() {
    // Transform function
    v.RegisterFunction("transformBatch", func(data interface{}) (interface{}, error) {
        dataMap := data.(map[string]interface{})
        batch := dataMap["batch"].([]interface{})
        
        transformed := make([]map[string]interface{}, 0)
        for _, item := range batch {
            user := item.(map[string]interface{})
            transformed = append(transformed, map[string]interface{}{
                "id":        user["id"],
                "name":      strings.ToUpper(user["name"].(string)),
                "email":     strings.ToLower(user["email"].(string)),
                "processed": true,
            })
        }
        
        return map[string]interface{}{"transformed": transformed}, nil
    })
    
    // Save function
    v.RegisterFunction("saveBatch", func(data interface{}) (interface{}, error) {
        dataMap := data.(map[string]interface{})
        transformed := dataMap["transformed"].([]interface{})
        
        ctx := context.Background()
        for _, item := range transformed {
            user := item.(map[string]interface{})
            _, err := v.db.Exec(
                ctx,
                "INSERT INTO processed_users (id, name, email, processed) VALUES ($1, $2, $3, $4) ON CONFLICT DO UPDATE",
                user["id"], user["name"], user["email"], user["processed"],
            )
            if err != nil {
                return nil, err
            }
        }
        
        return map[string]interface{}{"saved": len(transformed)}, nil
    })
}
```

### Pattern 2: Workflow với EventBus Nodes

Workflow có thể send/publish messages qua EventBus:

```json
{
  "id": "data-pipeline",
  "nodes": [
    {
      "id": "start",
      "type": "event",
      "config": {
        "address": "data.batch.process"
      },
      "next": ["process"]
    },
    {
      "id": "process",
      "type": "function",
      "config": {
        "function": "processBatch"
      },
      "next": ["notify"]
    },
    {
      "id": "notify",
      "type": "eventbus",
      "config": {
        "address": "data.processed",
        "action": "publish"
      },
      "next": []
    }
  ]
}
```

### Complete Setup Example

```go
func main() {
    ctx := context.Background()
    gocmd := core.NewGoCMD(ctx)
    
    // 1. Deploy producer verticle
    producer := &DataProducerVerticle{
        BaseVerticle: core.NewBaseVerticle("data-producer"),
    }
    gocmd.DeployVerticle(producer)
    
    // 2. Deploy workflow verticle
    workflowVerticle := NewDataProcessingWorkflowVerticle()
    gocmd.DeployVerticle(workflowVerticle)
    
    // 3. Register workflow
    workflowDef := loadWorkflowDefinition("data-processing.json")
    workflowVerticle.Engine().RegisterWorkflow(workflowDef)
    
    // 4. Deploy consumer verticle (triggers workflow)
    triggerVerticle := &WorkflowTriggerVerticle{
        BaseVerticle: core.NewBaseVerticle("workflow-trigger"),
    }
    triggerVerticle.workflowEngine = workflowVerticle.Engine()
    gocmd.DeployVerticle(triggerVerticle)
    
    // Start
    gocmd.Start()
    gocmd.Wait()
}
```

### Comparison với Python (Celery + Airflow)

#### Python (Celery + Airflow)

```python
# Airflow DAG
from airflow import DAG
from airflow.operators.python import PythonOperator

def process_batch(batch):
    # Process batch
    pass

dag = DAG('data_processing')
task = PythonOperator(
    task_id='process',
    python_callable=process_batch,
    dag=dag
)

# Celery worker (separate process)
@celery.task
def process_user_batch(batch_ids):
    # Process batch
    pass

# Send to queue
process_user_batch.delay(batch_ids)
```

**Vấn đề:**
- Cần Airflow (complex setup)
- Cần Redis/RabbitMQ (external dependencies)
- Separate processes (high overhead)
- Complex deployment

#### Fluxor (EventBus + Workflow)

```go
// Simple: Built-in EventBus + Workflow Engine
v.EventBus().Send("data.batch.process", batch)

// Workflow defined in JSON (visual, flexible)
workflowEngine.ExecuteWorkflow(ctx, "data-processing", data)

// All in same process (low overhead)
// Easy deployment (just deploy verticles)
```

**Ưu điểm:**
- ✅ Built-in EventBus (no external dependencies)
- ✅ JSON workflow definitions (visual, flexible)
- ✅ Same process (low overhead)
- ✅ Simple deployment
- ✅ Easy scaling (deploy more verticles)

### Benefits của Pattern này

1. **Separation of Concerns**
   - Producer: Data fetching
   - Consumer: Workflow triggering
   - Workflow: Business logic orchestration

2. **Scalability**
   - Deploy multiple consumer verticles
   - Workflow engine handles parallelism
   - EventBus distributes load

3. **Flexibility**
   - Change workflow logic without code changes
   - JSON-based workflow definitions
   - Easy to version and deploy

4. **Error Handling**
   - Workflow retry mechanisms
   - Error nodes for handling failures
   - Context cancellation support

5. **Monitoring**
   - Track workflow executions
   - Monitor EventBus messages
   - Debug individual nodes

### Use Cases

1. **ETL Pipelines**
   - Extract from multiple sources
   - Transform data
   - Load to destinations

2. **Data Enrichment**
   - Fetch base data
   - Enrich with external APIs
   - Save enriched data

3. **Batch Processing**
   - Process large datasets
   - Transform and validate
   - Store results

4. **Event-Driven Processing**
   - React to events
   - Process with workflows
   - Trigger other workflows

5. **Data Synchronization**
   - Sync between systems
   - Handle conflicts
   - Retry on failures

### Performance: 1M Records Processing

**With EventBus + Workflow:**

```go
// Producer: Fetch batches
for offset := 0; offset < 1000000; offset += 1000 {
    batch := fetchBatch(offset, 1000)
    v.EventBus().Send("data.batch.process", batch) // Non-blocking
}

// Consumer: Trigger workflows (parallel)
consumer.Handler(func(ctx core.FluxorContext, msg core.Message) error {
    workflowEngine.ExecuteWorkflow(ctx.Context(), "process", batch) // Async
    return nil
})

// Workflow: Process with complex logic
// - Validate
// - Transform
// - Enrich
// - Save
// All orchestrated by workflow engine
```

**Performance:**
- Producer: Non-blocking sends (fast)
- EventBus: Efficient message distribution
- Consumer: Parallel workflow executions
- Workflow: Efficient node execution
- **Result: Process 1M records in minutes with complex logic!**

### Best Practices

1. **Batch Size**
   ```go
   // ✅ Good: 1000-5000 records per batch
   batchSize := 1000
   
   // ❌ Bad: Too small (overhead) or too large (memory)
   batchSize := 10      // Too small
   batchSize := 100000  // Too large
   ```

2. **Workflow Design**
   - Keep workflows focused (single responsibility)
   - Use error nodes for error handling
   - Use retry for transient failures
   - Use parallel nodes for independent operations

3. **Verticle Deployment**
   ```go
   // ✅ Good: Deploy multiple consumers for scaling
   for i := 0; i < 5; i++ {
       gocmd.DeployVerticle(&WorkflowTriggerVerticle{...})
   }
   ```

4. **Monitoring**
   - Track workflow executions
   - Monitor EventBus message counts
   - Log workflow node executions
   - Monitor database operations

### Summary

**EventBus + Verticles + Workflow Engine = 💥 Bom Hạt Nhân cho Data Processing!**

Kết hợp này cho phép:
- ✅ Process 1M+ records với complex logic
- ✅ Visual workflow definitions (JSON)
- ✅ Easy scaling và deployment
- ✅ Built-in error handling và retries
- ✅ No external dependencies
- ✅ High performance (goroutines, EventBus)

**Think of it as**: "Celery + Airflow, but built-in, simpler, and faster!"

## Migration Guide

### Step 1: Map Models to Structs

Convert Django models or SQLAlchemy models to Go structs:

**Python:**
```python
class User(models.Model):
    name = models.CharField(max_length=100)
    email = models.EmailField()
    created_at = models.DateTimeField(auto_now_add=True)
```

**Go:**
```go
type User struct {
    ID        int       `db:"id" json:"id"`
    Name      string    `db:"name" json:"name"`
    Email     string    `db:"email" json:"email"`
    CreatedAt time.Time `db:"created_at" json:"created_at"`
}
```

### Step 2: Convert Queries

Convert ORM queries to SQL queries:

**Python (Django ORM):**
```python
users = User.objects.filter(name__contains="John").order_by('-created_at')[:10]
```

**Go:**
```go
rows, err := db.Query(
    ctx,
    "SELECT id, name, email, created_at FROM users WHERE name LIKE $1 ORDER BY created_at DESC LIMIT 10",
    "%John%",
)
```

### Step 3: Convert Routes

Convert Flask/FastAPI routes to Fluxor routes:

**Python (Flask):**
```python
@app.route('/users/<int:user_id>', methods=['GET'])
def get_user(user_id):
    ...
```

**Go:**
```go
router.GETFast("/users/:id", func(ctx *web.FastRequestContext) error {
    ...
})
```

### Step 4: Handle Errors

Convert Python exception handling to Go error handling:

**Python:**
```python
try:
    user = User.objects.get(id=user_id)
except User.DoesNotExist:
    return {"error": "not found"}, 404
```

**Go:**
```go
user, err := repo.GetByID(ctx, userID)
if err == sql.ErrNoRows {
    return ctx.JSON(404, map[string]interface{}{"error": "not found"})
}
if err != nil {
    return ctx.JSON(500, map[string]interface{}{"error": err.Error()})
}
```

## Best Practices

### 1. Use Context for All Database Operations

```go
// ✅ Good: Context-aware
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
user, err := db.QueryRow(ctx, "SELECT * FROM users WHERE id = $1", userID)

// ❌ Bad: No context
user, err := db.QueryRow(context.Background(), "SELECT * FROM users WHERE id = $1", userID)
```

### 2. Always Handle Errors

```go
// ✅ Good: Explicit error handling
user, err := repo.GetByID(ctx, userID)
if err != nil {
    return err
}

// ❌ Bad: Ignore errors
user, _ := repo.GetByID(ctx, userID)
```

### 3. Use Transactions for Multi-Step Operations

```go
// ✅ Good: Use transactions
tx, err := db.Begin(ctx)
defer tx.Rollback()
// ... operations ...
return tx.Commit()

// ❌ Bad: Multiple separate operations
db.Exec(ctx, "INSERT INTO users ...")
db.Exec(ctx, "INSERT INTO profiles ...")
```

### 4. Close Resources Properly

```go
// ✅ Good: Always close rows
rows, err := db.Query(ctx, "SELECT * FROM users")
if err != nil {
    return err
}
defer rows.Close()

// ❌ Bad: Forget to close (memory leak)
rows, _ := db.Query(ctx, "SELECT * FROM users")
```

## Summary

Fluxor data management provides:

- ✅ **Connection pooling** - Like SQLAlchemy engine (automatic)
- ✅ **Simple query API** - Like Django ORM (straightforward SQL)
- ✅ **Type safety** - Compile-time checks (no runtime errors)
- ✅ **Performance** - Native Go, no GIL (faster than Python)
- ✅ **Context support** - Timeout and cancellation built-in
- ✅ **Transactions** - Simple transaction API

**Think of it as**: "SQLAlchemy-like database access with Go's performance, type safety, and simplicity."

## Next Steps

1. **Map your models**: Convert Python models to Go structs
2. **Convert queries**: Rewrite ORM queries as SQL queries
3. **Set up database**: Create `DatabaseComponent` with pooling
4. **Add caching**: Use `cache` package for frequently accessed data
5. **Read documentation**: See [DATA_APPROACH.md](DATA_APPROACH.md) for complete guide

## Resources

- [Data Approach Guide](DATA_APPROACH.md) - Complete data management guide
- [Database Package Documentation](pkg/datanas/README.md) - Database connection pooling
- [Cache Package Documentation](pkg/cache/README.md) - Caching layer
- [DATABASE_POOLING.md](DATABASE_POOLING.md) - Database pooling details
- [Node.js Developer's Guide](NODEJS_APPROACH.md) - Similar guide for Node.js developers

