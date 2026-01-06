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

package health_test

import (
	"context"
	"testing"
	"time"

	"github.com/fluxorio/fluxor/pkg/web/health"
)

func TestHealthCheckIntegration(t *testing.T) {
	// Register a simple health check
	health.Register("test", func(ctx context.Context) error {
		return nil
	})

	// Register a failing health check
	health.Register("failing", func(ctx context.Context) error {
		return &health.Error{Message: "test failure"}
	})

	// Run health checks
	results := health.Check(context.Background())

	if len(results) != 2 {
		t.Errorf("Expected 2 health checks, got %d", len(results))
	}

	if results["test"].Status != health.StatusUp {
		t.Errorf("test check should be UP, got %s", results["test"].Status)
	}

	if results["failing"].Status != health.StatusDown {
		t.Errorf("failing check should be DOWN, got %s", results["failing"].Status)
	}
}

func TestDatabaseHealthCheck(t *testing.T) {
	// This would require an actual database connection
	// For now, just test that the function exists and can be called
	checker := health.DatabaseCheck(nil)
	if checker == nil {
		t.Error("DatabaseCheck should return a checker function")
	}
}

func TestHTTPHealthCheck(t *testing.T) {
	// This would require an actual HTTP server
	// For now, just test that the function exists
	checker := health.HTTPCheck("http://localhost:8080/health", 5*time.Second)
	if checker == nil {
		t.Error("HTTPCheck should return a checker function")
	}
}
