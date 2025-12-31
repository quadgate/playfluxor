package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/md5"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/fluxor"
	"github.com/fluxorio/fluxor/pkg/web"
)

// FlowListenerVerticle listens to events from flox service and serves HTTP
type FlowListenerVerticle struct {
	*core.BaseVerticle
	server         *web.FastHTTPServer
	bus            core.EventBus
	addr           string
	properties     map[string]string
	templates      map[string]*template.Template
	fileModTimes   map[string]time.Time // Track file modification times for hot reload
	htmlDir        string
	router         *web.FastRouter
	mu             sync.RWMutex           // Protect templates and routes
	cachedData     map[string]interface{} // Cached template data
	cachedDataTime time.Time              // When cached data was built
	dataMu         sync.RWMutex           // Protect cached data
	etags          map[string]string      // ETag cache: route -> etag
}

func NewFlowListenerVerticle() *FlowListenerVerticle {
	// Try to find html/ folder relative to current working directory
	htmlDir := "html"
	if wd, err := os.Getwd(); err == nil {
		// Check if html exists in current working directory
		testPath := filepath.Join(wd, "html")
		if _, err := os.Stat(testPath); err == nil {
			htmlDir = testPath
		} else {
			// Try relative to executable directory
			if execPath, err := os.Executable(); err == nil {
				execDir := filepath.Dir(execPath)
				testPath = filepath.Join(execDir, "html")
				if _, err := os.Stat(testPath); err == nil {
					htmlDir = testPath
				}
			}
		}
	}

	return &FlowListenerVerticle{
		BaseVerticle: core.NewBaseVerticle("flow-listener"),
		properties:   make(map[string]string),
		templates:    make(map[string]*template.Template),
		fileModTimes: make(map[string]time.Time),
		htmlDir:      htmlDir,
		etags:        make(map[string]string),
	}
}

// loadProperties loads application.properties file
func (v *FlowListenerVerticle) loadProperties(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			v.properties[key] = value
		}
	}

	return nil
}

// scanHTMLFiles scans html/ folder and returns map of route -> file path
func (v *FlowListenerVerticle) scanHTMLFiles(htmlDir string) (map[string]string, error) {
	routes := make(map[string]string)

	err := filepath.Walk(htmlDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(path, ".html") {
			// Get relative path from htmlDir
			relPath, err := filepath.Rel(htmlDir, path)
			if err != nil {
				return err
			}

			// Convert to route: html/index.html -> /index
			route := "/" + strings.TrimSuffix(relPath, ".html")
			// Convert Windows path separators to forward slashes
			route = strings.ReplaceAll(route, "\\", "/")
			routes[route] = path
		}

		return nil
	})

	return routes, err
}

// loadTemplate loads and parses a template file
func (v *FlowListenerVerticle) loadTemplate(filePath string) (*template.Template, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	tmpl, err := template.New(filepath.Base(filePath)).Parse(string(data))
	if err != nil {
		return nil, err
	}

	return tmpl, nil
}

// buildTemplateData builds data map for template rendering
// Uses caching to avoid rebuilding on every request
func (v *FlowListenerVerticle) buildTemplateData() map[string]interface{} {
	// Check cache (valid for 1 second to allow timestamp updates)
	v.dataMu.RLock()
	if v.cachedData != nil && time.Since(v.cachedDataTime) < 1*time.Second {
		// Return cached copy (shallow copy is safe for read-only access)
		data := make(map[string]interface{})
		for k, v := range v.cachedData {
			data[k] = v
		}
		// Update timestamp in copy
		data["timestamp"] = time.Now().Format("2006-01-02 15:04:05.000")
		v.dataMu.RUnlock()
		return data
	}
	v.dataMu.RUnlock()

	// Build new data
	data := make(map[string]interface{})

	// Predefined variables
	data["timestamp"] = time.Now().Format("2006-01-02 15:04:05.000")

	// Build nested maps from properties (support dot notation)
	// e.g., "service.name" -> data["service"]["name"]
	nestedMaps := make(map[string]map[string]string)
	for key, value := range v.properties {
		parts := strings.Split(key, ".")
		if len(parts) == 2 {
			// Nested property: service.name
			if nestedMaps[parts[0]] == nil {
				nestedMaps[parts[0]] = make(map[string]string)
			}
			nestedMaps[parts[0]][parts[1]] = value
		} else {
			// Flat property: status
			data[key] = value
		}
	}

	// Add nested maps to data
	for key, nestedMap := range nestedMaps {
		data[key] = nestedMap
	}

	// Ensure service map exists (for predefined service.name and service.port)
	if data["service"] == nil {
		data["service"] = make(map[string]string)
	}
	if serviceMap, ok := data["service"].(map[string]string); ok {
		if serviceMap["name"] == "" {
			serviceMap["name"] = "hellowork1"
		}
		if serviceMap["port"] == "" {
			serviceMap["port"] = "8083"
		}
	}

	// Cache the data (without timestamp, will be added per request)
	v.dataMu.Lock()
	v.cachedData = data
	v.cachedDataTime = time.Now()
	v.dataMu.Unlock()

	return data
}

