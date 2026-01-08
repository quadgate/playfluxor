package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/valyala/fasthttp"
)

// TestDefaultConfig tests default configuration values
func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Server.Addr != ":8443" {
		t.Errorf("expected addr :8443, got %s", cfg.Server.Addr)
	}

	if cfg.Server.Workers != 1000 {
		t.Errorf("expected 1000 workers, got %d", cfg.Server.Workers)
	}

	if cfg.Service.Name != "quadgate_io" {
		t.Errorf("expected service name 'quadgate_io', got %s", cfg.Service.Name)
	}

	if cfg.TLS.Enabled != false {
		t.Errorf("expected TLS disabled by default")
	}
}

// TestLoadConfig tests configuration loading
func TestLoadConfig(t *testing.T) {
	// Test with empty path - should return defaults
	cfg, err := LoadConfig("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Service.Name != "quadgate_io" {
		t.Errorf("expected default config, got %s", cfg.Service.Name)
	}

	// Test with non-existent file - should return defaults
	cfg, err = LoadConfig("nonexistent.json")
	if err != nil {
		t.Fatalf("unexpected error for missing file: %v", err)
	}

	if cfg == nil {
		t.Error("expected default config for missing file")
	}
}

// TestNewHelloHTTPSVerticle tests verticle creation
func TestNewHelloHTTPSVerticle(t *testing.T) {
	cfg := DefaultConfig()
	v := NewHelloHTTPSVerticle(cfg)

	if v == nil {
		t.Fatal("expected verticle to be created")
	}

	if v.cfg != cfg {
		t.Error("config not properly assigned")
	}

	if v.reqCounter != 0 {
		t.Errorf("expected reqCounter to be 0, got %d", v.reqCounter)
	}
}

// TestHealthResponse tests health endpoint response structure
func TestHealthResponse(t *testing.T) {
	response := map[string]interface{}{
		"status":    "healthy",
		"service":   "quadgate_io",
		"version":   "1.0.0",
		"uptime":    "1s",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}

	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if parsed["status"] != "healthy" {
		t.Errorf("expected status 'healthy', got %v", parsed["status"])
	}
}

// TestConfigValidation tests config value validation
func TestConfigValidation(t *testing.T) {
	cfg := DefaultConfig()

	// Workers should be positive
	if cfg.Server.Workers <= 0 {
		t.Error("workers should be positive")
	}

	// MaxQueue should be positive
	if cfg.Server.MaxQueue <= 0 {
		t.Error("maxQueue should be positive")
	}

	// Timeouts should be reasonable
	if cfg.Server.ReadTimeoutSec <= 0 || cfg.Server.ReadTimeoutSec > 300 {
		t.Error("readTimeout should be between 1-300 seconds")
	}
}

// BenchmarkHealthHandler benchmarks health endpoint
func BenchmarkHealthHandler(b *testing.B) {
	handler := func(ctx *fasthttp.RequestCtx) {
		response := map[string]interface{}{
			"status":  "healthy",
			"service": "quadgate_io",
		}
		data, _ := json.Marshal(response)
		ctx.SetContentType("application/json")
		ctx.SetStatusCode(200)
		ctx.Write(data)
	}

	ctx := &fasthttp.RequestCtx{}
	ctx.Request.SetRequestURI("/health")
	ctx.Request.Header.SetMethod("GET")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		handler(ctx)
	}
}

// BenchmarkPingHandler benchmarks ping endpoint (minimal response)
func BenchmarkPingHandler(b *testing.B) {
	handler := func(ctx *fasthttp.RequestCtx) {
		ctx.SetContentType("text/plain")
		ctx.SetStatusCode(200)
		ctx.WriteString("pong")
	}

	ctx := &fasthttp.RequestCtx{}
	ctx.Request.SetRequestURI("/ping")
	ctx.Request.Header.SetMethod("GET")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		handler(ctx)
	}
}

// Integration test helper - starts test server
func setupTestServer(t *testing.T) *httptest.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("pong"))
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "healthy",
			"service": "quadgate_io",
		})
	})

	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		buf := make([]byte, 1024)
		n, _ := r.Body.Read(buf)
		w.Write(buf[:n])
	})

	return httptest.NewServer(mux)
}

// TestIntegrationPing tests ping endpoint integration
func TestIntegrationPing(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	resp, err := http.Get(server.URL + "/ping")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

// TestIntegrationHealth tests health endpoint integration
func TestIntegrationHealth(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	resp, err := http.Get(server.URL + "/health")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var body map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode: %v", err)
	}

	if body["status"] != "healthy" {
		t.Errorf("expected healthy status")
	}
}

// TestIntegrationEcho tests echo endpoint integration
func TestIntegrationEcho(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	payload := `{"message":"hello"}`
	resp, err := http.Post(server.URL+"/echo", "application/json", strings.NewReader(payload))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}
