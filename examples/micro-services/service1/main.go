package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fluxorio/fluxor/pkg/config"
	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
	"github.com/fluxorio/fluxor/pkg/web"
	"github.com/fluxorio/fluxor/pkg/workflow"
	"golang.org/x/time/rate"
)

// AppConfig extends BaseConfig with application-specific configuration
type AppConfig struct {
	*config.BaseConfig // Embed base config (Java-style inheritance)

	// Application-specific sections
	Workflow  WorkflowConfig  `config:"workflow"`
	AI        AIConfig        `config:"ai"`
	App       AppInfoConfig   `config:"app"`
	RateLimit RateLimitConfig `config:"ratelimit"`
	Logger    LoggerConfig    `config:"logger"`
}

// WorkflowConfig configuration section
type WorkflowConfig struct {
	Enabled bool          `default:"true" env:"WORKFLOW_ENABLED" description:"Enable workflow engine"`
	ID      string        `default:"dynamic-content" env:"WORKFLOW_ID" validate:"required" description:"Default workflow ID"`
	Timeout time.Duration `default:"2s" env:"WORKFLOW_TIMEOUT" description:"Workflow execution timeout"`
}

// AIConfig configuration section
type AIConfig struct {
	Provider string `default:"test" env:"AI_PROVIDER" validate:"oneof:test openai cursor grok gemini" description:"AI provider"`
	Model    string `default:"test-model" env:"AI_MODEL" description:"AI model name"`
	APIKey   string `env:"AI_API_KEY" secret:"true" description:"AI API key (encrypted in logs)"`
	TestMode bool   `env:"AI_TEST_MODE" description:"Enable test mode (mock responses)"`
	BaseURL  string `env:"AI_BASE_URL" description:"Custom AI API base URL"`
}

// AppInfoConfig configuration section
type AppInfoConfig struct {
	Title  string `default:"Hello from Hellowork1" env:"APP_TITLE" description:"Application title"`
	Status string `default:"Running" env:"APP_STATUS" description:"Application status"`
}

// RateLimitConfig configuration section for per-IP rate limiting
type RateLimitConfig struct {
	Enabled         bool          `default:"true" env:"RATE_LIMIT_ENABLED" description:"Enable rate limiting"`
	RequestsPerMin  int           `default:"60" env:"RATE_LIMIT_REQUESTS_PER_MIN" description:"Maximum requests per minute per IP"`
	BurstSize       int           `default:"10" env:"RATE_LIMIT_BURST_SIZE" description:"Burst size for token bucket"`
	CleanupInterval time.Duration `default:"5m" env:"RATE_LIMIT_CLEANUP_INTERVAL" description:"Interval to cleanup inactive rate limiters"`
}

// LoggerConfig configuration section for logger
type LoggerConfig struct {
	Timezone string `default:"UTC" env:"LOGGER_TIMEZONE" description:"Logger timezone (e.g., UTC+7, UTC-5, UTC+0)"`
}

// NewAppConfig creates a new AppConfig extending BaseConfig
func NewAppConfig() *AppConfig {
	return &AppConfig{
		BaseConfig: config.NewBaseConfig(),
		Workflow: WorkflowConfig{
			Enabled: true,
			ID:      "dynamic-content",
			Timeout: 2 * time.Second,
		},
		AI: AIConfig{
			Provider: "grok",
			Model:    "grok-beta",
			TestMode: false,
		},
		App: AppInfoConfig{
			Title:  "Hello from Hellowork1",
			Status: "Running",
		},
		RateLimit: RateLimitConfig{
			Enabled:         true,
			RequestsPerMin:  60,
			BurstSize:       10,
			CleanupInterval: 5 * time.Minute,
		},
		Logger: LoggerConfig{
			Timezone: "UTC",
		},
	}
}

// AfterLoad is called after configuration is loaded
func (ac *AppConfig) AfterLoad() error {
	// Call parent's AfterLoad
	if err := ac.BaseConfig.AfterLoad(); err != nil {
		return err
	}

	// Custom post-load processing
	if ac.AI.TestMode {
		if ac.AI.APIKey == "" {
			ac.AI.APIKey = "test-key" // Set test key if in test mode
		}
	}

	return nil
}

// GetValidators returns validators for this configuration
func (ac *AppConfig) GetValidators() []config.Validator {
	// Get base validators
	validators := ac.BaseConfig.GetValidators()

	// Add application-specific validators
	validators = append(validators,
		config.RequiredFields("Workflow.ID"),
		config.RangeValidator("Workflow.Timeout", float64(time.Second), float64(60*time.Second)),
	)

	return validators
}

// FlowListenerVerticle listens to events from flox service and serves HTTP
type FlowListenerVerticle struct {
	*core.BaseVerticle
	server         *web.FastHTTPServer
	bus            core.EventBus
	addr           string
	cfg            *AppConfig        // Structured configuration
	properties     map[string]string // Legacy properties map (for backward compatibility)
	templates      map[string]*template.Template
	fileModTimes   map[string]time.Time // Track file modification times for hot reload
	htmlDir        string
	router         *web.FastRouter
	mu             sync.RWMutex           // Protect templates and routes
	cachedData     map[string]interface{} // Cached template data
	cachedDataTime time.Time              // When cached data was built
	dataMu         sync.RWMutex           // Protect cached data
	etags          map[string]string      // ETag cache: route -> etag

	// Rate limiting per IP
	ipLimiters  map[string]*rate.Limiter   // IP -> rate limiter
	ipLimiterMu sync.RWMutex               // Protect ipLimiters map
	lastCleanup time.Time                  // Last cleanup time for rate limiters
	wfVerticle  *workflow.WorkflowVerticle // Workflow verticle for dynamic content
	ctx         core.FluxorContext         // Store context for workflow execution
}