// generateETag generates ETag for a route based on file path and mod time
func (v *FlowListenerVerticle) generateETag(route, filePath string, modTime time.Time) string {
	// Use route + modTime to generate ETag
	hash := md5.Sum([]byte(fmt.Sprintf("%s:%s:%d", route, filePath, modTime.UnixNano())))
	return fmt.Sprintf(`"%x"`, hash)
}

// compressResponse compresses response body if client accepts gzip
func (v *FlowListenerVerticle) compressResponse(c *web.FastRequestContext, body []byte) ([]byte, error) {
	acceptEncoding := string(c.RequestCtx.Request.Header.Peek("Accept-Encoding"))
	if !strings.Contains(acceptEncoding, "gzip") || len(body) < 1024 {
		return body, nil // No compression needed
	}

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(body); err != nil {
		gz.Close()
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}

	c.RequestCtx.Response.Header.Set("Content-Encoding", "gzip")
	return buf.Bytes(), nil
}

// reloadTemplates scans html/ folder, loads templates, and registers routes
func (v *FlowListenerVerticle) reloadTemplates() {
	logger := core.NewDefaultLogger()

	if v.router == nil {
		logger.Error("Router is nil, cannot register routes")
		return
	}

	if _, err := os.Stat(v.htmlDir); err != nil {
		logger.Info("html/ folder not found, skipping file-based routing")
		return
	}

	routes, err := v.scanHTMLFiles(v.htmlDir)
	if err != nil {
		logger.Error("Failed to scan HTML files:", err)
		return
	}

	logger.Info(fmt.Sprintf("Found %d HTML templates", len(routes)))

	// Track which routes need to be added/updated
	newTemplates := make(map[string]*template.Template)
	newModTimes := make(map[string]time.Time)

	// Load templates and check for changes
	for route, filePath := range routes {
		// Get file modification time
		fileInfo, err := os.Stat(filePath)
		if err != nil {
			logger.Error(fmt.Sprintf("Failed to stat file %s: %v", filePath, err))
			continue
		}

		modTime := fileInfo.ModTime()

		// Check if file has changed
		v.mu.RLock()
		oldModTime, fileExists := v.fileModTimes[filePath]
		oldTemplate, routeExists := v.templates[route]
		v.mu.RUnlock()

		var tmpl *template.Template
		needsReload := false

		if fileExists && modTime.Equal(oldModTime) && routeExists {
			// File hasn't changed, reuse existing template
			tmpl = oldTemplate
		} else {
			// File is new or changed, reload it
			tmpl, err = v.loadTemplate(filePath)
			if err != nil {
				logger.Error(fmt.Sprintf("Failed to load template %s: %v", filePath, err))
				continue
			}
			needsReload = true
		}

		// Always add to new maps
		newTemplates[route] = tmpl
		newModTimes[filePath] = modTime

		// Register or update route only if needed
		if !routeExists || needsReload {
			routePath := route
			filePathForRoute := filePath
			modTimeForRoute := modTime

			// Generate ETag for this route
			etag := v.generateETag(routePath, filePathForRoute, modTimeForRoute)
			v.mu.Lock()
			v.etags[routePath] = etag
			v.mu.Unlock()

			v.router.GETFast(route, func(c *web.FastRequestContext) error {
				// Check ETag (conditional GET)
				v.mu.RLock()
				etag := v.etags[routePath]
				v.mu.RUnlock()

				ifNoneMatch := string(c.RequestCtx.Request.Header.Peek("If-None-Match"))
				if ifNoneMatch != "" && strings.Contains(ifNoneMatch, etag) {
					// Client has cached version, return 304 Not Modified
					c.RequestCtx.SetStatusCode(304)
					c.RequestCtx.Response.Header.Set("ETag", etag)
					c.RequestCtx.Response.Header.Set("Cache-Control", "public, max-age=60")
					return nil
				}

				// Build template data (cached)
				data := v.buildTemplateData()

				// Get template with lock (for hot reload safety)
				v.mu.RLock()
				tmpl, exists := v.templates[routePath]
				v.mu.RUnlock()

				if !exists {
					return c.JSON(404, map[string]string{"error": "template not found"})
				}

				// Render template
				var buf strings.Builder
				if err := tmpl.Execute(&buf, data); err != nil {
					logger.Error(fmt.Sprintf("Template execution error for %s: %v", routePath, err))
					return c.JSON(500, map[string]string{"error": "template execution failed"})
				}

				body := []byte(buf.String())

				// Compress response if client accepts gzip
				compressedBody, err := v.compressResponse(c, body)
				if err != nil {
					logger.Error(fmt.Sprintf("Compression error for %s: %v", routePath, err))
					compressedBody = body // Fallback to uncompressed
				} else {
					body = compressedBody
				}

				// Set headers
				c.RequestCtx.SetContentType("text/html; charset=utf-8")
				c.RequestCtx.Response.Header.Set("ETag", etag)
				c.RequestCtx.Response.Header.Set("Cache-Control", "public, max-age=60")
				c.RequestCtx.SetStatusCode(200)

				// Write response
				_, err = c.RequestCtx.Write(body)
				return err
			})

			if !routeExists {
				logger.Info(fmt.Sprintf("Registered route: %s -> %s", route, filePath))
			} else {
				logger.Info(fmt.Sprintf("Reloaded route: %s -> %s", route, filePath))
			}
		}
	}

	// Update templates and mod times atomically
	v.mu.Lock()
	v.templates = newTemplates
	v.fileModTimes = newModTimes
	// Regenerate ETags for all routes
	for route, filePath := range routes {
		if modTime, ok := newModTimes[filePath]; ok {
			v.etags[route] = v.generateETag(route, filePath, modTime)
		}
	}
	v.mu.Unlock()

	// Invalidate cached template data when properties might have changed
	// (This is a simple approach - in production, you might want to track property changes)
	v.dataMu.Lock()
	v.cachedData = nil
	v.dataMu.Unlock()
}

