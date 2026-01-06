package ecu

import (
	"github.com/fluxorio/fluxor/pkg/observability/prometheus"
)

// CreateMetrics creates a metrics collector based on ECU configuration
func (e *ECU) CreateMetrics() (*prometheus.Metrics, error) {
	if !e.config.EnableMetrics {
		return nil, nil // Metrics disabled
	}

	// Use the global metrics instance from prometheus package
	// This ensures consistent metrics across the application
	return prometheus.GetMetrics(), nil
}

// Metrics returns the registered metrics instance
func (e *ECU) Metrics() *prometheus.Metrics {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.metrics
}