// newLoggerWithConfig creates a logger with timezone from config
// Falls back to UTC if cfg is nil or timezone is empty
func newLoggerWithConfig(cfg *AppConfig) core.Logger {
	timezone := "UTC"
	if cfg != nil && cfg.Logger.Timezone != "" {
		timezone = cfg.Logger.Timezone
	}
	return core.NewLogger(core.LoggerConfig{
		JSONOutput:       false,
		Level:            "DEBUG",
		AppendLogEnabled: false,
		Timezone:         timezone,
	})
}

func NewFlowListenerVerticle(wfVerticle *workflow.WorkflowVerticle) *FlowListenerVerticle {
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
		cfg:          nil, // Will be loaded in Start()
		properties:   make(map[string]string),
		templates:    make(map[string]*template.Template),
		fileModTimes: make(map[string]time.Time),
		htmlDir:      htmlDir,
		etags:        make(map[string]string),
		wfVerticle:   wfVerticle,
		ipLimiters:   make(map[string]*rate.Limiter),
		lastCleanup:  time.Now(),
	}
}

// buildPropertiesMap builds legacy properties map from structured config for backward compatibility
func (v *FlowListenerVerticle) buildPropertiesMap() {
	if v.cfg == nil {
		return
	}
	v.properties["service.name"] = v.cfg.Service.Name
	v.properties["service.port"] = fmt.Sprintf("%d", v.cfg.Service.Port)
	v.properties["server.addr"] = v.cfg.Server.Addr
	v.properties["server.maxCCU"] = fmt.Sprintf("%d", v.cfg.Server.MaxCCU)
	v.properties["server.utilizationPercent"] = fmt.Sprintf("%d", v.cfg.Server.UtilizationPercent)
	v.properties["workflow.enabled"] = fmt.Sprintf("%v", v.cfg.Workflow.Enabled)
	v.properties["workflow.id"] = v.cfg.Workflow.ID
	v.properties["workflow.timeout"] = v.cfg.Workflow.Timeout.String()
	v.properties["ai.provider"] = v.cfg.AI.Provider
	v.properties["ai.model"] = v.cfg.AI.Model
	v.properties["ai.apiKey"] = v.cfg.AI.APIKey
	v.properties["ai.testMode"] = fmt.Sprintf("%v", v.cfg.AI.TestMode)
	v.properties["ai.baseURL"] = v.cfg.AI.BaseURL
	v.properties["app.title"] = v.cfg.App.Title
	v.properties["status"] = v.cfg.App.Status
}

// loadConfig loads configuration using BaseConfig pattern with optional caching
// Fail-fast: Validates and fails immediately on any error
func (v *FlowListenerVerticle) loadConfig() (*AppConfig, error) {
	// Fail-fast: Create config instance (extends BaseConfig)
	cfg := NewAppConfig()
	if cfg == nil {
		return nil, fmt.Errorf("fail-fast: failed to create AppConfig")
	}

	// Step 1: Call BeforeLoad hook (for pre-processing)
	// Fail-fast: If BeforeLoad fails, stop immediately
	if err := cfg.BeforeLoad(); err != nil {
		return nil, fmt.Errorf("fail-fast: before load hook failed: %w", err)
	}

	// Step 2: Apply defaults from struct tags
	// Fail-fast: If defaults application fails, stop immediately
	if err := config.ApplyDefaults(cfg); err != nil {
		return nil, fmt.Errorf("fail-fast: failed to apply defaults: %w", err)
	}

	// Step 3: Determine config file path
	configFile := "application.properties"
	if cfg.Profile != "default" {
		configFile = fmt.Sprintf("application-%s.properties", cfg.Profile)
	}

	// Step 4: Setup optional cache (memory cache by default, Redis if available)
	var cache config.Cache
	cacheKey := configFile
	cacheTTL := 5 * time.Minute // Default TTL: 5 minutes

	// Check if caching is enabled via environment variable
	useCache := os.Getenv("APP_CONFIG_CACHE") != "false"
	if useCache {
		// Try to use Redis cache if available, otherwise use memory cache
		// Note: Redis client would need to be provided by the application
		// For now, we'll use memory cache as default
		cache = config.NewMemoryCache()
		cfg.SetCache(cache, cacheKey)

		// Try to load from cache first
		if err := config.LoadWithCache(configFile, cfg, cache, cacheKey, cacheTTL); err == nil {
			// Successfully loaded from cache
			cfg.SetSource(configFile + " (cached)")
			cfg.SetLoaded()
			logger := core.NewDefaultLogger()
			logger.Info(fmt.Sprintf("Configuration loaded from cache: %s", cacheKey))
			// Still need to apply env overrides and validate
			goto applyOverrides
		}
		// Cache miss, continue to load from file
	}

	// Step 5: Load from properties file (if exists)
	// Fail-fast: Configuration file loading must succeed - do not continue with invalid config
	if err := config.LoadProperties(configFile, cfg); err != nil {
		return nil, fmt.Errorf("fail-fast: failed to load configuration from %s: %w", configFile, err)
	}
	cfg.SetSource(configFile)
	// Store in cache if available
	if cache != nil {
		if data, err := json.Marshal(cfg); err == nil {
			ctx := context.Background()
			_ = cache.Set(ctx, cacheKey, data, cacheTTL)
		}
	}

applyOverrides:
	// Step 6: Apply environment variable overrides
	// Fail-fast: If env override fails, stop immediately
	if err := config.ApplyEnvOverrides("APP", cfg); err != nil {
		return nil, fmt.Errorf("fail-fast: failed to apply env overrides: %w", err)
	}

	// Step 7: Decrypt secrets (if any)
	// Fail-fast: If secret decryption fails, stop immediately
	if err := config.DecryptSecrets(cfg); err != nil {
		return nil, fmt.Errorf("fail-fast: failed to decrypt secrets: %w", err)
	}

	// Step 8: Call AfterLoad hook (for post-processing)
	// Fail-fast: If AfterLoad fails, stop immediately
	if err := cfg.AfterLoad(); err != nil {
		return nil, fmt.Errorf("fail-fast: after load hook failed: %w", err)
	}

	// Step 9: Validate configuration (using hook method)
	// Fail-fast: If validation fails, stop immediately - do not proceed with invalid config
	validators := cfg.GetValidators()
	if err := config.Validate(cfg, validators...); err != nil {
		return nil, fmt.Errorf("fail-fast: config validation failed: %w", err)
	}

	// Mark as loaded
	cfg.SetLoaded()

	return cfg, nil
}

