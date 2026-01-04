package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
	"github.com/fluxorio/fluxor/pkg/web"
	_ "github.com/mattn/go-sqlite3"
)

const (
	defaultPort     = "8080"
	defaultDBPath   = "urlshortener.db"
	shortCodeLength = 8
)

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

	// Start application
	if err := app.Start(); err != nil {
		log.Fatalf("Failed to start app: %v", err)
	}

	log.Printf("URL Shortener service started on port %s", port)

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")
	if err := app.Stop(); err != nil {
		log.Printf("Error stopping app: %v", err)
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
	log.Println("API Verticle started")

	// Create FastHTTPServer
	addr := ":" + v.port
	cfg := web.DefaultFastHTTPServerConfig(addr)
	v.server = web.NewFastHTTPServer(ctx.GoCMD(), cfg)

	// Setup routes
	router := v.server.FastRouter()

	// Health check endpoint
	router.GETFast("/health", func(c *web.FastRequestContext) error {
		return c.JSON(200, map[string]interface{}{
			"status":  "UP",
			"service": "url-shortener",
		})
	})

	// Shorten URL endpoint
	router.POSTFast("/api/shorten", func(c *web.FastRequestContext) error {
		var req ShortenRequest
		if err := c.BindJSON(&req); err != nil {
			return c.JSON(400, map[string]interface{}{
				"error": "invalid request body",
			})
		}

		if req.URL == "" {
			return c.JSON(400, map[string]interface{}{
				"error": "url is required",
			})
		}

		shortURL, err := v.service.ShortenURL(c.Context(), req.URL, req.CustomCode)
		if err != nil {
			log.Printf("Error shortening URL: %v", err)
			return c.JSON(500, map[string]interface{}{
				"error": "failed to shorten URL",
			})
		}

		return c.JSON(201, map[string]interface{}{
			"short_url": shortURL,
			"original_url": req.URL,
		})
	})

	// Analytics endpoint
	router.GETFast("/api/analytics/:code", func(c *web.FastRequestContext) error {
		code := c.Param("code")
		if code == "" {
			return c.JSON(400, map[string]interface{}{
				"error": "code is required",
			})
		}

		analytics, err := v.service.GetAnalytics(c.Context(), code)
		if err != nil {
			if err == sql.ErrNoRows {
				return c.JSON(404, map[string]interface{}{
					"error": "short URL not found",
				})
			}
			log.Printf("Error getting analytics: %v", err)
			return c.JSON(500, map[string]interface{}{
				"error": "failed to get analytics",
			})
		}

		return c.JSON(200, analytics)
	})

	// Root endpoint
	router.GETFast("/", func(c *web.FastRequestContext) error {
		return c.JSON(200, map[string]interface{}{
			"status":  "OK",
			"service": "url-shortener",
			"message": "URL Shortener API is running",
		})
	})

	// Redirect endpoint (must be last to catch all other routes)
	router.GETFast("/:code", func(c *web.FastRequestContext) error {
		code := c.Param("code")
		if code == "" {
			return c.JSON(400, map[string]interface{}{
				"error": "code is required",
			})
		}

		// Skip redirect for API endpoints
		if code == "api" || code == "health" {
			return c.JSON(404, map[string]interface{}{
				"error": "not found",
			})
		}

		originalURL, err := v.service.GetOriginalURL(c.Context(), code)
		if err != nil {
			if err == sql.ErrNoRows {
				return c.JSON(404, map[string]interface{}{
					"error": "short URL not found",
				})
			}
			log.Printf("Error getting original URL: %v", err)
			return c.JSON(500, map[string]interface{}{
				"error": "failed to get URL",
			})
		}

		// Record click
		if err := v.service.RecordClick(c.Context(), code, c.RequestCtx.RemoteIP().String(), string(c.RequestCtx.UserAgent())); err != nil {
			log.Printf("Error recording click: %v", err)
		}

		// Redirect
		c.RequestCtx.Redirect(originalURL, 302)
		return nil
	})

	// Start server
	go func() {
		log.Printf("HTTP server starting on %s", addr)
		if err := v.server.Start(); err != nil {
			log.Printf("Server error: %v", err)
		}
	}()

	log.Println("API endpoints registered:")
	log.Println("  GET / - Root endpoint")
	log.Println("  POST /api/shorten - Create short URL")
	log.Println("  GET /:code - Redirect to original URL")
	log.Println("  GET /api/analytics/:code - Get analytics")
	log.Println("  GET /health - Health check")

	return nil
}

func (v *APIVerticle) Stop(ctx core.FluxorContext) error {
	log.Println("API Verticle stopped")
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

