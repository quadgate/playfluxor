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
// For licensing inquiries, please contact: support@fluxor.io

package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
	"github.com/fluxorio/fluxor/pkg/web"
	_ "github.com/mattn/go-sqlite3"
)

//go:embed dashboard.html dashboard.css dashboard.js
var dashboardFiles embed.FS

const (
	defaultPort     = "8080"
	defaultDBPath   = "urlshortener.db"
	shortCodeLength = 8
)

// Build-time variables (set via -ldflags during build)
var (
	// Copyright information embedded at build time
	buildCopyright = "Copyright (c) 2024 Fluxor Framework. All Rights Reserved."
	buildLicense   = "Proprietary - Unauthorized copying, modification, or distribution is prohibited."
	buildVersion   = "dev"
	buildTime      = "unknown"
)

var (
	logEnabled = true
)

// File modification times for hot-reload (development mode only)
var (
	fileModTimes = make(map[string]time.Time)
	fileModMu    sync.RWMutex
)

// isDevMode checks if development mode is enabled
func isDevMode() bool {
	return os.Getenv("DEV_MODE") == "true"
}

func init() {
	// Check if logging is disabled via environment variable
	disableLog := strings.ToLower(os.Getenv("DISABLE_LOG"))
	if disableLog == "true" || disableLog == "1" || disableLog == "yes" {
		logEnabled = false
		// Disable all log output
		log.SetOutput(io.Discard)
	}

	// Display copyright notice on startup (even if logging is disabled, show once)
	if !logEnabled {
		// Print directly to stderr to ensure copyright is always shown
		fmt.Fprintf(os.Stderr, "\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
		fmt.Fprintf(os.Stderr, "  %s\n", buildCopyright)
		fmt.Fprintf(os.Stderr, "  %s\n", buildLicense)
		fmt.Fprintf(os.Stderr, "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n")
	}
}

func main() {
	// Get configuration from environment
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = defaultDBPath
	}

	// Initialize database
	db, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=1")
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := runMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Create service
	service := NewURLShortenerService(db)

	// Create Fluxor application
	app, err := entrypoint.NewMainVerticleWithoutConfig()
	if err != nil {
		log.Fatalf("Failed to create app: %v", err)
	}

	// Deploy API verticle
	_, err = app.DeployVerticle(NewAPIVerticle(service, port))
	if err != nil {
		log.Fatalf("Failed to deploy API verticle: %v", err)
	}

	// Start application (this will start verticles and block until shutdown signal)
	// app.Start() handles SIGINT/SIGTERM internally and calls app.Stop() automatically
	if err := app.Start(); err != nil {
		log.Fatalf("Failed to start app: %v", err)
	}
}

// APIVerticle handles HTTP endpoints
type APIVerticle struct {
	server  *web.FastHTTPServer
	service *URLShortenerService
	port    string
}

func NewAPIVerticle(service *URLShortenerService, port string) *APIVerticle {
	return &APIVerticle{
		service: service,
		port:    port,
	}
}

