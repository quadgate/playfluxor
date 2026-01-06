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

package core

import (
	"context"
	"log/slog"
)

type FluxorContext struct {
	id     string
	bus    *Bus
	worker *WorkerPool
	stdCtx context.Context
	logger *slog.Logger
}

func NewFluxorContext(stdCtx context.Context, bus *Bus, wp *WorkerPool, id string) *FluxorContext {
	if stdCtx == nil {
		stdCtx = context.Background()
	}
	return &FluxorContext{
		id:     id,
		bus:    bus,
		worker: wp,
		stdCtx: stdCtx,
		logger: slog.Default().With("component_id", id),
	}
}

func (c *FluxorContext) ID() string           { return c.id }
func (c *FluxorContext) Bus() *Bus            { return c.bus }
func (c *FluxorContext) Worker() *WorkerPool  { return c.worker }
func (c *FluxorContext) Log() *slog.Logger    { return c.logger }
func (c *FluxorContext) Ctx() context.Context { return c.stdCtx }
