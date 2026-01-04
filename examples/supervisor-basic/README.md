# Supervisor Basic Example

This example demonstrates basic supervisor usage with simple worker verticles.

## Overview

The supervisor manages 3 worker verticles using the **one-for-one** restart strategy. Workers run continuously and log periodic heartbeats to demonstrate they are running.

## Components

- **Supervisor**: Manages 3 worker children
- **Worker Verticles**: Simple workers that log heartbeats every 5 seconds

## Features Demonstrated

- Basic supervisor creation and deployment
- One-for-one restart strategy
- Worker lifecycle management
- Periodic logging to show workers are running

## Running

```bash
cd examples/supervisor-basic
go run main.go
```

## Expected Output

You should see logs like:

```
[INFO] Starting Supervisor Basic Example...
[INFO] Deploying supervisor with 3 workers...
[INFO] Supervisor deployed successfully
[INFO] Starting application...
[INFO] ✅ Supervisor Basic Example is running
[INFO]    - 3 workers are supervised
[INFO]    - Workers will log heartbeats every 5 seconds
[INFO]    - Press Ctrl+C to stop
[INFO] Worker 1 started successfully
[INFO] Worker 2 started successfully
[INFO] Worker 3 started successfully
[INFO] Worker 1: heartbeat - still running
[INFO] Worker 2: heartbeat - still running
[INFO] Worker 3: heartbeat - still running
...
```

## How It Works

1. **Main Application** creates a `SupervisorVerticle` with 3 child workers
2. **Supervisor** deploys all children using factory functions
3. **Workers** start and run periodic tasks (heartbeats)
4. **Supervisor** monitors children and will restart them on failure (one-for-one strategy)

## Supervisor Configuration

- **Strategy**: `RestartStrategyOneForOne` - Only the failed child is restarted
- **MaxRestarts**: 5 - Maximum 5 restarts allowed
- **Within**: 10 seconds - Restart limit applies within 10-second windows
- **Restart Type**: `RestartPermanent` - Children are always restarted on failure

## Next Steps

- See `examples/supervisor-strategies/` for different restart strategies
- See `examples/supervisor-recovery/` for failure and recovery scenarios