func (v *APIVerticle) Start(ctx core.FluxorContext) error {
	if logEnabled {
		log.Println("API Verticle started")
		// Display copyright and license notice
		log.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		log.Printf("  %s", buildCopyright)
		log.Printf("  %s", buildLicense)
		log.Printf("  Version: %s | Build Time: %s", buildVersion, buildTime)
		log.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	}

	// Create FastHTTPServer with low-latency optimized configuration
	addr := ":" + v.port
	cfg := &web.FastHTTPServerConfig{
		Addr:            addr,
		MaxQueue:        2000,            // Small queue = less wait time (critical for low latency)
		Workers:         400,             // More workers = faster processing, less queuing
		ReadTimeout:     3 * time.Second, // Reduced timeout
		WriteTimeout:    3 * time.Second, // Reduced timeout
		MaxConns:        100000,
		ReadBufferSize:  2048, // Smaller buffer = less memory, faster allocation
		WriteBufferSize: 2048, // Smaller buffer = less memory, faster allocation
	}
	v.server = web.NewFastHTTPServer(ctx.GoCMD(), cfg)

	// Setup routes
	router := v.server.FastRouter()

	// Initialize file modification times in development mode
	if isDevMode() {
		updateFileModTimes()
		// Start file watcher
		go v.watchDashboardFiles(ctx.Context())
	}

	// Dashboard routes - serve HTML, CSS, and JS
	router.GETFast("/dashboard", func(c *web.FastRequestContext) error {
		return v.serveDashboardFile(c, "dashboard.html", "text/html; charset=utf-8")
	})

	router.GETFast("/dashboard.css", func(c *web.FastRequestContext) error {
		return v.serveDashboardFile(c, "dashboard.css", "text/css; charset=utf-8")
	})

	router.GETFast("/dashboard.js", func(c *web.FastRequestContext) error {
		return v.serveDashboardFile(c, "dashboard.js", "application/javascript; charset=utf-8")
	})

	// Reload check endpoint (development mode only)
	if isDevMode() {
		router.GETFast("/api/reload-check", func(c *web.FastRequestContext) error {
			fileModMu.RLock()
			modTimes := make(map[string]int64)
			for file, modTime := range fileModTimes {
				modTimes[file] = modTime.Unix()
			}
			fileModMu.RUnlock()

			c.RequestCtx.SetStatusCode(200)
			c.RequestCtx.SetContentType("application/json")
			jsonData, _ := json.Marshal(modTimes)
			c.RequestCtx.WriteString(string(jsonData))
			return nil
		})
	}

	// Health check endpoint - optimized for speed
	router.GETFast("/health", func(c *web.FastRequestContext) error {
		c.RequestCtx.SetStatusCode(200)
		c.RequestCtx.SetContentType("application/json")
		c.RequestCtx.WriteString(`{"status":"UP","service":"url-shortener"}`)
		return nil
	})

	// Shorten URL endpoint - optimized JSON parsing
	router.POSTFast("/api/shorten", func(c *web.FastRequestContext) error {
		// Fast manual JSON parsing for simple request (only 2 fields)
		// This avoids json.Unmarshal overhead for better latency
		body := c.RequestCtx.PostBody()
		if len(body) == 0 {
			c.RequestCtx.SetStatusCode(400)
			c.RequestCtx.SetContentType("application/json")
			c.RequestCtx.WriteString(`{"error":"invalid request body"}`)
			return nil
		}

		// Manual JSON parsing for simple case (faster than json.Unmarshal)
		var url, customCode string
		url = extractJSONString(body, "url")
		customCode = extractJSONString(body, "custom_code")

		if url == "" {
			c.RequestCtx.SetStatusCode(400)
			c.RequestCtx.SetContentType("application/json")
			c.RequestCtx.WriteString(`{"error":"url is required"}`)
			return nil
		}

		shortURL, err := v.service.ShortenURL(c.Context(), url, customCode)
		if err != nil {
			c.RequestCtx.SetStatusCode(500)
			c.RequestCtx.SetContentType("application/json")
			c.RequestCtx.WriteString(`{"error":"failed to shorten URL"}`)
			return nil
		}

		// Use WriteString instead of JSON for better performance
		c.RequestCtx.SetStatusCode(201)
		c.RequestCtx.SetContentType("application/json")
		c.RequestCtx.WriteString(fmt.Sprintf(`{"short_url":"%s","original_url":"%s"}`, shortURL, url))
		return nil
	})

	// Analytics endpoint - optimized JSON building
	router.GETFast("/api/analytics/:code", func(c *web.FastRequestContext) error {
		code := c.Param("code")
		if code == "" {
			c.RequestCtx.SetStatusCode(400)
			c.RequestCtx.SetContentType("application/json")
			c.RequestCtx.WriteString(`{"error":"code is required"}`)
			return nil
		}

		analytics, err := v.service.GetAnalytics(c.Context(), code)
		if err != nil {
			if err == sql.ErrNoRows {
				c.RequestCtx.SetStatusCode(404)
				c.RequestCtx.SetContentType("application/json")
				c.RequestCtx.WriteString(`{"error":"short URL not found"}`)
				return nil
			}
			c.RequestCtx.SetStatusCode(500)
			c.RequestCtx.SetContentType("application/json")
			c.RequestCtx.WriteString(`{"error":"failed to get analytics"}`)
			return nil
		}

		// Build JSON manually for better performance (avoids json.Marshal overhead)
		c.RequestCtx.SetStatusCode(200)
		c.RequestCtx.SetContentType("application/json")
		jsonStr := buildAnalyticsJSON(analytics)
		c.RequestCtx.WriteString(jsonStr)
		return nil
	})

	// Root endpoint - redirect to dashboard
	router.GETFast("/", func(c *web.FastRequestContext) error {
		// Check if request wants JSON (API client)
		accept := string(c.RequestCtx.Request.Header.Peek("Accept"))
		if strings.Contains(accept, "application/json") {
			c.RequestCtx.SetStatusCode(200)
			c.RequestCtx.SetContentType("application/json")
			c.RequestCtx.WriteString(`{"status":"OK","service":"url-shortener","message":"URL Shortener API is running","dashboard":"/dashboard"}`)
			return nil
		}
		// Otherwise serve dashboard
		return v.serveDashboardFile(c, "dashboard.html", "text/html; charset=utf-8")
	})

	// Redirect endpoint (must be last to catch all other routes)
	router.GETFast("/:code", func(c *web.FastRequestContext) error {
		code := c.Param("code")
		if code == "" {
			c.RequestCtx.SetStatusCode(400)
			c.RequestCtx.SetContentType("application/json")
			c.RequestCtx.WriteString(`{"error":"code is required"}`)
			return nil
		}

		// Skip redirect for API endpoints
		if code == "api" || code == "health" {
			c.RequestCtx.SetStatusCode(404)
			c.RequestCtx.SetContentType("application/json")
			c.RequestCtx.WriteString(`{"error":"not found"}`)
			return nil
		}

		originalURL, err := v.service.GetOriginalURL(c.Context(), code)
		if err != nil {
			if err == sql.ErrNoRows {
				c.RequestCtx.SetStatusCode(404)
				c.RequestCtx.SetContentType("application/json")
				c.RequestCtx.WriteString(`{"error":"short URL not found"}`)
				return nil
			}
			c.RequestCtx.SetStatusCode(500)
			c.RequestCtx.SetContentType("application/json")
			c.RequestCtx.WriteString(`{"error":"failed to get URL"}`)
			return nil
		}

		// Record click asynchronously to not block redirect (critical for low latency)
		go func() {
			if err := v.service.RecordClick(c.Context(), code, c.RequestCtx.RemoteIP().String(), string(c.RequestCtx.UserAgent())); err != nil {
				// Log error but don't block - async operation
			}
		}()

		// Redirect immediately
		c.RequestCtx.Redirect(originalURL, 302)
		return nil
	})

	if logEnabled {
		log.Println("API endpoints registered:")
		log.Println("  GET / - Root endpoint")
		log.Println("  POST /api/shorten - Create short URL")
		log.Println("  GET /:code - Redirect to original URL")
		log.Println("  GET /api/analytics/:code - Get analytics")
		log.Println("  GET /health - Health check")
	}

	// Start server (blocking call - runs in verticle's goroutine)
	// The framework will call this in a goroutine, so it won't block
	go func() {
		if err := v.server.Start(); err != nil {
			if logEnabled {
				log.Printf("Server error: %v", err)
			}
		}
	}()

	return nil
}

