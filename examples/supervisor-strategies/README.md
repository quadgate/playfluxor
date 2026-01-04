# Supervisor Strategies Example

This example demonstrates the three different restart strategies available in Fluxor's supervisor system.

## Overview

Three supervisors are deployed, each using a different restart strategy:
1. **One-for-one**: Only the failed child is restarted
2. **One-for-all**: All children are restarted when one fails
3. **Rest-for-one**: The failed child and all children started after it are restarted

## Restart Strategies Explained

### One-for-one (`RestartStrategyOneForOne`)

When a child fails, **only that child** is restarted. Other children continue running unaffected.

**Use case**: When children are independent and one failure doesn't affect others.

**Example**: If worker-b fails, only worker-b is restarted. worker-a and worker-c continue running.

### One-for-all (`RestartStrategyOneForAll`)

When a child fails, **all children** are restarted together.

**Use case**: When children share state or resources and one failure affects all.

**Example**: If worker-x fails, all three workers (x, y, z) are restarted together.

### Rest-for-one (`RestartStrategyRestForOne`)

When a child fails, **the failed child and all children started after it** are restarted. Children started before it are not affected.

**Use case**: When children have dependencies where a later child depends on an earlier one.

**Example**: If worker-2 fails, worker-2 and worker-3 are restarted (worker-1 is not).

## Components

- **3 Supervisors**: Each with a different restart strategy
- **9 Workers**: 3 workers per supervisor (workers a/b/c, x/y/z, 1/2/3)
- **FailingWorkerVerticle**: Workers that log simulated failures after a delay

## Running

```bash
cd examples/supervisor-strategies
go run main.go
```

## Expected Output

You should see logs showing:
- Three supervisors being deployed
- Workers starting and running
- Workers logging their status

```
[INFO] Starting Supervisor Strategies Example...
[INFO] Deploying Supervisor 1: One-for-one strategy...
[INFO] Supervisor 1 deployed (one-for-one)
[INFO] Deploying Supervisor 2: One-for-all strategy...
[INFO] Supervisor 2 deployed (one-for-all)
[INFO] Deploying Supervisor 3: Rest-for-one strategy...
[INFO] Supervisor 3 deployed (rest-for-one)
...
```

## Important Note

This example demonstrates the **concept** of restart strategies, but workers don't actually crash in a way that triggers supervisor restarts. This is because:

1. In Go, a verticle's `Start()` method must return successfully for the deployment to be considered running
2. Actual failures happen during runtime (panics, errors during operation)
3. To fully demonstrate restart behavior, you would need workers that actually fail during operation

**To see actual restart behavior**, you would need to:
- Have workers that panic during operation
- Have workers that return errors from critical operations
- Use deployment state monitoring to detect actual failures

The supervisor system is designed to handle real failures - this example shows the configuration and structure of different strategies.

## Next Steps

- See `examples/supervisor-basic/` for basic supervisor usage
- See `examples/supervisor-recovery/` for restart limits and recovery scenarios
- Review `pkg/core/supervisor.go` for implementation details

