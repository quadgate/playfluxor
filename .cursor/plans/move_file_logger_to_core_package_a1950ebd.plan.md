---
name: Move file logger to core package
overview: Move the file name logger implementation from the example to pkg/core/logger.go, making it a reusable core feature. Add NewLoggerWithFileName() function following the same pattern as NewDefaultLogger() and NewJSONLogger(). Update the example to use the core package version.
todos:
  - id: add_filelogger_to_core
    content: Add fileLogger struct and its methods (Error, Info, Debug, WithFields, WithContext) to pkg/core/logger.go
    status: pending
  - id: add_constructor_to_core
    content: Add NewLoggerWithFileName() function to pkg/core/logger.go following the pattern of other logger constructors
    status: pending
    dependencies:
      - add_filelogger_to_core
  - id: remove_local_implementation
    content: Remove fileLogger struct and newLoggerWithFileName() function from examples/fluxor-project/hellowork/main.go
    status: pending
    dependencies:
      - add_constructor_to_core
  - id: update_example_usage
    content: Update example to use core.NewLoggerWithFileName() and add .WithContext(ctx.Context()) in Start() and Stop() methods
    status: pending
    dependencies:
      - remove_local_implementation
---

# Move File Logger to Core Package

## Current State

- File logger implementation (`fileLogger` struct and `newLoggerWithFileName()` function) exists in `examples/fluxor-project/hellowork/main.go`
- Other logger functions like `NewDefaultLogger()`, `NewJSONLogger()` are in `pkg/core/logger.go`
- The file logger is only available in the example file

## Implementation Plan

### 1. Add fileLogger struct to pkg/core/logger.go

Add the `fileLogger` wrapper struct and its methods to [pkg/core/logger.go](pkg/core/logger.go):

- Add `fileLogger` struct after the `defaultLogger` struct (around line 59)
- Implement `Error()`, `Info()`, `Debug()`, `WithFields()`, and `WithContext()` methods for `fileLogger`
- The `fileLogger` wraps a `Logger` and prepends file name to messages

### 2. Add NewLoggerWithFileName() function to pkg/core/logger.go

Add a new exported function following the pattern of other logger constructors:

- Function name: `NewLoggerWithFileName() Logger`
- Uses `runtime.Caller(1)` to detect the caller's file name
- Returns a `fileLogger` instance wrapping a default logger
- Place it near other constructor functions (after `NewJSONLogger()` around line 95)

### 3. Update the example file

Update [examples/fluxor-project/hellowork/main.go](examples/fluxor-project/hellowork/main.go):

- Remove the local `fileLogger` struct definition and `newLoggerWithFileName()` function
- Remove `runtime` and `path/filepath` imports if they're no longer needed
- Replace all `newLoggerWithFileName()` calls with `core.NewLoggerWithFileName()`
- Update `Start()` and `Stop()` methods to use `core.NewLoggerWithFileName().WithContext(ctx.Context())`

### 4. Files to Modify

- **pkg/core/logger.go**: Add `fileLogger` struct and `NewLoggerWithFileName()` function
- **examples/fluxor-project/hellowork/main.go**: Remove local implementation, use core package version

### 5. Result

- File name logger becomes a core feature, reusable across the entire codebase
- Follows the same pattern as other logger constructors (`NewDefaultLogger`, `NewJSONLogger`)
- Example code is simplified and uses the core package
- Can be used with context: `core.NewLoggerWithFileName().WithContext(ctx)`