func (v *APIVerticle) Stop(ctx core.FluxorContext) error {
	if logEnabled {
		log.Println("API Verticle stopped")
	}
	if v.server != nil {
		return v.server.Stop()
	}
	return nil
}

// Helper function to generate short code
func generateShortCode() string {
	// Use random bytes for uniqueness
	b := make([]byte, shortCodeLength)
	if _, err := rand.Read(b); err != nil {
		// Fallback to timestamp-based if rand fails
		data := fmt.Sprintf("%d%d", time.Now().UnixNano(), time.Now().Unix())
		encoded := base64.URLEncoding.EncodeToString([]byte(data))
		if len(encoded) > shortCodeLength {
			return encoded[:shortCodeLength]
		}
		return encoded
	}
	encoded := base64.URLEncoding.EncodeToString(b)
	if len(encoded) > shortCodeLength {
		return encoded[:shortCodeLength]
	}
	return encoded
}

// extractJSONString extracts a string value from JSON body (fast manual parsing)
// This is optimized for simple JSON objects to avoid json.Unmarshal overhead
func extractJSONString(body []byte, key string) string {
	keyBytes := []byte(`"` + key + `"`)
	keyLen := len(keyBytes)

	// Find the key in the JSON
	for i := 0; i < len(body)-keyLen; i++ {
		if body[i] == keyBytes[0] {
			// Check if this is the key we're looking for
			match := true
			for j := 0; j < keyLen; j++ {
				if body[i+j] != keyBytes[j] {
					match = false
					break
				}
			}
			if match {
				// Skip key and colon, find the value
				i += keyLen
				// Skip whitespace and colon
				for i < len(body) && (body[i] == ' ' || body[i] == '\t' || body[i] == ':') {
					i++
				}
				// Find opening quote
				if i < len(body) && body[i] == '"' {
					i++
					start := i
					// Find closing quote (handle escaped quotes)
					for i < len(body) {
						if body[i] == '"' && (i == start || body[i-1] != '\\') {
							return string(body[start:i])
						}
						i++
					}
				}
				break
			}
		}
	}
	return ""
}

