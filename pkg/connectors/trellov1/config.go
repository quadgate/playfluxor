package trellov1

import (
	"os"
	"time"

	"github.com/fluxorio/fluxor/pkg/config"
)

// Config represents Trello connector configuration (v1 scaffold).
// Uses environment variables: TRELLO_API_KEY, TRELLO_TOKEN.
type Config struct {
	config.BaseConfig

	// APIKey is the Trello API key (required).
	APIKey string `json:"apiKey" env:"TRELLO_API_KEY" description:"Trello API key"`

	// Token is the Trello API token (required).
	Token string `json:"token" env:"TRELLO_TOKEN" description:"Trello API token"`

	// Timeout for Trello API calls (default: 30s).
	Timeout string `json:"timeout" env:"TRELLO_TIMEOUT" default:"30s" description:"Timeout for Trello API calls"`
}

// DefaultConfig returns a default Trello configuration with BaseConfig initialized.
func DefaultConfig() Config {
	return Config{
		BaseConfig: *config.NewBaseConfig(),
		APIKey:     os.Getenv("TRELLO_API_KEY"),
		Token:      os.Getenv("TRELLO_TOKEN"),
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

	if c.APIKey == "" {
		c.APIKey = os.Getenv("TRELLO_API_KEY")
		if c.APIKey == "" {
			return &ConfigError{Code: "MISSING_API_KEY", Message: "Trello API key is required (set apiKey or TRELLO_API_KEY)"}
		}
	}
	if c.Token == "" {
		c.Token = os.Getenv("TRELLO_TOKEN")
		if c.Token == "" {
			return &ConfigError{Code: "MISSING_TOKEN", Message: "Trello token is required (set token or TRELLO_TOKEN)"}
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