// loadProperties loads application.properties file (legacy method for backward compatibility)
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

// generateDynamicContent is a custom function for the workflow
func generateDynamicContent(data interface{}) (interface{}, error) {
	input, ok := data.(map[string]interface{})
	if !ok {
		return map[string]interface{}{
			"status":  "error",
			"message": "Invalid input data",
		}, nil
	}

	result := map[string]interface{}{
		"status":      "running",
		"message":     "Service is operational",
		"generatedAt": time.Now().Format(time.RFC3339),
		"timestamp":   input["timestamp"],
	}

	// Add service info if available
	if service, ok := input["service"].(map[string]string); ok {
		result["serviceName"] = service["name"]
		result["servicePort"] = service["port"]
	}

	return result, nil
}

// registerDynamicContentWorkflow creates and registers a simple workflow for dynamic content
func (v *FlowListenerVerticle) registerDynamicContentWorkflow() {
	logger := newLoggerWithConfig(v.cfg)

	// Register custom function
	v.wfVerticle.RegisterFunction("generateDynamicContent", generateDynamicContent)

	// Create a simple workflow that generates dynamic status information
	wf := workflow.NewWorkflowBuilder("dynamic-content", "Dynamic Content Workflow").
		AddNode("start", "manual").
		Name("Start").
		Next("generate").
		Done().
		AddNode("generate", "function").
		Name("Generate Dynamic Content").
		Config(map[string]interface{}{
			"function": "generateDynamicContent",
		}).
		Next("complete").
		Done().
		AddNode("complete", "set").
		Name("Complete").
		Config(map[string]interface{}{
			"values": map[string]interface{}{
				"status": "completed",
			},
		}).
		Done().
		Build()

	// Register workflow
	if err := v.wfVerticle.Engine().RegisterWorkflow(wf); err != nil {
		logger.Error("Failed to register dynamic-content workflow:", err)
	} else {
		logger.Info("Dynamic-content workflow registered successfully")
	}
}

