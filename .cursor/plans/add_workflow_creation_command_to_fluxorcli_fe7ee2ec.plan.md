---
name: Add workflow creation command to fluxorcli
overview: Add `fluxorcli new workflow <workflow-name>` command to create workflow JSON files with templates, following the same pattern as the existing `new` command for creating applications.
todos: []
---

# Add

Workflow Creation Command to fluxorcli

## Overview

Add a new subcommand `fluxorcli new workflow <workflow-name>` to generate workflow JSON files with template structures. This follows the same pattern as `fluxorcli new <appname>` but generates workflow definition files instead of full applications.

## Implementation Plan

### 1. Update Command Structure

**File:** `cmd/fluxorcli/main.go`Modify the command structure to support nested commands:

- `fluxorcli new <appname>` - Creates application (existing)
- `fluxorcli new workflow <workflow-name>` - Creates workflow JSON file (new)

Use flag parsing to handle the nested structure:

- Parse `new` command
- Check if next argument is `workflow`
- If `workflow`, parse workflow name and call workflow creation function
- If not `workflow`, use existing app creation logic (backward compatible)

### 2. Create Workflow Generation Function

**File:** `cmd/fluxorcli/main.go`Create `createNewWorkflow(workflowName string) error` function:

- Validate workflow name (similar to app name validation)
- Check if file already exists (with `.json` extension)
- Generate workflow JSON file with template structure
- Use workflow name as both `id` and default `name` in JSON
- Create a minimal but valid workflow template

### 3. Create Workflow Template

**File:** `cmd/fluxorcli/main.go`Create workflow template with:

- Basic structure: `id`, `name`, `nodes` array
- Minimal starter nodes:
- Trigger node: `manual` type (allows manual execution via API)
- Action node: Example node (can be `noop` or `set`)
- Valid JSON structure matching `WorkflowDefinition`

Template structure:

```json
{
  "id": "<workflow-name>",
  "name": "<workflow-name>",
  "nodes": [
    {
      "id": "start",
      "type": "manual",
      "next": ["process"]
    },
    {
      "id": "process",
      "type": "noop",
      "next": []
    }
  ]
}
```



### 4. Update Usage/Help Text

**File:** `cmd/fluxorcli/main.go`Update `printUsage()` function to include workflow command:

```javascript
Usage:
  fluxorcli new <appname>           Create a new Fluxor application
  fluxorcli new workflow <name>     Create a new workflow JSON file
  fluxorcli version                 Show version
```



### 5. File Output

The workflow file should be created in the current directory as:

- Filename: `<workflow-name>.json`
- Location: Current working directory
- Format: Pretty-printed JSON (with indentation)

### 6. Error Handling

- Validate workflow name (non-empty, valid filename characters)
- Check if file already exists (prevent overwrite)
- Return clear error messages
- Follow existing error handling pattern

## Implementation Details

### Command Parsing Logic

```go
case "new":
    if len(os.Args) >= 3 && os.Args[2] == "workflow" {
        // Handle: fluxorcli new workflow <name>
        workflowCmd.Parse(os.Args[3:])
        if workflowCmd.NArg() == 0 {
            // Error: workflow name required
        }
        workflowName := workflowCmd.Arg(0)
        createNewWorkflow(workflowName)
    } else {
        // Handle: fluxorcli new <appname> (existing logic)
        newCmd.Parse(os.Args[2:])
        // ... existing app creation code
    }
```



### Workflow Template

Use a simple template with:

- `id`: workflow name (sanitized if needed)
- `name`: workflow name
- `nodes`: Array with 2 nodes (trigger + simple action)

### JSON Encoding

Use `encoding/json` package with `json.MarshalIndent` for pretty printing:

```go
data, err := json.MarshalIndent(workflow, "", "  ")
```



## Files to Modify

1. `cmd/fluxorcli/main.go` - Add workflow command parsing, creation function, and template
2. Optionally update `cmd/fluxorcli/README.md` - Document the new command

## Example Usage

After implementation:

```bash
# Create a workflow
fluxorcli new workflow order-processing

# Creates: order-processing.json
# Content: Valid workflow JSON with manual trigger and noop node
```



## Backward Compatibility