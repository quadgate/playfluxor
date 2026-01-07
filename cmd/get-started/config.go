package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// ============================================================================
// Configuration
// ============================================================================

// AppConfig holds application configuration
type AppConfig struct {
	Server  ServerConfig  `json:"server"`
	TLS     TLSConfig     `json:"tls"`
	Metrics MetricsConfig `json:"metrics"`
	Service ServiceConfig `json:"service"`
}

// ServerConfig configures the HTTP/HTTPS server
type ServerConfig struct {
	// ConfigMode: "default", "high-throughput", "custom", "target-rps"
	// - "default": Use DefaultFastHTTPServerConfig (100 workers, 10k queue)
	// - "high-throughput": Use HighThroughputIOBoundConfig (2000 workers, 50k queue)
	// - "target-rps": Use HighThroughputIOBoundConfigWithTargetRPS (calculate from TargetRPS and AvgLatencyMs)
	// - "custom": Use values from config file
	ConfigMode          string `json:"configMode"`          // Configuration mode
	TargetRPS          int    `json:"targetRPS"`           // Target RPS (for target-rps mode)
	AvgLatencyMs       int    `json:"avgLatencyMs"`        // Average latency in ms (for target-rps mode)
	Addr               string `json:"addr"`                // Server address (e.g., ":443")
	MaxCCU             int    `json:"maxCCU"`               // Maximum concurrent users
	UtilizationPercent int    `json:"utilizationPercent"`   // Target utilization (67% recommended)
	Workers            int    `json:"workers"`              // Number of worker goroutines (for custom mode)
	MaxQueue           int    `json:"maxQueue"`             // Maximum queue size (for custom mode)
	ReadTimeoutSec     int    `json:"readTimeoutSec"`       // Read timeout in seconds
	WriteTimeoutSec    int    `json:"writeTimeoutSec"`      // Write timeout in seconds
	MaxConns           int    `json:"maxConns"`              // Maximum connections
	ReadBufferSize     int    `json:"readBufferSize"`       // Read buffer size
	WriteBufferSize    int    `json:"writeBufferSize"`      // Write buffer size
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
			Name:    "get-started",
			Version: "1.0.0",
		},
	}
}

// LoadConfig loads configuration from file or returns defaults
func LoadConfig(path string) (*AppConfig, error) {
	cfg := DefaultConfig()

	if path == "" {
		return cfg, nil
	}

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
