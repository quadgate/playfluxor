// Copyright (c) 2024-2028 Fluxor Framework
// Airtable Connector Demo - Example Verticle

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/fluxorio/fluxor/pkg/connectors/airtable"
	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
)

// AirtableVerticle demonstrates Airtable connector usage
type AirtableVerticle struct {
	*core.BaseVerticle
	airtable *airtable.AirtableComponent
}

func NewAirtableVerticle() *AirtableVerticle {
	return &AirtableVerticle{
		BaseVerticle: core.NewBaseVerticle("airtable-demo"),
	}
}

func (v *AirtableVerticle) Start(ctx core.FluxorContext) error {
	// Call base Start first
	if err := v.BaseVerticle.Start(ctx); err != nil {
		return err
	}

	logger := core.NewDefaultLogger()
	logger.Info("AirtableVerticle Starting...")

	// Create Airtable component with config
	config := airtable.DefaultConfig()

	// Override from environment if needed
	if config.APIKey == "" {
		logger.Info("AIRTABLE_API_KEY not set - using demo mode")
		config.APIKey = "keyDEMO123"
	}
	if config.BaseID == "" {
		logger.Info("AIRTABLE_BASE_ID not set - using demo mode")
		config.BaseID = "appDEMO456"
	}

	v.airtable = airtable.NewAirtableComponent(config)
	v.airtable.SetParent(v.BaseVerticle)

	// Start Airtable component
	if err := v.airtable.Start(ctx); err != nil {
		logger.Error("Failed to start Airtable component", "error", err)
		return err
	}

	logger.Info("Airtable component started successfully")

	// Listen for airtable.ready event
	v.Consumer("airtable.ready").Handler(func(c core.FluxorContext, msg core.Message) error {
		logger.Info("Received airtable.ready event")
		return nil
	})

	// Setup EventBus handlers for Airtable operations

	// 1. Create record handler
	v.Consumer("airtable.create").Handler(func(c core.FluxorContext, msg core.Message) error {
		logger.Info("Handling airtable.create request")

		var req struct {
			Table  string                 `json:"table"`
			Fields map[string]interface{} `json:"fields"`
		}

		if err := msg.DecodeBody(&req); err != nil {
			return msg.Fail(400, "Invalid request format")
		}

		// Get records client
		records, err := v.airtable.Records()
		if err != nil {
			return msg.Fail(500, err.Error())
		}

		// Create record
		newRecord := &airtable.Record{
			Fields: req.Fields,
		}

		created, err := records.Create(c.Context(), req.Table, newRecord)
		if err != nil {
			logger.Error("Failed to create record", "error", err)
			return msg.Fail(500, err.Error())
		}

		logger.Info("Record created successfully", "recordID", created.ID)

		// Publish event for other verticles
		v.Publish("airtable.record.created", map[string]interface{}{
			"recordID": created.ID,
			"table":    req.Table,
		})

		return msg.Reply(map[string]interface{}{
			"ok":       true,
			"recordID": created.ID,
			"record":   created,
		})
	})

	// 2. Get record handler
	v.Consumer("airtable.get").Handler(func(c core.FluxorContext, msg core.Message) error {
		logger.Info("Handling airtable.get request")

		var req struct {
			Table    string `json:"table"`
			RecordID string `json:"recordID"`
		}

		if err := msg.DecodeBody(&req); err != nil {
			return msg.Fail(400, "Invalid request format")
		}

		records, err := v.airtable.Records()
		if err != nil {
			return msg.Fail(500, err.Error())
		}

		record, err := records.Get(c.Context(), req.Table, req.RecordID)
		if err != nil {
			logger.Error("Failed to get record", "error", err)
			return msg.Fail(404, err.Error())
		}

		return msg.Reply(map[string]interface{}{
			"ok":     true,
			"record": record,
		})
	})

	// 3. List records handler
	v.Consumer("airtable.list").Handler(func(c core.FluxorContext, msg core.Message) error {
		logger.Info("Handling airtable.list request")

		var req struct {
			Table      string `json:"table"`
			MaxRecords int    `json:"maxRecords"`
		}

		if err := msg.DecodeBody(&req); err != nil {
			return msg.Fail(400, "Invalid request format")
		}

		records, err := v.airtable.Records()
		if err != nil {
			return msg.Fail(500, err.Error())
		}

		params := airtable.ListParams{
			MaxRecords: req.MaxRecords,
		}

		recordsList, err := records.List(c.Context(), req.Table, params)
		if err != nil {
			logger.Error("Failed to list records", "error", err)
			return msg.Fail(500, err.Error())
		}

		logger.Info("Records listed successfully", "count", len(recordsList))

		return msg.Reply(map[string]interface{}{
			"ok":      true,
			"count":   len(recordsList),
			"records": recordsList,
		})
	})

	// 4. List tables handler
	v.Consumer("airtable.tables").Handler(func(c core.FluxorContext, msg core.Message) error {
		logger.Info("Handling airtable.tables request")

		tables, err := v.airtable.Tables()
		if err != nil {
			return msg.Fail(500, err.Error())
		}

		tablesList, err := tables.List(c.Context())
		if err != nil {
			logger.Error("Failed to list tables", "error", err)
			return msg.Fail(500, err.Error())
		}

		logger.Info("Tables listed successfully", "count", len(tablesList))

		return msg.Reply(map[string]interface{}{
			"ok":     true,
			"count":  len(tablesList),
			"tables": tablesList,
		})
	})

	logger.Info("AirtableVerticle ready - listening on EventBus")
	logger.Info("Available addresses:")
	logger.Info("  - airtable.create  : Create a new record")
	logger.Info("  - airtable.get     : Get a record by ID")
	logger.Info("  - airtable.list    : List records from a table")
	logger.Info("  - airtable.tables  : List all tables")

	return nil
}

