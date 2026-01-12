// Package main provides a high-performance HTTPS/TLS server example
// Designed for 50k+ RPS with backpressure and fail-fast patterns
package main

import (
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
)

// Global logger - initialized once in main, used everywhere
// var Log *core.MultiLogger
var Log = core.NewDefaultLogger()

func main() {
	// Initialize global logger (console + file)
	// consoleLog := core.NewHybridLogger("fluxor", false)
	// fileLog, _ := core.NewFileAppendLogger(core.FileLoggerConfig{
	// 	Service:  "fluxor",
	// 	FilePath: "app.log",
	// })
	// defer fileLog.Close()
	// Log = core.NewMultiLogger(consoleLog, fileLog)

	Log.Info("============================================================")
	Log.Info("  Fluxor High-Performance Server")
	Log.Info("============================================================")

	// Set GOMAXPROCS
	runtime.GOMAXPROCS(runtime.NumCPU())
	Log.Info(fmt.Sprintf("Runtime: Go %s, GOMAXPROCS=%d, NumCPU=%d",
		runtime.Version(), runtime.GOMAXPROCS(0), runtime.NumCPU()))

	// Load configuration
	configPath := "config.json"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		Log.Error(fmt.Sprintf("Failed to load config: %v", err))
		os.Exit(1)
	}

	// Create Fluxor app
	app, err := entrypoint.NewMainVerticleWithOptions(configPath, entrypoint.MainVerticleOptions{})
	if err != nil {
		Log.Error(fmt.Sprintf("Failed to create runtime: %v", err))
		os.Exit(1)
	}

	// Deploy verticle
	httpsVerticle := NewHelloHTTPSVerticle(cfg)
	if _, err := app.DeployVerticle(httpsVerticle); err != nil {
		Log.Error(fmt.Sprintf("Failed to deploy verticle: %v", err))
		os.Exit(1)
	}

	// Dashboard routes are registered directly in HelloHTTPSVerticle
	// No need to deploy separate DashboardVerticle to avoid port conflicts
	if cfg.Dashboard.Enabled {
		// Format prefix correctly for URLs (for display only)
		prefix := cfg.Dashboard.Prefix
		displayPrefix := ""
		if prefix != "" {
			// Ensure prefix starts with /
			if !strings.HasPrefix(prefix, "/") {
				prefix = "/" + prefix
			}
			// Ensure prefix ends with /
			if !strings.HasSuffix(prefix, "/") {
				prefix = prefix + "/"
			}
			displayPrefix = prefix
		} else {
			displayPrefix = "/"
		}
		
		Log.Info("============================================================")
		Log.Info("  Dashboard Enabled")
		Log.Info(fmt.Sprintf("  Dashboard UI: http://localhost%s%sdashboard", cfg.Server.Addr, displayPrefix))
		Log.Info(fmt.Sprintf("  Metrics API: http://localhost%s%sapi/dashboard/metrics", cfg.Server.Addr, displayPrefix))
		Log.Info(fmt.Sprintf("  Health API: http://localhost%s%sapi/dashboard/health", cfg.Server.Addr, displayPrefix))
		Log.Info("============================================================")
	}

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Channel to catch app errors
	errChan := make(chan error, 1)

	// Start app in background
	go func() {
		if err := app.Start(); err != nil {
			errChan <- err
		}
	}()

	// Wait for shutdown signal or error
	select {
	case err := <-errChan:
		Log.Error(fmt.Sprintf("Application error: %v", err))
		os.Exit(1)
	case sig := <-sigChan:
		Log.Info(fmt.Sprintf("Received %v, shutting down...", sig))
	}

	if err := app.Stop(); err != nil {
		Log.Error(fmt.Sprintf("Shutdown error: %v", err))
		os.Exit(1)
	}

	Log.Info("Server shutdown complete")
}
