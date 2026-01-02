package main

import (
	"fmt"

	"github.com/fluxorio/fluxor/pkg/core"

	"github.com/quadgatefoundation/fluxor/examples/fluxor-project/common/contracts"
)

// FlowListenerVerticle listens to events from flox service
type FlowListenerVerticle struct {
	*core.BaseVerticle
}

func NewFlowListenerVerticle() *FlowListenerVerticle {
	return &FlowListenerVerticle{
		BaseVerticle: core.NewBaseVerticle("flow-listener"),
	}
}

func (v *FlowListenerVerticle) Start(ctx core.FluxorContext) error {
	// Call base Start first to setup event loop
	if err := v.BaseVerticle.Start(ctx); err != nil {
		return err
	}

	logger := core.NewLoggerWithFileName().WithContext(ctx.Context())
	logger.Info("FlowListenerVerticle Started")

	// Listen to flox.process events
	logger.Info("Starting EventBus consumer on address:", contracts.AddressFloxProcess)
	consumer := v.Consumer(contracts.AddressFloxProcess)
	consumer.Handler(func(c core.FluxorContext, msg core.Message) error {
		body, ok := msg.Body().([]byte)
		if !ok {
			logger.Error("Invalid payload type")
			return msg.Reply(contracts.FloxProcessReply{OK: false, Error: "invalid_request"})
		}

		var req contracts.FloxProcessRequest
		if err := core.JSONDecode(body, &req); err != nil {
			logger.Error("Invalid JSON", "error", err)
			return msg.Reply(contracts.FloxProcessReply{OK: false, Error: "invalid_request"})
		}

		// Process the flow event
		logger.Info(fmt.Sprintf("FlowListener received event - requestId: %s, data: %v", req.RequestID, req.Data))

		// Reply with success
		return msg.Reply(contracts.FloxProcessReply{
			OK:        true,
			RequestID: req.RequestID,
			Result:    "processed_by_flow_listener",
		})
	})

	// Listen to logs events
	logger.Info("Starting EventBus consumer on address:", contracts.AddressLogs)
	logsConsumer := v.Consumer(contracts.AddressLogs)
	logsConsumer.Handler(func(c core.FluxorContext, msg core.Message) error {
		body, ok := msg.Body().([]byte)
		if !ok {
			return nil // Ignore invalid logs
		}

		var logEvent contracts.LogEvent
		if err := core.JSONDecode(body, &logEvent); err != nil {
			return nil // Ignore invalid logs
		}

		logger.Info(fmt.Sprintf("FlowListener received log - service: %s, message: %s", logEvent.Service, logEvent.Message))
		return nil
	})

	logger.Info("FlowListenerVerticle ready - listening to events")
	return nil
}

func (v *FlowListenerVerticle) Stop(ctx core.FluxorContext) error {
	logger := core.NewLoggerWithFileName().WithContext(ctx.Context())
	logger.Info("FlowListenerVerticle Stopped")
	return v.BaseVerticle.Stop(ctx)
}

