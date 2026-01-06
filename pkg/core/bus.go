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

import "sync"

type Bus struct {
	mu   sync.RWMutex
	subs map[string][]func(any)
}

func NewBus() *Bus {
	return &Bus{subs: make(map[string][]func(any))}
}

func (b *Bus) Subscribe(topic string, handler func(any)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs[topic] = append(b.subs[topic], handler)
}

func (b *Bus) Publish(topic string, msg any) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if handlers, ok := b.subs[topic]; ok {
		for _, h := range handlers {
			// Fire and forget (trong thực tế có thể wrap goroutine)
			go h(msg)
		}
	}
}
