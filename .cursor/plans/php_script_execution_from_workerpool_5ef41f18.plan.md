---
name: PHP Script Execution from WorkerPool
overview: Create implementations to execute PHP scripts from WorkerPool (both as a Task for direct submission and as a workflow function node). The solution will use os/exec to run PHP scripts with proper context cancellation, output capture, and error handling.
todos: []
---

# PHP Script Executio

n from WorkerPool

## Overview

Implement PHP script execution capabilities that can be used both:

1. **As a Task** for direct submission to `pkg/core/concurrency` WorkerPool
2. **As a workflow function** for use in workflow nodes

## Implementation Plan

### 1. Create PHP Script Executor Package

**File**: `pkg/script/phpexec.go`Create a reusable PHP executor that:

- Uses `os/exec` to execute PHP scripts
- Supports context cancellation
- Captures stdout/stderr
- Handles timeouts
- Returns structured results

**Key Components**:

- `PHPExecutor` struct with configuration (PHP path, timeout, working directory)
- `ExecuteScript()` method that takes script path, arguments, and context
- `ExecutionResult` struct containing exit code, stdout, stderr, duration

### 2. Create Task Implementation

**File**: `pkg/script/phptask.go`Create a Task implementation for WorkerPool:

- Implements `concurrency.Task` interface
- Wraps PHPExecutor
- Can be submitted directly to WorkerPool
- Supports result callback or channel for async results

**Key Components**:

- `PHPTask` struct implementing `Task` interface
- Constructor `NewPHPTask()` that accepts script path, args, and executor
- Optional result channel for async result retrieval

### 3. Create Workflow Function

**File**: `examples/workflow-demo/php_functions.go`Create workflow function wrapper:

- Signature: `func(data interface{}) (interface{}, error)`
- Extracts script path and arguments from input data
- Executes PHP script using PHPExecutor
- Returns structured result compatible with workflow data flow

**Key Components**:

- `executePHPScript()` function matching workflow function signature
- Input format: `{"script": "path/to/script.php", "args": ["arg1", "arg2"], ...}`
- Output format: `{"exitCode": 0, "stdout": "...", "stderr": "", "duration": "..."}`

### 4. Integration into Workflow Demo

**File**: `examples/workflow-demo/main.go`

- Register PHP execution function: `wfVerticle.RegisterFunction("executePHP", executePHPScript)`
- Add example usage in comments or documentation

### 5. Example Usage

**File**: `examples/workflow-demo/php_example.go` (optional)Create example demonstrating:

- Direct WorkerPool submission using PHPTask
- Workflow node usage with executePHP function
- Error handling and result processing

## Technical Details

### PHP Executor Configuration

```go
type PHPExecutor struct {
    PHPPath      string        // Path to PHP executable (default: "php")
    Timeout      time.Duration // Execution timeout
    WorkingDir   string        // Working directory for script execution
    Environment  []string      // Environment variables
}
```



### Task Implementation

```go
type PHPTask struct {
    executor *PHPExecutor
    script   string
    args     []string
    resultCh chan ExecutionResult // Optional result channel
}
```



### Workflow Function Input Format

```json
{
  "script": "/path/to/script.php",
  "args": ["arg1", "arg2"],
  "timeout": "30s",
  "workingDir": "/optional/path"
}
```



## Files to Create/Modify

1. **New Files**:

- `pkg/script/phpexec.go` - Core PHP executor
- `pkg/script/phptask.go` - Task implementation
- `examples/workflow-demo/php_functions.go` - Workflow function wrapper
- `examples/workflow-demo/php_example.go` - Usage examples (optional)

2. **Modified Files**:

- `examples/workflow-demo/main.go` - Register PHP function

## Error Handling

- Handle PHP executable not found
- Handle script file not found
- Handle execution timeout
- Handle non-zero exit codes (configurable as error or result)
- Capture and return stderr for debugging

## Security Considerations

- Validate script paths (prevent directory traversal)
- Sanitize arguments