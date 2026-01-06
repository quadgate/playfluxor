// Copyright (c) 2024-2028 Fluxor Framework
// All rights reserved.
//
// This source code is proprietary and confidential.
// Unauthorized copying, modification, distribution, or use of this software,
// via any medium is strictly prohibited without the express written permission
// of Fluxor Framework.
//
// This code is provided as an example for demonstration purposes only.
// Redistribution or sharing of this source code is not permitted.
//
// License: Proprietary - All Rights Reserved
// For licensing inquiries, please contact: caokhang91@gmail.com

package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/entrypoint"
	"github.com/fluxorio/fluxor/pkg/web"
	"github.com/fluxorio/fluxor/pkg/workflow"
)

func main() {
	app, err := entrypoint.NewMainVerticle("")
	if err != nil {
		log.Fatal(err)
	}

	// Deploy workflow verticle
	wfVerticle := workflow.NewWorkflowVerticle(&workflow.WorkflowVerticleConfig{
		HTTPAddr: ":8081", // Workflow management API
	})

	// Register custom functions
	wfVerticle.RegisterFunction("processOrder", processOrder)
	wfVerticle.RegisterFunction("calculateDiscount", calculateDiscount)
	wfVerticle.RegisterFunction("formatResponse", formatResponse)

	// Register maintenance functions
	wfVerticle.RegisterFunction("checkHealth", checkHealth)
	wfVerticle.RegisterFunction("createBackup", createBackup)
	wfVerticle.RegisterFunction("cleanupLogs", cleanupLogs)
	wfVerticle.RegisterFunction("checkUpdates", checkUpdates)
	wfVerticle.RegisterFunction("applyUpdates", applyUpdates)
	wfVerticle.RegisterFunction("verifyUpdates", verifyUpdates)
	wfVerticle.RegisterFunction("rollbackUpdates", rollbackUpdates)
	wfVerticle.RegisterFunction("completeMaintenance", completeMaintenance)
	wfVerticle.RegisterFunction("notifyMaintenance", notifyMaintenance)

	// Register PHP script execution function
	wfVerticle.RegisterFunction("executePHP", executePHPScript)

	app.DeployVerticle(wfVerticle)

	// Deploy API gateway
	app.DeployVerticle(NewApiGateway(wfVerticle))

	fmt.Println("🚀 Workflow Demo Running")
	fmt.Println("   API Gateway: http://localhost:8080")
	fmt.Println("   Workflow API: http://localhost:8081")
	fmt.Println("")
	fmt.Println("📋 Try these commands:")
	fmt.Println("")
	fmt.Println("   # Create order-processing workflow")
	fmt.Println(`   curl -X POST http://localhost:8081/workflows -H "Content-Type: application/json" -d @workflow.json`)
	fmt.Println("")
	fmt.Println("   # Execute workflow via API")
	fmt.Println(`   curl -X POST http://localhost:8080/api/orders -H "Content-Type: application/json" -d '{"orderId":"123","amount":150}'`)
	fmt.Println("")
	fmt.Println("   # Check execution status")
	fmt.Println("   curl http://localhost:8081/executions/{executionId}")
	fmt.Println("")
	fmt.Println("   # Create maintenance workflow")
	fmt.Println(`   curl -X POST http://localhost:8081/workflows -H "Content-Type: application/json" -d @maintenance-workflow.json`)
	fmt.Println("")
	fmt.Println("   # Execute maintenance workflow")
	fmt.Println(`   curl -X POST http://localhost:8080/api/maintenance -H "Content-Type: application/json" -d '{"target":"website","backupEnabled":true}'`)
	fmt.Println("")

	app.Start()
}

// Custom functions for workflow nodes

func processOrder(data interface{}) (interface{}, error) {
	order, _ := data.(map[string]interface{})
	order["processed"] = true
	order["processedAt"] = time.Now().Format(time.RFC3339)
	return order, nil
}

func calculateDiscount(data interface{}) (interface{}, error) {
	order, _ := data.(map[string]interface{})
	amount, _ := order["amount"].(float64)

	var discount float64
	if amount > 100 {
		discount = amount * 0.1 // 10% discount
	} else if amount > 50 {
		discount = amount * 0.05 // 5% discount
	}

	order["discount"] = discount
	order["finalAmount"] = amount - discount
	return order, nil
}

func formatResponse(data interface{}) (interface{}, error) {
	order, _ := data.(map[string]interface{})
	return map[string]interface{}{
		"success": true,
		"order":   order,
		"message": "Order processed successfully",
	}, nil
}

// Maintenance functions for website/system maintenance workflow

