---
name: Variable Definition and Management
overview: Add comprehensive variable support to the workflow system with multiple definition methods (workflow-level, set node, and variable node) and explicit access via ExecutionContext.Variables.
todos: []
---

# Variable Definition a

nd Management

## Overview

Add comprehensive variable support to workflows with multiple ways to define variables (workflow-level, set node enhancement, and new variable node) and explicit access via `ExecutionContext.Variables`.

## Implementation Plan

### 1. Add Variables Field to WorkflowDefinition

**File:** `pkg/workflow/types.go`Add `Variables` field to `WorkflowDefinition`:

```go
type WorkflowDefinition struct {
    // ... existing fields
    Variables map[string]interface{} `json:"variables,omitempty"` // Workflow-level variables
}
```



### 2. Initialize Variables from WorkflowDefinition

**File:** `pkg/workflow/engine.go`In `startExecution`, initialize `execCtxData.Variables` from workflow definition:

- Copy variables from `def.Variables` if present
- Merge with any variables from workflow settings if needed

### 3. Enhance set Node Handler

**File:** `pkg/workflow/nodes.go`Modify `setHandler` to support storing variables in `ExecutionContext.Variables`:

- Add config option: `"storeInVariables": true` (optional, default false for backward compatibility)
- If `storeInVariables` is true, store values in `input.Context.Variables` instead of (or in addition to) output data
- Keep backward compatibility: if `storeInVariables` is false/not set, merge into output data as before

### 4. Create New variable Node Type

**File:** `pkg/workflow/types.go`Add new node type constant:

```go
NodeTypeVariable NodeType = "variable" // Define variables
```

**File:** `pkg/workflow/nodes.go`Create `variableHandler` function:

- Config: `"values"` - map of key-value pairs to store as variables
- Stores values in `input.Context.Variables`
- Returns output data unchanged (variables persist in context, not data flow)
- Similar to set handler but always stores in Variables

**File:** `pkg/workflow/registry.go`Register the new handler:

```go
r.handlers[NodeTypeVariable] = variableHandler
```



### 5. Update Documentation

**File:** `pkg/workflow/README.md`Add documentation for:

- Workflow-level variables in workflow definition
- Enhanced set node with `storeInVariables` option
- New variable node type
- How to access variables via `input.Context.Variables`

## Implementation Details

### Variable Storage

Variables are stored in `ExecutionContext.Variables` and persist throughout workflow execution. They are accessible to all nodes via `input.Context.Variables`.

### Variable Definition Methods

1. **Workflow-level**: Defined in workflow JSON under `variables` field
2. **set node**: Use `"storeInVariables": true` in config to store in Variables
3. **variable node**: Dedicated node type that stores values in Variables

### Variable Access

Variables are explicitly accessible via `input.Context.Variables` in node handlers. Node handlers can access them like:

```go
if input.Context != nil && input.Context.Variables != nil {
    myVar := input.Context.Variables["myVariable"]
}
```



### Backward Compatibility

- Existing `set` node behavior unchanged (stores in output data by default)
- `storeInVariables` is optional, defaults to false
- No breaking changes to existing workflows

## Example Usage

### Workflow-level variables:

```json
{
  "id": "my-workflow",
  "variables": {
    "apiBaseUrl": "https://api.example.com",
    "timeout": 30
  },
  "nodes": [...]
}
```



### Enhanced set node:

```json
{
  "id": "set-vars",
  "type": "set",
  "config": {
    "values": {"userId": "123", "status": "active"},
    "storeInVariables": true
  }
}
```



### Variable node:

```json
{
  "id": "define-vars",
  "type": "variable",
  "config": {
    "values": {
      "apiKey": "secret-key",
      "retryCount": 3
    }
  }
}
```