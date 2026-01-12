package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fluxorio/fluxor/pkg/cache"
	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/core/entrypoint"
	"github.com/fluxorio/fluxor/pkg/web"
	"github.com/fluxorio/fluxor/pkg/wordpress"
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
		v.wpBaseURL = "https://wordpress.org/news" // Default to WordPress news
	}

	// Create WordPress client with cache
	v.wpClient = wordpress.NewClient(v.wpBaseURL)
	v.wpClient.SetTimeout(10 * time.Second)
	
	// Enable caching (5 minutes TTL for posts, 30 minutes for categories)
	v.wpCache = cache.NewMemoryCache()
	v.wpClient.SetCache(v.wpCache)
	v.wpClient.SetCacheTTL(5 * time.Minute)
	
	v.Logger().Info("WordPress client configured with in-memory cache (5min TTL)")
	
	// Create image proxy with caching
	v.imageProxy = wordpress.NewImageProxy(v.wpBaseURL)
	v.imageProxy.SetCache(v.wpCache) // Share cache with API client
	v.imageProxy.SetCacheTTL(24 * time.Hour) // Cache images for 24 hours
	v.imageProxy.SetTimeout(30 * time.Second)
	
	v.Logger().Info("WordPress image proxy configured with cache (24h TTL)")

	// Create server config
	cfg := web.DefaultFastHTTPServerConfig(":8080")
	server := web.NewFastHTTPServer(gocmd, cfg)
	router := server.FastRouter()

	// WordPress API endpoints
	router.GETFast("/api/wordpress/posts", v.handleWordPressPosts)
	router.GETFast("/api/wordpress/posts/:id", v.handleWordPressPost)
	router.GETFast("/api/wordpress/posts/slug/:slug", v.handleWordPressPostBySlug)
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

	// Create SSR handler (points to Node.js SSR server on port 3001)
	ssrHandler := web.NewSSRHandler("http://localhost:3001")
	ssrHandler.SetTimeout(10 * time.Second)

	// All other routes go to SSR
	router.GETFast("/*", ssrHandler.ProxyHandler())
	router.POSTFast("/*", ssrHandler.ProxyHandler())

	v.server = server
	v.router = router

	v.Logger().Info(fmt.Sprintf("SSR server started with WordPress integration: %s", v.wpBaseURL))
	return server.Start()
}

// handleWordPressPosts handles GET /api/wordpress/posts
func (v *SSRExampleVerticle) handleWordPressPosts(ctx *web.FastRequestContext) error {
	// Parse query parameters
	page := 1
	perPage := 10
	search := ""

	if pageStr := string(ctx.QueryArgs().Peek("page")); pageStr != "" {
		if p, err := ctx.QueryArgs().GetUintOrZero("page"); err == nil && p > 0 {
			page = int(p)
		}
	}
	if perPageStr := string(ctx.QueryArgs().Peek("per_page")); perPageStr != "" {
		if pp, err := ctx.QueryArgs().GetUintOrZero("per_page"); err == nil && pp > 0 {
			perPage = int(pp)
		}
	}
	if searchStr := string(ctx.QueryArgs().Peek("search")); searchStr != "" {
		search = searchStr
	}

	// Fetch posts from WordPress
	opts := &wordpress.GetPostsOptions{
		Page:    page,
		PerPage: perPage,
		Search:  search,
		OrderBy: "date",
		Order:   "desc",
	}

	posts, err := v.wpClient.GetPosts(ctx.Context(), opts)
	if err != nil {
		v.Logger().Error(fmt.Sprintf("Failed to fetch WordPress posts: %v", err))
		return ctx.Error(500, fmt.Sprintf("Failed to fetch posts: %v", err))
	}

	// Transform to API response format
	apiPosts := make([]map[string]any, len(posts))
	for i, post := range posts {
		apiPosts[i] = map[string]any{
			"id":        post.ID,
			"title":     post.Title.Rendered,
			"content":   post.Content.Rendered,
			"excerpt":   post.Excerpt.Rendered,
			"link":      post.Link,
			"date":      post.Date,
			"modified":  post.Modified,
			"author":    post.Author,
			"categories": post.Categories,
			"tags":      post.Tags,
		}
	}

	// Set cache headers
	ctx.ResponseHeader().Set("Cache-Control", "public, max-age=300") // 5 minutes
	ctx.ResponseHeader().Set("X-Cache-Status", "HIT") // Will be updated if cache miss
	
	return ctx.JSON(200, map[string]any{
		"posts": apiPosts,
		"count": len(apiPosts),
		"page":  page,
		"per_page": perPage,
	})
}

