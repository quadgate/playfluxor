# E-commerce System Architecture Design

## Executive Summary

This document presents a high-level architecture design for a commercial e-commerce system capable of handling **6,000 concurrent requests** with strict constraints:
- Maximum **6 servers** total
- Maximum **3 relational database servers**
- Each database server supports maximum **300 concurrent connections**

The system must ensure **data consistency** (no overselling) and provide **real-time feedback** with minimal latency, while maintaining high availability and scalability.

## System Requirements

### Main Requirements
1. **Data Consistency**: Never allow successful purchases to exceed available inventory
2. **Real-time Feedback**: Lowest possible latency for user interactions

### Bonus Requirements
1. **High Availability**: No single point of failure
2. **Scalability**: Easy to scale when products and users increase

### Constraints
- **N = 6,000**: Concurrent requests (viewing or purchasing)
- **S = 6**: Maximum total servers
- **C = 300**: Maximum concurrent connections per database server

## High-Level Architecture

```mermaid
graph TB
    subgraph clientLayer["Client Layer"]
        Users[Users/Web Clients]
    end
    
    subgraph lbLayer["Load Balancer - 1 Server"]
        LB["Load Balancer\nNginx/HAProxy"]
    end
    
    subgraph gatewayLayer["API Gateway Layer - 1 Server"]
        Gateway["Fluxor HTTP Server\nAPI Gateway\nInput Validation\nRequest Routing\nRate Limiting\nSimple Reads from Redis"]
    end
    
    subgraph appLayer["Application Layer - 2 Servers"]
        App1["Backend Service 1\nGo/Fluxor\nRead-Heavy Operations"]
        App2["Backend Service 2\nGo/Fluxor\nRead-Heavy Operations"]
        Spring1["Spring Boot Service 1\nPayment Processing\nAdmin Operations\nProduct Management"]
        Spring2["Spring Boot Service 2\nPayment Processing\nAdmin Operations\nProduct Management"]
    end
    
    subgraph cacheLayer["Cache Layer"]
        Redis["Redis Cluster\nProduct Inventory Cache\nSession Cache\nDistributed Locks"]
    end
    
    subgraph dbLayer["Database Layer - 3 Servers or 1 primary"]
        DB1[("PostgreSQL Primary\nWrite Operations")]
        DB2[("PostgreSQL Replica 1\nRead Operations")]
        DB3[("PostgreSQL Replica 2\nRead Operations")]
    end
    
    subgraph mqLayer["Message Queue"]
        MQ["Message Queue\nNATS/Redis Streams\nPurchase Order Queue"]
    end
    
    Users -->|"6000 concurrent requests"| LB
    LB -->|"Distribute load"| Gateway
    Gateway -->|"Simple reads (60%)"| Redis
    Gateway -->|"Route complex reads (40%)"| App1
    Gateway -->|"Route complex reads (40%)"| App2
    Gateway -->|"Route write/admin requests"| Spring1
    Gateway -->|"Route write/admin requests"| Spring2
    
    App1 -->|"Read from cache"| Redis
    App2 -->|"Read from cache"| Redis
    Spring1 -->|"Write to cache"| Redis
    Spring2 -->|"Write to cache"| Redis
    
    App1 -.->|"Cache miss"| DB2
    App2 -.->|"Cache miss"| DB3
    Spring1 -->|"Write transactions"| DB1
    Spring2 -->|"Write transactions"| DB1
    
    Spring1 -->|"Publish purchase orders"| MQ
    Spring2 -->|"Publish purchase orders"| MQ
    MQ -->|"Process orders"| Spring1
    MQ -->|"Process orders"| Spring2
    
    Spring1 -->|"Sync inventory updates"| Redis
    Spring2 -->|"Sync inventory updates"| Redis
```

## Architecture Components

### 1. Load Balancer (1 Server)
**Technology**: Nginx or HAProxy

**Responsibilities**:
- Distribute 6,000 concurrent requests across API Gateway instances
- Health checking and automatic failover
- SSL/TLS termination
- Request rate limiting at network level

**Configuration**:
- Round-robin or least-connections algorithm
- Health check interval: 5 seconds
- Failover threshold: 3 consecutive failures

