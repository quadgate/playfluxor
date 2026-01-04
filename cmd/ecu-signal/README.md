# ECU Signal Example

This example demonstrates the ECU (Execution Control Unit) event signaling system with HTTP server lifecycle events.

## What It Demonstrates

- **ECU as Control Plane**: ECU coordinates and manages components (control plane pattern)
- **Event Signaling**: HTTP server signals ECU when it starts/stops
- **Event Handlers**: Register handlers to observe component lifecycle events
- **Component Registration**: Register components with ECU for coordination

## How It Works

1. **Create GoCMD and ECU**: Sets up the runtime (GoCMD) and control plane (ECU)
2. **Register Event Handlers**: Registers handlers for HTTP server start/stop events
3. **Create HTTP Server**: Uses `ECU.CreateHTTPServer()` which wraps the server to send signals
4. **Start Server**: When `httpServer.Start()` is called, the wrapper signals ECU
5. **Event Triggers**: ECU emits events, triggering registered handlers

## Key Concepts

- **ECU = Control Plane**: ECU coordinates but doesn't start/stop components (runtime does that)
- **Signal Pattern**: Components signal ECU when lifecycle events occur
- **Event Observers**: Register handlers to observe and react to component events
- **Component Wrapper**: `CreateHTTPServer()` wraps the server to automatically signal ECU

## Running the Example

```bash
go run ./cmd/ecu-signal
```

The server will start on `http://localhost:8080`. You'll see:

1. Event handlers registered
2. HTTP server created via ECU
3. Server started (triggers start event handler)
4. Event handlers called with component name and event type

## Testing

```bash
# In another terminal, test the endpoints
curl http://localhost:8080/
curl http://localhost:8080/status
```

Press Ctrl+C to stop. The stop event handler will be triggered.

## Output Example

```
Created GoCMD instance
Created ECU instance (control plane)
Registered event handlers with ECU
Created HTTP server via ECU (wrapped for signaling)
Configured HTTP routes
Registered HTTP server with ECU
Wired components via ECU
Starting HTTP server...
→ This will trigger ECU event handlers when server starts
🚀 ECU Event Handler: Component 'http-server' started
   → HTTP server has started successfully!
   → Server is now listening on :8080
📡 General Event Handler: Component 'http-server' event: started

✅ Server is running. Event handlers were triggered!
   Send HTTP requests to http://localhost:8080/
   Press Ctrl+C to stop...
```

