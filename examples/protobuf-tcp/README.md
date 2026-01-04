# Protobuf TCP Example

This example demonstrates how to use Protocol Buffers (protobuf) with Fluxor's TCP server for high-performance binary message communication.

## Features

- **Length-prefixed protocol**: Messages are prefixed with a 4-byte length header
- **Protobuf encoding/decoding**: Uses the `pkg/protobuf` package for serialization
- **Fail-fast error handling**: Validates message size and handles errors gracefully
- **Echo server**: Responds to incoming protobuf messages

## Protocol Format

```
[4 bytes: message length (big-endian)][protobuf data]
```

## Running

```bash
go run examples/protobuf-tcp/main.go
```

The server will start on `:9090` and log received messages.

## Testing

### Using a Simple Go Client

Create a test client:

```go
package main

import (
    "encoding/binary"
    "net"
    "github.com/fluxorio/fluxor/pkg/protobuf"
)

func main() {
    conn, _ := net.Dial("tcp", "localhost:9090")
    defer conn.Close()
    
    msg := &SimpleMessage{Id: "123", Name: "Hello Protobuf"}
    data, _ := protobuf.ProtobufEncode(msg)
    
    // Send length prefix
    binary.Write(conn, binary.BigEndian, uint32(len(data)))
    // Send data
    conn.Write(data)
    
    // Read response...
}
```

### Using Python Client

```python
import socket
import struct
import sys

# Simple protobuf client (requires protobuf library)
# pip install protobuf

def send_protobuf_message(host, port, message_data):
    sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    sock.connect((host, port))
    
    # Send length prefix
    length = len(message_data)
    sock.send(struct.pack('>I', length))
    
    # Send protobuf data
    sock.send(message_data)
    
    # Read response length
    length_data = sock.recv(4)
    response_length = struct.unpack('>I', length_data)[0]
    
    # Read response data
    response_data = sock.recv(response_length)
    
    sock.close()
    return response_data
```

## Production Usage

For production, you should:

1. **Generate proto code**: Run `make proto` to generate Go code from `.proto` files
2. **Use generated types**: Replace `SimpleMessage` with generated types from `proto/fluxor/common/`
3. **Add message framing**: Consider using a more robust framing protocol (e.g., gRPC streaming)
4. **Add authentication**: Implement TLS and/or authentication middleware
5. **Add metrics**: Track message sizes, processing times, errors

## Example with Generated Proto Types

Once you've generated proto code:

```go
import (
    "github.com/fluxorio/fluxor/proto/fluxor/common"
)

func handleProtobufConnection(ctx *tcp.ConnContext) error {
    // Read and decode using generated types
    var request common.Request
    // ... decode logic ...
    
    // Create response using generated types
    response := &common.Response{
        RequestId: request.RequestId,
        Success:   true,
        Payload:   []byte("response"),
    }
    // ... encode and send ...
}
```

## Performance Benefits

Protobuf offers several advantages over JSON for TCP communication:

- **Smaller payloads**: Binary format is typically 20-30% smaller
- **Faster encoding/decoding**: No text parsing overhead
- **Type safety**: Schema validation at compile time
- **Schema evolution**: Can add fields without breaking compatibility

## Error Handling

The example demonstrates fail-fast error handling:

- Validates message size (max 1MB)
- Handles connection errors gracefully
- Returns error responses when decoding fails
- Logs errors without crashing the server

