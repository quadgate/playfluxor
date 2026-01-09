package notionv1

import (
	"context"
	"sync"

	"github.com/fluxorio/fluxor/pkg/connectors"
	"github.com/fluxorio/fluxor/pkg/core"
)

// NotionV1Component provides a minimal Notion connector implementation scaffold.
// Kept as "v1" to avoid clashing with the upstream notion connector.
type NotionV1Component struct {
	*core.BaseComponent
	config  Config
	mu      sync.RWMutex
	started bool
}

// NewNotionV1Component creates a new Notion v1 connector component.
func NewNotionV1Component(config Config) *NotionV1Component {
	return &NotionV1Component{
		BaseComponent: core.NewBaseComponent("notionv1"),
		config:        config,
	}
}

func (c *NotionV1Component) Start(ctx core.FluxorContext) error {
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

func (c *NotionV1Component) Stop(ctx core.FluxorContext) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.started {
		return nil
	}
	c.started = false
	return nil
}

func (c *NotionV1Component) IsStarted() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.started
}

func (c *NotionV1Component) Name() string { return "notionv1" }

func (c *NotionV1Component) Type() connectors.ConnectorType { return connectors.TypeProductivity }

func (c *NotionV1Component) Version() string { return "0.1.0" }

func (c *NotionV1Component) IsHealthy(_ context.Context) (bool, error) {
	if !c.IsStarted() {
		return false, &core.EventBusError{Code: "NOT_STARTED", Message: "Notion v1 component is not started"}
	}
	return true, nil
}

func (c *NotionV1Component) GetMetadata() connectors.ConnectorMetadata {
	return connectors.ConnectorMetadata{
		Name:        "notionv1",
		DisplayName: "Notion (v1 scaffold)",
		Description: "Notion connector scaffold (legacy/dev version)",
		Version:     c.Version(),
		Type:        connectors.TypeProductivity,
		Author:      "Fluxor Team",
		DocsURL:     "https://github.com/fluxorio/fluxor/tree/main/pkg/connectors/notionv1",
		Capabilities: []connectors.Capability{
			{Name: "read", Description: "Read databases and pages", Enabled: true},
			{Name: "write", Description: "Create/update pages and blocks", Enabled: false},
		},
		AuthMethods: []string{"token"},
		Tags:        []string{"productivity", "notes", "knowledge-base", "legacy"},
	}
}