// registerAIChatWorkflow creates and registers an AI chat workflow
// Fail-fast: Validates config is loaded before accessing AI config
func (v *FlowListenerVerticle) registerAIChatWorkflow() {
	logger := newLoggerWithConfig(v.cfg)

	// Fail-fast: Config must be loaded
	if v.cfg == nil {
		logger.Error("fail-fast: configuration not loaded - cannot register AI chat workflow")
		return
	}

	// Get AI configuration from structured config
	aiProvider := v.cfg.AI.Provider
	if aiProvider == "" {
		aiProvider = "openai"
	}

	// Check for test mode
	isTestMode := aiProvider == "test" || v.cfg.AI.TestMode
	logger.Info(fmt.Sprintf("DEBUG: aiProvider=%s, cfg.AI.TestMode=%v, isTestMode=%v", aiProvider, v.cfg.AI.TestMode, isTestMode))

	aiModel := v.cfg.AI.Model
	if aiModel == "" {
		if aiProvider == "openai" || aiProvider == "test" {
			aiModel = "gpt-3.5-turbo"
		} else if aiProvider == "grok" {
			aiModel = "grok-beta"
		} else if aiProvider == "gemini" {
			aiModel = "gemini-1.5-flash"
		} else {
			aiModel = "gpt-4"
		}
	}

	// Get API key from config or environment variable
	aiApiKey := v.cfg.AI.APIKey
	if aiApiKey == "" {
		// Try environment variable based on provider
		if aiProvider == "cursor" {
			aiApiKey = os.Getenv("CURSOR_API_KEY")
			if aiApiKey == "" {
				aiApiKey = os.Getenv("OPENAI_API_KEY") // Fallback for OpenAI-compatible
			}
		} else if aiProvider == "openai" {
			aiApiKey = os.Getenv("OPENAI_API_KEY")
		} else if aiProvider == "grok" {
			aiApiKey = os.Getenv("GROK_API_KEY")
		} else if aiProvider == "gemini" {
			aiApiKey = os.Getenv("GEMINI_API_KEY")
		}
	}

	if aiApiKey == "" && aiProvider == "cursor" {
		logger.Error("Cursor API key not found. Please set ai.apiKey in application.properties or CURSOR_API_KEY environment variable")
	} else if aiApiKey == "" && aiProvider == "grok" {
		logger.Error("Grok API key not found. Please set ai.apiKey in application.properties or GROK_API_KEY environment variable")
	} else if aiApiKey == "" && aiProvider == "gemini" {
		logger.Error("Gemini API key not found. Please set ai.apiKey in application.properties or GEMINI_API_KEY environment variable")
	}

	// Build workflow config
	aiConfig := map[string]interface{}{
		"provider":    aiProvider,
		"model":       aiModel,
		"prompt":      "{{ $.input.message }}",
		"temperature": 0.7,
		"maxTokens":   1000,
	}

	// Add API key to config if available
	if aiApiKey != "" {
		aiConfig["apiKey"] = aiApiKey
	}

	// For Cursor, check if custom baseURL is needed
	if aiProvider == "cursor" {
		// Cursor may use OpenAI-compatible endpoint or custom endpoint
		// Allow override via config
		baseURL := v.cfg.AI.BaseURL
		if baseURL != "" {
			aiConfig["baseURL"] = baseURL
		} else {
			// Cursor typically uses OpenAI-compatible API at OpenAI's endpoint
			// But with a Cursor API key, we may need to use a different endpoint
			// Try OpenAI endpoint first (if key format allows)
			aiConfig["baseURL"] = "https://api.openai.com/v1"
		}
	}

	// For Gemini, set the correct base URL
	if aiProvider == "gemini" {
		baseURL := v.cfg.AI.BaseURL
		if baseURL != "" {
			aiConfig["baseURL"] = baseURL
		} else {
			aiConfig["baseURL"] = "https://generativelanguage.googleapis.com/v1"
		}
	}

	var wf *workflow.WorkflowDefinition

	if isTestMode {
		// Register test function that calls real AI API
		v.wfVerticle.RegisterFunction("testAIChat", func(data interface{}) (interface{}, error) {
			input, ok := data.(map[string]interface{})
			if !ok {
				return map[string]interface{}{"response": "Invalid input"}, nil
			}

			message, _ := input["message"].(string)
			if message == "" {
				return map[string]interface{}{"response": "Hello! I'm an AI assistant. Please provide a message."}, nil
			}

			// Call real AI API using the same config as the real workflow
			// Build request payload
			requestBody := map[string]interface{}{
				"model": aiModel,
				"messages": []map[string]interface{}{
					{
						"role":    "user",
						"content": message,
					},
				},
				"temperature": 0.7,
				"max_tokens":  1000,
			}

			// Marshal request body
			jsonBody, err := json.Marshal(requestBody)
			if err != nil {
				return map[string]interface{}{"response": fmt.Sprintf("Error preparing request: %v", err)}, nil
			}

			// Determine endpoint and base URL
			var baseURL string
			if baseURLVal, ok := aiConfig["baseURL"].(string); ok && baseURLVal != "" {
				baseURL = baseURLVal
			} else if v.cfg.AI.BaseURL != "" {
				baseURL = v.cfg.AI.BaseURL
			} else {
				// Provider-specific defaults
				switch aiProvider {
				case "openai", "cursor":
					baseURL = "https://api.openai.com/v1"
				case "grok":
					baseURL = "https://api.x.ai/v1"
				case "gemini":
					baseURL = "https://generativelanguage.googleapis.com/v1"
				default:
					baseURL = "https://api.openai.com/v1"
				}
			}
			endpoint := "/chat/completions"
			url := baseURL + endpoint

			// Create HTTP request with timeout
			reqCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()

			req, err := http.NewRequestWithContext(reqCtx, "POST", url, bytes.NewReader(jsonBody))
			if err != nil {
				return map[string]interface{}{"response": fmt.Sprintf("Error creating request: %v", err)}, nil
			}

			// Set headers
			req.Header.Set("Content-Type", "application/json")
			if apiKey, ok := aiConfig["apiKey"].(string); ok && apiKey != "" {
				req.Header.Set("Authorization", "Bearer "+apiKey)
			} else {
				return map[string]interface{}{"response": "API key not configured"}, nil
			}

			// Execute request
			client := &http.Client{Timeout: 60 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				return map[string]interface{}{"response": fmt.Sprintf("Error calling AI API: %v", err)}, nil
			}
			defer resp.Body.Close()

			// Read response
			respBody, err := io.ReadAll(resp.Body)
			if err != nil {
				return map[string]interface{}{"response": fmt.Sprintf("Error reading response: %v", err)}, nil
			}

			// Check for errors
			if resp.StatusCode != http.StatusOK {
				var errorResp map[string]interface{}
				if err := json.Unmarshal(respBody, &errorResp); err == nil {
					if errorMsg, ok := errorResp["error"].(map[string]interface{}); ok {
						if msg, ok := errorMsg["message"].(string); ok {
							return map[string]interface{}{"response": fmt.Sprintf("AI API error: %s", msg)}, nil
						}
					}
				}
				return map[string]interface{}{"response": fmt.Sprintf("AI API error: status %d", resp.StatusCode)}, nil
			}

			// Parse response
			var responseData map[string]interface{}
			if err := json.Unmarshal(respBody, &responseData); err != nil {
				return map[string]interface{}{"response": fmt.Sprintf("Error parsing response: %v", err)}, nil
			}

			// Extract text from response
			var aiResponse string
			if choices, ok := responseData["choices"].([]interface{}); ok && len(choices) > 0 {
				if choice, ok := choices[0].(map[string]interface{}); ok {
					if msg, ok := choice["message"].(map[string]interface{}); ok {
						if content, ok := msg["content"].(string); ok {
							aiResponse = content
						}
					}
				}
			}

			if aiResponse == "" {
				aiResponse = "No response content received from AI"
			}

			return map[string]interface{}{
				"response": aiResponse,
				"provider": aiProvider,
				"model":    aiModel,
			}, nil
		})

		// Build test mode workflow
		wf = workflow.NewWorkflowBuilder("ai-chat", "AI Chat Workflow (Test Mode)").
			AddNode("start", "manual").
			Name("Start").
			Next("test-ai").
			Done().
			AddNode("test-ai", "function").
			Name("Test AI Chat").
			Config(map[string]interface{}{
				"function": "testAIChat",
			}).
			Next("format").
			Done().
			AddNode("format", "set").
			Name("Format Response").
			Config(map[string]interface{}{
				"values": map[string]interface{}{
					"success":  true,
					"provider": aiProvider,
				},
			}).
			Done().
			Build()
	} else {
		// Build real AI workflow
		wf = workflow.NewWorkflowBuilder("ai-chat", "AI Chat Workflow").
			AddNode("start", "manual").
			Name("Start").
			Next("ai-chat").
			Done().
			AddNode("ai-chat", "ai").
			Name("AI Chat").
			Config(aiConfig).
			Next("format").
			Done().
			AddNode("format", "set").
			Name("Format Response").
			Config(map[string]interface{}{
				"values": map[string]interface{}{
					"success":  true,
					"provider": aiProvider,
				},
			}).
			Done().
			Build()
	}

	// Register workflow
	if err := v.wfVerticle.Engine().RegisterWorkflow(wf); err != nil {
		logger.Error("Failed to register AI chat workflow:", err)
	} else {
		if isTestMode {
			logger.Info(fmt.Sprintf("AI chat workflow registered successfully (TEST MODE - real AI responses, provider: %s, model: %s)", aiProvider, aiModel))
		} else if aiApiKey != "" {
			logger.Info(fmt.Sprintf("AI chat workflow registered successfully (provider: %s, model: %s, API key configured)", aiProvider, aiModel))
		} else {
			logger.Info(fmt.Sprintf("AI chat workflow registered successfully (provider: %s, model: %s, using env var for API key)", aiProvider, aiModel))
		}
	}
}

