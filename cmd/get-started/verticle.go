package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/web"
)

// ============================================================================
// High-Performance HTTPS Verticle
// ============================================================================

// HelloHTTPSVerticle implements a high-performance HTTPS server
type HelloHTTPSVerticle struct {
	*core.BaseVerticle
	server      *web.FastHTTPServer
	router      *web.FastRouter
	cfg         *AppConfig
	startTime   time.Time
	reqCounter  int64 // Atomic request counter
	landingPage []byte
}

// NewHelloHTTPSVerticle creates a new HTTPS verticle
func NewHelloHTTPSVerticle(cfg *AppConfig) *HelloHTTPSVerticle {
	return &HelloHTTPSVerticle{
		BaseVerticle: core.NewBaseVerticle("hello-https"),
		cfg:          cfg,
	}
}

// Start initializes and starts the HTTPS server
func (v *HelloHTTPSVerticle) Start(ctx core.FluxorContext) error {
	if err := v.BaseVerticle.Start(ctx); err != nil {
		return err
	}

	v.startTime = time.Now()
	gocmd := ctx.GoCMD()

	Log.Info("============================================================")
	Log.Info("  High-Performance HTTPS Server")
	Log.Info("  Target: 50k+ RPS with TLS")
	Log.Info("============================================================")

	// Build server configuration
	serverCfg := &web.FastHTTPServerConfig{
		Addr:            v.cfg.Server.Addr,
		MaxQueue:        v.cfg.Server.MaxQueue,
		Workers:         v.cfg.Server.Workers,
		ReadTimeout:     time.Duration(v.cfg.Server.ReadTimeoutSec) * time.Second,
		WriteTimeout:    time.Duration(v.cfg.Server.WriteTimeoutSec) * time.Second,
		MaxConns:        v.cfg.Server.MaxConns,
		ReadBufferSize:  v.cfg.Server.ReadBufferSize,
		WriteBufferSize: v.cfg.Server.WriteBufferSize,
	}

	// Configure TLS if enabled
	if v.cfg.TLS.Enabled {
		tlsCfg, err := web.NewTLSConfigFromFiles(v.cfg.TLS.CertFile, v.cfg.TLS.KeyFile)
		if err != nil {
			return fmt.Errorf("fail-fast: TLS configuration error: %w", err)
		}
		if v.cfg.TLS.CAFile != "" {
			tlsCfg.CAFile = v.cfg.TLS.CAFile
		}
		serverCfg.TLSConfig = tlsCfg
		Log.Info(fmt.Sprintf("TLS enabled for domain: %s", v.cfg.TLS.Domain))
	} else {
		Log.Info("TLS disabled - running HTTP only")
	}

	// Load landing page (optional)
	if data, err := os.ReadFile("hello.html"); err == nil {
		v.landingPage = data
	}

	// Create server and router
	v.server = web.NewFastHTTPServer(gocmd, serverCfg)
	v.router = v.server.FastRouter()
	v.registerRoutes()

	// Log configuration
	Log.Info(fmt.Sprintf("Server: %s | Workers: %d | MaxQueue: %d",
		v.cfg.Server.Addr, v.cfg.Server.Workers, v.cfg.Server.MaxQueue))

	// Start metrics reporting
	if v.cfg.Metrics.Enabled {
		go v.reportMetrics(ctx.Context())
	}

	// Start server (blocking)
	return v.server.Start()
}

// registerRoutes registers all HTTP routes
func (v *HelloHTTPSVerticle) registerRoutes() {
	// GET / - Landing page
	v.router.GETFast("/", func(c *web.FastRequestContext) error {
		atomic.AddInt64(&v.reqCounter, 1)
		if len(v.landingPage) == 0 {
			return c.JSON(200, map[string]interface{}{
				"status":  "ok",
				"service": v.cfg.Service.Name,
			})
		}
		c.RequestCtx.SetContentType("text/html; charset=utf-8")
		c.RequestCtx.SetStatusCode(200)
		_, err := c.RequestCtx.Write(v.landingPage)
		return err
	})

	// GET /health - Health check
	v.router.GETFast("/health", func(c *web.FastRequestContext) error {
		atomic.AddInt64(&v.reqCounter, 1)
		return c.JSON(200, map[string]interface{}{
			"status":    "healthy",
			"service":   v.cfg.Service.Name,
			"version":   v.cfg.Service.Version,
			"uptime":    time.Since(v.startTime).String(),
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})

	// GET /ping - Minimal latency endpoint
	v.router.GETFast("/ping", func(c *web.FastRequestContext) error {
		atomic.AddInt64(&v.reqCounter, 1)
		c.RequestCtx.SetContentType("text/plain")
		c.RequestCtx.SetStatusCode(200)
		_, err := c.RequestCtx.WriteString("pong")
		return err
	})

	// GET /metrics - Server metrics
	v.router.GETFast("/metrics", func(c *web.FastRequestContext) error {
		metrics := v.server.Metrics()
		return c.JSON(200, map[string]interface{}{
			"server": map[string]interface{}{
				"uptime":           time.Since(v.startTime).String(),
				"totalRequests":    atomic.LoadInt64(&v.reqCounter),
				"queuedRequests":   metrics.QueuedRequests,
				"rejectedRequests": metrics.RejectedRequests,
				"workers":          metrics.Workers,
				"currentCCU":       metrics.CurrentCCU,
				"ccuUtilization":   fmt.Sprintf("%.2f%%", metrics.CCUUtilization),
			},
			"runtime": map[string]interface{}{
				"goroutines": runtime.NumGoroutine(),
				"numCPU":     runtime.NumCPU(),
				"goMaxProcs": runtime.GOMAXPROCS(0),
			},
		})
	})

	// POST /echo - Echo endpoint
	v.router.POSTFast("/echo", func(c *web.FastRequestContext) error {
		atomic.AddInt64(&v.reqCounter, 1)
		body := c.RequestCtx.PostBody()
		c.RequestCtx.SetContentType("application/json")
		c.RequestCtx.SetStatusCode(200)
		_, err := c.RequestCtx.Write(body)
		return err
	})
}

// reportMetrics periodically logs server metrics
func (v *HelloHTTPSVerticle) reportMetrics(ctx context.Context) {
	ticker := time.NewTicker(time.Duration(v.cfg.Metrics.IntervalSec) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			metrics := v.server.Metrics()
			reqCount := atomic.LoadInt64(&v.reqCounter)
			uptime := time.Since(v.startTime)
			rps := float64(reqCount) / uptime.Seconds()

			Log.Info(fmt.Sprintf(
				"[METRICS] uptime=%s reqs=%d rps=%.2f queued=%d rejected=%d ccu=%d util=%.1f%% goroutines=%d",
				uptime.Round(time.Second),
				reqCount,
				rps,
				metrics.QueuedRequests,
				metrics.RejectedRequests,
				metrics.CurrentCCU,
				metrics.CCUUtilization,
				runtime.NumGoroutine(),
			))
		}
	}
}

// Stop gracefully stops the HTTPS server
func (v *HelloHTTPSVerticle) Stop(ctx core.FluxorContext) error {
	Log.Info("Stopping HTTPS server...")

	if v.server != nil {
		if err := v.server.Stop(); err != nil {
			Log.Error(fmt.Sprintf("Error stopping server: %v", err))
			return err
		}
	}

	Log.Info(fmt.Sprintf("Server stopped. Total requests: %d", atomic.LoadInt64(&v.reqCounter)))
	return v.BaseVerticle.Stop(ctx)
}
