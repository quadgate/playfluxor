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
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fluxorio/fluxor/pkg/cache"
	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
	"github.com/fluxorio/fluxor/pkg/web"
	"github.com/fluxorio/fluxor/pkg/wordpress"
	"github.com/fluxorio/fluxor/cmd/ssr-example/adapters"
	"github.com/fluxorio/fluxor/cmd/ssr-example/domain"
	"github.com/fluxorio/fluxor/cmd/ssr-example/handlers"
	"github.com/fluxorio/fluxor/cmd/ssr-example/services"
)

// SSRExampleVerticle demonstrates SSR integration with WordPress
type SSRExampleVerticle struct {
	*core.BaseVerticle
	server       *web.FastHTTPServer
	router       *web.FastRouter
	wpClient     *wordpress.Client
	wpBaseURL    string // WordPress base URL from config or env
	wpCache      cache.Cache // WordPress cache reference for stats
	imageProxy   *wordpress.ImageProxy // WordPress image proxy
	
	// New architecture components
	postRepository   domain.PostRepository
	postQueryService *services.PostQueryService
	postsHandler     *handlers.PostsHandler
	postMetrics      *services.PostMetrics
	analytics        *services.AnalyticsService
}

// NewSSRExampleVerticle creates a new SSR example verticle
func NewSSRExampleVerticle() *SSRExampleVerticle {
	return &SSRExampleVerticle{
		BaseVerticle: core.NewBaseVerticle("ssr-example"),
	}
}

