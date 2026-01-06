// Copyright (c) 2024-2026 Fluxor Framework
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

package datanas_test

import (
	"context"
	"database/sql"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/datanas"
)

// ExampleNewPool demonstrates creating a connection pool (HikariCP-like)
func ExampleNewPool() {
	// Create pool configuration (similar to HikariConfig)
	config := datanas.DefaultPoolConfig(
		"postgres://user:pass@localhost/dbname",
		"postgres",
	)

	// Create pool (similar to HikariDataSource)
	pool, err := datanas.NewPool(config)
	if err != nil {
		// Handle error
		return
	}
	defer pool.Close()

	// Use pool (connections are automatically managed)
	ctx := context.Background()
	rows, err := pool.Query(ctx, "SELECT id, name FROM users")
	if err != nil {
		// Handle error
		return
	}
	defer rows.Close()

	// Process rows
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			// Handle error
			return
		}
		// Use id and name
		_ = id
		_ = name
	}
}

// ExampleDatabaseComponent demonstrates using DatabaseComponent with Premium Pattern
func ExampleDatabaseComponent() {
	// Create database component
	config := datanas.DefaultPoolConfig(
		"postgres://user:pass@localhost/dbname",
		"postgres",
	)
	component := datanas.NewDatabaseComponent(config)

	// In a verticle's doStart method:
	// Note: In real usage, FluxorContext is provided by the framework
	// This is just an example - actual usage would be in a verticle's doStart method
	// Example:
	// func (v *MyVerticle) doStart(ctx core.FluxorContext) error {
	//     component.SetParent(v.BaseVerticle)
	//     if err := component.Start(ctx); err != nil {
	//         return err
	//     }
	//     // Then use component
	//     rows, err := component.Query(ctx.Context(), "SELECT * FROM users")
	//     ...
	// }

	_ = component
}

// ExampleDatabaseComponent_inService demonstrates using DatabaseComponent in a service
func ExampleDatabaseComponent_inService() {
	// Service with database component
	type UserService struct {
		*core.BaseService
		db *datanas.DatabaseComponent
	}

	// Create service
	service := &UserService{
		BaseService: core.NewBaseService("user-service", "user.service"),
		db: datanas.NewDatabaseComponent(
			datanas.DefaultPoolConfig(
				"postgres://user:pass@localhost/dbname",
				"postgres",
			),
		),
	}

	// In doStart:
	doStart := func(ctx core.FluxorContext) error {
		service.db.SetParent(service.BaseVerticle)
		return service.db.Start(ctx)
	}

	// In doHandleRequest:
	doHandleRequest := func(ctx core.FluxorContext, msg core.Message) error {
		userID := msg.Body().(string)

		var name string
		err := service.db.QueryRow(
			context.Background(), // Use context from FluxorContext: ctx.Context()
			"SELECT name FROM users WHERE id = $1",
			userID,
		).Scan(&name)

		if err != nil {
			if err == sql.ErrNoRows {
				return service.Fail(msg, 404, "User not found")
			}
			return service.Fail(msg, 500, err.Error())
		}

		return service.Reply(msg, map[string]interface{}{
			"id":   userID,
			"name": name,
		})
	}

	_ = doStart
	_ = doHandleRequest
}

// ExamplePool_Stats demonstrates monitoring pool statistics (like HikariPoolMXBean)
func ExamplePool_Stats() {
	config := datanas.DefaultPoolConfig(
		"postgres://user:pass@localhost/dbname",
		"postgres",
	)
	pool, _ := datanas.NewPool(config)
	defer pool.Close()

	// Get pool statistics
	stats := pool.Stats()

	// Monitor pool health
	_ = stats.OpenConnections   // Current open connections
	_ = stats.InUse             // Connections in use
	_ = stats.Idle              // Idle connections
	_ = stats.WaitCount         // Number of connections waiting
	_ = stats.WaitDuration      // Total time waiting for connections
	_ = stats.MaxIdleClosed     // Connections closed due to MaxIdleConns
	_ = stats.MaxIdleTimeClosed // Connections closed due to MaxIdleTime
	_ = stats.MaxLifetimeClosed // Connections closed due to MaxLifetime
}
