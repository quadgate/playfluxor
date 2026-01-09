package github

import (
	"context"
	"sync"

	"github.com/fluxorio/fluxor/pkg/connectors"
	"github.com/fluxorio/fluxor/pkg/core"
)

// GitHubComponent provides a minimal GitHub connector implementation scaffold.
type GitHubComponent struct {
	*core.BaseComponent
	config  Config
	mu      sync.RWMutex
	started bool
}

// NewGitHubComponent creates a new GitHub connector component.
func NewGitHubComponent(config Config) *GitHubComponent {
	return &GitHubComponent{
		BaseComponent: core.NewBaseComponent("github"),
		config:        config,
	}
}

func (c *GitHubComponent) Start(ctx core.FluxorContext) error {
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

func (c *GitHubComponent) Stop(ctx core.FluxorContext) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.started {
		return nil
	}
	c.started = false
	return nil
}

func (c *GitHubComponent) IsStarted() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.started
}

func (c *GitHubComponent) Name() string { return "github" }

func (c *GitHubComponent) Type() connectors.ConnectorType { return connectors.TypeAPI }

func (c *GitHubComponent) Version() string { return "0.1.0" }

func (c *GitHubComponent) IsHealthy(_ context.Context) (bool, error) {
	if !c.IsStarted() {
		return false, &core.EventBusError{Code: "NOT_STARTED", Message: "GitHub component is not started"}
	}
	return true, nil
}

func (c *GitHubComponent) GetMetadata() connectors.ConnectorMetadata {
	return connectors.ConnectorMetadata{
		Name:        "github",
		DisplayName: "GitHub",
		Description: "GitHub connector scaffold (repos, issues, PRs, webhooks)",
		Version:     c.Version(),
		Type:        connectors.TypeAPI,
		Author:      "Fluxor Team",
		DocsURL:     "https://github.com/fluxorio/fluxor/tree/main/pkg/connectors/github",
		Capabilities: []connectors.Capability{
			{Name: "read", Description: "Read repos, issues, pull requests", Enabled: true},
			{Name: "write", Description: "Create/update issues and PR comments", Enabled: false},
			{Name: "webhook", Description: "Receive webhook events", Enabled: false},
		},
		AuthMethods: []string{"token", "oauth", "app"},
		Tags:        []string{"api", "devtools", "git"},
	}
}