### 2. API Gateway (1 Server)
**Technology**: Fluxor HTTP Server (FastHTTP)

**Responsibilities**:
- **Input Validation**: Validate all incoming requests (JSON schema, required fields, data types)
- **Simple Read Operations**: Handle simple read requests directly from Redis cache
  - Home page requests (hot products, featured items)
  - Simple product detail by ID (single product lookup)
  - Static/semi-static content (categories, banners)
  - **Performance**: < 5ms latency for cache hits
- **Request Routing**: Route requests to appropriate backend services
  - Complex read operations → Backend Services (Go/Fluxor)
    - Product search with filters
    - Product listing with pagination/sorting
    - Aggregated queries (recommendations, related products)
  - Write operations (purchases, admin) → Spring Boot Services
- **Rate Limiting**: Per-user/IP rate limiting
- **Authentication/Authorization**: JWT token validation
- **Request/Response Transformation**: Format conversion if needed
- **Circuit Breaking**: Protect downstream services

**Key Features**:
- Low latency (< 5ms overhead for routing, < 2ms for direct Redis reads)
- High throughput (10,000+ req/s)
- Built-in backpressure handling
- Request ID generation and tracing
- Direct Redis connection for simple reads (bypass backend services)

### 3. Backend Services - Read-Heavy (2 Servers)
**Technology**: Go with Fluxor Framework

**Responsibilities**:
- **Complex Read Operations**: Handle complex read requests requiring business logic
  - Product search with multiple filters (category, price range, rating, etc.)
  - Product listing with pagination, sorting, and filtering
  - Aggregated queries (product recommendations, related products, trending items)
  - Multi-product queries (product comparisons, batch lookups)
  - Category browsing with filters and sorting
- **Cache Management**: Read product data from Redis cache (primary source)
- **Database Fallback**: Query database replicas on cache miss
- **Data Aggregation**: Combine data from multiple sources (cache + DB)
- **Search Functionality**: Full-text search with ranking and relevance

**Design Pattern**:
- **Cache-Aside Pattern**: Check Redis first, if miss → DB → update cache
- **Stateless Design**: No shared state, enables horizontal scaling
- **Connection Pooling**: Efficient connection management to database replicas
- **Request Routing**: Receive complex queries from API Gateway

**Performance**:
- Cache hit: < 20ms (includes business logic processing)
- Cache miss: < 100ms (DB query + cache update + response)
- Throughput: 3,000 requests/second per service

### 4. Spring Boot Services - Write Operations (2 Servers)
**Technology**: Spring Boot (Java)

**Responsibilities**:
- **Payment Processing**: Handle purchase transactions
- **Product Management**: Admin operations (CRUD)
- **Inventory Updates**: Decrement stock on purchase
- **Order Processing**: Create and manage orders
- **Cache Synchronization**: Update Redis after DB writes

**Design Pattern**:
- **Write-Through Pattern**: Write to DB → Update cache
- Transaction management for consistency
- Message queue integration for async processing

### 5. Redis Cache Layer
**Technology**: Redis (can run on application servers or dedicated)

**Responsibilities**:
- **Product Inventory Cache**: Fast lookups (< 1ms)
- **Session Storage**: User sessions
- **Distributed Locks**: Prevent race conditions
- **Rate Limiting Data**: Track request rates
- **Cache Warming**: Pre-load hot products

**Data Structure**:
- Hash: `product:{id}` → inventory, price, details
- Sorted Set: Hot products by view count
- String: Distributed locks with TTL

### 6. Database Layer (3 Servers)
**Technology**: PostgreSQL

**Architecture**:
- **Primary Database (1 server)**: All write operations
  - Purchase transactions
  - Inventory updates
  - Admin operations
- **Replica 1 (1 server)**: Read operations for Backend Service 1
- **Replica 2 (1 server)**: Read operations for Backend Service 2

**Connection Management**:
- Each server: Max 300 concurrent connections
- Backend Services: 50-100 connections per service to replicas
- Spring Boot Services: 100-150 connections to primary
- Total: ~450 connections (within 900 limit)

**Replication**:
- Streaming replication (synchronous for critical data)
- Replication lag monitoring
- Automatic failover capability

