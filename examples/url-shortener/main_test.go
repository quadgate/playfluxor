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

package main

import (
	"context"
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	if err := runMigrations(db); err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	return db
}

func TestURLShortenerService_ShortenURL(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewURLShortenerService(db)
	ctx := context.Background()

	// Test shortening a URL
	shortURL, err := service.ShortenURL(ctx, "https://example.com", "")
	if err != nil {
		t.Fatalf("Failed to shorten URL: %v", err)
	}

	if shortURL == "" {
		t.Error("Short URL should not be empty")
	}

	// Test custom code
	customCode := "test123"
	_, err = service.ShortenURL(ctx, "https://example2.com", customCode)
	if err != nil {
		t.Fatalf("Failed to shorten URL with custom code: %v", err)
	}

	// Verify custom code was used
	originalURL, err := service.GetOriginalURL(ctx, customCode)
	if err != nil {
		t.Fatalf("Failed to get original URL: %v", err)
	}

	if originalURL != "https://example2.com" {
		t.Errorf("Expected original URL to be https://example2.com, got %s", originalURL)
	}

	// Test duplicate custom code
	_, err = service.ShortenURL(ctx, "https://example3.com", customCode)
	if err == nil {
		t.Error("Expected error when using duplicate custom code")
	}
}

func TestURLShortenerService_GetOriginalURL(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewURLShortenerService(db)
	ctx := context.Background()

	// Shorten a URL
	shortURL, err := service.ShortenURL(ctx, "https://example.com", "")
	if err != nil {
		t.Fatalf("Failed to shorten URL: %v", err)
	}

	// Extract code from short URL (assuming format: baseURL/code)
	code := shortURL[len(shortURL)-8:] // Last 8 characters should be the code

	// Get original URL
	originalURL, err := service.GetOriginalURL(ctx, code)
	if err != nil {
		t.Fatalf("Failed to get original URL: %v", err)
	}

	if originalURL != "https://example.com" {
		t.Errorf("Expected original URL to be https://example.com, got %s", originalURL)
	}

	// Test non-existent code
	_, err = service.GetOriginalURL(ctx, "nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent code")
	}
}

func TestURLShortenerService_RecordClick(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewURLShortenerService(db)
	ctx := context.Background()

	// Shorten a URL
	shortURL, err := service.ShortenURL(ctx, "https://example.com", "")
	if err != nil {
		t.Fatalf("Failed to shorten URL: %v", err)
	}

	code := shortURL[len(shortURL)-8:]

	// Record a click
	err = service.RecordClick(ctx, code, "127.0.0.1", "test-agent")
	if err != nil {
		t.Fatalf("Failed to record click: %v", err)
	}

	// Verify click was recorded
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM clicks WHERE short_code = ?", code).Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query clicks: %v", err)
	}

	if count != 1 {
		t.Errorf("Expected 1 click, got %d", count)
	}
}

func TestURLShortenerService_GetAnalytics(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	service := NewURLShortenerService(db)
	ctx := context.Background()

	// Shorten a URL
	shortURL, err := service.ShortenURL(ctx, "https://example.com", "")
	if err != nil {
		t.Fatalf("Failed to shorten URL: %v", err)
	}

	code := shortURL[len(shortURL)-8:]

	// Record multiple clicks
	service.RecordClick(ctx, code, "127.0.0.1", "agent1")
	service.RecordClick(ctx, code, "127.0.0.2", "agent2")
	service.RecordClick(ctx, code, "127.0.0.1", "agent1") // Same IP

	// Get analytics
	analytics, err := service.GetAnalytics(ctx, code)
	if err != nil {
		t.Fatalf("Failed to get analytics: %v", err)
	}

	if analytics.TotalClicks != 3 {
		t.Errorf("Expected 3 total clicks, got %d", analytics.TotalClicks)
	}

	if analytics.UniqueIPs != 2 {
		t.Errorf("Expected 2 unique IPs, got %d", analytics.UniqueIPs)
	}

	if analytics.OriginalURL != "https://example.com" {
		t.Errorf("Expected original URL to be https://example.com, got %s", analytics.OriginalURL)
	}

	if len(analytics.Clicks) != 3 {
		t.Errorf("Expected 3 click records, got %d", len(analytics.Clicks))
	}
}

func TestGenerateShortCode(t *testing.T) {
	// Generate multiple codes and check they're mostly unique
	codes := make(map[string]bool)
	for i := 0; i < 100; i++ {
		code := generateShortCode()
		if len(code) != shortCodeLength {
			t.Errorf("Expected code length to be %d, got %d", shortCodeLength, len(code))
		}
		codes[code] = true
	}

	// With 100 random codes, we should have at least 95 unique ones (very high probability)
	if len(codes) < 95 {
		t.Errorf("Expected at least 95 unique codes out of 100, got %d", len(codes))
	}
}

func TestRunMigrations(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	err = runMigrations(db)
	if err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	// Verify tables exist
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('urls', 'clicks')").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query tables: %v", err)
	}

	if count != 2 {
		t.Errorf("Expected 2 tables, got %d", count)
	}
}

