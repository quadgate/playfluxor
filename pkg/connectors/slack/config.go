package slack

import (
	"os"
	"time"

	"github.com/fluxorio/fluxor/pkg/config"
)

// Config represents Slack connector configuration.
// Uses environment variables: SLACK_BOT_TOKEN, SLACK_APP_TOKEN.
type Config struct {
	config.BaseConfig

	// BotToken is the Slack bot token (required).
	BotToken string `json:"botToken" env:"SLACK_BOT_TOKEN" description:"Slack bot token (xoxb-...)"`

	// AppToken is the Slack app-level token (optional; used for Socket Mode).
	AppToken string `json:"appToken" env:"SLACK_APP_TOKEN" description:"Slack app token (xapp-...)"`

	// Timeout for Slack API calls (default: 30s).
	Timeout string `json:"timeout" env:"SLACK_TIMEOUT" default:"30s" description:"Timeout for Slack API calls"`
}

// DefaultConfig returns a default Slack configuration with BaseConfig initialized.
func DefaultConfig() Config {
	return Config{
		BaseConfig: *config.NewBaseConfig(),
		BotToken:   os.Getenv("SLACK_BOT_TOKEN"),
		AppToken:   os.Getenv("SLACK_APP_TOKEN"),
		Timeout:    "30s",
	}
}

// Validate validates the configuration (fail-fast).
func (c *Config) Validate() error {
	// Validate BaseConfig validators (if any).
	for _, validator := range c.BaseConfig.GetValidators() {
		if err := validator.Validate(c); err != nil {
			return &ConfigError{Code: "BASE_CONFIG_VALIDATION", Message: err.Error()}
		}
	}

	if c.BotToken == "" {
		c.BotToken = os.Getenv("SLACK_BOT_TOKEN")
		if c.BotToken == "" {
			return &ConfigError{Code: "MISSING_BOT_TOKEN", Message: "Slack bot token is required (set botToken or SLACK_BOT_TOKEN)"}
		}
	}

	if c.Timeout == "" {
		c.Timeout = "30s"
	}
	_ = c.GetTimeout() // ensures timeout parses; fallback handled inside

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

func (e *ConfigError) Error() string {
	return e.Message
}