func checkHealth(data interface{}) (interface{}, error) {
	// Simulate health check
	// In real implementation, this would check:
	// - HTTP endpoint availability
	// - Database connectivity
	// - Disk space
	// - Memory usage
	// - Service status

	config, _ := data.(map[string]interface{})
	target, _ := config["target"].(string)
	if target == "" {
		target = "website"
	}

	// Simulate health check with 95% success rate
	healthy := true
	responseTime := 50 + time.Now().Unix()%100 // Simulated response time

	result := map[string]interface{}{
		"target":       target,
		"healthy":      healthy,
		"responseTime": responseTime,
		"checkedAt":    time.Now().Format(time.RFC3339),
		"checks": map[string]interface{}{
			"http":      true,
			"database":  true,
			"diskSpace": true,
			"memory":    true,
		},
	}

	// Merge with input data
	if config != nil {
		for k, v := range config {
			if _, exists := result[k]; !exists {
				result[k] = v
			}
		}
	}

	return result, nil
}

func createBackup(data interface{}) (interface{}, error) {
	// Simulate backup creation
	// In real implementation, this would:
	// - Backup database
	// - Backup files
	// - Backup configuration
	// - Store backup metadata

	config, _ := data.(map[string]interface{})
	target, _ := config["target"].(string)
	if target == "" {
		target = "website"
	}

	backupID := fmt.Sprintf("backup-%d", time.Now().Unix())
	backupPath := fmt.Sprintf("/backups/%s/%s", target, backupID)

	result := map[string]interface{}{
		"target":        target,
		"backupId":      backupID,
		"backupPath":    backupPath,
		"backupSuccess": true,
		"backupSize":    1024 * 1024 * 500, // 500MB simulated
		"backedUpAt":    time.Now().Format(time.RFC3339),
		"components": []string{
			"database",
			"files",
			"config",
		},
	}

	// Merge with input data
	if config != nil {
		for k, v := range config {
			if _, exists := result[k]; !exists {
				result[k] = v
			}
		}
	}

	return result, nil
}

func cleanupLogs(data interface{}) (interface{}, error) {
	// Simulate log cleanup
	// In real implementation, this would:
	// - Remove old log files
	// - Compress archived logs
	// - Clean temporary files

	config, _ := data.(map[string]interface{})
	target, _ := config["target"].(string)
	if target == "" {
		target = "website"
	}

	// Simulate cleanup
	filesRemoved := 15
	spaceFreed := 1024 * 1024 * 100 // 100MB

	result := map[string]interface{}{
		"target":       target,
		"cleanedAt":    time.Now().Format(time.RFC3339),
		"filesRemoved": filesRemoved,
		"spaceFreed":   spaceFreed,
		"status":       "completed",
	}

	// Merge with input data
	if config != nil {
		for k, v := range config {
			if _, exists := result[k]; !exists {
				result[k] = v
			}
		}
	}

	return result, nil
}

func checkUpdates(data interface{}) (interface{}, error) {
	// Simulate update check
	// In real implementation, this would:
	// - Check for package updates
	// - Check for security patches
	// - Check for application updates

	config, _ := data.(map[string]interface{})
	target, _ := config["target"].(string)
	if target == "" {
		target = "website"
	}

	// Simulate update availability (30% chance)
	updatesAvailable := time.Now().Unix()%10 < 3
	updateCount := 0
	if updatesAvailable {
		updateCount = 3 + int(time.Now().Unix()%5)
	}

	result := map[string]interface{}{
		"target":           target,
		"updatesAvailable": updatesAvailable,
		"updateCount":      updateCount,
		"checkedAt":        time.Now().Format(time.RFC3339),
		"updates": []map[string]interface{}{
			{
				"name":    "security-patch",
				"version": "1.2.3",
				"type":    "security",
			},
			{
				"name":    "bug-fix",
				"version": "1.2.4",
				"type":    "patch",
			},
		},
	}

	// Merge with input data
	if config != nil {
		for k, v := range config {
			if _, exists := result[k]; !exists {
				result[k] = v
			}
		}
	}

	return result, nil
}

func applyUpdates(data interface{}) (interface{}, error) {
	// Simulate applying updates
	// In real implementation, this would:
	// - Download updates
	// - Apply patches
	// - Restart services if needed

	config, _ := data.(map[string]interface{})
	target, _ := config["target"].(string)
	if target == "" {
		target = "website"
	}

	updateCount, _ := config["updateCount"].(float64)
	if updateCount == 0 {
		updateCount = 2
	}

	result := map[string]interface{}{
		"target":          target,
		"updatesApplied":  int(updateCount),
		"appliedAt":       time.Now().Format(time.RFC3339),
		"status":          "completed",
		"restartRequired": false,
	}

	// Merge with input data
	if config != nil {
		for k, v := range config {
			if _, exists := result[k]; !exists {
				result[k] = v
			}
		}
	}

	return result, nil
}

