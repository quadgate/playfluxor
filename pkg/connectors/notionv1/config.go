package notionv1

import (
	"os"
	"time"

	"github.com/fluxorio/fluxor/pkg/config"
)

// Config represents Notion connector configuration (v1 scaffold).
// Uses environment variables: NOTION_TOKEN.
type Config struct {
	config.BaseConfig

	// Token is the Notion integration token (required).
	Token string `json:"token" env:"NOTION_TOKEN" description:"Notion integration token"`

	// Timeout for Notion API calls (default: 30s).
	Timeout string `json:"timeout" env:"NOTION_TIMEOUT" default:"30s" description:"Timeout for Notion API calls"`
}

// DefaultConfig returns a default Notion configuration with BaseConfig initialized.
func DefaultConfig() Config {
	return Config{
		BaseConfig: *config.NewBaseConfig(),
		Token:      os.Getenv("NOTION_TOKEN"),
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
		c.Token = os.Getenv("NOTION_TOKEN")
		if c.Token == "" {
			return &ConfigError{Code: "MISSING_TOKEN", Message: "Notion token is required (set token or NOTION_TOKEN)"}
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

