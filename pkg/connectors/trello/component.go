package trello

import (
	"context"
	"sync"

	"github.com/fluxorio/fluxor/pkg/connectors"
	"github.com/fluxorio/fluxor/pkg/core"
)

// TrelloComponent provides a minimal Trello connector implementation scaffold.
type TrelloComponent struct {
	*core.BaseComponent
	config  Config
	mu      sync.RWMutex
	started bool
}

// NewTrelloComponent creates a new Trello connector component.
func NewTrelloComponent(config Config) *TrelloComponent {
	return &TrelloComponent{
		BaseComponent: core.NewBaseComponent("trello"),
		config:        config,
	}
}

func (c *TrelloComponent) Start(ctx core.FluxorContext) error {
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

func (c *TrelloComponent) Stop(ctx core.FluxorContext) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.started {
		return nil
	}
	c.started = false
	return nil
}

func (c *TrelloComponent) IsStarted() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.started
}

func (c *TrelloComponent) Name() string { return "trello" }

func (c *TrelloComponent) Type() connectors.ConnectorType { return connectors.TypeProductivity }

func (c *TrelloComponent) Version() string { return "0.1.0" }

func (c *TrelloComponent) IsHealthy(_ context.Context) (bool, error) {
	if !c.IsStarted() {
		return false, &core.EventBusError{Code: "NOT_STARTED", Message: "Trello component is not started"}
	}
	return true, nil
}

func (c *TrelloComponent) GetMetadata() connectors.ConnectorMetadata {
	return connectors.ConnectorMetadata{
		Name:        "trello",
		DisplayName: "Trello",
		Description: "Trello connector scaffold (boards, lists, cards)",
		Version:     c.Version(),
		Type:        connectors.TypeProductivity,
		Author:      "Fluxor Team",
		DocsURL:     "https://github.com/fluxorio/fluxor/tree/main/pkg/connectors/trello",
		Capabilities: []connectors.Capability{
			{Name: "read", Description: "Read boards, lists, and cards", Enabled: true},
			{Name: "write", Description: "Create/update cards and lists", Enabled: false},
		},
		AuthMethods: []string{"api_key"},
		Tags:        []string{"productivity", "kanban", "project-management"},
	}
}

