// Copyright (c) 2024-2028 Fluxor Framework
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
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
)

func main() {
	// Create app
	app, err := entrypoint.NewMainVerticle("")
	if err != nil {
		log.Fatal(err)
	}

	// Deploy EventBus WebSocket bridge verticle
	app.DeployVerticle(NewEventBusWSVerticle())

	// Deploy HTTP server for serving static files and WebSocket
	app.DeployVerticle(NewHTTPServerVerticle())

	log.Println("🚀 WASM EventBus Example Server")
	log.Println("   Server: http://localhost:8080")
	log.Println("   WebSocket: ws://localhost:8080/eventbus/ws")

	app.Start()
}

// EventBusWSVerticle provides WebSocket bridge for EventBus
type EventBusWSVerticle struct {
	*core.BaseVerticle
	bridge *core.WebSocketEventBusBridge
}

func NewEventBusWSVerticle() *EventBusWSVerticle {
	return &EventBusWSVerticle{
		BaseVerticle: core.NewBaseVerticle("eventbus-ws"),
	}
}

func (v *EventBusWSVerticle) Start(ctx core.FluxorContext) error {
	// Create WebSocket bridge
	v.bridge = core.NewWebSocketEventBusBridge(ctx.EventBus())

	// Register some test consumers
	eventBus := ctx.EventBus()

	// Test consumer for user.created
	eventBus.Consumer("user.created").Handler(func(ctx core.FluxorContext, msg core.Message) error {
		var data map[string]interface{}
		if err := msg.DecodeBody(&data); err != nil {
			return err
		}
		log.Printf("📨 Received user.created: %v", data)
		return nil
	})

	// Test consumer for echo
	eventBus.Consumer("echo").Handler(func(ctx core.FluxorContext, msg core.Message) error {
		var data interface{}
		if err := msg.DecodeBody(&data); err != nil {
			return err
		}
		log.Printf("📨 Received echo: %v", data)
		// Echo back
		return msg.Reply(data)
	})

	return nil
}

// HTTPServerVerticle serves static files and WebSocket
type HTTPServerVerticle struct {
	*core.BaseVerticle
	server    *http.Server
	bridge    *core.WebSocketEventBusBridge
	staticDir string
}

func NewHTTPServerVerticle() *HTTPServerVerticle {
	return &HTTPServerVerticle{
		BaseVerticle: core.NewBaseVerticle("http-server"),
		staticDir:    "examples/wasm-eventbus",
	}
}

func (v *HTTPServerVerticle) Start(ctx core.FluxorContext) error {
	// Create WebSocket bridge
	v.bridge = core.NewWebSocketEventBusBridge(ctx.EventBus())

	mux := http.NewServeMux()

	// WebSocket endpoint
	mux.HandleFunc("/eventbus/ws", v.bridge.HandleWebSocket)

	// Serve static files
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/" {
			path = "/index.html"
		}

		// Normalize and validate the requested path to prevent directory traversal
		absStaticDir, err := filepath.Abs(v.staticDir)
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		absPath, err := filepath.Abs(filepath.Join(absStaticDir, path))
		if err != nil {
			http.Error(w, "Invalid path", http.StatusBadRequest)
			return
		}

		safePrefix := absStaticDir
		if !strings.HasSuffix(safePrefix, string(os.PathSeparator)) {
			safePrefix += string(os.PathSeparator)
		}

		if !strings.HasPrefix(absPath, safePrefix) {
			http.Error(w, "Invalid path", http.StatusBadRequest)
			return
		}

		http.ServeFile(w, r, absPath)
	})

	v.server = &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		if err := v.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	return nil
}

func (v *HTTPServerVerticle) Stop(ctx core.FluxorContext) error {
	if v.server != nil {
		return v.server.Close()
	}
	return nil
}
