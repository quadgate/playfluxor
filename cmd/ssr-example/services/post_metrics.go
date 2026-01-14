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
// For licensing inquiries, please contact: support@fluxor.io

package services

import (
	"sync"
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
)

// PostMetrics collects metrics from post query events
type PostMetrics struct {
	mu sync.RWMutex

	// Query metrics
	TotalQueries      int64
	SuccessfulQueries int64
	FailedQueries     int64

	// Post fetch metrics
	TotalPostsFetched int64

	// Cache metrics
	CacheHits   int64
	CacheMisses int64

	// Timing
	LastQueryTime time.Time
	AvgQueryTime  time.Duration
}

// NewPostMetrics creates a new post metrics collector
func NewPostMetrics() *PostMetrics {
	return &PostMetrics{}
}

// Start starts listening to EventBus events
func (m *PostMetrics) Start(eventBus core.EventBus) {
	// Subscribe to post query events
	consumer := eventBus.Consumer("post.query.started")
	consumer.Handler(func(ctx core.FluxorContext, msg core.Message) error {
		m.mu.Lock()
		m.TotalQueries++
		m.LastQueryTime = time.Now()
		m.mu.Unlock()
		return nil
	})

	consumer2 := eventBus.Consumer("post.fetched")
	consumer2.Handler(func(ctx core.FluxorContext, msg core.Message) error {
		var data map[string]interface{}
		if err := msg.DecodeBody(&data); err == nil {
			if count, ok := data["count"].(float64); ok {
				m.mu.Lock()
				m.TotalPostsFetched += int64(count)
				m.SuccessfulQueries++
				m.mu.Unlock()
			}
		}
		return nil
	})

	consumer3 := eventBus.Consumer("post.query.error")
	consumer3.Handler(func(ctx core.FluxorContext, msg core.Message) error {
		m.mu.Lock()
		m.FailedQueries++
		m.mu.Unlock()
		return nil
	})

	consumer4 := eventBus.Consumer("post.query.completed")
	consumer4.Handler(func(ctx core.FluxorContext, msg core.Message) error {
		m.mu.Lock()
		// Update average query time if available
		m.mu.Unlock()
		return nil
	})
}

// Stats returns current metrics
func (m *PostMetrics) Stats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	total := m.SuccessfulQueries + m.FailedQueries
	successRate := 0.0
	if total > 0 {
		successRate = float64(m.SuccessfulQueries) / float64(total) * 100
	}

	return map[string]interface{}{
		"total_queries":       m.TotalQueries,
		"successful_queries":  m.SuccessfulQueries,
		"failed_queries":     m.FailedQueries,
		"success_rate":       successRate,
		"total_posts_fetched": m.TotalPostsFetched,
		"cache_hits":         m.CacheHits,
		"cache_misses":       m.CacheMisses,
		"last_query_time":    m.LastQueryTime,
	}
}
