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

package core

import (
	"sync"

	"github.com/fluxorio/fluxor/pkg/core/failfast"
)

// BaseRouter provides a Java-style abstract base class for routers
// It provides common router functionality and thread safety
type BaseRouter struct {
	// Name of the router (can be set by subclasses)
	name string

	// State management
	mu sync.RWMutex
}

// NewBaseRouter creates a new BaseRouter
func NewBaseRouter(name string) *BaseRouter {
	return &BaseRouter{
		name: name,
	}
}

// Name returns the router name
func (br *BaseRouter) Name() string {
	br.mu.RLock()
	defer br.mu.RUnlock()
	return br.name
}

// SetName sets the router name
func (br *BaseRouter) SetName(name string) {
	// Fail-fast: name cannot be empty
	failfast.If(name != "", "router name cannot be empty")
	br.mu.Lock()
	defer br.mu.Unlock()
	br.name = name
}
