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

package workflow

import (
	"sync"
)

// nodeRegistry implements NodeRegistry.
type nodeRegistry struct {
	handlers map[NodeType]NodeHandler
	mu       sync.RWMutex
}

// NewNodeRegistry creates a new node registry with built-in handlers.
func NewNodeRegistry() NodeRegistry {
	r := &nodeRegistry{
		handlers: make(map[NodeType]NodeHandler),
	}
	r.registerBuiltins()
	return r
}

func (r *nodeRegistry) Register(nodeType NodeType, handler NodeHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.handlers[nodeType] = handler
}

func (r *nodeRegistry) Get(nodeType NodeType) (NodeHandler, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	h, ok := r.handlers[nodeType]
	return h, ok
}

func (r *nodeRegistry) registerBuiltins() {
	// Register all built-in node handlers
	r.handlers[NodeTypeNoOp] = noOpHandler
	r.handlers[NodeTypeSet] = setHandler
	r.handlers[NodeTypeVariable] = variableHandler
	r.handlers[NodeTypeCondition] = conditionHandler
	r.handlers[NodeTypeWait] = waitHandler
	r.handlers[NodeTypeError] = errorHandler
	r.handlers[NodeTypeLoop] = loopHandler
	r.handlers[NodeTypeSplit] = splitHandler
	r.handlers[NodeTypeMerge] = mergeHandler
	r.handlers[NodeTypeSwitch] = switchHandler
}