func verifyUpdates(data interface{}) (interface{}, error) {
	// Simulate update verification
	// In real implementation, this would:
	// - Verify update integrity
	// - Test system functionality
	// - Check service health after updates

	config, _ := data.(map[string]interface{})
	target, _ := config["target"].(string)
	if target == "" {
		target = "website"
	}

	// Simulate verification (90% success rate)
	updatesVerified := time.Now().Unix()%10 != 0

	result := map[string]interface{}{
		"target":          target,
		"updatesVerified": updatesVerified,
		"verifiedAt":      time.Now().Format(time.RFC3339),
		"healthCheck":     updatesVerified,
		"testsPassed":     updatesVerified,
	}

	// Merge with input data
	if config != nil {
		for k, v := range config {
			if _, exists := result[k]; !exists {
				result[k] = v
			}
		}
	}

	return result, nil
}

func rollbackUpdates(data interface{}) (interface{}, error) {
	// Simulate rollback
	// In real implementation, this would:
	// - Restore from backup
	// - Revert changes
	// - Restart services

	config, _ := data.(map[string]interface{})
	target, _ := config["target"].(string)
	if target == "" {
		target = "website"
	}

	backupID, _ := config["backupId"].(string)
	if backupID == "" {
		backupID = "backup-latest"
	}

	result := map[string]interface{}{
		"target":       target,
		"backupId":     backupID,
		"rolledBackAt": time.Now().Format(time.RFC3339),
		"status":       "completed",
		"message":      "Updates rolled back successfully",
	}

	// Merge with input data
	if config != nil {
		for k, v := range config {
			if _, exists := result[k]; !exists {
				result[k] = v
			}
		}
	}

	return result, nil
}

func completeMaintenance(data interface{}) (interface{}, error) {
	// Complete maintenance and prepare summary
	config, _ := data.(map[string]interface{})
	target, _ := config["target"].(string)
	if target == "" {
		target = "website"
	}

	status := "completed"
	if err, ok := config["error"].(string); ok && err != "" {
		status = config["status"].(string)
		if status == "" {
			status = "failed"
		}
	}

	result := map[string]interface{}{
		"target":        target,
		"status":        status,
		"completedAt":   time.Now().Format(time.RFC3339),
		"duration":      "5m 23s", // Simulated
		"maintenanceId": fmt.Sprintf("maint-%d", time.Now().Unix()),
		"summary": map[string]interface{}{
			"healthCheck":    config["healthy"],
			"backup":         config["backupSuccess"],
			"cleanup":        true,
			"updates":        config["updatesAvailable"],
			"updatesApplied": config["updatesApplied"],
		},
	}

	// Merge with input data
	if config != nil {
		for k, v := range config {
			if _, exists := result[k]; !exists {
				result[k] = v
			}
		}
	}

	return result, nil
}

func notifyMaintenance(data interface{}) (interface{}, error) {
	// Simulate notification
	// In real implementation, this would:
	// - Send email
	// - Send Slack message
	// - Create ticket
	// - Log to monitoring system

	config, _ := data.(map[string]interface{})
	status, _ := config["status"].(string)
	if status == "" {
		status = "completed"
	}

	message := "Maintenance completed successfully"
	if status != "completed" {
		errMsg, _ := config["message"].(string)
		if errMsg != "" {
			message = errMsg
		} else {
			message = fmt.Sprintf("Maintenance %s", status)
		}
	}

	result := map[string]interface{}{
		"notifiedAt": time.Now().Format(time.RFC3339),
		"status":     status,
		"message":    message,
		"channels": []string{
			"email",
			"slack",
			"log",
		},
		"recipients": []string{
			"admin@example.com",
			"ops-team@example.com",
		},
	}

	// Merge with input data
	if config != nil {
		for k, v := range config {
			if _, exists := result[k]; !exists {
				result[k] = v
			}
		}
	}

	log.Printf("🔔 Maintenance Notification: %s - %s", status, message)

	return result, nil
}

// ApiGateway verticle

type ApiGateway struct {
	wfVerticle *workflow.WorkflowVerticle
	server     *web.FastHTTPServer
}

func NewApiGateway(wfVerticle *workflow.WorkflowVerticle) *ApiGateway {
	return &ApiGateway{wfVerticle: wfVerticle}
}

