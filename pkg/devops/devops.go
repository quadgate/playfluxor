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

package devops

import (
	"context"
	"time"
)

// HealthStatus represents the health status of a component or service.
type HealthStatus string

const (
	// HealthStatusHealthy indicates the component is healthy and operational.
	HealthStatusHealthy HealthStatus = "healthy"
	// HealthStatusDegraded indicates the component is operational but with reduced functionality.
	HealthStatusDegraded HealthStatus = "degraded"
	// HealthStatusUnhealthy indicates the component is not operational.
	HealthStatusUnhealthy HealthStatus = "unhealthy"
)

// HealthCheck represents a health check result.
type HealthCheck struct {
	Status    HealthStatus           `json:"status"`
	Message   string                 `json:"message,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// Checker is an interface for components that can perform health checks.
type Checker interface {
	CheckHealth(ctx context.Context) (*HealthCheck, error)
}

// NewHealthCheck creates a new health check result.
func NewHealthCheck(status HealthStatus, message string) *HealthCheck {
	return &HealthCheck{
		Status:    status,
		Message:   message,
		Timestamp: time.Now(),
		Details:   make(map[string]interface{}),
	}
}

// WithDetails adds details to the health check.
func (h *HealthCheck) WithDetails(key string, value interface{}) *HealthCheck {
	if h.Details == nil {
		h.Details = make(map[string]interface{})
	}
	h.Details[key] = value
	return h
}