// getIPLimiter returns or creates a rate limiter for the given IP address
func (v *FlowListenerVerticle) getIPLimiter(ip string) *rate.Limiter {
	v.ipLimiterMu.Lock()
	defer v.ipLimiterMu.Unlock()

	// Cleanup old limiters periodically
	now := time.Now()
	if now.Sub(v.lastCleanup) > v.cfg.RateLimit.CleanupInterval {
		for ipAddr, limiter := range v.ipLimiters {
			// Remove limiters that haven't been used recently (simple heuristic)
			// In production, you might want more sophisticated cleanup
			if limiter.Tokens() == float64(v.cfg.RateLimit.BurstSize) {
				delete(v.ipLimiters, ipAddr)
			}
		}
		v.lastCleanup = now
	}

	limiter, exists := v.ipLimiters[ip]
	if !exists {
		// Create new limiter: requestsPerMin tokens per minute, burst size
		rps := rate.Limit(float64(v.cfg.RateLimit.RequestsPerMin) / 60.0) // Convert to per second
		limiter = rate.NewLimiter(rps, v.cfg.RateLimit.BurstSize)
		v.ipLimiters[ip] = limiter
	}

	return limiter
}

// rateLimitMiddleware implements per-IP rate limiting
func (v *FlowListenerVerticle) rateLimitMiddleware(next func(*web.FastRequestContext) error) func(*web.FastRequestContext) error {
	return func(c *web.FastRequestContext) error {
		// Skip rate limiting if disabled
		if !v.cfg.RateLimit.Enabled {
			return next(c)
		}

		// Get client IP address
		clientIP := v.getClientIP(c)

		// Get rate limiter for this IP
		limiter := v.getIPLimiter(clientIP)

		// Check if request is allowed
		if !limiter.Allow() {
			// Rate limit exceeded
			c.RequestCtx.Response.Header.Set("X-RateLimit-Limit", fmt.Sprintf("%d", v.cfg.RateLimit.RequestsPerMin))
			c.RequestCtx.Response.Header.Set("X-RateLimit-Remaining", "0")
			c.RequestCtx.Response.Header.Set("Retry-After", "60") // Suggest retry after 1 minute
			return c.JSON(http.StatusTooManyRequests, map[string]interface{}{
				"error":      "Rate limit exceeded",
				"message":    "Too many requests from this IP address",
				"retryAfter": "60 seconds",
			})
		}

		// Set rate limit headers
		c.RequestCtx.Response.Header.Set("X-RateLimit-Limit", fmt.Sprintf("%d", v.cfg.RateLimit.RequestsPerMin))
		// Note: We can't easily get remaining tokens, so we'll skip this header for now

		// Call next handler
		return next(c)
	}
}

// getClientIP extracts the real client IP address from the request
func (v *FlowListenerVerticle) getClientIP(c *web.FastRequestContext) string {
	// Check X-Forwarded-For header first (for proxies/load balancers)
	xff := string(c.RequestCtx.Request.Header.Peek("X-Forwarded-For"))
	if xff != "" {
		// X-Forwarded-For can contain multiple IPs, take the first one
		if idx := strings.Index(xff, ","); idx > 0 {
			xff = strings.TrimSpace(xff[:idx])
		}
		if net.ParseIP(xff) != nil {
			return xff
		}
	}

	// Check X-Real-IP header
	xri := string(c.RequestCtx.Request.Header.Peek("X-Real-IP"))
	if xri != "" && net.ParseIP(xri) != nil {
		return xri
	}

	// Fallback to remote address
	remoteAddr := c.RequestCtx.RemoteAddr().String()
	if host, _, err := net.SplitHostPort(remoteAddr); err == nil {
		return host
	}

	return remoteAddr
}

// registerChatAPIEndpoints registers API endpoints for AI chat
func (v *FlowListenerVerticle) registerChatAPIEndpoints() {
	logger := core.NewDefaultLogger()

	// Register /api/chat endpoint with rate limiting
	v.router.POSTFast("/api/chat", v.rateLimitMiddleware(func(c *web.FastRequestContext) error {
		var request map[string]interface{}
		if err := c.BindJSON(&request); err != nil {
			return c.JSON(400, map[string]interface{}{"error": "invalid JSON"})
		}

		message, ok := request["message"].(string)
		if !ok || message == "" {
			return c.JSON(400, map[string]interface{}{"error": "message field is required"})
		}

		// Prepare input for workflow
		input := map[string]interface{}{
			"message": message,
		}

		// Execute AI chat workflow
		execID, err := v.wfVerticle.Engine().ExecuteWorkflow(c.Context(), "ai-chat", input)
		if err != nil {
			logger.Error("Failed to execute AI chat workflow:", err)
			return c.JSON(500, map[string]interface{}{"error": err.Error()})
		}

		// Wait for workflow completion with timeout
		timeout := 30 * time.Second
		deadline := time.Now().Add(timeout)
		var execCtx *workflow.ExecutionContext
		var chatResponse interface{}

		for time.Now().Before(deadline) {
			var err error
			execCtx, err = v.wfVerticle.Engine().GetExecution(execID)
			if err == nil && execCtx != nil {
				// Check for test AI response in node outputs
				if testOutput, ok := execCtx.NodeOutputs["test-ai"]; ok {
					// Extract response from test function output
					if testMap, ok := testOutput.(map[string]interface{}); ok {
						if response, exists := testMap["response"]; exists {
							chatResponse = response
						} else {
							chatResponse = testMap
						}
					} else {
						chatResponse = testOutput
					}
					break
				}
				// Check for AI response in node outputs
				if aiOutput, ok := execCtx.NodeOutputs["ai-chat"]; ok {
					// Extract response from AI node output
					if aiMap, ok := aiOutput.(map[string]interface{}); ok {
						if content, exists := aiMap["content"]; exists {
							chatResponse = content
						} else if text, exists := aiMap["text"]; exists {
							chatResponse = text
						} else if response, exists := aiMap["response"]; exists {
							chatResponse = response
						} else {
							chatResponse = aiMap
						}
					} else {
						chatResponse = aiOutput
					}
					break
				}
				// Check for formatted output
				if formatOutput, ok := execCtx.NodeOutputs["format"]; ok {
					chatResponse = formatOutput
					break
				}
				// Check for errors
				if len(execCtx.Errors) > 0 {
					return c.JSON(500, map[string]interface{}{
						"error": execCtx.Errors[0].Message,
					})
				}
			}
			time.Sleep(100 * time.Millisecond)
		}

		if chatResponse == nil {
			if execCtx != nil && len(execCtx.Errors) > 0 {
				return c.JSON(500, map[string]interface{}{
					"error": execCtx.Errors[0].Message,
				})
			}
			return c.JSON(500, map[string]interface{}{
				"error": "Workflow execution timeout or no response",
			})
		}

		return c.JSON(200, map[string]interface{}{
			"success":     true,
			"message":     chatResponse,
			"executionId": execID,
		})
	}))

	logger.Info("AI chat API endpoint registered at /api/chat")
}