// Start initializes and starts the server with SSR integration
func (v *SSRExampleVerticle) Start(ctx core.FluxorContext) error {
	if err := v.BaseVerticle.Start(ctx); err != nil {
		return err
	}

	gocmd := ctx.GoCMD()

	// Get WordPress URL from environment or use default
	v.wpBaseURL = os.Getenv("WORDPRESS_URL")
	if v.wpBaseURL == "" {
		v.wpBaseURL = "https://gitvn.com" // Default WordPress site
	}

	logger := core.NewDefaultLogger()
	logger.Info(fmt.Sprintf("[Main] WordPress URL: %s", v.wpBaseURL))

	// Create WordPress client with cache
	v.wpClient = wordpress.NewClient(v.wpBaseURL)
	v.wpClient.SetTimeout(10 * time.Second)
	logger.Info("[Main] WordPress client created with 10s timeout")
	
	// Enable caching (5 minutes TTL for posts, 30 minutes for categories)
	v.wpCache = cache.NewMemoryCache()
	v.wpClient.SetCache(v.wpCache)
	v.wpClient.SetCacheTTL(5 * time.Minute)
	logger.Info("WordPress client configured with in-memory cache (5min TTL)")
	
	// Test WordPress connection
	logger.Info("[Main] Testing WordPress connection...")
	testCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	testPosts, testErr := v.wpClient.GetPosts(testCtx, &wordpress.GetPostsOptions{Page: 1, PerPage: 1})
	if testErr != nil {
		logger.Error(fmt.Sprintf("[Main] WordPress connection test FAILED: %v", testErr))
	} else {
		logger.Info(fmt.Sprintf("[Main] WordPress connection test SUCCESS: got %d test posts", len(testPosts)))
		if len(testPosts) > 0 {
			logger.Info(fmt.Sprintf("[Main] Test post: ID=%d, Title=%s", testPosts[0].ID, testPosts[0].Title.Rendered))
		}
	}
	
	// Create image proxy with caching
	v.imageProxy = wordpress.NewImageProxy(v.wpBaseURL)
	v.imageProxy.SetCache(v.wpCache) // Share cache with API client
	v.imageProxy.SetCacheTTL(24 * time.Hour) // Cache images for 24 hours
	v.imageProxy.SetTimeout(30 * time.Second)
	
	logger.Info("WordPress image proxy configured with cache (24h TTL)")

	// Create server config
	cfg := web.DefaultFastHTTPServerConfig(":8050")
	server := web.NewFastHTTPServer(gocmd, cfg)
	router := server.FastRouter()

	// Wire dependencies: Repository → Service → Handler
	eventBus := ctx.EventBus()
	v.postRepository = adapters.NewWordPressRepository(v.wpClient)
	v.postQueryService = services.NewPostQueryService(v.postRepository, eventBus)
	v.postsHandler = handlers.NewPostsHandler(v.postQueryService)
	
	// Initialize analytics service
	v.analytics = services.NewAnalyticsService()
	logger.Info("Analytics service started")
	
	// Track page views for all routes using middleware (register BEFORE routes)
	router.UseFast(func(next web.FastRequestHandler) web.FastRequestHandler {
		return func(c *web.FastRequestContext) error {
			// Record page view before handling request
			path := string(c.RequestCtx.Path())
			// Skip API endpoints and static assets
			if !strings.HasPrefix(path, "/api/") && 
			   !strings.HasPrefix(path, "/wp-") &&
			   !strings.HasPrefix(path, "/vite.svg") &&
			   !strings.HasPrefix(path, "/favicon") {
				ip := c.RequestCtx.RemoteIP().String()
				userAgent := string(c.RequestCtx.UserAgent())
				v.analytics.RecordPageView(path, ip, userAgent)
			}
			return next(c)
		}
	})

	// Start EventBus consumers for metrics and logging
	v.postMetrics = services.NewPostMetrics()
	v.postMetrics.Start(eventBus)
	logger.Info("Post metrics collector started")

	// Logging consumer
	loggingConsumer := eventBus.Consumer("post.query.error")
	loggingConsumer.Handler(func(ctx core.FluxorContext, msg core.Message) error {
		var data map[string]interface{}
		if err := msg.DecodeBody(&data); err == nil {
			if errMsg, ok := data["error"].(string); ok {
				logger.Error(fmt.Sprintf("Post query error: %s", errMsg))
			}
		}
		return nil
	})
	logger.Info("Post query logging consumer started")

	// Track page views for all routes using middleware (register BEFORE routes)
	router.UseFast(func(next web.FastRequestHandler) web.FastRequestHandler {
		return func(c *web.FastRequestContext) error {
			// Record page view before handling request
			path := string(c.RequestCtx.Path())
			// Skip API endpoints and static assets
			if !strings.HasPrefix(path, "/api/") && 
			   !strings.HasPrefix(path, "/wp-") &&
			   !strings.HasPrefix(path, "/vite.svg") &&
			   !strings.HasPrefix(path, "/favicon") {
				ip := c.RequestCtx.RemoteIP().String()
				userAgent := string(c.RequestCtx.UserAgent())
				v.analytics.RecordPageView(path, ip, userAgent)
			}
			return next(c)
		}
	})

	// WordPress API endpoints (using new handlers)
	router.GETFast("/api/wordpress/posts", v.postsHandler.HandleListPosts)
	router.GETFast("/api/wordpress/posts/:id", v.postsHandler.HandleGetPost)
	router.GETFast("/api/wordpress/posts/slug/:slug", v.postsHandler.HandleGetPostBySlug)
	router.GETFast("/api/wordpress/categories", v.handleWordPressCategories)
	
	// WordPress image proxy endpoints
	router.GETFast("/wp-images/*", v.imageProxy.HandleFastHTTP)
	router.GETFast("/wp-content/*", v.imageProxy.HandleFastHTTP)

	// Health check
	router.GETFast("/api/health", func(c *web.FastRequestContext) error {
		return c.JSON(200, map[string]any{
			"status": "ok",
			"wordpress_url": v.wpBaseURL,
		})
	})
	
	// Cache stats endpoint
	router.GETFast("/api/cache/stats", func(c *web.FastRequestContext) error {
		if v.wpCache != nil {
			if cacheWithStats, ok := v.wpCache.(cache.CacheWithStats); ok {
				stats := cacheWithStats.Stats()
				total := stats.Hits + stats.Misses
				hitRate := 0.0
				if total > 0 {
					hitRate = float64(stats.Hits) / float64(total) * 100
				}
				return c.JSON(200, map[string]any{
					"hits": stats.Hits,
					"misses": stats.Misses,
					"size": stats.Size,
					"memory_usage_bytes": stats.MemoryUsage,
					"hit_rate_percent": hitRate,
				})
			}
		}
		return c.JSON(200, map[string]any{
			"message": "Cache stats not available",
		})
	})

	// Post metrics endpoint
	router.GETFast("/api/posts/metrics", func(c *web.FastRequestContext) error {
		return c.JSON(200, v.postMetrics.Stats())
	})
	
	// Analytics endpoint (who is using the site)
	router.GETFast("/api/analytics", func(c *web.FastRequestContext) error {
		// Return analytics stats
		return c.JSON(200, v.analytics.GetStats())
	})
	
	// Analytics endpoint (who is using the site)
	router.GETFast("/api/analytics", func(c *web.FastRequestContext) error {
		// Return analytics stats
		return c.JSON(200, v.analytics.GetStats())
	})

	// Create SSR handler (points to Node.js SSR server on port 3001)
	ssrHandler := web.NewSSRHandler("http://localhost:3001")
	ssrHandler.SetTimeout(10 * time.Second)

	// All unmatched routes go to SSR (catch-all)
	router.SetDefaultHandler(func(ctx *web.FastRequestContext) error {
		// Handle both GET and POST (and other methods) via SSR
		return ssrHandler.Handle(ctx)
	})

	v.server = server
	v.router = router
	// logger.Info(fmt.Sprintf("SSR server started with WordPress integration: %s", v.wpBaseURL))
    // return server.Start()
	// Start server in goroutine (non-blocking)
	// server.Start() is blocking, so we run it in a background goroutine
	go func() {
		logger.Info(fmt.Sprintf("SSR server starting with WordPress integration: %s", v.wpBaseURL))
		if err := server.Start(); err != nil {
			logger.Error(fmt.Sprintf("SSR server error: %v", err))
		}
	}()

	logger.Info("SSR server startup initiated")
	return nil
}

