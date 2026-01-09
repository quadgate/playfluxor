# Airtable Connector Demo

Example Fluxor application demonstrating the Airtable connector with EventBus integration.

## Features

- ✅ Airtable connector integration
- ✅ EventBus-based API (reactive pattern)
- ✅ CRUD operations via message passing
- ✅ Embedded NATS server
- ✅ Component lifecycle management

## Prerequisites

- Go 1.21+
- Airtable account with API key
- Airtable base ID

## Setup

### 1. Get Airtable Credentials

1. Go to https://airtable.com/account
2. Generate API key under "API" section
3. Get your base ID from the API documentation

### 2. Set Environment Variables

```bash
export AIRTABLE_API_KEY=keyXXXXXXXXXXXXXX
export AIRTABLE_BASE_ID=appXXXXXXXXXXXXXX
```

### 3. Run the Application

```bash
cd examples/airtable-demo
go run main.go
```

## Architecture

```
┌─────────────────┐
│ AirtableVerticle│
│                 │
│  ┌───────────┐  │      ┌─────────────┐
│  │  Airtable │  │──────│   Airtable  │
│  │ Component │  │      │     API     │
│  └───────────┘  │      └─────────────┘
│        │        │
│        ↓        │
│  ┌───────────┐  │
│  │ EventBus  │  │
│  │ Handlers  │  │
│  └───────────┘  │
└─────────────────┘
        │
        ↓
  ┌──────────┐
  │   NATS   │
  │ EventBus │
  └──────────┘
```

## Available EventBus Addresses

The verticle listens on the following addresses:

### 1. `airtable.create` - Create Record

**Request:**
```json
{
  "table": "Tasks",
  "fields": {
    "Name": "My Task",
    "Status": "In Progress",
    "Priority": "High"
  }
}
```

**Response:**
```json
{
  "ok": true,
  "recordID": "recXXXXXXXXXXXXXX",
  "record": {
    "id": "recXXXXXXXXXXXXXX",
    "fields": { ... },
    "createdTime": "2024-01-01T00:00:00.000Z"
  }
}
```

### 2. `airtable.get` - Get Record

**Request:**
```json
{
  "table": "Tasks",
  "recordID": "recXXXXXXXXXXXXXX"
}
```

**Response:**
```json
{
  "ok": true,
  "record": {
    "id": "recXXXXXXXXXXXXXX",
    "fields": { ... }
  }
}
```

### 3. `airtable.list` - List Records

**Request:**
```json
{
  "table": "Tasks",
  "maxRecords": 10
}
```

**Response:**
```json
{
  "ok": true,
  "count": 10,
  "records": [ ... ]
}
```

### 4. `airtable.tables` - List Tables

**Request:**
```json
{}
```

**Response:**
```json
{
  "ok": true,
  "count": 3,
  "tables": [
    {
      "id": "tblXXX",
      "name": "Tasks",
      "fields": [ ... ]
    }
  ]
}
```

## Testing with EventBus

You can test the verticle by sending messages to the EventBus. Here's a simple test client:

### Test Client Example

Create a file `test_client.go`:

```go
package main

import (
    "context"
    "fmt"
    "time"

    "github.com/fluxorio/fluxor/pkg/core"
)

func main() {
    ctx := context.Background()
    gocmd := core.NewGoCMD(ctx)
    defer gocmd.Close()

    // Create EventBus connection
    eventBus, _ := core.NewClusterEventBusJetStream(ctx, gocmd, core.ClusterJetStreamConfig{
        URL:     "nats://localhost:4222",
        Prefix:  "fluxor.airtable.demo",
        Service: "test-client",
    })

    // Test: List tables
    fmt.Println("Listing tables...")
    reply, err := eventBus.Request("airtable.tables", map[string]interface{}{}, 5*time.Second)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
        return
    }

    var response map[string]interface{}
    reply.Decode(&response)
    fmt.Printf("Response: %+v\n\n", response)

    // Test: Create record
    fmt.Println("Creating record...")
    createReply, err := eventBus.Request("airtable.create", map[string]interface{}{
        "table": "Tasks",
        "fields": map[string]interface{}{
            "Name":   "Test Task from EventBus",
            "Status": "New",
        },
    }, 5*time.Second)

    if err != nil {
        fmt.Printf("Error: %v\n", err)
        return
    }

    createReply.Decode(&response)
    fmt.Printf("Created: %+v\n", response)
}
```

Run the test client:
```bash
go run test_client.go
```

## Events Published

The verticle publishes the following events:

- `airtable.ready` - When Airtable component is ready
- `airtable.record.created` - When a record is created
- `airtable.stopped` - When Airtable component stops

You can subscribe to these events in other verticles:

```go
v.Consumer("airtable.record.created").Handler(func(ctx core.FluxorContext, msg core.Message) error {
    var data map[string]interface{}
    msg.Decode(&data)

    recordID := data["recordID"].(string)
    table := data["table"].(string)

    // Do something with the event
    fmt.Printf("Record created: %s in table %s\n", recordID, table)

    return nil
})
```

## Configuration

Edit `config.json` to customize:

```json
{
  "service": {
    "name": "airtable-demo",
    "version": "1.0.0"
  },
  "nats": {
    "prefix": "fluxor.airtable.demo"
  }
}
```

## Troubleshooting

### Authentication Error

If you see authentication errors, verify your API key:
```bash
echo $AIRTABLE_API_KEY
```

### Connection Error

Make sure NATS is running. The app starts embedded NATS automatically, but if you see connection errors, check:
```bash
netstat -an | grep 4222
```

### No Tables Found

Verify your base ID is correct:
```bash
echo $AIRTABLE_BASE_ID
```

## Next Steps

- Add more handlers for update/delete operations
- Integrate with workflows
- Add webhooks for real-time updates
- Create a REST API wrapper
- Add rate limiting and caching

## Learn More

- [Airtable Connector README](../../pkg/connectors/airtable/README.md)
- [Fluxor Documentation](../../README.md)
- [EventBus Guide](../../pkg/core/README.md)