// executeWorkflow executes a workflow and returns the result
// Fail-fast: Validates inputs and state before processing
func (v *FlowListenerVerticle) executeWorkflow(workflowID string, input interface{}, timeout time.Duration) map[string]interface{} {
	result := make(map[string]interface{})
	result["status"] = "pending"
	result["result"] = nil
	result["error"] = nil

	// Fail-fast: workflowID cannot be empty
	if workflowID == "" {
		result["status"] = "error"
		result["error"] = "fail-fast: workflowID cannot be empty"
		return result
	}

	// Fail-fast: timeout must be positive
	if timeout <= 0 {
		result["status"] = "error"
		result["error"] = fmt.Sprintf("fail-fast: timeout must be positive, got %v", timeout)
		return result
	}

	if v.wfVerticle == nil || v.ctx == nil {
		result["status"] = "error"
		result["error"] = "fail-fast: workflow verticle or context not available"
		return result
	}

	// Fail-fast: Config must be loaded
	if v.cfg == nil {
		result["status"] = "error"
		result["error"] = "fail-fast: configuration not loaded"
		return result
	}

	// Check if workflow is enabled
	if !v.cfg.Workflow.Enabled {
		result["status"] = "disabled"
		return result
	}

	// Execute workflow
	execID, err := v.wfVerticle.Engine().ExecuteWorkflow(v.ctx.Context(), workflowID, input)
	if err != nil {
		result["status"] = "error"
		result["error"] = err.Error()
		return result
	}

	// Wait for completion with timeout
	deadline := time.Now().Add(timeout)
	var execCtx *workflow.ExecutionContext
	for time.Now().Before(deadline) {
		var err error
		execCtx, err = v.wfVerticle.Engine().GetExecution(execID)
		if err == nil && execCtx != nil {
			// Check if workflow has completed by looking for final nodes
			if len(execCtx.NodeOutputs) > 0 {
				// Find the best output node (prefer "complete", "generate", or "format" nodes)
				var finalOutput interface{}
				if output, ok := execCtx.NodeOutputs["complete"]; ok {
					finalOutput = output
					// If complete node has data, use it; otherwise use generate node output
					if completeMap, ok := output.(map[string]interface{}); ok {
						if generateOutput, hasGenerate := execCtx.NodeOutputs["generate"]; hasGenerate {
							// Merge generate output into complete output
							if generateMap, ok := generateOutput.(map[string]interface{}); ok {
								for k, v := range generateMap {
									if _, exists := completeMap[k]; !exists {
										completeMap[k] = v
									}
								}
							}
						}
					}
				} else if output, ok := execCtx.NodeOutputs["generate"]; ok {
					finalOutput = output
				} else if output, ok := execCtx.NodeOutputs["format"]; ok {
					finalOutput = output
				} else {
					// Get the last node output
					for _, output := range execCtx.NodeOutputs {
						finalOutput = output
						break
					}
				}
				if finalOutput != nil {
					result["status"] = "completed"
					result["result"] = finalOutput
					return result
				}
			}
		}
		time.Sleep(50 * time.Millisecond)
	}

	// Timeout or no result
	if execCtx != nil && len(execCtx.NodeOutputs) > 0 {
		// Partial results available - use generate node if available
		var partialOutput interface{}
		if output, ok := execCtx.NodeOutputs["generate"]; ok {
			partialOutput = output
		} else {
			partialOutput = execCtx.NodeOutputs
		}
		result["status"] = "partial"
		result["result"] = partialOutput
	} else {
		result["status"] = "timeout"
		result["error"] = "Workflow execution timeout"
	}

	return result
}

// buildTemplateData builds data map for template rendering
// Uses caching to avoid rebuilding on every request
// Fail-fast: Validates config is loaded before building template data
func (v *FlowListenerVerticle) buildTemplateData() map[string]interface{} {
	// Fail-fast: Config must be loaded
	if v.cfg == nil {
		// Return minimal data if config not loaded
		return map[string]interface{}{
			"timestamp": time.Now().Format("2006-01-02 15:04:05.000"),
			"service": map[string]interface{}{
				"name": "unknown",
				"port": "0",
			},
			"app": map[string]interface{}{
				"title":  "Configuration not loaded",
				"status": "Error",
			},
		}
	}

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

		// Execute workflow (not cached, always fresh)
		v.executeWorkflowForTemplate(data)

		return data
	}
	v.dataMu.RUnlock()

	// Build new data
	data := make(map[string]interface{})

	// Predefined variables
	data["timestamp"] = time.Now().Format("2006-01-02 15:04:05.000")

	// Build nested maps from structured config
	data["service"] = map[string]interface{}{
		"name": v.cfg.Service.Name,
		"port": fmt.Sprintf("%d", v.cfg.Service.Port),
	}
	data["app"] = map[string]interface{}{
		"title":  v.cfg.App.Title,
		"status": v.cfg.App.Status,
	}

	// Execute workflow to get dynamic content
	v.executeWorkflowForTemplate(data)

	// Cache the data (without timestamp, will be added per request)
	v.dataMu.Lock()
	v.cachedData = data
	v.cachedDataTime = time.Now()
	v.dataMu.Unlock()

	return data
}