// escapeJSONString escapes special characters in JSON strings
func escapeJSONString(s string) string {
	var buf []byte
	buf = append(buf, '"')
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			buf = append(buf, '\\', '"')
		case '\\':
			buf = append(buf, '\\', '\\')
		case '\n':
			buf = append(buf, '\\', 'n')
		case '\r':
			buf = append(buf, '\\', 'r')
		case '\t':
			buf = append(buf, '\\', 't')
		default:
			if s[i] < 0x20 {
				buf = append(buf, fmt.Sprintf("\\u%04x", s[i])...)
			} else {
				buf = append(buf, s[i])
			}
		}
	}
	buf = append(buf, '"')
	return string(buf)
}

// buildAnalyticsJSON builds JSON string manually for better performance
func buildAnalyticsJSON(a *Analytics) string {
	// Build JSON string manually to avoid json.Marshal overhead
	var buf []byte
	buf = append(buf, `{"short_code":`...)
	buf = append(buf, escapeJSONString(a.ShortCode)...)
	buf = append(buf, `,"original_url":`...)
	buf = append(buf, escapeJSONString(a.OriginalURL)...)
	buf = append(buf, `,"created_at":"`...)
	buf = append(buf, a.CreatedAt.Format(time.RFC3339)...)
	buf = append(buf, `","total_clicks":`...)
	buf = append(buf, fmt.Sprintf("%d", a.TotalClicks)...)
	buf = append(buf, `,"unique_ips":`...)
	buf = append(buf, fmt.Sprintf("%d", a.UniqueIPs)...)

	// Build clicks array
	buf = append(buf, `,"clicks":[`...)
	for i, click := range a.Clicks {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = append(buf, `{"id":`...)
		buf = append(buf, fmt.Sprintf("%d", click.ID)...)
		buf = append(buf, `,"short_code":`...)
		buf = append(buf, escapeJSONString(click.ShortCode)...)
		buf = append(buf, `,"ip_address":`...)
		buf = append(buf, escapeJSONString(click.IPAddress)...)
		buf = append(buf, `,"user_agent":`...)
		buf = append(buf, escapeJSONString(click.UserAgent)...)
		buf = append(buf, `,"clicked_at":"`...)
		buf = append(buf, click.ClickedAt.Format(time.RFC3339)...)
		buf = append(buf, `"}`...)
	}
	buf = append(buf, `]}`...)
	return string(buf)
}

// serveDashboardFile serves dashboard files from filesystem (dev mode) or embed (production)
func (v *APIVerticle) serveDashboardFile(c *web.FastRequestContext, filename string, contentType string) error {
	var data []byte
	var err error

	if isDevMode() {
		// Development mode: read from filesystem (current directory)
		data, err = os.ReadFile(filename)
	} else {
		// Production mode: read from embed
		data, err = dashboardFiles.ReadFile(filename)
	}

	if err != nil {
		c.RequestCtx.SetStatusCode(500)
		c.RequestCtx.WriteString(fmt.Sprintf("Internal Server Error: Failed to read %s: %v", filename, err))
		return nil
	}

	c.RequestCtx.SetContentType(contentType)
	c.RequestCtx.SetBody(data)
	return nil
}

// updateFileModTimes updates file modification times for dashboard files
func updateFileModTimes() {
	files := []string{"dashboard.html", "dashboard.css", "dashboard.js"}
	fileModMu.Lock()
	defer fileModMu.Unlock()

	for _, file := range files {
		if info, err := os.Stat(file); err == nil {
			fileModTimes[file] = info.ModTime()
		}
	}
}

// watchDashboardFiles watches dashboard files for changes (development mode only)
func (v *APIVerticle) watchDashboardFiles(ctx context.Context) {
	if !isDevMode() {
		return
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	if logEnabled {
		log.Println("File watcher started - monitoring dashboard files for changes")
	}

	for {
		select {
		case <-ctx.Done():
			if logEnabled {
				log.Println("File watcher stopped")
			}
			return
		case <-ticker.C:
			v.checkDashboardFiles()
		}
	}
}

// checkDashboardFiles checks if dashboard files have changed
func (v *APIVerticle) checkDashboardFiles() {
	files := []string{"dashboard.html", "dashboard.css", "dashboard.js"}
	changed := false

	fileModMu.Lock()
	defer fileModMu.Unlock()

	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil {
			// File doesn't exist or can't be accessed - skip
			continue
		}

		modTime := info.ModTime()
		lastMod, exists := fileModTimes[file]

		if !exists || modTime.After(lastMod) {
			fileModTimes[file] = modTime
			changed = true
			if logEnabled {
				log.Printf("Dashboard file changed: %s", file)
			}
		}
	}

	if changed && logEnabled {
		log.Println("Dashboard files updated - browser will auto-refresh")
	}
}