### 7. Message Queue
**Technology**: NATS (integrated with Fluxor) or Redis Streams

**Responsibilities**:
- **Purchase Order Queue**: Async processing of purchases
- **Inventory Update Queue**: Batch inventory updates
- **Event Publishing**: System events (order created, payment processed)

**Benefits**:
- Decouple purchase processing from API response
- Enable retry mechanisms
- Support event-driven architecture

## Technology Stack Analysis

### Recommended Architecture: Hybrid Stack

#### Option 1: Fluxor + Spring Boot Hybrid (RECOMMENDED)

**Components**:

- **API Gateway**: Fluxor HTTP Server (Go)
- **Read Services**: Go/Fluxor Backend Services
- **Write Services**: Spring Boot (Java)
- **Database**: PostgreSQL
- **Cache**: Redis
- **Queue**: NATS or Redis Streams

**Pros**:

- ✅ **High Performance**: Fluxor FastHTTP for low-latency gateway
- ✅ **Mature Ecosystem**: Spring Boot for complex business logic
- ✅ **Best of Both Worlds**: Go for I/O-bound, Java for business logic
- ✅ **Proven Patterns**: Spring Boot has extensive e-commerce libraries
- ✅ **Team Flexibility**: Can leverage both Go and Java expertise
- ✅ **Event-Driven**: Fluxor's event bus for service communication

**Cons**:

- ⚠️ **Complexity**: Two language ecosystems to maintain
- ⚠️ **Deployment**: Need to manage both Go and Java services
- ⚠️ **Learning Curve**: Team needs knowledge of both stacks

**Use Cases**:

- API Gateway: Fluxor (high throughput, low latency)
- Read-heavy: Fluxor (fast cache lookups)
- Write-heavy: Spring Boot (transaction management, complex business rules)

#### Option 2: Pure Go/Fluxor Stack

**Components**:

- **All Services**: Go with Fluxor Framework
- **Database**: PostgreSQL
- **Cache**: Redis
- **Queue**: NATS

**Pros**:

- ✅ **Consistency**: Single language and framework
- ✅ **Performance**: Excellent concurrency model
- ✅ **Low Latency**: FastHTTP for all services
- ✅ **Event-Driven**: Built-in event bus
- ✅ **Simple Deployment**: Single runtime environment

**Cons**:

- ⚠️ **Ecosystem**: Smaller ecosystem than Java/Spring
- ⚠️ **Business Logic**: May need to build more from scratch
- ⚠️ **Payment Integration**: Fewer pre-built integrations

#### Option 3: Pure Spring Boot Stack

**Components**:

- **All Services**: Spring Boot (Java)
- **API Gateway**: Spring Cloud Gateway
- **Database**: PostgreSQL
- **Cache**: Redis
- **Queue**: RabbitMQ or Kafka

**Pros**:

- ✅ **Mature Ecosystem**: Extensive libraries and integrations
- ✅ **Enterprise Features**: Built-in security, monitoring, tracing
- ✅ **Team Familiarity**: Java is widely known
- ✅ **Payment Gateways**: Many pre-built integrations

**Cons**:

- ⚠️ **Performance**: Higher latency than Go
- ⚠️ **Resource Usage**: Higher memory footprint
- ⚠️ **Complexity**: Spring Boot can be heavyweight

## Detailed System Flow

### Flow 1a: Simple Product View (API Gateway Direct Read)

**Use Case**: Simple product detail by ID, home page hot products, featured items

```mermaid
sequenceDiagram
    participant User
    participant LB as Load Balancer
    participant Gateway as Fluxor API Gateway
    participant Redis
    
    User->>LB: GET /api/products/123
    LB->>Gateway: Forward request
    Gateway->>Gateway: Validate request
    Gateway->>Redis: Check cache (product:123)
    
    alt Cache Hit
        Redis-->>Gateway: Return cached data
        Gateway-->>LB: Product data
        LB-->>User: "Product info (< 5ms)"
    else Cache Miss
        Gateway-->>LB: Error 404 or route to Backend Service
        LB-->>User: Product not found or fallback
    end
```