// watchFiles periodically checks for file changes and reloads templates
func (v *FlowListenerVerticle) watchFiles(ctx context.Context) {
	logger := core.NewDefaultLogger()
	ticker := time.NewTicker(2 * time.Second) // Check every 2 seconds
	defer ticker.Stop()

	logger.Info("File watcher started - monitoring html/ folder for changes")

	for {
		select {
		case <-ctx.Done():
			logger.Info("File watcher stopped")
			return
		case <-ticker.C:
			v.reloadTemplates()
		}
	}
}

func (v *FlowListenerVerticle) Start(ctx core.FluxorContext) error {
	// Call base Start first to setup event loop
	if err := v.BaseVerticle.Start(ctx); err != nil {
		return err
	}

	logger := core.NewDefaultLogger()
	logger.Info("FlowListenerVerticle Started")

	v.bus = ctx.EventBus()
	gocmd := ctx.GoCMD()

	// Load properties file
	if err := v.loadProperties("application.properties"); err != nil {
		logger.Error("Failed to load properties file:", err)
		// Continue with empty properties
	} else {
		logger.Info("Properties file loaded successfully")
	}

	// Setup HTTP server address - hardcode port :8083
	v.addr = ":8083"

	// Create FastHTTPServer using context's GoCMD
	logger.Info("Setting up HTTP server on:", v.addr)
	cfg := web.DefaultFastHTTPServerConfig(v.addr)
	v.server = web.NewFastHTTPServer(gocmd, cfg)

	// Setup routes on the server's router
	v.router = v.server.FastRouter()

	// Initial load of templates
	v.reloadTemplates()

	// Start file watcher for hot reload (check every 2 seconds)
	go v.watchFiles(ctx.Context())

	// Listen to flox.process events
	// logger.Info("Starting EventBus consumer on address:", contracts.AddressFloxProcess)
	// consumer := v.Consumer(contracts.AddressFloxProcess)
	// consumer.Handler(func(c core.FluxorContext, msg core.Message) error {
	// 	body, ok := msg.Body().([]byte)
	// 	if !ok {
	// 		logger.Error("Invalid payload type")
	// 		return msg.Reply(contracts.FloxProcessReply{OK: false, Error: "invalid_request"})
	// 	}

	// 	var req contracts.FloxProcessRequest
	// 	if err := core.JSONDecode(body, &req); err != nil {
	// 		logger.Error("Invalid JSON", "error", err)
	// 		return msg.Reply(contracts.FloxProcessReply{OK: false, Error: "invalid_request"})
	// 	}

	// 	// Process the flow event
	// 	logger.Info(fmt.Sprintf("FlowListener received event - requestId: %s, data: %v", req.RequestID, req.Data))

	// 	// Reply with success
	// 	return msg.Reply(contracts.FloxProcessReply{
	// 		OK:        true,
	// 		RequestID: req.RequestID,
	// 		Result:    "processed_by_flow_listener",
	// 	})
	// })

	// Listen to logs events
	// logger.Info("Starting EventBus consumer on address:", contracts.AddressLogs)
	// logsConsumer := v.Consumer(contracts.AddressLogs)
	// logsConsumer.Handler(func(c core.FluxorContext, msg core.Message) error {
	// 	body, ok := msg.Body().([]byte)
	// 	if !ok {
	// 		return nil // Ignore invalid logs
	// 	}

	// 	var logEvent contracts.LogEvent
	// 	if err := core.JSONDecode(body, &logEvent); err != nil {
	// 		return nil // Ignore invalid logs
	// 	}

	// 	logger.Info(fmt.Sprintf("FlowListener received log - service: %s, message: %s", logEvent.Service, logEvent.Message))
	// 	return nil
	// })

	logger.Info("FlowListenerVerticle ready - listening to events")

	// Start HTTP server - blocking operation, but framework calls Start() in goroutine
	logger.Info("Starting HTTP server on:", v.addr)
	if err := v.server.Start(); err != nil {
		logger.Error("HTTP server failed to start:", err)
		return err
	}

	return nil
}

