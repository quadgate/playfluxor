// Copyright (c) 2024-2026 Fluxor Framework
// All rights reserved.
//
// This source code is proprietary and confidential.
// Unauthorized copying, modification, distribution, or use of this software,
// via any medium is strictly prohibited without the express written permission
// of Fluxor Framework.
//
// This code is provided as an example for demonstration purposes only.
// Redistribution or sharing of this source code is not permitted.
//
// License: Proprietary - All Rights Reserved
// For licensing inquiries, please contact: caokhang91@gmail.com

package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/ecu"
	"github.com/fluxorio/fluxor/pkg/web"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create GoCMD (car structure)
	gocmd := core.NewGoCMD(ctx)
	log.Println("Created GoCMD instance")

	// Create ECU with default config (control plane)
	config := ecu.DefaultConfig()
	config.HTTPAddr = ":8080"
	ecuInstance, err := ecu.NewECUWithGoCMD(gocmd, config)
	if err != nil {
		log.Fatalf("Failed to create ECU: %v", err)
	}
	log.Println("Created ECU instance (control plane)")

	// Register event handlers for HTTP server lifecycle events
	// These handlers will be called when the HTTP server starts/stops
	ecuInstance.OnHTTPServerStart(func(componentName string, event ecu.ComponentEvent) {
		log.Printf("🚀 ECU Event Handler: Component '%s' %s", componentName, event)
		log.Printf("   → HTTP server has started successfully!")
		log.Printf("   → Server is now listening on %s", config.HTTPAddr)
	})

	ecuInstance.OnHTTPServerStop(func(componentName string, event ecu.ComponentEvent) {
		log.Printf("🛑 ECU Event Handler: Component '%s' %s", componentName, event)
		log.Printf("   → HTTP server has stopped")
		log.Printf("   → Cleanup completed")
	})

	// Also register a general component event handler to demonstrate flexibility
	ecuInstance.OnComponentEvent("http-server", func(componentName string, event ecu.ComponentEvent) {
		log.Printf("📡 General Event Handler: Component '%s' event: %s", componentName, event)
	})

	// Register heartbeat event handlers
	ecuInstance.OnHeartbeat(func(componentName string, event ecu.ComponentEvent) {
		log.Printf("💓 ECU Heartbeat: Component '%s' event: %s", componentName, event)
		log.Printf("   → ECU is alive and functioning")
	})

	ecuInstance.OnHeartbeatMissed("example-component", func(componentName string, event ecu.ComponentEvent) {
		log.Printf("⚠️  Heartbeat Missed: Component '%s' event: %s", componentName, event)
		log.Printf("   → Component may be unhealthy or unresponsive")
	})

	log.Println("Registered event handlers with ECU")

	// Create HTTP server using ECU (this wraps the server to send signals)
	httpServer, err := ecuInstance.CreateHTTPServer(gocmd)
	if err != nil {
		log.Fatalf("Failed to create HTTP server: %v", err)
	}
	log.Println("Created HTTP server via ECU (wrapped for signaling)")

	// Get router and setup a simple route
	router := httpServer.Router()
	router.GET("/", func(ctx *web.RequestContext) error {
		return ctx.JSON(200, map[string]interface{}{
			"message": "Hello from ECU-controlled HTTP server!",
			"ecu":     "control plane active",
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	router.GET("/status", func(ctx *web.RequestContext) error {
		return ctx.JSON(200, map[string]interface{}{
			"status": "ok",
			"ecu":    "control plane",
			"server": "running",
		})
	})

	log.Println("Configured HTTP routes")

	// Register HTTP server with ECU (component registry)
	ecuInstance.RegisterHTTPServer(httpServer)
	log.Println("Registered HTTP server with ECU")

	// Wire components (ECU coordinates car systems)
	if err := ecuInstance.Wire(); err != nil {
		log.Fatalf("Failed to wire components: %v", err)
	}
	log.Println("Wired components via ECU")

	// Start heartbeat system
	if err := ecuInstance.StartHeartbeat(); err != nil {
		log.Fatalf("Failed to start heartbeat: %v", err)
	}
	log.Println("Started ECU heartbeat system")

	// Subscribe to heartbeat messages on EventBus
	eventBus := ecuInstance.EventBus()
	if eventBus != nil {
		consumer := eventBus.Consumer(config.HeartbeatEventBusAddress)
		consumer.Handler(func(ctx core.FluxorContext, msg core.Message) error {
			var heartbeatEvent ecu.HeartbeatEvent
			if err := msg.DecodeBody(&heartbeatEvent); err == nil {
				log.Printf("📨 EventBus Heartbeat: ECU alive=%v, timestamp=%s", heartbeatEvent.ECUAlive, heartbeatEvent.Timestamp.Format(time.RFC3339))
			}
			return nil
		})
		log.Printf("Subscribed to heartbeat events on EventBus address: %s", config.HeartbeatEventBusAddress)
	}

	// Simulate a component sending heartbeats
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				ecuInstance.SendHeartbeat("example-component")
				log.Println("📤 Example component sent heartbeat")
			case <-ctx.Done():
				return
			}
		}
	}()
	log.Println("Started example component heartbeat sender")

	// Start HTTP server in a goroutine
	// When Start() is called, the wrapper will signal ECU, triggering event handlers
	log.Println("Starting HTTP server...")
	log.Println("→ This will trigger ECU event handlers when server starts")
	go func() {
		if err := httpServer.Start(); err != nil {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	// Give server a moment to start and trigger the event
	time.Sleep(100 * time.Millisecond)

	// Wait for interrupt signal
	log.Println("✅ Server is running. Event handlers were triggered!")
	log.Println("   Send HTTP requests to http://localhost:8080/")
	log.Println("   Press Ctrl+C to stop...")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("\n🛑 Shutting down...")

	// Stop heartbeat system
	ecuInstance.StopHeartbeat()
	log.Println("Stopped ECU heartbeat system")

	// Stop HTTP server (this will trigger the stop event handler)
	if err := httpServer.Stop(); err != nil {
		log.Printf("Error stopping HTTP server: %v", err)
	}

	log.Println("Shutdown complete")
}