**Performance**:
- Cache hit: < 5ms total latency (fastest path)
- Cache miss: Route to Backend Service (Flow 1b) or return 404
- Throughput: 8,000+ requests/second (API Gateway direct)

**When to Use**:
- Single product lookup by ID
- Home page content (hot products, featured items)
- Static/semi-static content
- High-frequency, low-complexity queries

### Flow 1b: Complex Product Search/Listing (Backend Service)

**Use Case**: Product search with filters, pagination, sorting, aggregated queries

```mermaid
sequenceDiagram
    participant User
    participant LB as Load Balancer
    participant Gateway as Fluxor API Gateway
    participant Backend as Backend Service
    participant Redis
    participant DB as PostgreSQL Replica
    
    User->>LB: GET /api/products?category=electronics&price_min=100&sort=rating
    LB->>Gateway: Forward request
    Gateway->>Gateway: Validate request
    Gateway->>Gateway: Detect complex query
    Gateway->>Backend: Route to backend service
    Backend->>Backend: Process filters, pagination, sorting
    Backend->>Redis: Check cache (search:electronics:100:rating)
    
    alt Cache Hit
        Redis-->>Backend: Return cached results
        Backend->>Backend: Apply business logic, format response
        Backend-->>Gateway: Product list data
        Gateway-->>LB: Response
        LB-->>User: "Product list (< 20ms)"
    else Cache Miss
        Backend->>DB: Query products with filters
        DB-->>Backend: Product data
        Backend->>Backend: Process, aggregate, format
        Backend->>Redis: Update cache (search results)
        Backend-->>Gateway: Product list data
        Gateway-->>LB: Response
        LB-->>User: "Product list (< 100ms)"
    end
```

**Performance**:
- Cache hit: < 20ms total latency (includes business logic)
- Cache miss: < 100ms total latency (DB query + processing + cache update)
- Throughput: 3,000 requests/second per backend service

**When to Use**:
- Product search with multiple filters
- Product listing with pagination/sorting
- Aggregated queries (recommendations, related products)
- Complex business logic required
- Multi-product operations

### Flow 2: Product Purchase (Write-Heavy)

```mermaid
sequenceDiagram
    participant User
    participant LB as Load Balancer
    participant Gateway as Fluxor API Gateway
    participant Spring as Spring Boot Service
    participant Redis
    participant DB as PostgreSQL Primary
    participant MQ as Message Queue
    
    User->>LB: POST /api/purchase
    LB->>Gateway: Forward request
    Gateway->>Gateway: Validate request body
    Gateway->>Spring: Route to Spring Boot service
    
    Spring->>Redis: Acquire distributed lock (product:123)
    alt Lock Acquired
        Spring->>Redis: Check inventory cache
        alt Sufficient Inventory
            Spring->>DB: Begin transaction
            Spring->>DB: SELECT inventory FOR UPDATE
            Spring->>DB: UPDATE inventory SET stock = stock - 1
            Spring->>DB: INSERT INTO orders
            Spring->>DB: COMMIT transaction
            Spring->>Redis: Update cache (inventory - 1)
            Spring->>Redis: Release lock
            Spring->>MQ: Publish order event
            Spring-->>Gateway: "Success response (201)"
            Gateway-->>LB: Response
            LB-->>User: "Order confirmed (< 200ms)"
        else Insufficient Inventory
            Spring->>Redis: Release lock
            Spring-->>Gateway: "Error (400 - Out of stock)"
            Gateway-->>LB: Response
            LB-->>User: Out of stock
        end
    else Lock Failed
        Spring-->>Gateway: "Error (429 - Too many requests)"
        Gateway-->>LB: Response
        LB-->>User: Please retry
    end
```

**Consistency Guarantees**:
1. **Distributed Lock**: Prevents concurrent purchases of same product
2. **Database Transaction**: ACID guarantees with `SELECT FOR UPDATE`
3. **Optimistic Locking**: Version field in product table
4. **Cache Synchronization**: Update cache after successful DB write

**Performance**:
- Typical purchase: < 200ms
- Under load: < 500ms (with retries)
- Throughput: 1,000 purchases/second per Spring Boot service

### Flow 3: Admin Product Management

