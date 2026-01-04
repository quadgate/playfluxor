---
name: Supervisor Examples
overview: Create example applications demonstrating the supervisor system with different restart strategies and failure scenarios.
todos: []
---

# Supervisor Examples Implementation Pl

an

## Overview

Create example applications demonstrating the supervisor system in Fluxor, following the existing examples structure. The examples will show:

1. **Basic supervisor usage** - Simple worker supervision
2. **Restart strategies** - Demonstrating one-for-one, one-for-all, and rest-for-one
3. **Failure and recovery** - Showing automatic restart behavior

## Example Structure

Following existing examples pattern (`examples/load-balancing`, `examples/workflow-demo`):

- Each example has its own directory in `examples/`
- `main.go` file with entry point
- `README.md` with documentation
- Optional `verticles/` subdirectory for verticle implementations
- Simple, focused demonstration of specific patterns

## Example 1: Basic Supervisor (`examples/supervisor-basic/`)

**Purpose**: Demonstrate basic supervisor usage with simple worker verticles.**Components**:

- `main.go` - Entry point that creates and deploys supervisor
- `verticles/worker.go` - Simple worker verticle that logs periodically
- `README.md` - Documentation with usage instructions

**Features**:

- Supervisor with 2-3 worker children
- One-for-one restart strategy
- Workers that run indefinitely (simulate normal operation)
- Basic logging to show supervision

**File Structure**:

```javascript
examples/supervisor-basic/
├── main.go
├── verticles/
│   └── worker.go
└── README.md
```



## Example 2: Restart Strategies (`examples/supervisor-strategies/`)

**Purpose**: Demonstrate different restart strategies (one-for-one, one-for-all, rest-for-one).**Components**:

- `main.go` - Creates multiple supervisors with different strategies
- `verticles/crashable_worker.go` - Worker that can intentionally crash
- `README.md` - Explains differences between strategies

**Features**:

- Three supervisors, each with different restart strategy
- Workers that crash after a delay (to simulate failure)
- Logging to show which children get restarted
- Demonstrates the difference between strategies

**File Structure**:

```javascript
examples/supervisor-strategies/
├── main.go
├── verticles/
│   └── crashable_worker.go
└── README.md
```



## Example 3: Failure and Recovery (`examples/supervisor-recovery/`)

**Purpose**: Demonstrate supervisor handling failures, restart limits, and recovery scenarios.**Components**:

- `main.go` - Supervisor with restart frequency limits
- `verticles/unstable_worker.go` - Worker that fails repeatedly
- `README.md` - Explains restart limits and escalation

**Features**:

- Supervisor with restart frequency limits (MaxRestarts, Within)
- Worker that crashes repeatedly
- Demonstrates restart limit behavior
- Shows how supervisor handles excessive failures

**File Structure**:

```javascript
examples/supervisor-recovery/
├── main.go
├── verticles/
│   └── unstable_worker.go
└── README.md
```



## Implementation Details

### Worker Verticles

All worker verticles will:

- Extend `core.BaseVerticle`
- Implement `Start()` and `Stop()` methods
- Use `core.Logger` for logging
- Follow the template method pattern

### Supervisor Configuration

Examples will demonstrate:

- `RestartStrategy`: one-for-one, one-for-all, rest-for-one
- `RestartConfig`: MaxRestarts and Within duration
- `RestartType`: permanent, transient, temporary
- `ChildSpec.Factory`: Factory functions for creating verticle instances

### Logging

Examples will use structured logging to show:

- Supervisor startup
- Child deployment
- Child failures
- Restart actions
- Restart limit exceeded (when applicable)

## Files to Create

1. `examples/supervisor-basic/main.go`
2. `examples/supervisor-basic/verticles/worker.go`
3. `examples/supervisor-basic/README.md`
4. `examples/supervisor-strategies/main.go`
5. `examples/supervisor-strategies/verticles/crashable_worker.go`
6. `examples/supervisor-strategies/README.md`
7. `examples/supervisor-recovery/main.go`
8. `examples/supervisor-recovery/verticles/unstable_worker.go`
9. `examples/supervisor-recovery/README.md`

## Testing Instructions

Each example will include:

- Run instructions in README
- Expected output/logs
- How to observe supervision behavior
- How to trigger failures (if applicable)

## Documentation Style

Follow existing examples:

- Clear, concise README
- Code comments explaining key concepts