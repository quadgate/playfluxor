# Supervisor Recovery Example

This example demonstrates supervisor handling of failures, restart frequency limits, and recovery scenarios.

## Overview

A supervisor is configured with **restart frequency limits** to prevent restart loops. An unstable worker that fails repeatedly is used to demonstrate how the supervisor handles excessive failures.

## Restart Frequency Limits

The supervisor uses `RestartConfig` to limit how many times a child can be restarted:

- **MaxRestarts**: Maximum number of restarts allowed (default: unlimited)
- **Within**: Time window for counting restarts (default: unlimited)

### Example Configuration

```go
Config: core.RestartConfig{
    MaxRestarts: 3,              // Only 3 restarts allowed
    Within:      10 * time.Second, // Within 10 seconds
}
```

This means:
- A child can be restarted up to 3 times
- The count resets after 10 seconds
- If 3 restarts happen within 10 seconds, the restart limit is exceeded

## Behavior When Limit Exceeded

When the restart limit is exceeded:
1. The supervisor stops restarting the child
2. The supervisor logs an error
3. The supervisor may shut down (depending on implementation)
4. In a production system, this might escalate to a parent supervisor

## Components

- **Supervisor**: Manages one unstable worker with restart limits
- **UnstableWorkerVerticle**: Worker that fails repeatedly every 2 seconds

## Running

```bash
cd examples/supervisor-recovery
go run main.go
```

## Expected Output

You should see logs showing:
- Supervisor deployment
- Worker starting and running
- Worker logging simulated failures
- After multiple failures, restart limit would be exceeded

```
[INFO] Starting Supervisor Recovery Example...
[INFO] Deploying Supervisor with restart limits (MaxRestarts: 3, Within: 10s)...
[INFO] Supervisor deployed
[INFO] UnstableWorker 1 started (attempt #1, will fail in 2s)
[INFO] UnstableWorker 1: running (elapsed: 1s, attempt: #1)
[ERROR] UnstableWorker 1: SIMULATED FAILURE #1 after 2s
...
```

## Important Note

This example demonstrates the **concept** of restart frequency limits, but workers don't actually crash in a way that triggers supervisor restarts. This is because:

1. In Go, a verticle's `Start()` method must return successfully for the deployment to be considered running
2. Actual failures happen during runtime (panics, errors during operation)
3. To fully demonstrate restart limit behavior, you would need workers that actually fail during operation

**To see actual restart limit behavior**, you would need to:
- Have workers that panic during operation
- Have workers that return errors from critical operations
- Use deployment state monitoring to detect actual failures
- Observe the supervisor stopping restarts after the limit is exceeded

The supervisor system is designed to handle real failures with restart limits - this example shows the configuration and structure.

## Use Cases

Restart frequency limits are useful for:

1. **Preventing restart loops**: If a worker has a configuration error, it will fail repeatedly. Limits prevent infinite restart loops.

2. **Resource protection**: Excessive restarts can consume resources. Limits prevent resource exhaustion.

3. **Failure escalation**: When limits are exceeded, it signals a serious problem that may need human intervention or escalation to a parent supervisor.

4. **Graceful degradation**: Instead of continuously restarting a failing service, the supervisor can stop and allow the system to continue with reduced functionality.

## Configuration Guidelines

- **High-frequency services**: Use lower MaxRestarts (e.g., 3-5) with shorter windows (e.g., 10-30 seconds)
- **Critical services**: Use higher MaxRestarts (e.g., 10-20) with longer windows (e.g., 60 seconds)
- **Development**: Use unlimited restarts (MaxRestarts: 0) for easier debugging
- **Production**: Always set limits to prevent restart loops

## Next Steps

- See `examples/supervisor-basic/` for basic supervisor usage
- See `examples/supervisor-strategies/` for different restart strategies
- Review `pkg/core/supervisor.go` for implementation details
- Review `ERLANG_OTP_ANALYSIS.md` for architectural overview

