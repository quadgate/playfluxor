package slackv1

import (
	"context"
	"sync"

	"github.com/fluxorio/fluxor/pkg/connectors"
	"github.com/fluxorio/fluxor/pkg/core"
)

// SlackV1Component provides a minimal Slack connector implementation scaffold.
// Kept as "v1" to avoid clashing with the upstream slack connector.
type SlackV1Component struct {
	*core.BaseComponent
	config  Config
	mu      sync.RWMutex
	started bool
}

// NewSlackV1Component creates a new Slack v1 connector component.
func NewSlackV1Component(config Config) *SlackV1Component {
	return &SlackV1Component{
		BaseComponent: core.NewBaseComponent("slackv1"),
		config:        config,
	}
}

func (c *SlackV1Component) Start(ctx core.FluxorContext) error {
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

func (c *SlackV1Component) Stop(ctx core.FluxorContext) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.started {
		return nil
	}
	c.started = false
	return nil
}

func (c *SlackV1Component) IsStarted() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.started
}

func (c *SlackV1Component) Name() string { return "slackv1" }

func (c *SlackV1Component) Type() connectors.ConnectorType { return connectors.TypeProductivity }

func (c *SlackV1Component) Version() string { return "0.1.0" }

func (c *SlackV1Component) IsHealthy(_ context.Context) (bool, error) {
	if !c.IsStarted() {
		return false, &core.EventBusError{Code: "NOT_STARTED", Message: "Slack v1 component is not started"}
	}
	return true, nil
}

func (c *SlackV1Component) GetMetadata() connectors.ConnectorMetadata {
	return connectors.ConnectorMetadata{
		Name:        "slackv1",
		DisplayName: "Slack (v1 scaffold)",
		Description: "Slack connector scaffold (legacy/dev version)",
		Version:     c.Version(),
		Type:        connectors.TypeProductivity,
		Author:      "Fluxor Team",
		DocsURL:     "https://github.com/fluxorio/fluxor/tree/main/pkg/connectors/slackv1",
		Capabilities: []connectors.Capability{
			{Name: "read", Description: "Read Slack entities (channels, users, messages)", Enabled: true},
			{Name: "write", Description: "Post messages and manage workspace resources", Enabled: false},
			{Name: "stream", Description: "Subscribe to Slack events (RTM/Socket Mode)", Enabled: false},
		},
		AuthMethods: []string{"bot_token", "oauth"},
		Tags:        []string{"productivity", "messaging", "chat", "legacy"},
	}
}

