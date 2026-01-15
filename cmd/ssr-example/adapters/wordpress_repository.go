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

package adapters

import (
	"context"
	"fmt"
	"time"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/wordpress"
	"github.com/fluxorio/fluxor/cmd/ssr-example/domain"
)

// WordPressRepository implements PostRepository using WordPress REST API
type WordPressRepository struct {
	client *wordpress.Client
}

// NewWordPressRepository creates a new WordPress repository
func NewWordPressRepository(client *wordpress.Client) *WordPressRepository {
	return &WordPressRepository{
		client: client,
	}
}

// FindAll finds all posts matching the query
func (r *WordPressRepository) FindAll(ctx context.Context, query *domain.PostQuery) ([]*domain.Post, error) {
	logger := core.NewDefaultLogger()
	logger.Info(fmt.Sprintf("[Repository] FindAll called: Page=%d, PerPage=%d, Status=%s", query.Page, query.PerPage, query.Status))
	
	if err := query.Validate(); err != nil {
		logger.Error(fmt.Sprintf("[Repository] Query validation failed: %v", err))
		return nil, err
	}
	logger.Info("[Repository] Query validation passed")

	// Convert domain query to WordPress options
	opts := &wordpress.GetPostsOptions{
		Page:       query.Page,
		PerPage:    query.PerPage,
		Search:     query.Search,
		Categories: query.Categories,
		Tags:       query.Tags,
		OrderBy:    query.OrderBy,
		Order:      query.Order,
	}
	
	logger.Info(fmt.Sprintf("[Repository] WordPress options: Page=%d, PerPage=%d, OrderBy=%s, Order=%s", 
		opts.Page, opts.PerPage, opts.OrderBy, opts.Order))

	// Fetch from WordPress
	logger.Info("[Repository] Calling WordPress client.GetPosts()")
	wpPosts, err := r.client.GetPosts(ctx, opts)
	if err != nil {
		logger.Error(fmt.Sprintf("[Repository] WordPress client.GetPosts() failed: %v", err))
		return nil, fmt.Errorf("failed to fetch posts from WordPress: %w", err)
	}

	logger.Info(fmt.Sprintf("[Repository] WordPress returned %d posts", len(wpPosts)))
	if len(wpPosts) > 0 {
		logger.Info(fmt.Sprintf("[Repository] First WordPress post: ID=%d, Title=%s, Status=%s", 
			wpPosts[0].ID, wpPosts[0].Title.Rendered, wpPosts[0].Status))
	}

	// Transform WordPress posts to domain entities
	posts := make([]*domain.Post, 0, len(wpPosts))
	skippedCount := 0
	for i, wpPost := range wpPosts {
		// Only include published posts if status filter is set
		if query.Status != "" && wpPost.Status != query.Status {
			logger.Info(fmt.Sprintf("[Repository] Skipping post %d: status=%s (expected %s)", 
				wpPost.ID, wpPost.Status, query.Status))
			skippedCount++
			continue
		}

		post := r.transformToDomain(&wpPost)
		if post != nil {
			posts = append(posts, post)
			if i == 0 {
				logger.Info(fmt.Sprintf("[Repository] Transformed first post: ID=%d, Title=%s", post.ID, post.Title))
			}
		} else {
			logger.Info(fmt.Sprintf("[Repository] transformToDomain returned nil for post ID=%d", wpPost.ID))
		}
	}

	logger.Info(fmt.Sprintf("[Repository] Returning %d posts (skipped %d due to status filter)", len(posts), skippedCount))
	return posts, nil
}

// FindByID finds a post by ID
func (r *WordPressRepository) FindByID(ctx context.Context, id int) (*domain.Post, error) {
	logger := core.NewDefaultLogger()
	logger.Info(fmt.Sprintf("[Repository] FindByID called: id=%d", id))
	
	if id <= 0 {
		logger.Error(fmt.Sprintf("[Repository] Invalid post ID: %d", id))
		return nil, domain.ErrInvalidPostID
	}

	logger.Info(fmt.Sprintf("[Repository] Calling WordPress client.GetPost(%d)", id))
	wpPost, err := r.client.GetPost(ctx, id)
	if err != nil {
		logger.Error(fmt.Sprintf("[Repository] WordPress client.GetPost(%d) failed: %v", id, err))
		return nil, fmt.Errorf("failed to fetch post %d: %w", id, err)
	}

	if wpPost == nil {
		logger.Info(fmt.Sprintf("[Repository] WordPress returned nil for post ID %d", id))
		return nil, domain.ErrPostNotFound
	}

	logger.Info(fmt.Sprintf("[Repository] WordPress returned post: ID=%d, Title=%s, Status=%s", 
		wpPost.ID, wpPost.Title.Rendered, wpPost.Status))

	post := r.transformToDomain(wpPost)
	if post == nil {
		logger.Info(fmt.Sprintf("[Repository] transformToDomain returned nil for post ID %d", id))
		return nil, domain.ErrPostNotFound
	}

	logger.Info(fmt.Sprintf("[Repository] Transformed post: ID=%d, Title=%s", post.ID, post.Title))
	return post, nil
}

// FindBySlug finds a post by slug
func (r *WordPressRepository) FindBySlug(ctx context.Context, slug string) (*domain.Post, error) {
	if slug == "" {
		return nil, domain.ErrInvalidSlug
	}

	wpPost, err := r.client.GetPostBySlug(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch post by slug %s: %w", slug, err)
	}

	if wpPost == nil {
		return nil, domain.ErrPostNotFound
	}

	post := r.transformToDomain(wpPost)
	if post == nil {
		return nil, domain.ErrPostNotFound
	}

	return post, nil
}

// transformToDomain transforms a WordPress post to a domain Post entity
func (r *WordPressRepository) transformToDomain(wpPost *wordpress.Post) *domain.Post {
	if wpPost == nil {
		return nil
	}

	// Parse dates
	date, err := time.Parse(time.RFC3339, wpPost.Date)
	if err != nil {
		// Try alternative format
		date, _ = time.Parse("2006-01-02T15:04:05", wpPost.Date)
	}

	modified, err := time.Parse(time.RFC3339, wpPost.Modified)
	if err != nil {
		// Try alternative format
		modified, _ = time.Parse("2006-01-02T15:04:05", wpPost.Modified)
	}

	return domain.NewPost(
		wpPost.ID,
		wpPost.Title.Rendered,
		wpPost.Slug,
		wpPost.Content.Rendered,
		wpPost.Excerpt.Rendered,
		wpPost.Link,
		date,
		modified,
		wpPost.Author,
		wpPost.Categories,
		wpPost.Tags,
		wpPost.Status,
		wpPost.Type,
		wpPost.FeaturedMedia,
	)
}