// Old handlers removed - now using handlers package

// handleWordPressCategories handles GET /api/wordpress/categories
func (v *SSRExampleVerticle) handleWordPressCategories(ctx *web.FastRequestContext) error {
	categories, err := v.wpClient.GetCategories(ctx.Context())
	if err != nil {
		core.NewDefaultLogger().Error(fmt.Sprintf("Failed to fetch WordPress categories: %v", err))
		ctx.Error(fmt.Sprintf("Failed to fetch categories: %v", err), 500)
		return err
	}

	// Transform to API response format
	apiCategories := make([]map[string]any, len(categories))
	for i, cat := range categories {
		apiCategories[i] = map[string]any{
			"id":          cat.ID,
			"name":        cat.Name,
			"slug":        cat.Slug,
			"description": cat.Description,
			"count":       cat.Count,
			"link":        cat.Link,
		}
	}

	// Set cache headers (categories change less frequently)
	ctx.RequestCtx.Response.Header.Set("Cache-Control", "public, max-age=1800") // 30 minutes
	
	return ctx.JSON(200, map[string]any{
		"categories": apiCategories,
		"count":      len(apiCategories),
	})
}

// Stop stops the server
func (v *SSRExampleVerticle) Stop(ctx core.FluxorContext) error {
	if v.server != nil {
		if err := v.server.Stop(); err != nil {
			return err
		}
	}
	return v.BaseVerticle.Stop(ctx)
}

// Build-time variables (set via -ldflags during build)
var (
	// Copyright information embedded at build time
	buildCopyright = "Copyright (c) 2024 Fluxor Framework. All Rights Reserved."
	buildLicense   = "Proprietary - Unauthorized copying, modification, or distribution is prohibited."
	buildVersion   = "dev"
	buildDate      = "unknown"
)

func main() {
	// Display copyright notice on startup
	fmt.Fprintf(os.Stderr, "\n")
	fmt.Fprintf(os.Stderr, "  %s\n", buildCopyright)
	fmt.Fprintf(os.Stderr, "  %s\n", buildLicense)
	if buildVersion != "dev" {
		fmt.Fprintf(os.Stderr, "  Version: %s (Built: %s)\n", buildVersion, buildDate)
	}
	fmt.Fprintf(os.Stderr, "\n")

	// Create main verticle
	verticle := NewSSRExampleVerticle()

	// Use entrypoint for graceful shutdown (empty config path means no config file)
	app, err := entrypoint.NewMainVerticle("")
	if err != nil {
		panic(err)
	}

	// Deploy verticle
	if _, err := app.DeployVerticle(verticle); err != nil {
		panic(err)
	}

	// Start application (blocks until SIGINT/SIGTERM)
	if err := app.Start(); err != nil {
		panic(err)
	}
}
