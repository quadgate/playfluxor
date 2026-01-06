package ecu

import (
	"errors"
	"fmt"

	"github.com/fluxorio/fluxor/pkg/core"
)

// ECUKey is the key used to store ECU instance in FluxorContext config
const ECUKey = "ecu"

// GetECU retrieves ECU from FluxorContext
// Car analogy: Car part accesses ECU through car wiring (FluxorContext)
func GetECU(ctx core.FluxorContext) (*ECU, error) {
	if ctx == nil {
		return nil, errors.New("fluxor context cannot be nil")
	}

	config := ctx.Config()
	if config == nil {
		return nil, errors.New("context config is nil")
	}

	ecuValue, exists := config[ECUKey]
	if !exists {
		return nil, fmt.Errorf("ECU not found in context (key: %s)", ECUKey)
	}

	ecu, ok := ecuValue.(*ECU)
	if !ok {
		return nil, fmt.Errorf("ECU value in context is not *ECU type, got %T", ecuValue)
	}

	return ecu, nil
}

// WithECU stores ECU reference in FluxorContext config
// Car analogy: Stores ECU reference in car wiring
func WithECU(ctx core.FluxorContext, ecu *ECU) {
	if ctx == nil || ecu == nil {
		return
	}
	ctx.SetConfig(ECUKey, ecu)
}

// AttachToContext attaches ECU to a FluxorContext
// This is a convenience method that stores ECU in context config
func (e *ECU) AttachToContext(ctx core.FluxorContext) {
	WithECU(ctx, e)
}