func (v *FlowListenerVerticle) Stop(ctx core.FluxorContext) error {
	logger := core.NewDefaultLogger()
	logger.Info("FlowListenerVerticle Stopped")

	// Stop HTTP server
	if v.server != nil {
		logger.Info("Stopping HTTP server")
		if err := v.server.Stop(); err != nil {
			logger.Error("HTTP server stop error:", err)
			return err
		}
		logger.Info("HTTP server stopped successfully")
	}

	return v.BaseVerticle.Stop(ctx)
}

func main() {
	logger := core.NewDefaultLogger()
	logger.Info("Starting hellowork1 runtime...")

	// Create runtime with NATS EventBus (same as all-in-one)
	app, err := fluxor.NewMainVerticleWithOptions("config.json", fluxor.MainVerticleOptions{
		// EventBusFactory: func(ctx context.Context, gocmd core.GoCMD, cfg map[string]any) (core.EventBus, error) {
		// 	natsCfg, _ := cfg["nats"].(map[string]any)
		// 	url, _ := natsCfg["url"].(string)
		// 	prefix, _ := natsCfg["prefix"].(string)
		// 	eventBus, err := core.NewClusterEventBusJetStream(ctx, gocmd, core.ClusterJetStreamConfig{
		// 		URL:     url,
		// 		Prefix:  prefix,
		// 		Service: "hellowork1",
		// 	})
		// 	if err == nil {
		// 		core.Info(fmt.Sprintf("Connecting to NATS: %s (prefix: %s)", url, prefix))
		// 	}
		// 	return eventBus, err
		// },
	})
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to create runtime: %v", err))
		os.Exit(1)
	}

	// Deploy FlowListenerVerticle
	logger.Info("Deploying FlowListenerVerticle...")
	_, err = app.DeployVerticle(NewFlowListenerVerticle())
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to deploy FlowListenerVerticle: %v", err))
		os.Exit(1)
	}
	logger.Info("FlowListenerVerticle deployed successfully")

	// Start application
	logger.Info("Starting application...")
	if err := app.Start(); err != nil {
		logger.Error(fmt.Sprintf("Failed to start application: %v", err))
		os.Exit(1)
	}
}
