---
name: Add Schedule Package
overview: Create a new `pkg/schedule` package that provides task scheduling capabilities including cron-style scheduling, periodic execution, and delay-based scheduling, following Fluxor's package organization principles.
todos: []
---

#Add Schedule Package

## Overview

Create a new `pkg/schedule` package that provides task scheduling capabilities for the Fluxor framework. This package will support cron-style scheduling, periodic execution, and delay-based scheduling, following the project's interface-first design and fail-fast principles.

## Package Structure

The package will be created at `pkg/schedule/` with the following files:

- `schedule.go` - Main scheduler interface and types
- `cron.go` - Cron expression parser and evaluator
- `scheduler.go` - Scheduler implementation
- `schedule_test.go` - Unit tests
- `cron_test.go` - Cron parser tests
- `README.md` - Package documentation

## Implementation Details

### Core Interfaces

1. **Scheduler Interface** (`pkg/schedule/schedule.go`):

- `Schedule(task Task, spec ScheduleSpec) (string, error)` - Schedule a task with a schedule specification
- `Unschedule(id string) error` - Remove a scheduled task
- `Start(ctx context.Context) error` - Start the scheduler
- `Stop() error` - Stop the scheduler
- `List() []ScheduledTask` - List all scheduled tasks

2. **ScheduleSpec Types**:

- `CronSpec` - Cron expression (e.g., "0 0 * * *")
- `IntervalSpec` - Fixed interval (e.g., every 5 minutes)
- `DelaySpec` - One-time delay (e.g., execute after 1 hour)

3. **Task Interface**:

- Reuse `pkg/core/concurrency.Task` interface (already exists)

### Key Features

1. **Cron Expression Support**:

- Parse standard cron expressions (5-field: minute, hour, day, month, weekday)
- Support common cron formats
- Validate cron expressions with fail-fast errors

2. **Periodic Scheduling**:

- Fixed interval execution (every N seconds/minutes/hours)
- Start immediately or with initial delay

3. **Delay Scheduling**:

- One-time execution after a delay
- Useful for deferred tasks

4. **Thread-Safe Operations**:

- All operations protected with mutexes
- Safe for concurrent use

5. **Context Support**:

- All operations accept `context.Context` for cancellation
- Graceful shutdown support

### Implementation Pattern

Following existing package patterns:

- **Interface-First**: Export `Scheduler` interface, hide implementation
- **Fail-Fast**: Validate all inputs immediately with clear error messages
- **Context Support**: All operations accept context for cancellation
- **Thread-Safe**: Use mutexes for concurrent access
- **Documentation**: Include example usage in doc comments

### Dependencies

- `pkg/core/concurrency` - For Task interface
- Standard library: `context`, `time`, `sync`, `fmt`

### Example Usage

```go
// Create scheduler
scheduler := schedule.NewScheduler(ctx)

// Schedule with cron expression
task := &MyTask{name: "daily-cleanup"}
id, err := scheduler.Schedule(task, schedule.Cron("0 0 * * *"))

// Schedule with interval
id, err := scheduler.Schedule(task, schedule.Interval(5 * time.Minute))

// Schedule with delay
id, err := scheduler.Schedule(task, schedule.Delay(1 * time.Hour))

// Start scheduler
err = scheduler.Start(ctx)

// Unschedule
err = scheduler.Unschedule(id)

// Stop scheduler
err = scheduler.Stop()
```



## Files to Create

1. `pkg/schedule/schedule.go` - Main types and interfaces (~150 lines)
2. `pkg/schedule/cron.go` - Cron parser and evaluator (~200 lines)
3. `pkg/schedule/scheduler.go` - Scheduler implementation (~300 lines)
4. `pkg/schedule/schedule_test.go` - Unit tests (~200 lines)
5. `pkg/schedule/cron_test.go` - Cron tests (~150 lines)
6. `pkg/schedule/README.md` - Documentation (~200 lines)

## Testing Strategy

- Unit tests for cron parsing and validation
- Unit tests for scheduler operations (schedule, unschedule, start, stop)
- Integration tests for task execution
- Edge case tests (invalid cron expressions, nil tasks, etc.)

## Integration Points

- Uses `pkg/core/concurrency.Task` interface (no circular dependency)