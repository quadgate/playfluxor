package trellov1

import (
	"context"
	"sync"

	"github.com/fluxorio/fluxor/pkg/connectors"
	"github.com/fluxorio/fluxor/pkg/core"
)

// TrelloV1Component provides a minimal Trello connector implementation scaffold.
// Kept as "v1" to avoid clashing with the upstream trello connector.
type TrelloV1Component struct {
	*core.BaseComponent
	config  Config
	mu      sync.RWMutex
	started bool
}

// NewTrelloV1Component creates a new Trello v1 connector component.
func NewTrelloV1Component(config Config) *TrelloV1Component {
	return &TrelloV1Component{
		BaseComponent: core.NewBaseComponent("trellov1"),
		config:        config,
	}
}

func (c *TrelloV1Component) Start(ctx core.FluxorContext) error {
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

func (c *TrelloV1Component) Stop(ctx core.FluxorContext) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.started {
		return nil
	}
	c.started = false
	return nil
}

func (c *TrelloV1Component) IsStarted() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.started
}

func (c *TrelloV1Component) Name() string { return "trellov1" }

func (c *TrelloV1Component) Type() connectors.ConnectorType { return connectors.TypeProductivity }

func (c *TrelloV1Component) Version() string { return "0.1.0" }

func (c *TrelloV1Component) IsHealthy(_ context.Context) (bool, error) {
	if !c.IsStarted() {
		return false, &core.EventBusError{Code: "NOT_STARTED", Message: "Trello v1 component is not started"}
	}
	return true, nil
}

func (c *TrelloV1Component) GetMetadata() connectors.ConnectorMetadata {
	return connectors.ConnectorMetadata{
		Name:        "trellov1",
		DisplayName: "Trello (v1 scaffold)",
		Description: "Trello connector scaffold (legacy/dev version)",
		Version:     c.Version(),
		Type:        connectors.TypeProductivity,
		Author:      "Fluxor Team",
		DocsURL:     "https://github.com/fluxorio/fluxor/tree/main/pkg/connectors/trellov1",
		Capabilities: []connectors.Capability{
			{Name: "read", Description: "Read boards, lists, and cards", Enabled: true},
			{Name: "write", Description: "Create/update cards and lists", Enabled: false},
		},
		AuthMethods: []string{"api_key"},
		Tags:        []string{"productivity", "kanban", "project-management", "legacy"},
	}
}

