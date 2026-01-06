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

package main

import "time"

// ShortenRequest represents the request to shorten a URL
type ShortenRequest struct {
	URL        string `json:"url"`
	CustomCode string `json:"custom_code,omitempty"`
}

// URLRecord represents a shortened URL in the database
type URLRecord struct {
	ID          int64     `json:"id"`
	ShortCode   string    `json:"short_code"`
	OriginalURL string    `json:"original_url"`
	CreatedAt   time.Time `json:"created_at"`
}

// ClickRecord represents a click/access record
type ClickRecord struct {
	ID        int64     `json:"id"`
	ShortCode string    `json:"short_code"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	ClickedAt time.Time `json:"clicked_at"`
}

// Analytics represents analytics data for a short URL
type Analytics struct {
	ShortCode   string        `json:"short_code"`
	OriginalURL string        `json:"original_url"`
	CreatedAt   time.Time     `json:"created_at"`
	TotalClicks int           `json:"total_clicks"`
	Clicks      []ClickRecord `json:"clicks,omitempty"`
	UniqueIPs   int           `json:"unique_ips"`
}
