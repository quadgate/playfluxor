package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"time"

	"github.com/fluxorio/fluxor/pkg/fx"
	"github.com/fluxorio/fluxor/pkg/protobuf"
	"github.com/fluxorio/fluxor/pkg/tcp"
)

// SimpleMessage is a minimal proto message for demonstration
// In production, use generated code from .proto files
type SimpleMessage struct {
	Id   string
	Name string
}

// Implement proto.Message interface (simplified for example)
func (m *SimpleMessage) Reset()         { *m = SimpleMessage{} }
func (m *SimpleMessage) String() string { return fmt.Sprintf("SimpleMessage{Id:%s, Name:%s}", m.Id, m.Name) }
func (m *SimpleMessage) ProtoMessage()  {}

// Note: This is a simplified example. In production, use generated proto code.
// For a real implementation, run: make proto
// Then use the generated types from proto/fluxor/common/

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create Fluxor runtime
	app, err := fx.New(ctx)
	if err != nil {
		log.Fatalf("Failed to create Fluxor app: %v", err)
	}
	gocmd := app.GoCMD()

	// Create TCP server with protobuf handler
	config := tcp.DefaultTCPServerConfig(":9090")
	server := tcp.NewTCPServer(gocmd, config)

	// Set handler that processes protobuf messages
	server.SetHandler(handleProtobufConnection)

	// Start server
	go func() {
		if err := server.Start(); err != nil {
			log.Fatalf("TCP server error: %v", err)
		}
	}()

	// Wait a bit for server to start
	time.Sleep(100 * time.Millisecond)

	log.Printf("Protobuf TCP server started on %s", server.ListeningAddr())
	log.Println("Send protobuf messages to test the server")
	log.Println("Example client usage:")
	log.Println("  Use the protobuf client or implement a simple client")
	log.Println("  that sends length-prefixed protobuf messages")

	// Keep running
	select {
	case <-ctx.Done():
		log.Println("Shutting down...")
		if err := server.Stop(); err != nil {
			log.Printf("Error stopping server: %v", err)
		}
	}
}

// handleProtobufConnection handles TCP connections with protobuf messages
// Protocol: length-prefixed protobuf messages
// Format: [4 bytes length][protobuf data]
func handleProtobufConnection(ctx *tcp.ConnContext) error {
	conn := ctx.Conn

	for {
		// Read message length (4 bytes, big-endian)
		var length uint32
		if err := binary.Read(conn, binary.BigEndian, &length); err != nil {
			if err == io.EOF {
				return nil // Client closed connection
			}
			return fmt.Errorf("failed to read message length: %w", err)
		}

		// Validate length
		if length > 1024*1024 { // 1MB max
			return fmt.Errorf("message too large: %d bytes", length)
		}

		// Read protobuf data
		data := make([]byte, length)
		if _, err := io.ReadFull(conn, data); err != nil {
			return fmt.Errorf("failed to read message data: %w", err)
		}

		// Decode protobuf message
		// Note: In production, use generated proto types
		var msg SimpleMessage
		if err := protobuf.ProtobufDecode(data, &msg); err != nil {
			log.Printf("Failed to decode protobuf message: %v", err)
			// Send error response
			response := &SimpleMessage{
				Id:   "error",
				Name: fmt.Sprintf("Decode error: %v", err),
			}
			return sendProtobufResponse(conn, response)
		}

		log.Printf("Received protobuf message: %+v", msg)

		// Process message (echo it back with timestamp)
		response := &SimpleMessage{
			Id:   msg.Id,
			Name: fmt.Sprintf("Echo: %s (processed at %s)", msg.Name, time.Now().Format(time.RFC3339)),
		}

		// Send response
		if err := sendProtobufResponse(conn, response); err != nil {
			return fmt.Errorf("failed to send response: %w", err)
		}
	}
}

// sendProtobufResponse sends a protobuf message with length prefix
func sendProtobufResponse(conn io.Writer, msg *SimpleMessage) error {
	// Encode protobuf message
	data, err := protobuf.ProtobufEncode(msg)
	if err != nil {
		return fmt.Errorf("failed to encode response: %w", err)
	}

	// Write length prefix (4 bytes, big-endian)
	length := uint32(len(data))
	if err := binary.Write(conn, binary.BigEndian, length); err != nil {
		return fmt.Errorf("failed to write length: %w", err)
	}

	// Write protobuf data
	if _, err := conn.Write(data); err != nil {
		return fmt.Errorf("failed to write data: %w", err)
	}

	return nil
}

