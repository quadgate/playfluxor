package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/core/concurrency"
	"github.com/fluxorio/fluxor/pkg/web"
	"github.com/fluxorio/fluxor/pkg/web/dashboard"
	"github.com/fluxorio/fluxor/pkg/web/profiling"
)

// ============================================================================
// High-Performance HTTPS Verticle
// ============================================================================

// HelloHTTPSVerticle implements a high-performance HTTPS server
type HelloHTTPSVerticle struct {
	*core.BaseVerticle
	server         *web.FastHTTPServer
	router         *web.FastRouter
	cfg            *AppConfig
	startTime      time.Time
	reqCounter     int64 // Atomic request counter
	landingPage    []byte
	profiler       *profiling.RuntimeProfiler
	classifier     *profiling.WorkClassifier
	goroutineProf  *profiling.GoroutineProfiler
	bottleneckDet  *profiling.BottleneckDetector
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

	// Build server configuration based on mode
	var serverCfg *web.FastHTTPServerConfig
	configMode := v.cfg.Server.ConfigMode
	if configMode == "" {
		configMode = "custom" // Default to custom for backward compatibility
	}

	switch configMode {
	case "high-throughput":
		// Use high-throughput IO-bound config
		Log.Info("Using HighThroughputIOBoundConfig (2000 workers, 50k queue)")
		serverCfg = web.HighThroughputIOBoundConfig(v.cfg.Server.Addr)
		// Override timeouts from config if provided
		if v.cfg.Server.ReadTimeoutSec > 0 {
			serverCfg.ReadTimeout = time.Duration(v.cfg.Server.ReadTimeoutSec) * time.Second
		}
		if v.cfg.Server.WriteTimeoutSec > 0 {
			serverCfg.WriteTimeout = time.Duration(v.cfg.Server.WriteTimeoutSec) * time.Second
		}

	case "target-rps":
		// Use target RPS config
		targetRPS := v.cfg.Server.TargetRPS
		if targetRPS == 0 {
			targetRPS = 100000 // Default 100k RPS
		}
		avgLatencyMs := v.cfg.Server.AvgLatencyMs
		if avgLatencyMs == 0 {
			avgLatencyMs = 10 // Default 10ms latency
		}
		Log.Info(fmt.Sprintf("Using HighThroughputIOBoundConfigWithTargetRPS (target: %d RPS, latency: %dms)", targetRPS, avgLatencyMs))
		serverCfg = web.HighThroughputIOBoundConfigWithTargetRPS(v.cfg.Server.Addr, targetRPS, avgLatencyMs)
		// Override timeouts from config if provided
		if v.cfg.Server.ReadTimeoutSec > 0 {
			serverCfg.ReadTimeout = time.Duration(v.cfg.Server.ReadTimeoutSec) * time.Second
		}
		if v.cfg.Server.WriteTimeoutSec > 0 {
			serverCfg.WriteTimeout = time.Duration(v.cfg.Server.WriteTimeoutSec) * time.Second
		}

	case "default":
		// Use default config
		Log.Info("Using DefaultFastHTTPServerConfig (100 workers, 10k queue)")
		serverCfg = web.DefaultFastHTTPServerConfig(v.cfg.Server.Addr)
		// Override timeouts from config if provided
		if v.cfg.Server.ReadTimeoutSec > 0 {
			serverCfg.ReadTimeout = time.Duration(v.cfg.Server.ReadTimeoutSec) * time.Second
		}
		if v.cfg.Server.WriteTimeoutSec > 0 {
			serverCfg.WriteTimeout = time.Duration(v.cfg.Server.WriteTimeoutSec) * time.Second
		}

	case "custom":
		fallthrough
	default:
		// Use custom config from file
		Log.Info("Using custom configuration from config file")
		serverCfg = &web.FastHTTPServerConfig{
			Addr:            v.cfg.Server.Addr,
			MaxQueue:        v.cfg.Server.MaxQueue,
			Workers:         v.cfg.Server.Workers,
			ReadTimeout:     time.Duration(v.cfg.Server.ReadTimeoutSec) * time.Second,
			WriteTimeout:    time.Duration(v.cfg.Server.WriteTimeoutSec) * time.Second,
			MaxConns:        v.cfg.Server.MaxConns,
			ReadBufferSize:  v.cfg.Server.ReadBufferSize,
			WriteBufferSize: v.cfg.Server.WriteBufferSize,
		}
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

	// Initialize profiling system
	v.classifier = profiling.NewWorkClassifier()
	v.goroutineProf = profiling.NewGoroutineProfiler(v.classifier)
	v.bottleneckDet = profiling.NewBottleneckDetector()
	v.profiler = profiling.NewRuntimeProfiler(5*time.Second, v.classifier, v.goroutineProf)
	
	// Start profiling
	v.profiler.Start(ctx.Context())

	// Register built-in metrics endpoint (in addition to custom /metrics)
	v.server.RegisterMetricsEndpoint()

	// Register dashboard routes if enabled
	if v.cfg.Dashboard.Enabled {
		prefix := v.cfg.Dashboard.Prefix
		if prefix != "" {
			// Ensure prefix starts with /
			if !strings.HasPrefix(prefix, "/") {
				prefix = "/" + prefix
			}
			// Ensure prefix ends with /
			if !strings.HasSuffix(prefix, "/") {
				prefix = prefix + "/"
			}
		}
		dashboard.Register(v.router, prefix)
		Log.Info(fmt.Sprintf("Dashboard routes registered with prefix: '%s'", prefix))
	}

	v.registerRoutes()

	// Log configuration
	Log.Info(fmt.Sprintf("Server: %s | Mode: %s | Workers: %d | MaxQueue: %d | MaxConns: %d",
		v.cfg.Server.Addr, configMode, serverCfg.Workers, serverCfg.MaxQueue, serverCfg.MaxConns))

	// Start metrics reporting
	if v.cfg.Metrics.Enabled {
		go v.reportMetrics(ctx.Context())
	}

	// Start server in background goroutine (non-blocking)
	// The server's Start() method is blocking (calls ListenAndServe),
	// so we run it in a goroutine to avoid blocking the verticle Start() method
	go func() {
		if err := v.server.Start(); err != nil {
			Log.Error(fmt.Sprintf("Server error: %v", err))
		}
	}()

	// Return immediately - server is now running in background
	return nil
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

	// GET /test/throughput?size=1024 - Test network throughput with configurable payload size
	// Example: /test/throughput?size=10240 (10KB response)
	v.router.GETFast("/test/throughput", func(c *web.FastRequestContext) error {
		atomic.AddInt64(&v.reqCounter, 1)
		
		// Get size parameter (default: 1KB)
		size := 1024
		if sizeStr := string(c.RequestCtx.QueryArgs().Peek("size")); sizeStr != "" {
			if parsedSize, err := strconv.Atoi(sizeStr); err == nil && parsedSize > 0 && parsedSize <= 10*1024*1024 {
				size = parsedSize // Max 10MB
			}
		}
		
		// Generate payload of specified size
		payload := make([]byte, size)
		for i := range payload {
			payload[i] = byte(i % 256) // Fill with pattern
		}
		
		c.RequestCtx.SetContentType("application/octet-stream")
		c.RequestCtx.SetStatusCode(200)
		c.RequestCtx.SetBody(payload)
		return nil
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

	// GET /metrics/profiling - Advanced profiling metrics
	v.router.GETFast("/metrics/profiling", func(c *web.FastRequestContext) error {
		serverMetrics := v.server.Metrics()
		profilingData := v.profiler.GetProfilingData()
		goroutineStats := v.goroutineProf.GetStats()

		// Create profiling metrics
		profilingMetrics := &profiling.ServerMetricsForProfiling{
			QueuedRequests:     serverMetrics.QueuedRequests,
			RejectedRequests:   serverMetrics.RejectedRequests,
			QueueCapacity:      serverMetrics.QueueCapacity,
			Workers:            serverMetrics.Workers,
			QueueUtilization:   serverMetrics.QueueUtilization,
			CurrentCCU:         serverMetrics.CurrentCCU,
			CCUUtilization:     serverMetrics.CCUUtilization,
			IOBoundWorkersActive:  profilingData.WorkClassification.IOBound.ActiveWorkers,
			CPUBoundWorkersActive: profilingData.WorkClassification.CPUBound.ActiveWorkers,
			MixedWorkersActive:    profilingData.WorkClassification.Mixed.ActiveWorkers,
			IOBoundQueueLength:    0, // Will be set if we track separate queues
			CPUBoundQueueLength:   0,
		}

		// Detect bottlenecks
		bottlenecks := v.bottleneckDet.Detect(profilingMetrics, &goroutineStats)

		// Add warning for mixed work
		if profilingData.WorkClassification.Mixed.ActiveWorkers > 0 {
			profilingData.WorkClassification.Mixed.Warning = fmt.Sprintf(
				"Anti-pattern detected: %d workers doing both IO and CPU work",
				profilingData.WorkClassification.Mixed.ActiveWorkers,
			)
		}

		response := map[string]interface{}{
			"timestamp":          time.Now().UTC().Format(time.RFC3339),
			"workClassification": profilingData.WorkClassification,
			"bottlenecks":        bottlenecks,
			"goroutines": map[string]interface{}{
				"total": goroutineStats.Total,
				"byState": map[string]int{
					"running": goroutineStats.ByState[profiling.GoroutineStateRunning],
					"waiting": goroutineStats.ByState[profiling.GoroutineStateWaiting],
					"blocked": goroutineStats.ByState[profiling.GoroutineStateBlocked],
				},
				"byWorkType": map[string]int{
					"ioBound":  goroutineStats.ByWorkType[profiling.WorkTypeIOBound],
					"cpuBound": goroutineStats.ByWorkType[profiling.WorkTypeCPUBound],
					"mixed":    goroutineStats.ByWorkType[profiling.WorkTypeMixed],
				},
				"mixedWork": goroutineStats.MixedWork,
			},
		}

		return c.JSON(200, response)
	})

	// GET /metrics/goroutines - Detailed goroutine information
	v.router.GETFast("/metrics/goroutines", func(c *web.FastRequestContext) error {
		profiles := v.goroutineProf.GetAllProfiles()
		
		// Convert to JSON-friendly format
		goroutines := make([]map[string]interface{}, 0, len(profiles))
		for _, profile := range profiles {
			goroutines = append(goroutines, map[string]interface{}{
				"id":         profile.ID,
				"state":      string(profile.State),
				"workType":   string(profile.WorkType),
				"stackTrace": profile.StackTrace,
				"lastSeen":   profile.LastSeen.Format(time.RFC3339),
			})
		}

		response := map[string]interface{}{
			"timestamp":  time.Now().UTC().Format(time.RFC3339),
			"total":      len(profiles),
			"goroutines": goroutines,
		}

		return c.JSON(200, response)
	})

	// GET /metrics/bottlenecks - Bottleneck analysis
	v.router.GETFast("/metrics/bottlenecks", func(c *web.FastRequestContext) error {
		serverMetrics := v.server.Metrics()
		goroutineStats := v.goroutineProf.GetStats()
		profilingData := v.profiler.GetProfilingData()

		profilingMetrics := &profiling.ServerMetricsForProfiling{
			QueuedRequests:     serverMetrics.QueuedRequests,
			RejectedRequests:   serverMetrics.RejectedRequests,
			QueueCapacity:      serverMetrics.QueueCapacity,
			Workers:            serverMetrics.Workers,
			QueueUtilization:   serverMetrics.QueueUtilization,
			CurrentCCU:         serverMetrics.CurrentCCU,
			CCUUtilization:     serverMetrics.CCUUtilization,
			IOBoundWorkersActive:  profilingData.WorkClassification.IOBound.ActiveWorkers,
			CPUBoundWorkersActive: profilingData.WorkClassification.CPUBound.ActiveWorkers,
			MixedWorkersActive:    profilingData.WorkClassification.Mixed.ActiveWorkers,
			IOBoundQueueLength:    0,
			CPUBoundQueueLength:   0,
		}

		bottlenecks := v.bottleneckDet.Detect(profilingMetrics, &goroutineStats)

		summary := map[string]int{
			"total":    len(bottlenecks),
			"critical": 0,
			"high":     0,
			"medium":   0,
			"low":      0,
		}

		// Count by severity
		for _, b := range bottlenecks {
			switch b.Severity {
			case profiling.SeverityCritical:
				summary["critical"]++
			case profiling.SeverityHigh:
				summary["high"]++
			case profiling.SeverityMedium:
				summary["medium"]++
			case profiling.SeverityLow:
				summary["low"]++
			}
		}

		response := map[string]interface{}{
			"timestamp":   time.Now().UTC().Format(time.RFC3339),
			"bottlenecks": bottlenecks,
			"summary":    summary,
		}

		return c.JSON(200, response)
	})

	// GET /test/eventloop-thread - Test eventLoop bind OS thread
	v.router.GETFast("/test/eventloop-thread", func(c *web.FastRequestContext) error {
		atomic.AddInt64(&v.reqCounter, 1)
		
		// Channel to receive result from eventLoop
		resultChan := make(chan map[string]interface{}, 1)
		
		// Submit task to eventLoop
		task := concurrency.TaskFunc(func(ctx context.Context) error {
			// Get thread ID (approximate using stack trace)
			stackTrace := make([]byte, 4096)
			n := runtime.Stack(stackTrace, false)
			stackStr := string(stackTrace[:n])
			
			// Check if thread is locked
			// Note: Go doesn't provide direct thread ID, we use goroutine ID from stack
			goroutineID := fmt.Sprintf("goroutine-%d", runtime.NumGoroutine())
			
			result := map[string]interface{}{
				"executedOn":      "eventLoop",
				"goroutineID":     goroutineID,
				"stackTrace":      stackStr[:min(500, len(stackStr))], // First 500 chars
				"numGoroutines":   runtime.NumGoroutine(),
				"numCPU":          runtime.NumCPU(),
				"goMaxProcs":      runtime.GOMAXPROCS(0),
				"timestamp":       time.Now().UTC().Format(time.RFC3339),
			}
			
			resultChan <- result
			return nil
		})
		
		// Submit to eventLoop
		if err := v.RunOnEventLoop(task); err != nil {
			return c.JSON(500, map[string]interface{}{
				"error": err.Error(),
			})
		}
		
		// Wait for result (with timeout)
		select {
		case result := <-resultChan:
			return c.JSON(200, map[string]interface{}{
				"status": "success",
				"data":   result,
				"note":   "Task executed on verticle's eventLoop (sequential, race-free)",
			})
		case <-time.After(5 * time.Second):
			return c.JSON(500, map[string]interface{}{
				"error": "timeout waiting for eventLoop task",
			})
		}
	})

	// GET /test/eventloop-thread-locked - Test eventLoop with OS thread binding
	v.router.GETFast("/test/eventloop-thread-locked", func(c *web.FastRequestContext) error {
		atomic.AddInt64(&v.reqCounter, 1)
		
		// Channel to receive result from eventLoop
		resultChan := make(chan map[string]interface{}, 1)
		
		// Submit task to eventLoop with OS thread binding
		task := concurrency.TaskFunc(func(ctx context.Context) error {
			// Bind to OS thread (CPU-bound work pattern)
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			
			// Simulate some CPU-bound work
			sum := 0
			for i := 0; i < 1000000; i++ {
				sum += i
			}
			
			// Get thread info
			stackTrace := make([]byte, 4096)
			n := runtime.Stack(stackTrace, false)
			stackStr := string(stackTrace[:n])
			
			goroutineID := fmt.Sprintf("goroutine-%d", runtime.NumGoroutine())
			
			result := map[string]interface{}{
				"executedOn":      "eventLoop",
				"threadLocked":    true,
				"goroutineID":     goroutineID,
				"stackTrace":      stackStr[:min(500, len(stackStr))],
				"numGoroutines":   runtime.NumGoroutine(),
				"numCPU":          runtime.NumCPU(),
				"goMaxProcs":      runtime.GOMAXPROCS(0),
				"cpuWorkResult":   sum,
				"timestamp":       time.Now().UTC().Format(time.RFC3339),
			}
			
			resultChan <- result
			return nil
		})
		
		// Submit to eventLoop
		if err := v.RunOnEventLoop(task); err != nil {
			return c.JSON(500, map[string]interface{}{
				"error": err.Error(),
			})
		}
		
		// Wait for result (with timeout)
		select {
		case result := <-resultChan:
			return c.JSON(200, map[string]interface{}{
				"status": "success",
				"data":   result,
				"note":   "Task executed on eventLoop with runtime.LockOSThread() - pinned to OS thread for CPU-bound work",
			})
		case <-time.After(5 * time.Second):
			return c.JSON(500, map[string]interface{}{
				"error": "timeout waiting for eventLoop task",
			})
		}
	})

	// GET /test/eventloop-thread-compare - Compare normal vs locked thread execution
	v.router.GETFast("/test/eventloop-thread-compare", func(c *web.FastRequestContext) error {
		atomic.AddInt64(&v.reqCounter, 1)
		
		normalChan := make(chan map[string]interface{}, 1)
		lockedChan := make(chan map[string]interface{}, 1)
		
		// Task 1: Normal execution (no thread locking)
		task1 := concurrency.TaskFunc(func(ctx context.Context) error {
			start := time.Now()
			// Simulate work
			sum := 0
			for i := 0; i < 1000000; i++ {
				sum += i
			}
			duration := time.Since(start)
			
			normalChan <- map[string]interface{}{
				"type":        "normal",
				"threadLocked": false,
				"duration":    duration.String(),
				"result":      sum,
			}
			return nil
		})
		
		// Task 2: With thread locking
		task2 := concurrency.TaskFunc(func(ctx context.Context) error {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			
			start := time.Now()
			// Simulate CPU-bound work
			sum := 0
			for i := 0; i < 1000000; i++ {
				sum += i
			}
			duration := time.Since(start)
			
			lockedChan <- map[string]interface{}{
				"type":        "locked",
				"threadLocked": true,
				"duration":    duration.String(),
				"result":      sum,
			}
			return nil
		})
		
		// Submit both tasks sequentially (eventLoop processes sequentially)
		if err := v.RunOnEventLoop(task1); err != nil {
			return c.JSON(500, map[string]interface{}{"error": "task1 failed: " + err.Error()})
		}
		
		if err := v.RunOnEventLoop(task2); err != nil {
			return c.JSON(500, map[string]interface{}{"error": "task2 failed: " + err.Error()})
		}
		
		// Wait for both results
		var normalResult, lockedResult map[string]interface{}
		
		select {
		case normalResult = <-normalChan:
		case <-time.After(5 * time.Second):
			return c.JSON(500, map[string]interface{}{"error": "timeout waiting for normal task"})
		}
		
		select {
		case lockedResult = <-lockedChan:
		case <-time.After(5 * time.Second):
			return c.JSON(500, map[string]interface{}{"error": "timeout waiting for locked task"})
		}
		
		return c.JSON(200, map[string]interface{}{
			"status": "success",
			"comparison": map[string]interface{}{
				"normal": normalResult,
				"locked": lockedResult,
			},
			"note": "Both tasks executed sequentially on same eventLoop. Locked version pins goroutine to OS thread.",
		})
	})

	// GET /test/worker-pool - Test WorkerPool pattern (SubmitBlocking)
	v.router.GETFast("/test/worker-pool", func(c *web.FastRequestContext) error {
		atomic.AddInt64(&v.reqCounter, 1)

		// Test blocking work on WorkerPool
		future := core.SubmitBlockingFunc(v.BaseVerticle, func() (map[string]interface{}, error) {
			// Simulate CPU-bound work (blocking)
			start := time.Now()
			sum := 0
			for i := 0; i < 10000000; i++ {
				sum += i
			}
			duration := time.Since(start)

			return map[string]interface{}{
				"executedOn":    "workerPool",
				"workType":      "cpu-bound",
				"duration":      duration.String(),
				"result":        sum,
				"numGoroutines": runtime.NumGoroutine(),
				"numCPU":        runtime.NumCPU(),
				"timestamp":     time.Now().UTC().Format(time.RFC3339),
			}, nil
		})

		// Await result with timeout
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		result, err := future.Await(ctx)
		if err != nil {
			return c.JSON(500, map[string]interface{}{
				"error": err.Error(),
			})
		}

		return c.JSON(200, map[string]interface{}{
			"status": "success",
			"data":   result,
			"note":   "Blocking work executed on WorkerPool, not EventLoop",
		})
	})

	// GET /test/worker-pool-compare - Compare EventLoop vs WorkerPool
	v.router.GETFast("/test/worker-pool-compare", func(c *web.FastRequestContext) error {
		atomic.AddInt64(&v.reqCounter, 1)

		eventLoopChan := make(chan map[string]interface{}, 1)

		// Task 1: On EventLoop (should be fast, but we'll do blocking work to show warning)
		task1 := concurrency.TaskFunc(func(ctx context.Context) error {
			start := time.Now()
			sum := 0
			for i := 0; i < 1000000; i++ {
				sum += i
			}
			duration := time.Since(start)

			eventLoopChan <- map[string]interface{}{
				"executedOn": "eventLoop",
				"duration":   duration.String(),
				"result":     sum,
				"warning":    "This blocking work should use SubmitBlocking() instead",
			}
			return nil
		})

		// Task 2: On WorkerPool (correct way)
		future := core.SubmitBlockingFunc(v.BaseVerticle, func() (map[string]interface{}, error) {
			start := time.Now()
			sum := 0
			for i := 0; i < 1000000; i++ {
				sum += i
			}
			duration := time.Since(start)

			return map[string]interface{}{
				"executedOn": "workerPool",
				"duration":   duration.String(),
				"result":     sum,
				"note":       "Correct: blocking work on WorkerPool",
			}, nil
		})

		// Submit both
		if err := v.RunOnEventLoop(task1); err != nil {
			return c.JSON(500, map[string]interface{}{"error": "task1 failed: " + err.Error()})
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		result2, err := future.Await(ctx)
		if err != nil {
			return c.JSON(500, map[string]interface{}{"error": "task2 failed: " + err.Error()})
		}

		// Wait for eventLoop result
		var result1 map[string]interface{}
		select {
		case result1 = <-eventLoopChan:
		case <-time.After(5 * time.Second):
			return c.JSON(500, map[string]interface{}{"error": "timeout waiting for eventLoop task"})
		}

		return c.JSON(200, map[string]interface{}{
			"status": "success",
			"comparison": map[string]interface{}{
				"eventLoop": result1,
				"workerPool": result2,
			},
			"note": "EventLoop should only do IO + dispatch (< 20µs). Blocking work should use WorkerPool via SubmitBlocking().",
		})
	})
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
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

	// Stop profiler
	if v.profiler != nil {
		v.profiler.Stop()
	}

	if v.server != nil {
		if err := v.server.Stop(); err != nil {
			Log.Error(fmt.Sprintf("Error stopping server: %v", err))
			return err
		}
	}

	Log.Info(fmt.Sprintf("Server stopped. Total requests: %d", atomic.LoadInt64(&v.reqCounter)))
	return v.BaseVerticle.Stop(ctx)
}