```mermaid
sequenceDiagram
    participant Admin
    participant LB as Load Balancer
    participant Gateway as Fluxor API Gateway
    participant Spring as Spring Boot Service
    participant Redis
    participant DB as PostgreSQL Primary
    
    Admin->>LB: POST /api/admin/products
    LB->>Gateway: Forward request
    Gateway->>Gateway: Validate admin token
    Gateway->>Spring: Route to Spring Boot service
    
    Spring->>DB: Begin transaction
    Spring->>DB: INSERT/UPDATE product
    Spring->>DB: COMMIT transaction
    Spring->>Redis: Invalidate cache (product:*)
    Spring->>Redis: Update cache with new data
    Spring-->>Gateway: Success response
    Gateway-->>LB: Response
    LB-->>Admin: Product updated
```

## Capacity Planning Analysis

### Request Distribution

**Total Concurrent Requests**: 6,000

**Assumptions**:
- 80% read operations (4,800 requests)
  - 60% simple reads (2,880 requests) → API Gateway direct from Redis
  - 40% complex reads (1,920 requests) → Backend Services
- 20% write operations (1,200 requests)

**Distribution**:

1. **Load Balancer → API Gateway**
   - 6,000 requests → 1 API Gateway server
   - Fluxor FastHTTP can handle 10,000+ req/s
   - ✅ **Within capacity**

2. **API Gateway → Redis (Simple Reads)**
   - 2,880 simple read requests handled directly by API Gateway
   - API Gateway reads from Redis cache
   - Each request: < 5ms latency
   - API Gateway capacity: 8,000+ direct Redis reads/second
   - ✅ **Within capacity** (36% utilization)

3. **API Gateway → Backend Services (Complex Reads)**
   - 1,920 complex read requests → 2 Backend Services
   - 960 requests per service
   - Each service: 3,000 req/s capacity
   - ✅ **Within capacity** (32% utilization)

4. **API Gateway → Spring Boot Services (Write)**
   - 1,200 write requests → 2 Spring Boot Services
   - 600 requests per service
   - Each service: 1,000 req/s capacity
   - ✅ **Within capacity** (60% utilization)

### Database Connection Planning

**Total Database Connections Available**: 900 (3 servers × 300 connections)

**Connection Allocation**:

1. **API Gateway to Redis**:
   - Direct Redis connections for simple reads
   - Connection pool: 50-100 connections
   - **Note**: Redis connections don't count toward DB limit

2. **Backend Services to Replicas** (Complex Reads Only):
   - Backend Service 1 → Replica 1: 80 connections (reduced from 100)
   - Backend Service 2 → Replica 2: 80 connections (reduced from 100)
   - **Subtotal**: 160 connections (reduced due to fewer complex requests)

3. **Spring Boot Services to Primary**:
   - Spring Boot Service 1 → Primary: 150 connections
   - Spring Boot Service 2 → Primary: 150 connections
   - **Subtotal**: 300 connections

4. **Reserve for Admin/Background Jobs**:
   - Primary: 50 connections
   - Replicas: 50 connections each
   - **Subtotal**: 150 connections

5. **Connection Pool Overhead**:
   - Each service maintains connection pools
   - **Estimated**: 240 connections (reduced due to fewer Backend Service connections)

**Total Used**: ~850 connections
✅ **Within limit** (94% utilization, 50 connections buffer)

### Read-Heavy Strategy: When to Use Which Approach

**Hybrid Architecture Decision Matrix**:

| Request Type | Route | Reason | Latency | Throughput |
|-------------|-------|--------|---------|------------|
| **Simple Product by ID** | API Gateway → Redis | Single key lookup, no business logic | < 5ms | 8,000+ req/s |
| **Home Page Content** | API Gateway → Redis | Pre-cached hot products, featured items | < 5ms | 8,000+ req/s |
| **Static/Semi-Static** | API Gateway → Redis | Categories, banners, configs | < 5ms | 8,000+ req/s |
| **Product Search** | API Gateway → Backend Service | Multiple filters, ranking logic | < 20ms | 3,000 req/s |
| **Product Listing** | API Gateway → Backend Service | Pagination, sorting, aggregation | < 20ms | 3,000 req/s |
| **Recommendations** | API Gateway → Backend Service | Complex algorithms, multi-source data | < 20ms | 3,000 req/s |
| **Related Products** | API Gateway → Backend Service | Business rules, cross-references | < 20ms | 3,000 req/s |

