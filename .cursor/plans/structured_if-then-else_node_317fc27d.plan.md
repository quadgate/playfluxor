---
name: Structured IF-THEN-ELSE Node
overview: Add a new node type that allows defining IF-THEN-ELSE logic inline within a single node configuration, where the "then" and "else" branches contain arrays of node definitions that execute sequentially.
todos: []
---

# Add Str

uctured IF-THEN-ELSE Node Support

## Overview

Add a new `ifthenelse` node type that allows defining conditional branches inline within a single node. This differs from the existing `condition` node which requires separate nodes connected via `trueNext`/`falseNext`. The new node will execute inline node definitions from the "then" or "else" branches synchronously.

## Implementation Plan

### 1. Add Node Type Constant

**File:** `pkg/workflow/types.go`Add a new constant to the NodeType constants:

- `NodeTypeIfThenElse NodeType = "ifthenelse"` in the Flow Control Nodes section

### 2. Create Handler Function

**File:** `pkg/workflow/nodes.go` (or create new file `pkg/workflow/nodes_ifthenelse.go`)Create `ifThenElseHandler` function that:

- Extracts condition config (field, operator, value) from `input.Config["condition"]`
- Evaluates condition using existing `evaluateCondition` function
- Gets branch nodes from `input.Config["then"]` (array) or `input.Config["else"]` (array)
- Executes nodes in the selected branch sequentially using the registry
- Returns output from the last executed node in the branch

The handler needs access to the NodeRegistry to execute inline nodes. Create a factory function:

- `CreateIfThenElseHandler(registry NodeRegistry) NodeHandler`

Implementation approach:

- Parse inline node definitions from config (they'll be `map[string]interface{} `representations of `NodeDefinition`)
- Convert to `NodeDefinition` structs
- For each node in the branch:
- Get handler from registry
- Execute handler with current data
- Pass output data to next node
- Handle errors - if any node fails, return error
- Support nested conditions (nodes in branches can be any type including other ifthenelse nodes)

### 3. Register Handler

**File:** `pkg/workflow/registry.go`Update `registerBuiltins()` to include:

```go
r.handlers[NodeTypeIfThenElse] = CreateIfThenElseHandler(r)
```

Note: This requires passing registry to handler factory, so may need to adjust registration pattern.**Alternative approach:** Register in `pkg/workflow/verticle.go` where other handlers that need dependencies are registered:

- In `Start()` method, after engine is created: `v.engine.RegisterNodeHandler(NodeTypeIfThenElse, CreateIfThenElseHandler(v.engine.GetRegistry()))`
- This requires exposing registry from engine or creating handler there.

### 4. Update Documentation

**File:** `pkg/workflow/README.md`Add documentation for the new node type in the Flow Control Nodes section:

```markdown
| `ifthenelse` | Structured IF-THEN-ELSE with inline branches | `condition`: {field, operator, value}, `then`: array of node definitions, `else`: array of node definitions |
```

Add example usage showing how to define inline nodes in the config.

### 5. Implementation Details

**Key considerations:**

1. **Node Execution:** Since inline nodes execute synchronously within the handler, we'll need to call handlers directly rather than going through the engine's `executeNode` method. This means:

- Create `NodeInput` structs manually
- Call handlers directly (they're just functions)
- Chain outputs: output from node N becomes input to node N+1

2. **Registry Access:** The handler needs NodeRegistry to get handlers for inline nodes. Options:

- Pass registry through context (like engine does)
- Create factory function that captures registry
- Expose registry from engine

3. **Error Handling:** If any node in a branch fails, the entire ifthenelse node should fail. Consider whether to support error handling nodes in branches.
4. **Data Flow:** Input data flows through nodes in sequence. Each node's output becomes the next node's input.
5. **Node Definition Parsing:** Inline nodes in config will be JSON-serialized NodeDefinitions. Need to parse them properly, handling all fields (type, config, etc.).

## Example Usage

```json
{
  "id": "conditional-processing",
  "type": "ifthenelse",
  "config": {
    "condition": {
      "field": "amount",
      "operator": "gt",
      "value": 100
    },
    "then": [
      {
        "type": "set",
        "config": {"values": {"status": "premium"}}
      },
      {
        "type": "http",
        "config": {"url": "https://api.example.com/premium", "method": "POST"}
      }
    ],
    "else": [
      {
        "type": "set",
        "config": {"values": {"status": "standard"}}
      }
    ]
  }
}
```



## Files to Modify

1. `pkg/workflow/types.go` - Add NodeTypeIfThenElse constant