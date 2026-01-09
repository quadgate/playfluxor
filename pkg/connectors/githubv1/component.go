package githubv1

import (
	"context"
	"sync"

	"github.com/fluxorio/fluxor/pkg/connectors"
	"github.com/fluxorio/fluxor/pkg/core"
)

// GitHubV1Component provides a minimal GitHub connector implementation scaffold.
// Kept as "v1" to avoid clashing with the upstream github connector.
type GitHubV1Component struct {
	*core.BaseComponent
	config  Config
	mu      sync.RWMutex
	started bool
}

// NewGitHubV1Component creates a new GitHub v1 connector component.
func NewGitHubV1Component(config Config) *GitHubV1Component {
	return &GitHubV1Component{
		BaseComponent: core.NewBaseComponent("githubv1"),
		config:        config,
	}
}

func (c *GitHubV1Component) Start(ctx core.FluxorContext) error {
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

func (c *GitHubV1Component) Stop(ctx core.FluxorContext) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.started {
		return nil
	}
	c.started = false
	return nil
}

func (c *GitHubV1Component) IsStarted() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.started
}

func (c *GitHubV1Component) Name() string { return "githubv1" }

func (c *GitHubV1Component) Type() connectors.ConnectorType { return connectors.TypeAPI }

func (c *GitHubV1Component) Version() string { return "0.1.0" }

func (c *GitHubV1Component) IsHealthy(_ context.Context) (bool, error) {
	if !c.IsStarted() {
		return false, &core.EventBusError{Code: "NOT_STARTED", Message: "GitHub v1 component is not started"}
	}
	return true, nil
}

func (c *GitHubV1Component) GetMetadata() connectors.ConnectorMetadata {
	return connectors.ConnectorMetadata{
		Name:        "githubv1",
		DisplayName: "GitHub (v1 scaffold)",
		Description: "GitHub connector scaffold (legacy/dev version)",
		Version:     c.Version(),
		Type:        connectors.TypeAPI,
		Author:      "Fluxor Team",
		DocsURL:     "https://github.com/fluxorio/fluxor/tree/main/pkg/connectors/githubv1",
		Capabilities: []connectors.Capability{
			{Name: "read", Description: "Read repos, issues, pull requests", Enabled: true},
			{Name: "write", Description: "Create/update issues and PR comments", Enabled: false},
			{Name: "webhook", Description: "Receive webhook events", Enabled: false},
		},
		AuthMethods: []string{"token", "oauth", "app"},
		Tags:        []string{"api", "devtools", "git", "legacy"},
	}
}

