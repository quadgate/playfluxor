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
	if err := query.Validate(); err != nil {
		return nil, err
	}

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

	// Fetch from WordPress
	wpPosts, err := r.client.GetPosts(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch posts from WordPress: %w", err)
	}

	// Transform WordPress posts to domain entities
	posts := make([]*domain.Post, 0, len(wpPosts))
	for _, wpPost := range wpPosts {
		// Only include published posts if status filter is set
		if query.Status != "" && wpPost.Status != query.Status {
			continue
		}

		post := r.transformToDomain(&wpPost)
		if post != nil {
			posts = append(posts, post)
		}
	}

	return posts, nil
}

// FindByID finds a post by ID
func (r *WordPressRepository) FindByID(ctx context.Context, id int) (*domain.Post, error) {
	if id <= 0 {
		return nil, domain.ErrInvalidPostID
	}

	wpPost, err := r.client.GetPost(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch post %d: %w", id, err)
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
