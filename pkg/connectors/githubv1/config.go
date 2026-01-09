package githubv1

import (
	"os"
	"time"

	"github.com/fluxorio/fluxor/pkg/config"
)

// Config represents GitHub connector configuration (v1 scaffold).
// Uses environment variables: GITHUB_TOKEN, GITHUB_BASE_URL.
type Config struct {
	config.BaseConfig

	// Token is a GitHub personal access token or GitHub App installation token (required).
	Token string `json:"token" env:"GITHUB_TOKEN" description:"GitHub token"`

	// BaseURL is the GitHub API base URL (default: https://api.github.com).
	BaseURL string `json:"baseUrl" env:"GITHUB_BASE_URL" default:"https://api.github.com" description:"GitHub API base URL"`

	// Timeout for GitHub API calls (default: 30s).
	Timeout string `json:"timeout" env:"GITHUB_TIMEOUT" default:"30s" description:"Timeout for GitHub API calls"`
}

// DefaultConfig returns a default GitHub configuration with BaseConfig initialized.
func DefaultConfig() Config {
	baseURL := os.Getenv("GITHUB_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.github.com"
	}
	return Config{
		BaseConfig: *config.NewBaseConfig(),
		Token:      os.Getenv("GITHUB_TOKEN"),
		BaseURL:    baseURL,
		Timeout:    "30s",
	}
}

// Validate validates the configuration (fail-fast).
func (c *Config) Validate() error {
	for _, validator := range c.BaseConfig.GetValidators() {
		if err := validator.Validate(c); err != nil {
			return &ConfigError{Code: "BASE_CONFIG_VALIDATION", Message: err.Error()}
		}
	}

	if c.Token == "" {
		c.Token = os.Getenv("GITHUB_TOKEN")
		if c.Token == "" {
			return &ConfigError{Code: "MISSING_TOKEN", Message: "GitHub token is required (set token or GITHUB_TOKEN)"}
		}
	}

	if c.BaseURL == "" {
		c.BaseURL = os.Getenv("GITHUB_BASE_URL")
		if c.BaseURL == "" {
			c.BaseURL = "https://api.github.com"
		}
	}

	if c.Timeout == "" {
		c.Timeout = "30s"
	}
	_ = c.GetTimeout()

	return nil
}

// GetTimeout returns the timeout duration.
func (c *Config) GetTimeout() time.Duration {
	if c.Timeout == "" {
		return 30 * time.Second
	}
	d, err := time.ParseDuration(c.Timeout)
	if err != nil {
		return 30 * time.Second
	}
	return d
}

// ConfigError represents a configuration error.
type ConfigError struct {
	Code    string
	Message string
}

func (e *ConfigError) Error() string { return e.Message }

