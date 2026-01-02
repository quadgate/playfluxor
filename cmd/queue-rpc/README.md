# Queue RPC - Simple Queue RPC Example

A minimal Fluxor binary that demonstrates how to use RabbitMQ RPC pattern with queue `queue_ha_core` and cache.

## Overview

This example shows:
1. How to create a Queue RPC Server Verticle
2. How to consume RPC requests from `queue_ha_core`
3. How to retrieve data from cache using cache key
4. How to reply to RPC requests

## Building

```bash
go build -o queue-rpc.exe ./cmd/queue-rpc
```

Or from the project root:

```bash
go build -o bin/queue-rpc ./cmd/queue-rpc
```

## Running

### Prerequisites

1. Start RabbitMQ:
```bash
docker run -d --name rabbitmq \
  -p 5672:5672 \
  -p 15672:15672 \
  rabbitmq:3-management
```

2. Create queues (optional, will be auto-created):
- `queue_ha_core` - Request queue
- `queue_reply` - Reply queue

### Run the example

```bash
./queue-rpc.exe
```

Or with environment variables:

```bash
RABBITMQ_HOST=localhost \
RABBITMQ_USER=guest \
RABBITMQ_PASS=guest \
./queue-rpc.exe
```

## How it works

1. **Server starts**: Creates Queue Component and RPC Server
2. **Pre-populates cache**: Adds test data to cache
3. **Consumes requests**: Listens to `queue_ha_core` queue
4. **Processes requests**: 
   - Receives RPC request with `CacheKey`
   - Retrieves data from cache
   - Sends response to reply queue
5. **Handles errors**: Returns error response if cache key not found

## Example Output

```
Starting Queue RPC runtime...
Deploying QueueRPCServerVerticle...
QueueRPCServerVerticle deployed successfully
Starting application...
QueueRPCServerVerticle Started
Pre-populated cache: user:123
Pre-populated cache: config:app
Pre-populated cache: data:test
RPC Server started, consuming from queue: queue_ha_core
QueueRPCServerVerticle ready - listening to RPC requests
Queue RPC runtime started successfully - listening to RPC requests on queue_ha_core
```

## Testing with RPC Client

You can test the server using the RPC client from `examples/queue-rpc`:

```go
// In another process
cache := cache.NewMemoryCache()
conn, _ := queue.NewConnection(config)

client, err := queue.NewRPCClient(conn, cache, "queue_reply", 30*time.Second)

req := queue.RPCRequest{
    CacheKey: "user:123",
}

response, err := client.Call(ctx, "queue_ha_core", req)
if response.Success {
    fmt.Printf("Data: %s\n", string(response.Data))
}
```

## Code Structure

- `QueueRPCServerVerticle`: A verticle that implements RPC server
  - Uses `BaseVerticle` for lifecycle management
  - Creates `QueueComponent` for RabbitMQ connection
  - Creates `RPCServer` to handle RPC requests
  - Pre-populates cache with test data
  - Handles graceful shutdown

## Configuration

Edit `config.json` to change RabbitMQ settings:

```json
{
  "rabbitmq": {
    "host": "localhost",
    "port": 5672,
    "username": "guest",
    "password": "guest",
    "vhost": "/"
  }
}
```

Or use environment variables:
- `RABBITMQ_HOST` (default: localhost)
- `RABBITMQ_USER` (default: guest)
- `RABBITMQ_PASS` (default: guest)

