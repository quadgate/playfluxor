package ecu

import (
	"github.com/fluxorio/fluxor/pkg/core"
)

// CreateLogger creates a logger based on ECU configuration
func (e *ECU) CreateLogger() (core.Logger, error) {
	e.mu.RLock()
	config := e.config
	e.mu.RUnlock()

	if config.LogJSON {
		return core.NewJSONLogger(), nil
	}

	loggerConfig := core.LoggerConfig{
		JSONOutput:       config.LogJSON,
		Level:            config.LogLevel,
		AppendLogEnabled: false,
	}

	return core.NewLogger(loggerConfig), nil
}

// CreateJSONLogger creates a JSON logger
func (e *ECU) CreateJSONLogger() core.Logger {
	return core.NewJSONLogger()
}