func (v *ApiGateway) Start(ctx core.FluxorContext) error {
	// Register manual node handler FIRST, before creating workflows
	// This ensures the handler is available when workflows execute
	v.wfVerticle.Engine().RegisterNodeHandler(workflow.NodeTypeManual, func(ctx context.Context, input *workflow.NodeInput) (*workflow.NodeOutput, error) {
		return &workflow.NodeOutput{Data: input.Data}, nil
	})

	// Create the order-processing workflow programmatically
	wf := workflow.NewWorkflowBuilder("order-processing", "Order Processing Workflow").
		AddNode("start", "manual").
		Name("Start").
		Next("validate").
		Done().
		AddNode("validate", "condition").
		Name("Validate Order").
		Config(map[string]interface{}{
			"field":    "amount",
			"operator": "gt",
			"value":    0,
		}).
		TrueNext("process").
		FalseNext("invalid").
		Done().
		AddNode("process", "function").
		Name("Process Order").
		Config(map[string]interface{}{
			"function": "processOrder",
		}).
		Next("discount").
		Done().
		AddNode("discount", "function").
		Name("Calculate Discount").
		Config(map[string]interface{}{
			"function": "calculateDiscount",
		}).
		Next("check-amount").
		Done().
		AddNode("check-amount", "condition").
		Name("Check Final Amount").
		Config(map[string]interface{}{
			"field":    "finalAmount",
			"operator": "gt",
			"value":    100,
		}).
		TrueNext("premium").
		FalseNext("standard").
		Done().
		AddNode("premium", "set").
		Name("Mark Premium").
		Config(map[string]interface{}{
			"values": map[string]interface{}{
				"tier": "premium",
			},
		}).
		Next("format").
		Done().
		AddNode("standard", "set").
		Name("Mark Standard").
		Config(map[string]interface{}{
			"values": map[string]interface{}{
				"tier": "standard",
			},
		}).
		Next("format").
		Done().
		AddNode("format", "function").
		Name("Format Response").
		Config(map[string]interface{}{
			"function": "formatResponse",
		}).
		Done().
		AddNode("invalid", "set").
		Name("Invalid Order").
		Config(map[string]interface{}{
			"values": map[string]interface{}{
				"error":   "invalid_amount",
				"message": "Order amount must be greater than 0",
			},
		}).
		Done().
		Build()

	// Register workflow
	if err := v.wfVerticle.Engine().RegisterWorkflow(wf); err != nil {
		return err
	}

	// Create HTTP server
	config := web.DefaultFastHTTPServerConfig(":8080")
	v.server = web.NewFastHTTPServer(ctx.GoCMD(), config)
	router := v.server.FastRouter()

	// API endpoints
	router.GETFast("/health", func(c *web.FastRequestContext) error {
		return c.JSON(200, map[string]interface{}{"status": "ok"})
	})

	router.POSTFast("/api/orders", func(c *web.FastRequestContext) error {
		var input interface{}
		if err := c.BindJSON(&input); err != nil {
			return c.JSON(400, map[string]interface{}{"error": "invalid JSON"})
		}

		// Execute workflow
		execID, err := v.wfVerticle.Engine().ExecuteWorkflow(c.Context(), "order-processing", input)
		if err != nil {
			return c.JSON(500, map[string]interface{}{"error": err.Error()})
		}

		// Wait a bit for simple workflows to complete
		time.Sleep(100 * time.Millisecond)

		// Get result
		execCtx, err := v.wfVerticle.Engine().GetExecution(execID)
		if err != nil {
			return c.JSON(500, map[string]interface{}{"error": err.Error()})
		}

		// Return the last node output or format node output
		if result, ok := execCtx.NodeOutputs["format"]; ok {
			return c.JSON(200, result)
		}
		if result, ok := execCtx.NodeOutputs["invalid"]; ok {
			return c.JSON(400, result)
		}

		return c.JSON(200, map[string]interface{}{
			"executionId": execID,
			"outputs":     execCtx.NodeOutputs,
		})
	})

	router.POSTFast("/api/maintenance", func(c *web.FastRequestContext) error {
		var input interface{}
		if err := c.BindJSON(&input); err != nil {
			return c.JSON(400, map[string]interface{}{"error": "invalid JSON"})
		}

		// Execute maintenance workflow
		execID, err := v.wfVerticle.Engine().ExecuteWorkflow(c.Context(), "website-maintenance", input)
		if err != nil {
			return c.JSON(500, map[string]interface{}{"error": err.Error()})
		}

		// Wait a bit for workflow to start
		time.Sleep(200 * time.Millisecond)

		// Get result
		execCtx, err := v.wfVerticle.Engine().GetExecution(execID)
		if err != nil {
			return c.JSON(500, map[string]interface{}{"error": err.Error()})
		}

		// Return execution info
		if result, ok := execCtx.NodeOutputs["notify-success"]; ok {
			return c.JSON(200, result)
		}
		if result, ok := execCtx.NodeOutputs["notify-failure"]; ok {
			return c.JSON(500, result)
		}

		return c.JSON(200, map[string]interface{}{
			"executionId": execID,
			"status":      "running",
			"outputs":     execCtx.NodeOutputs,
		})
	})

	go v.server.Start()
	return nil
}

func (v *ApiGateway) Stop(ctx core.FluxorContext) error {
	if v.server != nil {
		return v.server.Stop()
	}
	return nil
}
