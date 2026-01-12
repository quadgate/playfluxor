package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ============================================================================
// Configuration
// ============================================================================

// AppConfig holds application configuration
type AppConfig struct {
	Server   ServerConfig   `json:"server"`
	TLS      TLSConfig      `json:"tls"`
	Metrics  MetricsConfig  `json:"metrics"`
	Service  ServiceConfig  `json:"service"`
	Dashboard DashboardConfig `json:"dashboard"`
}

// ServerConfig configures the HTTP/HTTPS server
type ServerConfig struct {
	// ConfigMode: "default", "high-throughput", "custom", "target-rps"
	// - "default": Use DefaultFastHTTPServerConfig (100 workers, 10k queue)
	// - "high-throughput": Use HighThroughputIOBoundConfig (2000 workers, 50k queue)
	// - "target-rps": Use HighThroughputIOBoundConfigWithTargetRPS (calculate from TargetRPS and AvgLatencyMs)
	// - "custom": Use values from config file
	ConfigMode         string `json:"configMode"`         // Configuration mode
	TargetRPS          int    `json:"targetRPS"`          // Target RPS (for target-rps mode)
	AvgLatencyMs       int    `json:"avgLatencyMs"`       // Average latency in ms (for target-rps mode)
	Addr               string `json:"addr"`               // Server address (e.g., ":443")
	MaxCCU             int    `json:"maxCCU"`             // Maximum concurrent users
	UtilizationPercent int    `json:"utilizationPercent"` // Target utilization (67% recommended)
	Workers            int    `json:"workers"`            // Number of worker goroutines (for custom mode)
	MaxQueue           int    `json:"maxQueue"`           // Maximum queue size (for custom mode)
	ReadTimeoutSec     int    `json:"readTimeoutSec"`     // Read timeout in seconds
	WriteTimeoutSec    int    `json:"writeTimeoutSec"`    // Write timeout in seconds
	MaxConns           int    `json:"maxConns"`           // Maximum connections
	ReadBufferSize     int    `json:"readBufferSize"`     // Read buffer size
	WriteBufferSize    int    `json:"writeBufferSize"`    // Write buffer size
}

// TLSConfig holds TLS configuration
type TLSConfig struct {
	Enabled  bool   `json:"enabled"`  // Enable TLS/HTTPS
	CertFile string `json:"certFile"` // Path to certificate file
	KeyFile  string `json:"keyFile"`  // Path to private key file
	CAFile   string `json:"caFile"`   // Path to CA certificate (optional)
	Domain   string `json:"domain"`   // Domain name (for logging)
}

// MetricsConfig configures metrics reporting
type MetricsConfig struct {
	Enabled     bool `json:"enabled"`     // Enable metrics endpoint
	IntervalSec int  `json:"intervalSec"` // Metrics reporting interval
}

// ServiceConfig holds service metadata
type ServiceConfig struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// DashboardConfig configures the dashboard
type DashboardConfig struct {
	Enabled bool   `json:"enabled"` // Enable dashboard
	Address string `json:"address"` // Dashboard server address (e.g., ":8080" or same as server)
	Prefix  string `json:"prefix"`  // Route prefix (e.g., "" or "/admin")
}

// DefaultConfig returns default configuration optimized for 50k+ RPS
func DefaultConfig() *AppConfig {
	return &AppConfig{
		Server: ServerConfig{
			Addr:               ":8443",
			MaxCCU:             100000,
			UtilizationPercent: 80,
			Workers:            1000,
			MaxQueue:           50000,
			ReadTimeoutSec:     10,
			WriteTimeoutSec:    10,
			MaxConns:           100000,
			ReadBufferSize:     8192,
			WriteBufferSize:    8192,
		},
		TLS: TLSConfig{
			Enabled:  false,
			CertFile: "certs/server.crt",
			KeyFile:  "certs/server.key",
			Domain:   "localhost",
		},
		Metrics: MetricsConfig{
			Enabled:     true,
			IntervalSec: 10,
		},
		Service: ServiceConfig{
			Name:    "quadgate_io",
			Version: "1.0.0",
		},
		Dashboard: DashboardConfig{
			Enabled: true,  // Enable dashboard by default
			Address: "",    // Use same address as server
			Prefix:  "",    // No prefix (routes at root)
		},
	}
}

// LoadConfig loads configuration from file or returns defaults
func LoadConfig(path string) (*AppConfig, error) {
	cfg := DefaultConfig()

	if path == "" {
		return cfg, nil
	}

	// Validate config file path to prevent directory traversal attacks
	if err := validateConfigPath(path); err != nil {
		return nil, fmt.Errorf("invalid config file path: %w", err)
	}

	// #nosec G304 -- path is validated by validateConfigPath() to prevent directory traversal attacks
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil // Use defaults if file doesn't exist
		}
		return nil, fmt.Errorf("fail-fast: failed to read config file: %w", err)
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("fail-fast: failed to parse config file: %w", err)
	}

	return cfg, nil
}

// validateConfigPath validates the config file path to prevent directory traversal attacks.
func validateConfigPath(path string) error {
	if path == "" {
		return fmt.Errorf("path cannot be empty")
	}

	// Check for directory traversal sequences in the original path
	if strings.Contains(path, "..") {
		return fmt.Errorf("path contains directory traversal sequence")
	}

	// Resolve absolute path to normalize it
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	// Clean the path to resolve any remaining ".." or "." components
	cleanPath := filepath.Clean(absPath)

	// After cleaning, if the path still contains "..", it indicates
	// an attempt to traverse outside the filesystem root
	if strings.Contains(cleanPath, "..") {
		return fmt.Errorf("path contains directory traversal sequence")
	}

	return nil
}
