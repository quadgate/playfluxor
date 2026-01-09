package notion

import (
	"context"
	"sync"

	"github.com/fluxorio/fluxor/pkg/connectors"
	"github.com/fluxorio/fluxor/pkg/core"
)

// NotionComponent provides a minimal Notion connector implementation scaffold.
type NotionComponent struct {
	*core.BaseComponent
	config  Config
	mu      sync.RWMutex
	started bool
}

// NewNotionComponent creates a new Notion connector component.
func NewNotionComponent(config Config) *NotionComponent {
	return &NotionComponent{
		BaseComponent: core.NewBaseComponent("notion"),
		config:        config,
	}
}

func (c *NotionComponent) Start(ctx core.FluxorContext) error {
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

func (c *NotionComponent) Stop(ctx core.FluxorContext) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.started {
		return nil
	}
	c.started = false
	return nil
}

func (c *NotionComponent) IsStarted() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.started
}

func (c *NotionComponent) Name() string { return "notion" }

func (c *NotionComponent) Type() connectors.ConnectorType { return connectors.TypeProductivity }

func (c *NotionComponent) Version() string { return "0.1.0" }

func (c *NotionComponent) IsHealthy(_ context.Context) (bool, error) {
	if !c.IsStarted() {
		return false, &core.EventBusError{Code: "NOT_STARTED", Message: "Notion component is not started"}
	}
	return true, nil
}

func (c *NotionComponent) GetMetadata() connectors.ConnectorMetadata {
	return connectors.ConnectorMetadata{
		Name:        "notion",
		DisplayName: "Notion",
		Description: "Notion connector scaffold (databases, pages, blocks)",
		Version:     c.Version(),
		Type:        connectors.TypeProductivity,
		Author:      "Fluxor Team",
		DocsURL:     "https://github.com/fluxorio/fluxor/tree/main/pkg/connectors/notion",
		Capabilities: []connectors.Capability{
			{Name: "read", Description: "Read databases and pages", Enabled: true},
			{Name: "write", Description: "Create/update pages and blocks", Enabled: false},
		},
		AuthMethods: []string{"token"},
		Tags:        []string{"productivity", "notes", "knowledge-base"},
	}
}

