// Test client for Airtable Demo
// Run this while the main application is running to test EventBus communication

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
)

func main() {
	fmt.Println("Starting Airtable Demo Test Client...")
	fmt.Println()

	ctx := context.Background()
	gocmd := core.NewGoCMD(ctx)
	defer gocmd.Close()

	// Connect to the same NATS server (embedded NATS from main app)
	fmt.Println("Connecting to NATS EventBus...")
	eventBus, err := core.NewClusterEventBusJetStream(ctx, gocmd, core.ClusterJetStreamConfig{
		URL:     "nats://localhost:4222",
		Prefix:  "fluxor.airtable.demo",
		Service: "test-client",
	})
	if err != nil {
		fmt.Printf("Failed to connect to EventBus: %v\n", err)
		fmt.Println("Make sure the main application is running first!")
		os.Exit(1)
	}

	fmt.Println("✅ Connected to EventBus")
	fmt.Println()

	// Test 1: List tables
	fmt.Println("📋 Test 1: Listing tables...")
	tablesReply, err := eventBus.Request("airtable.tables", map[string]interface{}{}, 5*time.Second)
	if err != nil {
		fmt.Printf("❌ Error: %v\n\n", err)
	} else {
		var response map[string]interface{}
		tablesReply.Decode(&response)
		prettyPrint("✅ Tables Response", response)
	}

	// Test 2: Create a record
	fmt.Println("➕ Test 2: Creating a new record...")
	createReply, err := eventBus.Request("airtable.create", map[string]interface{}{
		"table": "Tasks",
		"fields": map[string]interface{}{
			"Name":        "Test Task from EventBus Client",
			"Status":      "New",
			"Priority":    "High",
			"Description": "Created via Fluxor EventBus at " + time.Now().Format(time.RFC3339),
		},
	}, 5*time.Second)

	var createdRecordID string
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		fmt.Println("Note: This will fail if you don't have a 'Tasks' table in your Airtable base")
		fmt.Println()
	} else {
		var createResponse map[string]interface{}
		createReply.Decode(&createResponse)
		prettyPrint("✅ Create Response", createResponse)

		// Extract record ID for next test
		if createResponse["ok"] == true {
			createdRecordID = createResponse["recordID"].(string)
		}
	}

	// Test 3: Get the created record
	if createdRecordID != "" {
		fmt.Println("🔍 Test 3: Getting the created record...")
		getReply, err := eventBus.Request("airtable.get", map[string]interface{}{
			"table":    "Tasks",
			"recordID": createdRecordID,
		}, 5*time.Second)

		if err != nil {
			fmt.Printf("❌ Error: %v\n\n", err)
		} else {
			var getResponse map[string]interface{}
			getReply.Decode(&getResponse)
			prettyPrint("✅ Get Response", getResponse)
		}
	}

	// Test 4: List records
	fmt.Println("📝 Test 4: Listing records...")
	listReply, err := eventBus.Request("airtable.list", map[string]interface{}{
		"table":      "Tasks",
		"maxRecords": 5,
	}, 5*time.Second)

	if err != nil {
		fmt.Printf("❌ Error: %v\n\n", err)
	} else {
		var listResponse map[string]interface{}
		listReply.Decode(&listResponse)
		prettyPrint("✅ List Response", listResponse)
	}

	// Test 5: Subscribe to events
	fmt.Println("👂 Test 5: Subscribing to record.created events for 3 seconds...")
	eventReceived := false

	consumer := eventBus.Consumer("airtable.record.created")
	consumer.Handler(func(ctx core.FluxorContext, msg core.Message) error {
		eventReceived = true
		var eventData map[string]interface{}
		msg.DecodeBody(&eventData)
		prettyPrint("🔔 Event Received: airtable.record.created", eventData)
		return nil
	})

	// Wait for events
	time.Sleep(3 * time.Second)

	if !eventReceived {
		fmt.Println("ℹ️  No events received (create a record to trigger an event)")
	}

	fmt.Println()
	fmt.Println("✅ All tests completed!")
	fmt.Println()
	fmt.Println("Summary:")
	fmt.Println("  - Connected to EventBus: ✅")
	fmt.Println("  - List tables: Check output above")
	fmt.Println("  - Create record: Check output above")
	fmt.Println("  - Get record: Check output above")
	fmt.Println("  - List records: Check output above")
	fmt.Println("  - Subscribe to events: Check output above")
}

func prettyPrint(title string, data interface{}) {
	fmt.Printf("\n%s:\n", title)
	jsonData, _ := json.MarshalIndent(data, "", "  ")
	fmt.Println(string(jsonData))
	fmt.Println()
}