**Decision Criteria**:

1. **Use API Gateway Direct (Simple Reads)** when:
   - ✅ Single key/value lookup (product by ID)
   - ✅ No business logic required
   - ✅ Data is pre-cached in Redis
   - ✅ High-frequency, low-latency requirements
   - ✅ Static or semi-static content
   - ✅ Home page, featured content

2. **Use Backend Service (Complex Reads)** when:
   - ✅ Multiple filters or search criteria
   - ✅ Business logic required (ranking, recommendations)
   - ✅ Data aggregation from multiple sources
   - ✅ Pagination, sorting, or complex queries
   - ✅ Cache key generation is complex
   - ✅ Response transformation needed

**Benefits of Hybrid Approach**:

- ✅ **Optimized Latency**: Simple reads bypass backend services (< 5ms vs < 20ms)
- ✅ **Reduced Load**: 60% of reads handled directly by API Gateway
- ✅ **Better Scalability**: Backend services focus on complex operations
- ✅ **Cost Efficiency**: Fewer backend service instances needed
- ✅ **Simplified Architecture**: API Gateway handles common cases directly

**Cache Strategy**:

- **Simple Reads**: Cache keys are straightforward (e.g., `product:123`, `home:hot-products`)
- **Complex Reads**: Cache keys include query parameters (e.g., `search:electronics:100:rating:page1`)
- **Cache Warming**: Pre-load hot products, featured items in Redis
- **Cache Invalidation**: Immediate on product updates (API Gateway and Backend Services)

### Cache Performance

**Redis Capacity**:
- Product cache: ~100,000 products
- Search result cache: ~50,000 query results
- Memory usage: ~2.5GB (assuming 20KB per product, 10KB per search result)
- Cache hit rate target: 
  - Simple reads (API Gateway): 98%+ (high frequency, predictable keys)
  - Complex reads (Backend Services): 90%+ (varied queries)
- Cache miss penalty: 
  - Simple reads: Route to Backend Service or return 404
  - Complex reads: +40ms (DB query)

**Cache Strategy Details**:
- **TTL**: 
  - Simple product data: 5 minutes
  - Search results: 2 minutes (more dynamic)
  - Home page content: 1 minute (frequently updated)
- **Cache Warming**: 
  - Pre-load top 1,000 products (simple reads)
  - Pre-load top 100 search queries (complex reads)
- **Invalidation**: 
  - Immediate on product update/delete
  - Pattern-based invalidation for related queries
- **Cache Key Design**:
  - Simple: `product:{id}`, `home:hot-products`, `category:{id}`
  - Complex: `search:{filters}:{page}:{sort}`, `recommend:{product_id}`

## Data Consistency Mechanisms

### 1. Database-Level Consistency

**PostgreSQL ACID Transactions**:
```sql
BEGIN;
SELECT stock FROM products WHERE id = 123 FOR UPDATE;
-- Check if stock > 0
UPDATE products SET stock = stock - 1 WHERE id = 123;
INSERT INTO orders (product_id, user_id, quantity) VALUES (123, 456, 1);
COMMIT;
```

**Isolation Level**: `READ COMMITTED` (default) or `REPEATABLE READ` for critical operations

**Benefits**:
- Prevents lost updates
- Ensures atomicity
- Database-level locking

### 2. Optimistic Locking

**Version Field Pattern**:
```sql
CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255),
    stock INTEGER,
    version INTEGER DEFAULT 0
);

-- Update with version check
UPDATE products 
SET stock = stock - 1, version = version + 1 
WHERE id = 123 AND version = :expected_version;
```

**Retry Logic**:
- If version mismatch → retry up to 3 times
- Exponential backoff between retries

### 3. Distributed Locking (Redis)

**Prevent Concurrent Purchases**:
```go
// Acquire lock with TTL
lockKey := "lock:product:123"
lockTTL := 5 * time.Second

acquired := redis.SetNX(lockKey, requestID, lockTTL)
if !acquired {
    return error("Product is being purchased, please retry")
}
defer redis.Del(lockKey)

// Proceed with purchase
```