func (v *AirtableVerticle) Stop(ctx core.FluxorContext) error {
	logger := core.NewDefaultLogger()
	logger.Info("AirtableVerticle Stopping...")

	if v.airtable != nil {
		if err := v.airtable.Stop(ctx); err != nil {
			logger.Error("Error stopping Airtable component", "error", err)
		}
	}

	return v.BaseVerticle.Stop(ctx)
}

func main() {
	logger := core.NewDefaultLogger()
	logger.Info("Starting Airtable Demo Application...")

	// Create runtime with embedded NATS
	app, err := entrypoint.NewMainVerticleWithOptions("config.json", entrypoint.MainVerticleOptions{
		BootstrapHook: entrypoint.StartEmbeddedNATS,
		EventBusFactory: func(ctx context.Context, gocmd core.GoCMD, cfg map[string]any) (core.EventBus, error) {
			natsCfg, _ := cfg["nats"].(map[string]any)
			prefix, _ := natsCfg["prefix"].(string)
			if prefix == "" {
				prefix = "fluxor.airtable.demo"
			}
			natsURL, _ := cfg["nats_url"].(string)
			eventBus, err := core.NewClusterEventBusJetStream(ctx, gocmd, core.ClusterJetStreamConfig{
				URL:     natsURL,
				Prefix:  prefix,
				Service: "airtable-demo",
			})
			if err == nil {
				logger.Info(fmt.Sprintf("Embedded NATS started at %s (prefix: %s)", natsURL, prefix))
			}
			return eventBus, err
		},
	})
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to create runtime: %v", err))
		os.Exit(1)
	}

	// Deploy AirtableVerticle
	logger.Info("Deploying AirtableVerticle...")
	_, err = app.DeployVerticle(NewAirtableVerticle())
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to deploy AirtableVerticle: %v", err))
		os.Exit(1)
	}
	logger.Info("AirtableVerticle deployed successfully")

	// Start application
	logger.Info("Starting application...")
	if err := app.Start(); err != nil {
		logger.Error(fmt.Sprintf("Failed to start application: %v", err))
		os.Exit(1)
	}

	logger.Info("")
	logger.Info("========================================")
	logger.Info("Airtable Demo Application is running!")
	logger.Info("========================================")
	logger.Info("")
	logger.Info("Environment Variables:")
	logger.Info("  AIRTABLE_API_KEY=%s", os.Getenv("AIRTABLE_API_KEY"))
	logger.Info("  AIRTABLE_BASE_ID=%s", os.Getenv("AIRTABLE_BASE_ID"))
	logger.Info("")
	logger.Info("Try sending messages via EventBus:")
	logger.Info("  - Send to 'airtable.create' to create records")
	logger.Info("  - Send to 'airtable.list' to list records")
	logger.Info("  - Send to 'airtable.tables' to list tables")
	logger.Info("")
	logger.Info("Press Ctrl+C to shutdown")
}
