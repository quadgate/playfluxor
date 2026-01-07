package main

import (
	"context"
	"log"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"

	"github.com/quadgatefoundation/fluxor/examples/fluxor-project/api-gateway/verticles"
)

func main() {
	// Create app with embedded NATS server via BootstrapHook
	app, err := entrypoint.NewMainVerticleWithOptions("config.json", entrypoint.MainVerticleOptions{
		// BootstrapHook starts embedded NATS server before EventBus creation
		BootstrapHook: entrypoint.StartEmbeddedNATS,
		// EventBusFactory reads nats_url from config (set by BootstrapHook)
		EventBusFactory: func(ctx context.Context, gocmd core.GoCMD, cfg map[string]any) (core.EventBus, error) {
			natsCfg, _ := cfg["nats"].(map[string]any)
			prefix, _ := natsCfg["prefix"].(string)
			if prefix == "" {
				prefix = "fluxor.demo"
			}
			// Read nats_url from config (set by BootstrapHook)
			natsURL, _ := cfg["nats_url"].(string)
			return core.NewClusterEventBusJetStream(ctx, gocmd, core.ClusterJetStreamConfig{
				URL:     natsURL,
				Prefix:  prefix,
				Service: "api-gateway",
			})
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	_, _ = app.DeployVerticle(verticles.NewApiGatewayVerticle())
	_ = app.Start() // Blocks until SIGINT/SIGTERM, handles shutdown automatically
}
