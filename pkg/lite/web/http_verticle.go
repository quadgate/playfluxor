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

package web

import (
	"net/http"
	"time"

	"github.com/fluxorio/fluxor/pkg/lite/core"
	"github.com/fluxorio/fluxor/pkg/lite/fx"
)

type HttpVerticle struct {
	port   string
	router *Router
	server *http.Server
}

func NewHttpVerticle(port string, router *Router) *HttpVerticle {
	return &HttpVerticle{port: port, router: router}
}

func (v *HttpVerticle) OnStart(ctx *core.FluxorContext) error {
	ctx.Log().Info("HttpVerticle listening", "port", v.port)

	handler := func(w http.ResponseWriter, r *http.Request) {
		c := fx.NewContext(w, r, ctx)
		if err := v.router.Handle(c); err != nil {
			ctx.Log().Error("handler error", "err", err)
		}
	}

	v.server = &http.Server{
		Addr:              ":" + v.port,
		Handler:           http.HandlerFunc(handler),
		ReadHeaderTimeout: 5 * time.Second, // mitigate Slowloris
	}

	go func() {
		if err := v.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			ctx.Log().Error("server crashed", "err", err)
		}
	}()

	return nil
}

func (v *HttpVerticle) OnStop() error {
	if v.server != nil {
		return v.server.Close()
	}
	return nil
}