// executeWorkflowForTemplate executes workflow and adds results to template data
// Fail-fast: Validates config is loaded before accessing workflow config
func (v *FlowListenerVerticle) executeWorkflowForTemplate(data map[string]interface{}) {
	// Fail-fast: Config must be loaded
	if v.cfg == nil {
		return // Silently skip if config not loaded (template will work without workflow)
	}

	// Get workflow configuration from structured config
	workflowID := v.cfg.Workflow.ID
	if workflowID == "" {
		workflowID = "dynamic-content" // Default workflow ID
	}

	// Get timeout from config
	timeout := v.cfg.Workflow.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Second // Fallback to 2 seconds
	}

	// Prepare input data for workflow
	input := map[string]interface{}{
		"timestamp": data["timestamp"],
		"service":   data["service"],
	}

	// Execute workflow
	workflowResult := v.executeWorkflow(workflowID, input, timeout)

	// Add workflow results to template data
	data["workflow"] = workflowResult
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
	logger := newLoggerWithConfig(v.cfg)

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

	// Track which routes need to be added/updated
	newTemplates := make(map[string]*template.Template)
	newModTimes := make(map[string]time.Time)
	hasChanges := false
	isInitialLoad := false

	// Check if this is initial load (no templates loaded yet)
	v.mu.RLock()
	isInitialLoad = len(v.templates) == 0
	v.mu.RUnlock()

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
			hasChanges = true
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

			v.router.GETFast(route, v.rateLimitMiddleware(func(c *web.FastRequestContext) error {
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
			}))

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

	// Only log on initial load or when there are actual changes
	if isInitialLoad {
		logger.Info(fmt.Sprintf("Found %d HTML templates (initial load)", len(routes)))
	} else if hasChanges {
		logger.Info(fmt.Sprintf("Templates reloaded: %d templates (changes detected)", len(routes)))
	}

	// Invalidate cached template data when properties might have changed
	// (This is a simple approach - in production, you might want to track property changes)
	v.dataMu.Lock()
	v.cachedData = nil
	v.dataMu.Unlock()
}

