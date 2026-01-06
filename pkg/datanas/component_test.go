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

package datanas

import (
	"context"
	"testing"
)

func TestNewDatabaseComponent(t *testing.T) {
	config := DefaultPoolConfig("test-dsn", "postgres")
	component := NewDatabaseComponent(config)

	// Fail-fast: NewDatabaseComponent panics on invalid config, so component is never nil
	if component.Name() != "database" {
		t.Errorf("Name() = %v, want database", component.Name())
	}
}

func TestDatabaseComponent_NotStarted(t *testing.T) {
	config := DefaultPoolConfig("test-dsn", "postgres")
	component := NewDatabaseComponent(config)

	// Component not started, operations should fail
	ctx := context.Background()

	_, err := component.Query(ctx, "SELECT 1")
	if err == nil {
		t.Error("Query() should return error when not started")
	}

	_, err = component.Exec(ctx, "SELECT 1")
	if err == nil {
		t.Error("Exec() should return error when not started")
	}

	_, err = component.Begin(ctx)
	if err == nil {
		t.Error("Begin() should return error when not started")
	}

	err = component.Ping(ctx)
	if err == nil {
		t.Error("Ping() should return error when not started")
	}
}

func TestDatabaseComponent_Stats_NotStarted(t *testing.T) {
	config := DefaultPoolConfig("test-dsn", "postgres")
	component := NewDatabaseComponent(config)

	// Stats should return empty stats when not started
	stats := component.Stats()
	if stats.OpenConnections != 0 {
		t.Errorf("Stats().OpenConnections = %v, want 0", stats.OpenConnections)
	}
}

// Note: Integration tests with real database would require:
// - Database setup
// - Actual connection string
// - Test database cleanup
// These are unit tests for component structure only
