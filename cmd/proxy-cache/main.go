// Package main provides a caching proxy server for package managers (Go, npm, pip, etc.)
// Built on fluxor-cache architecture for high-performance package caching
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/fluxorio/fluxor/pkg/cache"
)

var (
	cacheDir  = flag.String("cache", "./proxycache", "Cache directory for packages")
	port      = flag.Int("port", 8080, "Port to listen on")
	upstream  = flag.String("upstream", "https://proxy.golang.org", "Upstream proxy URL")
	cacheType = flag.String("cache-type", "memory", "Cache type: memory, redis, or disk")
	redisAddr = flag.String("redis", "localhost:6379", "Redis address (if using redis cache)")
	verbose   = flag.Bool("v", false, "Enable verbose logging")
	cacheTTL  = flag.Duration("ttl", 24*time.Hour, "Cache TTL duration")
	maxSize   = flag.Int64("max-size", 10*1024*1024*1024, "Maximum cache size in bytes (default 10GB)")
	rateLimit = flag.Int("rate-limit", 10000, "Rate limit in requests per second")
)

// ProxyCache handles package caching with fail-fast validation
type ProxyCache struct {
	cacheRoot    string
	upstreamURL  string
	cache        cache.Cache
	diskCache    *DiskCache
	stats        *CacheStats
	maxCacheSize int64
}

// CacheStats tracks cache performance metrics
type CacheStats struct {
	Hits   int64
	Misses int64
	Errors int64
	Bytes  int64
}

// NewProxyCache creates a new proxy cache instance
func NewProxyCache(root, upstream string, c cache.Cache, maxSize int64) (*ProxyCache, error) {
	if root == "" {
		return nil, fmt.Errorf("fail-fast: cache root cannot be empty")
	}
	if upstream == "" {
		return nil, fmt.Errorf("fail-fast: upstream URL cannot be empty")
	}

	// Use restrictive permissions (0750) to prevent unauthorized access
	if err := os.MkdirAll(root, 0750); err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}

	diskCache := NewDiskCache(root, maxSize)

	return &ProxyCache{
		cacheRoot:    root,
		upstreamURL:  upstream,
		cache:        c,
		diskCache:    diskCache,
		stats:        &CacheStats{},
		maxCacheSize: maxSize,
	}, nil
}

// cachePath generates a deterministic cache path from module path
func (p *ProxyCache) cachePath(modulePath string) string {
	h := sha256.Sum256([]byte(modulePath))
	hash := hex.EncodeToString(h[:])
	// Create two-level directory structure for better filesystem performance
	return filepath.Join(p.cacheRoot, hash[:2], hash[2:4], hash)
}

// cacheKey generates a cache key for in-memory/redis cache
func (p *ProxyCache) cacheKey(modulePath string) string {
	return "pkg:" + modulePath
}

// serveFromCache attempts to serve content from cache
func (p *ProxyCache) serveFromCache(w http.ResponseWriter, r *http.Request, modulePath string) bool {
	ctx := r.Context()

	// Try memory/redis cache first (faster)
	key := p.cacheKey(modulePath)
	if data, err := p.cache.Get(ctx, key); err == nil {
		p.stats.Hits++
		if *verbose {
			log.Printf("CACHE HIT (memory): %s", modulePath)
		}
		w.Header().Set("X-Cache", "HIT")
		w.Header().Set("Content-Type", detectContentType(modulePath))
		w.WriteHeader(http.StatusOK)
		w.Write(data)
		return true
	}

	// Try disk cache as fallback
	cachePath := p.cachePath(modulePath)
	if data, err := os.ReadFile(cachePath); err == nil {
		p.stats.Hits++
		if *verbose {
			log.Printf("CACHE HIT (disk): %s", modulePath)
		}

		// Populate memory cache for next request
		go func() {
			p.cache.Set(context.Background(), key, data, *cacheTTL)
		}()

		w.Header().Set("X-Cache", "HIT-DISK")
		w.Header().Set("Content-Type", detectContentType(modulePath))
		w.WriteHeader(http.StatusOK)
		w.Write(data)
		return true
	}

	return false
}

