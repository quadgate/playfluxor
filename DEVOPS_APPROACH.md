# DevOps Approach: Fluxor DevOps Guide

This guide explains how to approach DevOps practices with Fluxor, covering health checks, metrics collection, monitoring, deployment automation, and CI/CD integration.

## Mental Model: What is DevOps in Fluxor?

Fluxor provides built-in DevOps tooling and patterns that make it easy to:
- ✅ Monitor application health and status
- ✅ Collect and export metrics
- ✅ Integrate with CI/CD pipelines
- ✅ Automate deployments
- ✅ Track application performance

**Think of it as**: "Built-in DevOps tooling for production-ready Go applications."

## Quick Start: Your First Health Check

### Fluxor Approach

Create a health check endpoint in your Fluxor application:

```go
package main

import (
    "github.com/fluxorio/fluxor/pkg/core"
    "github.com/fluxorio/fluxor/pkg/web"
    "github.com/fluxorio/fluxor/pkg/web/health"
)

func (v *ApiVerticle) Start(ctx core.FluxorContext) error {
    server := web.NewFastHTTPServer(ctx.GoCMD(), web.DefaultFastHTTPServerConfig(":8080"))
    router := server.FastRouter()
    
    // Health check endpoint
    router.GETFast("/health", health.Handler())
    router.GETFast("/ready", health.ReadyHandler())
    
    go server.Start()
    return nil
}
```

Then check it with DevOps CLI:

```bash
# Using devopscli
devopscli health -url http://localhost:8080/health

# Or using standalone healthcheck tool
healthcheck -url http://localhost:8080/health
```

## DevOps Tools

Fluxor provides several DevOps tools:

### 1. DevOps CLI (`devopscli`)

All-in-one DevOps tool with multiple commands:

```bash
# Health check
devopscli health -url http://localhost:8080/health

# Metrics collection
devopscli metrics -endpoint http://localhost:8080/metrics

# Deployment
devopscli deploy -target production -version 1.0.0
```

**Use when**: You need multiple DevOps operations in a single tool.

### 2. Healthcheck Tool (`healthcheck`)

Standalone health check tool:

```bash
healthcheck -url http://localhost:8080/health -format text
healthcheck -url http://localhost:8080/health -timeout 10s
```

**Use when**: You need focused health checking for scripts, Docker health checks, or CI/CD pipelines.

### 3. Metrics Collector (`metrics-collector`)

Standalone metrics collection tool:

```bash
# Single collection
metrics-collector -endpoint http://localhost:8080/metrics

# Continuous collection
metrics-collector -endpoint http://localhost:8080/metrics -interval 30s -output metrics.log
```

**Use when**: You need dedicated metrics collection for monitoring or backup.

## Pattern Mapping: DevOps Concepts → Fluxor

### 1. Health Checks

**Traditional DevOps:**
```bash
curl http://localhost:8080/health
# Manual checking, no structured response parsing
```

**Fluxor:**
```go
// In your application
import "github.com/fluxorio/fluxor/pkg/web/health"

router.GETFast("/health", health.Handler())
router.GETFast("/ready", health.ReadyHandler())

// Register custom health checks
health.Register("database", func(ctx context.Context) error {
    // Check database connection
    return db.Ping(ctx)
})

health.Register("cache", func(ctx context.Context) error {
    // Check cache connection
    return cache.Ping(ctx)
})
```

```bash
# Using DevOps tools
healthcheck -url http://localhost:8080/health -format json

# Output:
{
  "status": "healthy",
  "message": "Service is healthy",
  "timestamp": "2024-01-15T10:30:00Z",
  "details": {
    "url": "http://localhost:8080/health",
    "status_code": 200,
    "duration_ms": 45
  }
}
```

### 2. Metrics Collection

**Traditional DevOps:**
```bash
curl http://localhost:8080/metrics > metrics.txt
# Manual collection, no structured processing
```

**Fluxor:**
```go
// In your application - Prometheus metrics are automatically available
import "github.com/fluxorio/fluxor/pkg/observability/prometheus"

// Metrics middleware is automatically applied
router.UseFast(prometheus.FastHTTPMetricsMiddleware())

// Metrics endpoint is available at /metrics
```