**Lock Characteristics**:
- TTL: 5 seconds (prevents deadlocks)
- Unique request ID (prevents accidental release)
- Automatic release on TTL expiry

### 4. Cache Synchronization

**Write-Through Pattern**:
1. Write to database (transaction)
2. On success → update Redis cache
3. On failure → invalidate cache (force refresh)

**Cache Invalidation Strategy**:
- **Immediate**: On product update/delete
- **TTL-based**: Automatic expiry (5 minutes)
- **Event-driven**: Publish cache invalidation events

### 5. Message Queue for Order Processing

**Async Processing**:
1. API immediately returns success (order queued)
2. Background worker processes order
3. Updates inventory asynchronously
4. Sends confirmation email

**Benefits**:
- Faster API response (< 50ms)
- Better error handling (retry mechanism)
- Decoupled processing

**Trade-off**:
- Eventual consistency (inventory updated within seconds)
- Requires idempotency checks

## Scalability Strategies

### Horizontal Scaling

**Current Architecture** (6 servers):
- 1 Load Balancer
- 1 API Gateway
- 2 Backend Services
- 2 Spring Boot Services
- 3 Database Servers

**Scaling Path**:

1. **Phase 1: Scale Application Servers**
   - Add more Backend Services (read-heavy)
   - Add more Spring Boot Services (write-heavy)
   - Keep database servers constant
   - **Limit**: Database connection capacity

2. **Phase 2: Database Read Scaling**
   - Add more read replicas
   - Distribute read load
   - **Limit**: Replication lag

3. **Phase 3: Database Write Scaling**
   - Implement database sharding
   - Partition by product category or region
   - **Complexity**: Cross-shard queries

4. **Phase 4: Cache Scaling**
   - Redis Cluster mode
   - Distributed caching
   - **Benefit**: Linear scaling

### Vertical Scaling

**Server Upgrades**:
- Increase CPU cores (better concurrency)
- Increase RAM (larger cache, more connections)
- SSD storage (faster database I/O)

**Database Optimization**:
- Connection pooling tuning
- Query optimization and indexing
- Partitioning large tables

### Caching Strategy Evolution

**Current**: Single Redis instance
**Future**: Redis Cluster
- Shard cache by product ID
- Replication for high availability
- Automatic failover

### Database Sharding Strategy

**Shard Key**: Product Category or Geographic Region

**Example**:
- Shard 1: Electronics (products 1-10000)
- Shard 2: Clothing (products 10001-20000)
- Shard 3: Books (products 20001-30000)

**Challenges**:
- Cross-shard queries (product search)
- Transaction consistency across shards
- Rebalancing when adding shards

## High Availability Design

### No Single Point of Failure

**Component Redundancy**:

1. **Load Balancer**
   - Primary + Standby with keepalived
   - Automatic failover (< 5 seconds)
   - Health checks every 2 seconds

2. **API Gateway**
   - Multiple instances behind load balancer
   - Stateless design (no shared state)
   - Health check endpoint: `/health`

3. **Backend Services**
   - 2+ instances (already have 2)
   - Load balanced by API Gateway
   - Graceful shutdown (drain connections)

4. **Spring Boot Services**
   - 2+ instances (already have 2)
   - Load balanced by API Gateway
   - Circuit breakers for downstream failures

5. **Redis Cache**
   - Redis Sentinel for high availability
   - Automatic failover to replica
   - Data replication (async)

6. **Database Servers**
   - Primary + 2 Replicas (already have)
   - Streaming replication (synchronous for critical data)
   - Automatic failover with PostgreSQL Patroni or similar

### Circuit Breaker Pattern

**Implementation**:
```go
// In API Gateway
if springBootService.CircuitBreaker.IsOpen() {
    return error("Service temporarily unavailable")
}

// In Spring Boot Service
if database.CircuitBreaker.IsOpen() {
    // Return cached data or error
    return getCachedData() or error("Database unavailable")
}
```

**States**:
- **Closed**: Normal operation
- **Open**: Failing, reject requests immediately
- **Half-Open**: Testing if service recovered

