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
	"github.com/fluxorio/fluxor/pkg/workflow"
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
	mu             sync.RWMutex               // Protect templates and routes
	cachedData     map[string]interface{}     // Cached template data
	cachedDataTime time.Time                  // When cached data was built
	dataMu         sync.RWMutex               // Protect cached data
	etags          map[string]string          // ETag cache: route -> etag
	wfVerticle     *workflow.WorkflowVerticle // Workflow verticle for dynamic content
	ctx            core.FluxorContext         // Store context for workflow execution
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
		properties:   make(map[string]string),
		templates:    make(map[string]*template.Template),
		fileModTimes: make(map[string]time.Time),
		htmlDir:      htmlDir,
		etags:        make(map[string]string),
		wfVerticle:   wfVerticle,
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
	logger := core.NewDefaultLogger()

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
func (v *FlowListenerVerticle) registerAIChatWorkflow() {
	logger := core.NewDefaultLogger()

	// Get AI provider from properties (default to "openai")
	aiProvider := v.properties["ai.provider"]
	if aiProvider == "" {
		aiProvider = "openai"
	}

	// Check for test mode
	testMode := v.properties["ai.testMode"]
	isTestMode := testMode == "true" || aiProvider == "test"

	aiModel := v.properties["ai.model"]
	if aiModel == "" {
		if aiProvider == "openai" || aiProvider == "test" {
			aiModel = "gpt-3.5-turbo"
		} else {
			aiModel = "gpt-4"
		}
	}

	// Get API key from properties or environment variable
	aiApiKey := v.properties["ai.apiKey"]
	if aiApiKey == "" {
		// Try environment variable based on provider
		if aiProvider == "cursor" {
			aiApiKey = os.Getenv("CURSOR_API_KEY")
			if aiApiKey == "" {
				aiApiKey = os.Getenv("OPENAI_API_KEY") // Fallback for OpenAI-compatible
			}
		} else if aiProvider == "openai" {
			aiApiKey = os.Getenv("OPENAI_API_KEY")
		}
	}

	if aiApiKey == "" && aiProvider == "cursor" {
		logger.Error("Cursor API key not found. Please set ai.apiKey in application.properties or CURSOR_API_KEY environment variable")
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
		// Allow override via properties
		baseURL := v.properties["ai.baseURL"]
		if baseURL != "" {
			aiConfig["baseURL"] = baseURL
		} else {
			// Cursor typically uses OpenAI-compatible API at OpenAI's endpoint
			// But with a Cursor API key, we may need to use a different endpoint
			// Try OpenAI endpoint first (if key format allows)
			aiConfig["baseURL"] = "https://api.openai.com/v1"
		}
	}

	var wf *workflow.WorkflowDefinition

	if isTestMode {
		// Register test function for mock responses
		v.wfVerticle.RegisterFunction("testAIChat", func(data interface{}) (interface{}, error) {
			input, ok := data.(map[string]interface{})
			if !ok {
				return map[string]interface{}{"response": "Invalid input"}, nil
			}

			message, _ := input["message"].(string)
			if message == "" {
				return map[string]interface{}{"response": "Hello! I'm a test AI assistant. Please provide a message."}, nil
			}

			// Return mock response based on input
			mockResponse := fmt.Sprintf("[TEST MODE] I received your message: \"%s\". This is a mock AI response for internal testing. The message was %d characters long.",
				message, len(message))

			return map[string]interface{}{
				"response": mockResponse,
				"testMode": true,
				"provider": "test",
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
			logger.Info(fmt.Sprintf("AI chat workflow registered successfully (TEST MODE - mock responses enabled, provider: %s, model: %s)", aiProvider, aiModel))
		} else if aiApiKey != "" {
			logger.Info(fmt.Sprintf("AI chat workflow registered successfully (provider: %s, model: %s, API key configured)", aiProvider, aiModel))
		} else {
			logger.Info(fmt.Sprintf("AI chat workflow registered successfully (provider: %s, model: %s, using env var for API key)", aiProvider, aiModel))
		}
	}
}

// registerChatAPIEndpoints registers API endpoints for AI chat
func (v *FlowListenerVerticle) registerChatAPIEndpoints() {
	logger := core.NewDefaultLogger()

	// Register /api/chat endpoint
	v.router.POSTFast("/api/chat", func(c *web.FastRequestContext) error {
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
	})

	logger.Info("AI chat API endpoint registered at /api/chat")
}

// executeWorkflow executes a workflow and returns the result
func (v *FlowListenerVerticle) executeWorkflow(workflowID string, input interface{}, timeout time.Duration) map[string]interface{} {
	result := make(map[string]interface{})
	result["status"] = "pending"
	result["result"] = nil
	result["error"] = nil

	if v.wfVerticle == nil || v.ctx == nil {
		result["status"] = "error"
		result["error"] = "Workflow verticle not available"
		return result
	}

	// Check if workflow is enabled
	if enabled, ok := v.properties["workflow.enabled"]; ok && enabled != "true" {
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

		// Execute workflow (not cached, always fresh)
		v.executeWorkflowForTemplate(data)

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
func (v *FlowListenerVerticle) executeWorkflowForTemplate(data map[string]interface{}) {
	// Get workflow configuration from properties
	workflowID := v.properties["workflow.id"]
	if workflowID == "" {
		workflowID = "dynamic-content" // Default workflow ID
	}

	// Get timeout from properties
	timeoutStr := v.properties["workflow.timeout"]
	if timeoutStr == "" {
		timeoutStr = "2s" // Default 2 seconds
	}
	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil {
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

	v.ctx = ctx
	v.bus = ctx.EventBus()
	gocmd := ctx.GoCMD()

	// Load properties file FIRST (before registering workflows that depend on properties)
	if err := v.loadProperties("application.properties"); err != nil {
		logger.Error("Failed to load properties file:", err)
		// Continue with empty properties
	} else {
		logger.Info("Properties file loaded successfully")
	}

	// Register workflow if workflow verticle is available (after properties are loaded)
	if v.wfVerticle != nil {
		// Register manual node handler (passes data through)
		v.wfVerticle.Engine().RegisterNodeHandler(workflow.NodeTypeManual, func(ctx context.Context, input *workflow.NodeInput) (*workflow.NodeOutput, error) {
			return &workflow.NodeOutput{Data: input.Data}, nil
		})
		v.registerDynamicContentWorkflow()
		v.registerAIChatWorkflow()
	}

	// Setup HTTP server address - hardcode port :8083
	v.addr = ":8083"

	// Create FastHTTPServer using context's GoCMD
	logger.Info("Setting up HTTP server on:", v.addr)
	cfg := web.DefaultFastHTTPServerConfig(v.addr)
	v.server = web.NewFastHTTPServer(gocmd, cfg)

	// Setup routes on the server's router
	v.router = v.server.FastRouter()

	// Register chat API endpoints (must be after router is initialized)
	if v.wfVerticle != nil {
		v.registerChatAPIEndpoints()
	}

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