// handleWordPressPost handles GET /api/wordpress/posts/:id
func (v *SSRExampleVerticle) handleWordPressPost(ctx *web.FastRequestContext) error {
	// Get post ID from path parameters
	postIDStr := ctx.Param("id")
	if postIDStr == "" {
		return ctx.Error(400, "Post ID is required")
	}

	var postID int
	if _, err := fmt.Sscanf(postIDStr, "%d", &postID); err != nil {
		return ctx.Error(400, "Invalid post ID")
	}

	// Fetch post from WordPress
	post, err := v.wpClient.GetPost(ctx.Context(), postID)
	if err != nil {
		v.Logger().Error(fmt.Sprintf("Failed to fetch WordPress post %d: %v", postID, err))
		return ctx.Error(500, fmt.Sprintf("Failed to fetch post: %v", err))
	}

	// Transform to API response format
	apiPost := map[string]any{
		"id":        post.ID,
		"title":     post.Title.Rendered,
		"content":   post.Content.Rendered,
		"excerpt":   post.Excerpt.Rendered,
		"link":      post.Link,
		"date":      post.Date,
		"modified":  post.Modified,
		"author":    post.Author,
		"categories": post.Categories,
		"tags":      post.Tags,
	}

	// Set cache headers
	ctx.ResponseHeader().Set("Cache-Control", "public, max-age=300") // 5 minutes
	
	return ctx.JSON(200, apiPost)
}

// handleWordPressPostBySlug handles GET /api/wordpress/posts/slug/:slug
func (v *SSRExampleVerticle) handleWordPressPostBySlug(ctx *web.FastRequestContext) error {
	// Get slug from path parameters
	slug := ctx.Param("slug")
	if slug == "" {
		return ctx.Error(400, "Post slug is required")
	}

	// Fetch post from WordPress by slug
	post, err := v.wpClient.GetPostBySlug(ctx.Context(), slug)
	if err != nil {
		v.Logger().Error(fmt.Sprintf("Failed to fetch WordPress post by slug %s: %v", slug, err))
		return ctx.Error(500, fmt.Sprintf("Failed to fetch post: %v", err))
	}

	// Transform to API response format
	apiPost := map[string]any{
		"id":        post.ID,
		"title":     post.Title.Rendered,
		"content":   post.Content.Rendered,
		"excerpt":   post.Excerpt.Rendered,
		"link":      post.Link,
		"slug":      post.Slug,
		"date":      post.Date,
		"modified":  post.Modified,
		"author":    post.Author,
		"categories": post.Categories,
		"tags":      post.Tags,
	}

	// Set cache headers
	ctx.ResponseHeader().Set("Cache-Control", "public, max-age=300") // 5 minutes

	return ctx.JSON(200, apiPost)
}

// handleWordPressCategories handles GET /api/wordpress/categories
func (v *SSRExampleVerticle) handleWordPressCategories(ctx *web.FastRequestContext) error {
	categories, err := v.wpClient.GetCategories(ctx.Context())
	if err != nil {
		v.Logger().Error(fmt.Sprintf("Failed to fetch WordPress categories: %v", err))
		return ctx.Error(500, fmt.Sprintf("Failed to fetch categories: %v", err))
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
	ctx.ResponseHeader().Set("Cache-Control", "public, max-age=1800") // 30 minutes
	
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

func main() {
	// Create main verticle
	verticle := NewSSRExampleVerticle()

	// Use entrypoint for graceful shutdown
	app := entrypoint.NewApplication("ssr-example")
	app.DeployVerticle(verticle)

	// Handle signals for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start application
	if err := app.Start(); err != nil {
		panic(err)
	}

	// Wait for interrupt
	<-sigChan

	// Stop application
	ctx := context.Background()
	if err := app.Stop(ctx); err != nil {
		panic(err)
	}
}