```bash
# Using metrics collector
metrics-collector -endpoint http://localhost:8080/metrics -output metrics.txt

# Continuous collection
metrics-collector -endpoint http://localhost:8080/metrics -interval 1m -output metrics.log
```

### 3. CI/CD Integration

**Traditional DevOps:**
```yaml
# .github/workflows/deploy.yml
- name: Check health
  run: |
    curl -f http://localhost:8080/health || exit 1
```

**Fluxor:**
```yaml
# .github/workflows/deploy.yml
- name: Check health
  run: |
    healthcheck -url http://localhost:8080/health || exit 1

- name: Collect metrics
  run: |
    metrics-collector -endpoint http://localhost:8080/metrics -output metrics.json
```

```bash
#!/bin/bash
# deploy.sh
if healthcheck -url http://localhost:8080/health; then
    echo "✅ Service is healthy, proceeding with deployment"
    devopscli deploy -target production -version $VERSION
else
    echo "❌ Health check failed, aborting deployment"
    exit 1
fi
```

### 4. Docker Health Checks

**Traditional DevOps:**
```dockerfile
HEALTHCHECK --interval=30s --timeout=3s \
  CMD curl -f http://localhost:8080/health || exit 1
```

**Fluxor:**
```dockerfile
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD healthcheck -url http://localhost:8080/health -timeout 2s || exit 1
```

### 5. Monitoring Scripts

**Traditional DevOps:**
```bash
#!/bin/bash
while true; do
    curl -s http://localhost:8080/health >> health.log
    sleep 30
done
```

**Fluxor:**
```bash
#!/bin/bash
# Using metrics collector for continuous monitoring
metrics-collector -endpoint http://localhost:8080/metrics -interval 30s -output metrics.log
```

Or with health checks:

```bash
#!/bin/bash
for url in \
    "http://service1:8080/health" \
    "http://service2:8080/health" \
    "http://service3:8080/health"
do
    healthcheck -url "$url" -format json >> health_checks.log
done
```

## Key DevOps Patterns

### Pattern 1: Health Check Registry

Register multiple health checks and aggregate results:

```go
import (
    "context"
    "github.com/fluxorio/fluxor/pkg/web/health"
    "github.com/fluxorio/fluxor/pkg/datanas"
)

func setupHealthChecks(dbPool *datanas.Pool, cache *cache.Cache) {
    // Database health check
    health.Register("database", func(ctx context.Context) error {
        conn, err := dbPool.Acquire(ctx)
        if err != nil {
            return err
        }
        defer conn.Release()
        return conn.Ping(ctx)
    })
    
    // Cache health check
    health.Register("cache", func(ctx context.Context) error {
        return cache.Ping(ctx)
    })
    
    // Custom health check
    health.Register("external-api", health.HTTPCheck(
        "https://api.example.com/health",
        5*time.Second,
    ))
}
```

### Pattern 2: Metrics Collection Pipeline

Collect and export metrics:

```go
import "github.com/fluxorio/fluxor/pkg/observability/prometheus"

func setupMetrics(router *web.FastRouter) {
    // Add metrics middleware
    router.UseFast(prometheus.FastHTTPMetricsMiddleware())
    
    // Prometheus endpoint is automatically available at /metrics
}
```

```bash
# Collect metrics periodically
metrics-collector -endpoint http://localhost:8080/metrics -interval 5m -output "metrics-$(date +%Y%m%d-%H%M%S).txt"
```

### Pattern 3: Deployment Verification

Verify deployments with health checks:

```bash
#!/bin/bash
# post-deploy-verify.sh

SERVICE_URL="http://localhost:8080"

echo "Waiting for service to be ready..."
for i in {1..30}; do
    if healthcheck -url "$SERVICE_URL/health" -timeout 2s; then
        echo "✅ Service is healthy"
        break
    fi
    echo "Attempt $i/30: Service not ready, retrying..."
    sleep 2
done

# Final health check
if ! healthcheck -url "$SERVICE_URL/health"; then
    echo "❌ Service health check failed after deployment"
    exit 1
fi

echo "✅ Deployment verified successfully"
```

### Pattern 4: Multi-Service Monitoring

Monitor multiple services:

```bash
#!/bin/bash
# monitor-services.sh

SERVICES=(
    "http://service1:8080/health"
    "http://service2:8080/health"
    "http://service3:8080/health"
)

for service in "${SERVICES[@]}"; do
    if healthcheck -url "$service" -format json; then
        echo "✅ $service is healthy"
    else
        echo "❌ $service is unhealthy"
        # Send alert, log, etc.
    fi
done
```

## DevOps Package

The `pkg/devops` package provides core DevOps types and utilities:

```go
import "github.com/fluxorio/fluxor/pkg/devops"

// Health status types
devops.HealthStatusHealthy
devops.HealthStatusDegraded
devops.HealthStatusUnhealthy

// Create health checks
check := devops.NewHealthCheck(
    devops.HealthStatusHealthy,
    "Service is operational",
).WithDetails("version", "1.0.0")

// Checker interface
type MyChecker struct{}

func (c *MyChecker) CheckHealth(ctx context.Context) (*devops.HealthCheck, error) {
    // Perform health check
    return devops.NewHealthCheck(devops.HealthStatusHealthy, "OK"), nil
}
```

## Best Practices

### 1. Health Check Endpoints

- **Use `/health`** for overall service health (includes all checks)
- **Use `/ready`** for readiness (excludes non-critical checks)
- **Keep checks fast** (< 1 second ideally)
- **Add timeouts** to prevent hanging checks
- **Include version info** in health responses

```go
health.Register("database", func(ctx context.Context) error {
    ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
    defer cancel()
    return db.Ping(ctx)
})
```

### 2. Metrics Collection

- **Use Prometheus format** for compatibility
- **Collect metrics periodically** (not on every request)
- **Export to files** for backup and analysis
- **Monitor key metrics**: response times, error rates, request counts

```bash
# Collect metrics every 5 minutes
metrics-collector -endpoint http://localhost:8080/metrics -interval 5m -output metrics.log
```

### 3. CI/CD Integration

- **Check health before deployment**
- **Verify deployment after completion**
- **Collect metrics for deployment tracking**
- **Use exit codes** for automation

```bash
# Pre-deployment check
if ! healthcheck -url http://localhost:8080/health; then
    echo "Pre-deployment health check failed"
    exit 1
fi

# Deploy...

# Post-deployment verification
if ! healthcheck -url http://localhost:8080/health; then
    echo "Post-deployment health check failed - rolling back"
    # Rollback logic
    exit 1
fi
```

### 4. Docker Integration

- **Use healthcheck tool** in Docker HEALTHCHECK
- **Set appropriate intervals** (30s-1m)
- **Use timeouts** to prevent hanging
- **Include start period** for startup time

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o healthcheck ./cmd/healthcheck
RUN go build -o app ./cmd/main

FROM alpine:latest
COPY --from=builder /app/app /app/healthcheck /usr/local/bin/
EXPOSE 8080
CMD ["/usr/local/bin/app"]

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD healthcheck -url http://localhost:8080/health -timeout 2s || exit 1
```

## Common DevOps Workflows

### Workflow 1: Service Deployment

```bash
#!/bin/bash
# deploy-service.sh

VERSION=$1
TARGET=${2:-production}

echo "🚀 Deploying version $VERSION to $TARGET"

# 1. Pre-deployment health check
echo "Checking current service health..."
if ! healthcheck -url http://localhost:8080/health; then
    echo "❌ Pre-deployment health check failed"
    exit 1
fi

# 2. Deploy
echo "Deploying..."
devopscli deploy -target "$TARGET" -version "$VERSION" -strategy rolling

# 3. Wait for deployment
echo "Waiting for deployment to complete..."
sleep 10

# 4. Post-deployment verification
echo "Verifying deployment..."
if ! healthcheck -url http://localhost:8080/health; then
    echo "❌ Post-deployment health check failed"
    exit 1
fi

# 5. Collect metrics
echo "Collecting deployment metrics..."
metrics-collector -endpoint http://localhost:8080/metrics -output "deployment-$VERSION-metrics.txt"

echo "✅ Deployment completed successfully"
```

### Workflow 2: Continuous Monitoring

```bash
#!/bin/bash
# monitor.sh

