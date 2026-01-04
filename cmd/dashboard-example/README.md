# Dashboard Example

A simple Fluxor application that demonstrates how to use the reusable `DashboardVerticle` to add dashboard functionality to any application.

## Overview

This example shows how to:
1. Deploy the reusable `DashboardVerticle` into your application
2. Register executors for metrics collection using helper functions
3. View real-time metrics in the dashboard

## Building

```bash
go build -o dashboard-example ./cmd/dashboard-example
```

Or from the project root:

```bash
go build -o bin/dashboard-example ./cmd/dashboard-example
```

## Running

```bash
./dashboard-example
```

The application will start an HTTP server on port 8080.

## Endpoints

- **Dashboard UI**: http://localhost:8080/dashboard
- **Metrics API**: http://localhost:8080/api/dashboard/metrics
- **Health API**: http://localhost:8080/api/dashboard/health

## Features

- Reusable `DashboardVerticle` - deploy into any application
- Automatic metrics registration using helper functions
- Real-time metrics collection from executors and worker pools
- HTTP API for metrics data
- Simple HTML dashboard UI
- Health check endpoint

## Usage in Your Application

### Pattern 1: Deploy DashboardVerticle (Recommended)

The easiest way to add dashboard to your application:

```go
import (
    "github.com/fluxorio/fluxor/pkg/entrypoint"
    "github.com/fluxorio/fluxor/pkg/web/dashboard"
)

func main() {
    app, err := entrypoint.NewMainVerticle("")
    
    // Deploy your application verticles
    app.DeployVerticle(NewMyAppVerticle())
    
    // Deploy dashboard (add-on)
    app.DeployVerticle(dashboard.NewDashboardVerticle())
    
    app.Start()
}
```

### Pattern 2: Register Metrics with Helper Functions

In your application verticles, use helper functions to automatically register executors/worker pools:

```go
import "github.com/fluxorio/fluxor/pkg/core/concurrency"

// In your verticle's Start() method:
executor := concurrency.NewExecutorWithMetrics(
    ctx.GoCMD().Context(),
    "my-executor-id",  // ID for metrics
    concurrency.DefaultExecutorConfig(),
)
// Executor is automatically registered for metrics collection
```

### Pattern 3: Manual Route Registration

If you prefer to integrate dashboard routes into your existing HTTP server:

```go
import "github.com/fluxorio/fluxor/pkg/web/dashboard"

// In your verticle's Start() method:
router := server.FastRouter()
dashboard.Register(router, "")
```

### Custom Configuration

You can customize the dashboard configuration:

```go
config := dashboard.DashboardVerticleConfig{
    Address: ":9090",  // Custom port
    Prefix:  "/admin", // Routes at /admin/dashboard, etc.
}
app.DeployVerticle(dashboard.NewDashboardVerticleWithConfig(config))
```

## Example Code Structure

This example demonstrates:
- `TestMetricsVerticle`: A sample verticle that creates an executor and registers it for metrics
- `DashboardVerticle`: The reusable dashboard component deployed separately

The key pattern is that dashboard is a separate, reusable component that can be deployed into any application without modifying the application's core logic.