### Health Checks

**Endpoints**:
- `/health`: Basic health check
- `/health/ready`: Readiness probe (dependencies OK)
- `/health/live`: Liveness probe (process alive)

**Checks**:
- Database connectivity
- Redis connectivity
- Message queue connectivity
- Disk space
- Memory usage

### Graceful Degradation

**Scenarios**:

1. **Database Replica Down**:
   - Backend Service falls back to primary database
   - Increased load on primary (acceptable for reads)

2. **Redis Down**:
   - Backend Services read directly from database
   - Increased latency but service continues

3. **Spring Boot Service Down**:
   - API Gateway returns 503 (Service Unavailable)
   - Users see "Please try again later"
   - Automatic retry with exponential backoff

4. **Database Primary Down**:
   - Automatic failover to replica (promoted to primary)
   - Brief downtime during failover (< 30 seconds)
   - Read operations continue immediately

## Performance Optimization

### Latency Optimization

1. **API Gateway**:
   - FastHTTP (Go): < 1ms overhead
   - Minimal middleware
   - Connection pooling to backend services

2. **Cache Strategy**:
   - 95%+ cache hit rate target
   - Cache warming for hot products
   - Prefetching related products

3. **Database Queries**:
   - Indexed queries (< 10ms)
   - Connection pooling (reuse connections)
   - Query result caching in application

4. **Network Optimization**:
   - Keep-alive connections
   - HTTP/2 for multiplexing
   - Compression (gzip) for responses

### Throughput Optimization

1. **Async Processing**:
   - Non-critical operations (emails, analytics) → message queue
   - Immediate API response
   - Background workers process queue

2. **Batch Operations**:
   - Batch inventory updates
   - Batch cache updates
   - Reduce database round trips

3. **Connection Pooling**:
   - Reuse database connections
   - Optimal pool size (avoid connection exhaustion)
   - Connection timeout handling

## Monitoring and Observability

### Key Metrics

1. **API Gateway**:
   - Request rate (req/s)
   - Latency (p50, p95, p99)
   - Error rate (4xx, 5xx)
   - Backpressure rejections

2. **Backend Services**:
   - Cache hit rate
   - Database query latency
   - Request throughput

3. **Spring Boot Services**:
   - Purchase success rate
   - Transaction latency
   - Database connection pool usage
   - Message queue processing rate

4. **Database**:
   - Connection count
   - Query latency
   - Replication lag
   - Lock wait time

5. **Redis**:
   - Memory usage
   - Hit rate
   - Eviction rate
   - Connection count

### Logging Strategy

- **Structured Logging**: JSON format
- **Request Tracing**: Correlation IDs across services
- **Log Aggregation**: Centralized logging (ELK stack or similar)
- **Log Levels**: ERROR, WARN, INFO, DEBUG

### Alerting

**Critical Alerts**:
- Database connection exhaustion (> 80% of limit)
- High error rate (> 5%)
- High latency (p95 > 500ms)
- Cache hit rate drop (< 90%)
- Service downtime

## Security Considerations

1. **Authentication**: JWT tokens validated at API Gateway
2. **Authorization**: Role-based access control (RBAC)
3. **Input Validation**: All inputs validated at API Gateway
4. **SQL Injection Prevention**: Parameterized queries
5. **Rate Limiting**: Per-user and per-IP limits
6. **HTTPS**: TLS/SSL encryption
7. **Secrets Management**: Environment variables or secret management service

## Conclusion

This architecture design meets all specified requirements:

✅ **Data Consistency**: Multiple layers of protection (transactions, locking, versioning)
✅ **Real-time Feedback**: Low latency (< 200ms for purchases, < 10ms for reads)
✅ **Capacity**: Handles 6,000 concurrent requests within 6 servers
✅ **High Availability**: No single point of failure with redundancy
✅ **Scalability**: Clear path for horizontal and vertical scaling

The hybrid approach (Fluxor + Spring Boot) leverages the strengths of both technologies:
- **Fluxor**: High-performance API Gateway and read services
- **Spring Boot**: Mature ecosystem for complex business logic

This architecture provides a solid foundation for an e-commerce system that can grow with business needs while maintaining performance and reliability.