SERVICES=(
    "http://service1:8080"
    "http://service2:8080"
    "http://service3:8080"
)

LOG_DIR="./monitoring-logs"
mkdir -p "$LOG_DIR"

while true; do
    TIMESTAMP=$(date +%Y%m%d-%H%M%S)
    
    for service in "${SERVICES[@]}"; do
        SERVICE_NAME=$(echo "$service" | sed 's|http://||' | sed 's|:8080||')
        healthcheck -url "$service/health" -format json >> "$LOG_DIR/$SERVICE_NAME-$TIMESTAMP.json"
        metrics-collector -endpoint "$service/metrics" -output "$LOG_DIR/$SERVICE_NAME-metrics-$TIMESTAMP.txt"
    done
    
    sleep 60  # Check every minute
done
```

### Workflow 3: Health Check Dashboard

```bash
#!/bin/bash
# health-dashboard.sh

SERVICES=(
    "Frontend:http://frontend:8080/health"
    "Backend:http://backend:8080/health"
    "Database:http://db:8080/health"
)

echo "=== Service Health Dashboard ==="
echo "Timestamp: $(date)"
echo ""

for service_info in "${SERVICES[@]}"; do
    IFS=':' read -r name url <<< "$service_info"
    if healthcheck -url "$url" -format text > /dev/null 2>&1; then
        echo "✅ $name: HEALTHY"
    else
        echo "❌ $name: UNHEALTHY"
    fi
done
```

## Integration Examples

### GitHub Actions

```yaml
name: Deploy

on:
  push:
    branches: [main]

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      
      - name: Build DevOps tools
        run: |
          go build -o healthcheck ./cmd/healthcheck
          go build -o metrics-collector ./cmd/metrics-collector
      
      - name: Deploy
        run: |
          # Deploy application
          ./deploy.sh
      
      - name: Health Check
        run: |
          ./healthcheck -url http://localhost:8080/health || exit 1
      
      - name: Collect Metrics
        run: |
          ./metrics-collector -endpoint http://localhost:8080/metrics -output metrics.json
      
      - name: Upload Metrics
        uses: actions/upload-artifact@v3
        with:
          name: metrics
          path: metrics.json
```

### Docker Compose

```yaml
version: '3.8'

services:
  app:
    build: .
    ports:
      - "8080:8080"
    healthcheck:
      test: ["CMD", "healthcheck", "-url", "http://localhost:8080/health", "-timeout", "2s"]
      interval: 30s
      timeout: 3s
      retries: 3
      start_period: 5s
  
  metrics-collector:
    image: fluxor/metrics-collector
    command: -endpoint http://app:8080/metrics -interval 1m -output /metrics/metrics.log
    volumes:
      - ./metrics:/metrics
    depends_on:
      - app
```

## Summary

Fluxor DevOps provides:

- ✅ **Built-in health checks** - Easy health check registration and aggregation
- ✅ **Metrics collection** - Prometheus-compatible metrics with collection tools
- ✅ **DevOps CLI tools** - `devopscli`, `healthcheck`, `metrics-collector`
- ✅ **CI/CD integration** - Scriptable tools with proper exit codes
- ✅ **Docker support** - Health check tools for Docker HEALTHCHECK
- ✅ **Production-ready** - Real-world DevOps patterns and best practices

**Think of it as**: "Production-ready DevOps tooling built into Fluxor, making it easy to monitor, deploy, and maintain Go applications."

## Next Steps

1. **Set up health checks**: Add health endpoints to your application
2. **Install DevOps tools**: Build and install `devopscli`, `healthcheck`, `metrics-collector`
3. **Integrate with CI/CD**: Add health checks and metrics collection to your pipelines
4. **Monitor services**: Set up continuous monitoring with metrics collector
5. **Read documentation**: See [pkg/devops/README.md](pkg/devops/README.md) for API details

## Resources

- [DevOps Package Documentation](pkg/devops/README.md)
- [Health Package Documentation](pkg/web/health/)
- [Prometheus Integration](pkg/observability/prometheus/)
- [DevOps CLI Documentation](cmd/devopscli/README.md)
- [Healthcheck Tool](cmd/healthcheck/README.md)
- [Metrics Collector](cmd/metrics-collector/README.md)