// watchFiles periodically checks for file changes and reloads templates
func (v *FlowListenerVerticle) watchFiles(ctx context.Context) {
	logger := newLoggerWithConfig(v.cfg)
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
	// Use default logger initially (before config is loaded)
	logger := core.NewDefaultLogger()

	// ============================================================================
	// Phase 0: Configuration Loading (NEW - FIRST)
	// ============================================================================
	// Purpose: Load all configuration BEFORE any component initialization
	// Dependencies: None (this must happen first)
	// ============================================================================

	logger.Info("Phase 0: Loading configuration...")
	cfg, err := v.loadConfig()
	// Fail-fast: Configuration loading must succeed - do not continue with invalid config
	if err != nil {
		return fmt.Errorf("fail-fast: configuration loading failed: %w", err)
	}

	// Fail-fast: Config cannot be nil after successful load
	if cfg == nil {
		return fmt.Errorf("fail-fast: configuration is nil after successful load")
	}

	// Now switch to logger with configured timezone
	logger = newLoggerWithConfig(cfg)
	v.cfg = cfg

	logger.Info(fmt.Sprintf("Configuration loaded successfully from: %s", cfg.GetSource()))
	// Log configuration summary
	logger.Info(fmt.Sprintf("Service: %s:%d", cfg.Service.Name, cfg.Service.Port))
	logger.Info(fmt.Sprintf("Server: %s (maxCCU=%d, utilization=%d%%)", cfg.Server.Addr, cfg.Server.MaxCCU, cfg.Server.UtilizationPercent))
	logger.Info(fmt.Sprintf("Workflow: enabled=%v, id=%s", cfg.Workflow.Enabled, cfg.Workflow.ID))
	logger.Info(fmt.Sprintf("AI: provider=%s, model=%s, testMode=%v", cfg.AI.Provider, cfg.AI.Model, cfg.AI.TestMode))
	// Get timezone with fallback to UTC if not configured
	timezone := cfg.Logger.Timezone
	if timezone == "" {
		timezone = "UTC"
		logger.Info("Logger timezone not configured, using default: UTC")
	} else {
		logger.Info(fmt.Sprintf("Logger: timezone=%s", timezone))
	}

	// Set timezone in global context for application-wide access
	core.SetTimezone(ctx, timezone)
	logger.Info(fmt.Sprintf("Timezone set in global context: %s", timezone))

	// Build legacy properties map for backward compatibility
	v.properties = make(map[string]string)
	v.buildPropertiesMap()

	// ============================================================================
	// Phase 1: Core Initialization
	// ============================================================================
	// Purpose: Setup base verticle infrastructure and context
	// Dependencies: Phase 0 (config loaded)
	// ============================================================================

	// Setup base verticle event loop (must be called first)
	if err := v.BaseVerticle.Start(ctx); err != nil {
		return err
	}

	logger.Info("FlowListenerVerticle Started")

	// Store context references for use in other phases
	v.ctx = ctx
	v.bus = ctx.EventBus()
	gocmd := ctx.GoCMD()

	// ============================================================================
	// Phase 3: Workflow Engine Setup
	// ============================================================================
	// Purpose: Initialize workflow-related components
	// Dependencies: Phase 2 (properties must be loaded first)
	// ============================================================================

	logger.Info("Phase 3: Setting up workflow engine...")
	if v.wfVerticle != nil {
		// Register manual node handler (passes data through unchanged)
		// This handler is required for workflows that start with "manual" nodes
		v.wfVerticle.Engine().RegisterNodeHandler(workflow.NodeTypeManual, func(ctx context.Context, input *workflow.NodeInput) (*workflow.NodeOutput, error) {
			return &workflow.NodeOutput{Data: input.Data}, nil
		})

		// Register workflows in background to avoid blocking Start()
		// These are non-critical for server startup and can complete asynchronously
		go func() {
			v.registerDynamicContentWorkflow()
			v.registerAIChatWorkflow()
			logger.Info("Phase 3: Workflow engine setup complete (background)")
		}()
		logger.Info("Phase 3: Workflow engine setup initiated (async)")
	} else {
		logger.Info("Phase 3: Workflow verticle not available, skipping workflow setup")
	}

	// ============================================================================
	// Phase 4: HTTP Server Creation
	// ============================================================================
	// Purpose: Create HTTP server infrastructure
	// Dependencies: Phase 0 (config loaded), Phase 1 (GoCMD needed to create server)
	// ============================================================================

	logger.Info("Phase 4: Creating HTTP server...")

	// Fail-fast: Config must be loaded before server creation
	if v.cfg == nil {
		return fmt.Errorf("fail-fast: configuration not loaded - cannot create server")
	}

	// Fail-fast: Server address cannot be empty
	if v.cfg.Server.Addr == "" {
		return fmt.Errorf("fail-fast: server address cannot be empty")
	}

	// Fail-fast: MaxCCU must be positive
	if v.cfg.Server.MaxCCU <= 0 {
		return fmt.Errorf("fail-fast: server maxCCU must be positive, got %d", v.cfg.Server.MaxCCU)
	}

	// Fail-fast: UtilizationPercent must be in valid range
	if v.cfg.Server.UtilizationPercent < 1 || v.cfg.Server.UtilizationPercent > 100 {
		return fmt.Errorf("fail-fast: server utilizationPercent must be between 1 and 100, got %d", v.cfg.Server.UtilizationPercent)
	}

	// Set server address from config
	v.addr = v.cfg.Server.Addr

	// Create FastHTTPServer instance using config values
	serverCfg := web.CCUBasedConfigWithUtilization(
		v.cfg.Server.Addr,
		v.cfg.Server.MaxCCU,
		v.cfg.Server.UtilizationPercent,
	)
	// Override timeouts and buffer sizes from config
	serverCfg.ReadTimeout = v.cfg.Server.ReadTimeout
	serverCfg.WriteTimeout = v.cfg.Server.WriteTimeout
	serverCfg.MaxConns = v.cfg.Server.MaxConns
	serverCfg.ReadBufferSize = v.cfg.Server.ReadBufferSize
	serverCfg.WriteBufferSize = v.cfg.Server.WriteBufferSize

	v.server = web.NewFastHTTPServer(gocmd, serverCfg)
	logger.Info(fmt.Sprintf("Server configured: addr=%s, maxCCU=%d, utilization=%d%%, workers=%d, queue=%d",
		serverCfg.Addr, v.cfg.Server.MaxCCU, v.cfg.Server.UtilizationPercent, serverCfg.Workers, serverCfg.MaxQueue))

	// Get router from server (required before registering routes)
	v.router = v.server.FastRouter()
	logger.Info(fmt.Sprintf("Phase 4: HTTP server created on %s", v.addr))

	// ============================================================================
	// Phase 5: Route Registration
	// ============================================================================
	// Purpose: Register all HTTP routes and endpoints
	// Dependencies: Phase 4 (router must be initialized)
	// ============================================================================

	logger.Info("Phase 5: Registering routes...")

	// Register API endpoints (requires router from Phase 4)
	if v.wfVerticle != nil {
		v.registerChatAPIEndpoints()
	}

	// Register template-based routes (also requires router)
	// Do initial template load synchronously (must complete before server starts)
	v.reloadTemplates()
	logger.Info("Phase 5: Routes registered")

	// ============================================================================
	// Phase 6: Background Services
	// ============================================================================
	// Purpose: Start background tasks that don't block initialization
	// Dependencies: Phase 4 (file watcher may need router, but runs in background)
	// ============================================================================

	logger.Info("Phase 6: Starting background services...")

	// Start file watcher for hot reload (runs in separate goroutine)
	go v.watchFiles(ctx.Context())
	logger.Info("Phase 6: Background services started")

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

	// ============================================================================
	// Phase 7: Server Startup
	// ============================================================================
	// Purpose: Start the HTTP server to accept connections
	// Dependencies: Phase 5 (all routes must be registered before accepting requests)
	// ============================================================================

	logger.Info("Phase 7: Starting HTTP server...")
	logger.Info("FlowListenerVerticle ready - listening to events")

	// Start HTTP server in goroutine (non-blocking)
	// This allows Start() to return immediately so deployment can complete
	serverStarted := make(chan bool, 1)
	go func() {
		serverStarted <- true
		if err := v.server.Start(); err != nil {
			logger.Error("HTTP server failed to start:", err)
		}
	}()

	// Wait briefly to ensure server startup is initiated
	select {
	case <-serverStarted:
		logger.Info("Phase 7: HTTP server startup initiated")
	case <-time.After(100 * time.Millisecond):
		logger.Info("Phase 7: HTTP server startup initiated (timeout)")
	}

	return nil
}

func (v *FlowListenerVerticle) Stop(ctx core.FluxorContext) error {
	logger := newLoggerWithConfig(v.cfg)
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
	app, err := entrypoint.NewMainVerticleWithOptions("config.json", entrypoint.MainVerticleOptions{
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

	// Deploy WorkflowVerticle
	logger.Info("Deploying WorkflowVerticle...")
	wfVerticle := workflow.NewWorkflowVerticle(&workflow.WorkflowVerticleConfig{
		HTTPAddr: "", // No HTTP server needed, we'll use it programmatically
	})
	_, err = app.DeployVerticle(wfVerticle)
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to deploy WorkflowVerticle: %v", err))
		os.Exit(1)
	}
	logger.Info("WorkflowVerticle deployed successfully")

	// Deploy FlowListenerVerticle
	logger.Info("Deploying FlowListenerVerticle...")
	_, err = app.DeployVerticle(NewFlowListenerVerticle(wfVerticle))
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
