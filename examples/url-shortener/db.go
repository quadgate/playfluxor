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
// For licensing inquiries, please contact: support@fluxor.io

package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"
)

// URLShortenerService handles URL shortening operations
type URLShortenerService struct {
	db *sql.DB
}

func NewURLShortenerService(db *sql.DB) *URLShortenerService {
	return &URLShortenerService{db: db}
}

// ShortenURL creates a short URL for the given original URL
func (s *URLShortenerService) ShortenURL(ctx context.Context, originalURL string, customCode string) (string, error) {
	var shortCode string
	if customCode != "" {
		// Check if custom code already exists
		var exists bool
		err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM urls WHERE short_code = ?)", customCode).Scan(&exists)
		if err != nil {
			return "", fmt.Errorf("failed to check custom code: %w", err)
		}
		if exists {
			return "", errors.New("custom code already exists")
		}
		shortCode = customCode
	} else {
		// Generate unique short code
		for {
			shortCode = generateShortCode()
			var exists bool
			err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM urls WHERE short_code = ?)", shortCode).Scan(&exists)
			if err != nil {
				return "", fmt.Errorf("failed to check code uniqueness: %w", err)
			}
			if !exists {
				break
			}
		}
	}

	// Insert URL record
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO urls (short_code, original_url, created_at) VALUES (?, ?, ?)",
		shortCode, originalURL, time.Now())
	if err != nil {
		return "", fmt.Errorf("failed to insert URL: %w", err)
	}

	// Return full short URL (assuming base URL from environment or default)
	baseURL := getBaseURL()
	return fmt.Sprintf("%s/%s", baseURL, shortCode), nil
}

// GetOriginalURL retrieves the original URL for a given short code
func (s *URLShortenerService) GetOriginalURL(ctx context.Context, shortCode string) (string, error) {
	var originalURL string
	err := s.db.QueryRowContext(ctx,
		"SELECT original_url FROM urls WHERE short_code = ?",
		shortCode).Scan(&originalURL)
	if err != nil {
		return "", err
	}
	return originalURL, nil
}

// RecordClick records a click/access event
func (s *URLShortenerService) RecordClick(ctx context.Context, shortCode string, ipAddress string, userAgent string) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO clicks (short_code, ip_address, user_agent, clicked_at) VALUES (?, ?, ?, ?)",
		shortCode, ipAddress, userAgent, time.Now())
	if err != nil {
		return fmt.Errorf("failed to record click: %w", err)
	}
	return nil
}

// GetAnalytics retrieves analytics data for a short URL
func (s *URLShortenerService) GetAnalytics(ctx context.Context, shortCode string) (*Analytics, error) {
	// Get URL record
	var originalURL string
	var createdAt time.Time
	err := s.db.QueryRowContext(ctx,
		"SELECT original_url, created_at FROM urls WHERE short_code = ?",
		shortCode).Scan(&originalURL, &createdAt)
	if err != nil {
		return nil, err
	}

	// Get total clicks
	var totalClicks int
	err = s.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM clicks WHERE short_code = ?",
		shortCode).Scan(&totalClicks)
	if err != nil {
		return nil, fmt.Errorf("failed to count clicks: %w", err)
	}

	// Get unique IPs
	var uniqueIPs int
	err = s.db.QueryRowContext(ctx,
		"SELECT COUNT(DISTINCT ip_address) FROM clicks WHERE short_code = ?",
		shortCode).Scan(&uniqueIPs)
	if err != nil {
		return nil, fmt.Errorf("failed to count unique IPs: %w", err)
	}

	// Get recent clicks (last 100)
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, ip_address, user_agent, clicked_at FROM clicks WHERE short_code = ? ORDER BY clicked_at DESC LIMIT 100",
		shortCode)
	if err != nil {
		return nil, fmt.Errorf("failed to query clicks: %w", err)
	}
	defer rows.Close()

	var clicks []ClickRecord
	for rows.Next() {
		var click ClickRecord
		if err := rows.Scan(&click.ID, &click.IPAddress, &click.UserAgent, &click.ClickedAt); err != nil {
			return nil, fmt.Errorf("failed to scan click: %w", err)
		}
		click.ShortCode = shortCode
		clicks = append(clicks, click)
	}

	return &Analytics{
		ShortCode:   shortCode,
		OriginalURL: originalURL,
		CreatedAt:   createdAt,
		TotalClicks: totalClicks,
		Clicks:      clicks,
		UniqueIPs:   uniqueIPs,
	}, nil
}

// getBaseURL returns the base URL for short links
func getBaseURL() string {
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	return baseURL
}

