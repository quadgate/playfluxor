---
name: Execute ifthenelse Inline Nodes with Worker Pool
overview: Modify the ifThenElse handler to execute inline nodes in the "then" and "else" branches using an Executor (worker pool) from pkg/core/concurrency, similar to Vert.x's blocking execution pattern. This prevents blocking operations in inline nodes from blocking the event loop.
todos: []
---

# Exec

ute ifthenelse Inline Nodes with Worker Pool

## Overview

Modify the `ifThenElseHandler` to execute inline nodes in branches using an `Executor` from `pkg/core/concurrency`. This allows blocking operations (like synchronous I/O, CPU-intensive tasks) in inline nodes to run in worker threads without blocking the event loop, similar to Vert.x's `executeBlocking` pattern.

## Implementation Plan

### 1. Update CreateIfThenElseHandler Factory

**File:** `pkg/workflow/nodes.go`Modify `CreateIfThenElseHandler` to accept both `NodeRegistry` and `Executor`:

```go
func CreateIfThenElseHandler(registry NodeRegistry, executor concurrency.Executor) NodeHandler
```

The handler will use the executor to run the inline branch execution as a blocking task.

### 2. Modify ifThenElseHandler Implementation

**File:** `pkg/workflow/nodes.go`Update `ifThenElseHandler` to:

- Keep condition evaluation synchronous (fast, non-blocking)
- Create a `Task` that executes all nodes in the selected branch sequentially
- Submit the task to the executor and wait for completion using a channel or sync primitive
- Return the result from the executed branch

Implementation approach:

- Create a named task using `concurrency.NewNamedTask` or `concurrency.TaskFunc`
- The task function executes all nodes in the branch sequentially (existing logic)
- Use a channel or sync.WaitGroup to wait for task completion
- Wrap the wait in a select with context cancellation support

### 3. Create Executor in WorkflowVerticle

**File:** `pkg/workflow/verticle.go`In the `Start` method, create an Executor for blocking operations:

- Import `pkg/core/concurrency`
- Create executor using `concurrency.NewExecutor(ctx.Context(), config)`
- Use `concurrency.DefaultExecutorConfig()` or custom config
- Pass executor to `CreateIfThenElseHandler` when registering the handler
- Store executor in WorkflowVerticle struct for cleanup in Stop()

### 4. Handle Executor Lifecycle

**File:** `pkg/workflow/verticle.go`

- Store executor in WorkflowVerticle struct
- In `Stop()` method, call `executor.Shutdown(ctx)` to gracefully shut down
- Handle shutdown timeout appropriately

### 5. Update Imports

**File:** `pkg/workflow/nodes.go`Add import for concurrency package:

```go
import (
    "github.com/fluxorio/fluxor/pkg/core/concurrency"
)
```



## Implementation Details

### Task Execution Pattern

The executor will run a task that:

1. Executes nodes in the selected branch sequentially
2. Chains data from one node to the next
3. Returns the final output or error
4. All happens within a worker thread (blocking is OK here)

### Waiting for Task Completion

Since Executor.Submit is async, we need to wait for completion:

- Option 1: Use a channel to signal completion, submit task, wait on channel
- Option 2: Use sync.WaitGroup (but Task interface doesn't return results)
- Option 3: Create a result channel, task writes result to channel, handler reads from channel

We'll use Option 3 (result channel) because:

- Tasks can write both result and error to channel
- Handler can select on channel and context.Done()
- Clean error handling

### Error Handling

- If task execution fails, return error from handler
- If context is cancelled while waiting, return context error
- Ensure executor task respects context cancellation

## Example Code Structure

```go
// In ifThenElseHandler, after selecting branch:
resultChan := make(chan struct {
    data interface{}
    err  error
}, 1)

task := concurrency.NewNamedTask("ifthenelse-branch", func(ctx context.Context) error {
    // Execute nodes sequentially (existing logic)
    result, err := executeBranchNodes(...)
    resultChan <- struct{data interface{}; err error}{result, err}
    return err
})

if err := executor.Submit(task); err != nil {
    return nil, fmt.Errorf("failed to submit branch execution: %w", err)
}

// Wait for completion
select {
case result := <-resultChan:
    if result.err != nil {
        return nil, result.err
    }
    return &NodeOutput{Data: result.data}, nil
case <-ctx.Done():
    return nil, ctx.Err()
}

```