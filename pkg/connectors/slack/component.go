package slack

import (
	"context"
	"sync"

	"github.com/fluxorio/fluxor/pkg/connectors"
	"github.com/fluxorio/fluxor/pkg/core"
)

// SlackComponent provides a minimal Slack connector implementation.
// This is a scaffold that follows connectors.Connector, similar to Airtable.
type SlackComponent struct {
	*core.BaseComponent
	config  Config
	mu      sync.RWMutex
	started bool
}

// NewSlackComponent creates a new Slack connector component.
func NewSlackComponent(config Config) *SlackComponent {
	return &SlackComponent{
		BaseComponent: core.NewBaseComponent("slack"),
		config:        config,
	}
}

func (c *SlackComponent) Start(ctx core.FluxorContext) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return &core.EventBusError{Code: "ALREADY_STARTED", Message: "component already started"}
	}
	if ctx == nil {
		return &core.EventBusError{Code: "INVALID_INPUT", Message: "FluxorContext cannot be nil"}
	}
	if err := c.config.Validate(); err != nil {
		return &core.EventBusError{Code: "CONFIG_VALIDATION_ERROR", Message: err.Error()}
	}

	c.started = true
	return nil
}

func (c *SlackComponent) Stop(ctx core.FluxorContext) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.started {
		return nil
	}
	c.started = false
	return nil
}

func (c *SlackComponent) IsStarted() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.started
}

func (c *SlackComponent) Name() string { return "slack" }

func (c *SlackComponent) Type() connectors.ConnectorType { return connectors.TypeProductivity }

func (c *SlackComponent) Version() string { return "0.1.0" }

func (c *SlackComponent) IsHealthy(_ context.Context) (bool, error) {
	if !c.IsStarted() {
		return false, &core.EventBusError{Code: "NOT_STARTED", Message: "Slack component is not started"}
	}
	return true, nil
}

func (c *SlackComponent) GetMetadata() connectors.ConnectorMetadata {
	return connectors.ConnectorMetadata{
		Name:        "slack",
		DisplayName: "Slack",
		Description: "Slack connector scaffold (events, messaging, and workspace automation)",
		Version:     c.Version(),
		Type:        connectors.TypeProductivity,
		Author:      "Fluxor Team",
		DocsURL:     "https://github.com/fluxorio/fluxor/tree/main/pkg/connectors/slack",
		Capabilities: []connectors.Capability{
			{Name: "read", Description: "Read Slack entities (channels, users, messages)", Enabled: true},
			{Name: "write", Description: "Post messages and manage workspace resources", Enabled: false},
			{Name: "stream", Description: "Subscribe to Slack events (RTM/Socket Mode)", Enabled: false},
		},
		AuthMethods: []string{"bot_token", "oauth"},
		Tags:        []string{"productivity", "messaging", "chat"},
	}
}