// fetchAndCache fetches from upstream and caches the response
func (p *ProxyCache) fetchAndCache(w http.ResponseWriter, r *http.Request, modulePath string) {
	upstreamURL := p.upstreamURL + r.URL.Path
	if r.URL.RawQuery != "" {
		upstreamURL += "?" + r.URL.RawQuery
	}

	if *verbose {
		log.Printf("CACHE MISS → FETCH: %s", upstreamURL)
	}

	p.stats.Misses++

	// Create request to upstream
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, r.Method, upstreamURL, nil)
	if err != nil {
		p.stats.Errors++
		log.Printf("ERROR creating request: %v", err)
		http.Error(w, "request creation failed", http.StatusInternalServerError)
		return
	}

	// Copy headers from original request
	for key, values := range r.Header {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	// Fetch from upstream
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		p.stats.Errors++
		log.Printf("ERROR fetching upstream: %v", err)
		http.Error(w, "upstream error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Read response data
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		p.stats.Errors++
		log.Printf("ERROR reading response: %v", err)
		http.Error(w, "read error", http.StatusInternalServerError)
		return
	}

	// Only cache successful responses
	if resp.StatusCode == http.StatusOK {
		p.stats.Bytes += int64(len(data))

		// Save to disk cache
		cachePath := p.cachePath(modulePath)
		// Use restrictive permissions (0750) to prevent unauthorized access
		if err := os.MkdirAll(filepath.Dir(cachePath), 0750); err == nil {
			// Use restrictive permissions (0600) to prevent unauthorized access
			if err := os.WriteFile(cachePath, data, 0600); err != nil {
				log.Printf("ERROR writing disk cache: %v", err)
			} else {
				p.diskCache.Add(cachePath, int64(len(data)))
			}
		}

		// Save to memory/redis cache
		key := p.cacheKey(modulePath)
		if err := p.cache.Set(r.Context(), key, data, *cacheTTL); err != nil {
			log.Printf("ERROR writing memory cache: %v", err)
		}
	}

	// Forward response to client
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	w.Header().Set("X-Cache", "MISS")
	w.WriteHeader(resp.StatusCode)
	w.Write(data)
}

// handleRequest is the main HTTP handler
func (p *ProxyCache) handleRequest(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if strings.HasPrefix(path, "/") {
		path = path[1:]
	}

	// Decode module path (Go module proxy format)
	modulePath, err := url.PathUnescape(path)
	if err != nil {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	// Try cache first
	if p.serveFromCache(w, r, modulePath) {
		return
	}

	// Cache miss - fetch from upstream
	p.fetchAndCache(w, r, modulePath)
}

// statsHandler provides cache statistics
func (p *ProxyCache) statsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	hitRate := float64(0)
	total := p.stats.Hits + p.stats.Misses
	if total > 0 {
		hitRate = float64(p.stats.Hits) / float64(total) * 100
	}

	fmt.Fprintf(w, `{
  "hits": %d,
  "misses": %d,
  "errors": %d,
  "total_requests": %d,
  "hit_rate": %.2f,
  "cache_bytes": %d,
  "disk_cache_size": %d,
  "disk_cache_files": %d
}`,
		p.stats.Hits,
		p.stats.Misses,
		p.stats.Errors,
		total,
		hitRate,
		p.stats.Bytes,
		p.diskCache.Size(),
		p.diskCache.FileCount(),
	)
}

// healthHandler provides health check endpoint
func (p *ProxyCache) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"healthy","cache_root":"%s","upstream":"%s"}`,
		p.cacheRoot, p.upstreamURL)
}

// detectContentType determines content type from file path
func detectContentType(path string) string {
	if strings.HasSuffix(path, ".mod") {
		return "text/plain; charset=utf-8"
	}
	if strings.HasSuffix(path, ".info") {
		return "application/json"
	}
	if strings.HasSuffix(path, ".zip") {
		return "application/zip"
	}
	return "application/octet-stream"
}

func main() {
	flag.Parse()

	// Initialize cache based on type
	var c cache.Cache
	var err error

	switch *cacheType {
	case "memory":
		c = cache.NewMemoryCache()
		log.Println("Using memory cache")
	case "redis":
		// Note: Redis cache requires a RedisClient implementation
		// For now, fall back to memory cache with a warning
		log.Printf("WARNING: Redis cache requires implementing RedisClient interface")
		log.Printf("Falling back to memory cache. See pkg/cache/redis.go for implementation details")
		c = cache.NewMemoryCache()
	case "disk":
		c = cache.NewMemoryCache() // Still use memory for metadata
		log.Println("Using disk-only cache")
	default:
		log.Fatalf("Invalid cache type: %s (must be memory, redis, or disk)", *cacheType)
	}

	// Create proxy cache
	proxyCache, err := NewProxyCache(*cacheDir, *upstream, c, *maxSize)
	if err != nil {
		log.Fatalf("Failed to create proxy cache: %v", err)
	}

	// Setup HTTP handlers
	mux := http.NewServeMux()
	mux.HandleFunc("/", proxyCache.handleRequest)
	mux.HandleFunc("/_stats", proxyCache.statsHandler)
	mux.HandleFunc("/_health", proxyCache.healthHandler)

	// Add middleware
	limiter := NewRateLimiter(*rateLimit)
	logger := &RequestLogger{}

	handler := CORSMiddleware([]string{"*"})(
		RateLimitMiddleware(limiter)(
			LoggingMiddleware(logger)(mux),
		),
	)

	// Create server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", *port),
		Handler:      handler,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		log.Println("\nShutting down gracefully...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	log.Printf("🚀 ProxyCache starting on :%d", *port)
	log.Printf("   Cache directory: %s", *cacheDir)
	log.Printf("   Upstream: %s", *upstream)
	log.Printf("   Cache type: %s", *cacheType)
	log.Printf("   Max cache size: %d bytes", *maxSize)
	log.Printf("   Cache TTL: %v", *cacheTTL)
	log.Println("   Endpoints:")
	log.Println("     - / (proxy)")
	log.Println("     - /_stats (statistics)")
	log.Println("     - /_health (health check)")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed: %v", err)
	}
}
