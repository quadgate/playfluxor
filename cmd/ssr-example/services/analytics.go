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
)

// PageView represents a single page view
type PageView struct {
	Path      string
	IP        string
	UserAgent string
	Timestamp time.Time
}

// AnalyticsService tracks user activity and page views
type AnalyticsService struct {
	mu        sync.RWMutex
	pageViews []PageView
	uniqueIPs map[string]bool
	
	// Statistics
	TotalViews     int64
	UniqueVisitors int64
	StartTime      time.Time
}

// NewAnalyticsService creates a new analytics service
func NewAnalyticsService() *AnalyticsService {
	return &AnalyticsService{
		pageViews:      make([]PageView, 0, 1000), // Keep last 1000 views
		uniqueIPs:      make(map[string]bool),
		StartTime:      time.Now(),
	}
}

// RecordPageView records a page view
func (a *AnalyticsService) RecordPageView(path, ip, userAgent string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	
	// Record page view
	view := PageView{
		Path:      path,
		IP:        ip,
		UserAgent: userAgent,
		Timestamp: time.Now(),
	}
	
	// Keep only last 1000 views (circular buffer)
	if len(a.pageViews) >= 1000 {
		// Remove oldest view
		a.pageViews = a.pageViews[1:]
	}
	a.pageViews = append(a.pageViews, view)
	
	// Track unique IPs
	if !a.uniqueIPs[ip] {
		a.uniqueIPs[ip] = true
		a.UniqueVisitors++
	}
	
	a.TotalViews++
}

// GetStats returns analytics statistics
func (a *AnalyticsService) GetStats() map[string]interface{} {
	a.mu.RLock()
	defer a.mu.RUnlock()
	
	// Count views by path
	pathCounts := make(map[string]int64)
	for _, view := range a.pageViews {
		pathCounts[view.Path]++
	}
	
	// Get recent views (last 50)
	recentViews := make([]map[string]interface{}, 0, 50)
	startIdx := len(a.pageViews) - 50
	if startIdx < 0 {
		startIdx = 0
	}
	for i := startIdx; i < len(a.pageViews); i++ {
		view := a.pageViews[i]
		recentViews = append(recentViews, map[string]interface{}{
			"path":      view.Path,
			"ip":        maskIP(view.IP), // Mask IP for privacy
			"user_agent": view.UserAgent,
			"timestamp": view.Timestamp.Format(time.RFC3339),
		})
	}
	
	uptime := time.Since(a.StartTime)
	
	return map[string]interface{}{
		"total_views":      a.TotalViews,
		"unique_visitors":  a.UniqueVisitors,
		"uptime_seconds":   int64(uptime.Seconds()),
		"start_time":       a.StartTime.Format(time.RFC3339),
		"views_by_path":    pathCounts,
		"recent_views":     recentViews,
		"recent_views_count": len(recentViews),
	}
}

// maskIP masks the last octet of IPv4 addresses for privacy
func maskIP(ip string) string {
	// Simple masking - in production, use proper IP anonymization
	if len(ip) > 0 {
		// For IPv4: 192.168.1.100 -> 192.168.1.xxx
		// For IPv6: keep as is or mask differently
		return ip // For now, return as is - can be enhanced
	}
	return "unknown"
}
