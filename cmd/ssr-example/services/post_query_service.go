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
	"context"
	"fmt"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/cmd/ssr-example/domain"
)

// PostQueryService handles post queries with EventBus integration
type PostQueryService struct {
	repository domain.PostRepository
	eventBus   core.EventBus
}

// NewPostQueryService creates a new post query service
func NewPostQueryService(repository domain.PostRepository, eventBus core.EventBus) *PostQueryService {
	return &PostQueryService{
		repository: repository,
		eventBus:   eventBus,
	}
}

// PostsResult represents the result of a posts query
type PostsResult struct {
	Posts []*domain.Post `json:"posts"`
	Count int            `json:"count"`
	Page  int            `json:"page"`
	PerPage int          `json:"per_page"`
}

// ListPostsOptions represents options for listing posts
type ListPostsOptions struct {
	Page       int
	PerPage    int
	Search     string
	Categories []int
	Tags       []int
	OrderBy    string
	Order      string
}

// ListPosts lists posts matching the options
func (s *PostQueryService) ListPosts(ctx context.Context, opts ListPostsOptions) (*PostsResult, error) {
	logger := core.NewDefaultLogger()
	logger.Info(fmt.Sprintf("[Service] ListPosts called: page=%d, per_page=%d, search=%s", opts.Page, opts.PerPage, opts.Search))
	
	// Publish event: query started
	_ = s.eventBus.Publish("post.query.started", map[string]interface{}{
		"page":    opts.Page,
		"per_page": opts.PerPage,
		"search":  opts.Search,
	})

	// Convert to domain query
	query := &domain.PostQuery{
		Page:       opts.Page,
		PerPage:    opts.PerPage,
		Search:     opts.Search,
		Categories: opts.Categories,
		Tags:       opts.Tags,
		OrderBy:    opts.OrderBy,
		Order:      opts.Order,
		Status:     "publish", // Only published posts
	}
	
	logger.Info(fmt.Sprintf("[Service] Domain query: Page=%d, PerPage=%d, Status=%s, OrderBy=%s, Order=%s", 
		query.Page, query.PerPage, query.Status, query.OrderBy, query.Order))

	// Fetch from repository
	logger.Info("[Service] Calling repository.FindAll()")
	posts, err := s.repository.FindAll(ctx, query)
	if err != nil {
		logger.Error(fmt.Sprintf("[Service] Repository.FindAll() failed: %v", err))
		// Publish error event
		_ = s.eventBus.Publish("post.query.error", map[string]interface{}{
			"error": err.Error(),
		})
		return nil, fmt.Errorf("failed to list posts: %w", err)
	}

	logger.Info(fmt.Sprintf("[Service] Repository returned %d posts", len(posts)))
	if len(posts) > 0 {
		logger.Info(fmt.Sprintf("[Service] First post: ID=%d, Title=%s, Status=%s", 
			posts[0].ID, posts[0].Title, posts[0].Status))
	}

	// Publish success event
	_ = s.eventBus.Publish("post.fetched", map[string]interface{}{
		"count": len(posts),
		"page":  opts.Page,
	})

	// Publish query completed event
	_ = s.eventBus.Publish("post.query.completed", map[string]interface{}{
		"count": len(posts),
		"page":  opts.Page,
	})

	result := &PostsResult{
		Posts:   posts,
		Count:   len(posts),
		Page:    opts.Page,
		PerPage: opts.PerPage,
	}
	
	logger.Info(fmt.Sprintf("[Service] Returning result: %d posts, count=%d", len(result.Posts), result.Count))
	return result, nil
}

// GetPost gets a single post by ID
func (s *PostQueryService) GetPost(ctx context.Context, id int) (*domain.Post, error) {
	logger := core.NewDefaultLogger()
	logger.Info(fmt.Sprintf("[Service] GetPost called: id=%d", id))
	
	// Publish event: query started
	_ = s.eventBus.Publish("post.query.started", map[string]interface{}{
		"id": id,
	})

	logger.Info(fmt.Sprintf("[Service] Calling repository.FindByID(%d)", id))
	post, err := s.repository.FindByID(ctx, id)
	if err != nil {
		logger.Error(fmt.Sprintf("[Service] Repository.FindByID(%d) failed: %v", id, err))
		_ = s.eventBus.Publish("post.query.error", map[string]interface{}{
			"id":    id,
			"error": err.Error(),
		})
		return nil, err
	}

	logger.Info(fmt.Sprintf("[Service] Repository returned post: ID=%d, Title=%s, Status=%s", 
		post.ID, post.Title, post.Status))

	// Only return published posts
	if !post.IsPublished() {
		logger.Info(fmt.Sprintf("[Service] Post %d is not published (status=%s), returning error", id, post.Status))
		_ = s.eventBus.Publish("post.query.error", map[string]interface{}{
			"id":    id,
			"error": "post not published",
		})
		return nil, domain.ErrPostNotPublished
	}

	logger.Info(fmt.Sprintf("[Service] Post %d is published, returning", id))
	_ = s.eventBus.Publish("post.fetched", map[string]interface{}{
		"id": id,
	})

	return post, nil
}

// GetPostBySlug gets a single post by slug
func (s *PostQueryService) GetPostBySlug(ctx context.Context, slug string) (*domain.Post, error) {
	// Publish event: query started
	_ = s.eventBus.Publish("post.query.started", map[string]interface{}{
		"slug": slug,
	})

	post, err := s.repository.FindBySlug(ctx, slug)
	if err != nil {
		_ = s.eventBus.Publish("post.query.error", map[string]interface{}{
			"slug":  slug,
			"error": err.Error(),
		})
		return nil, err
	}

	// Only return published posts
	if !post.IsPublished() {
		_ = s.eventBus.Publish("post.query.error", map[string]interface{}{
			"slug":  slug,
			"error": "post not published",
		})
		return nil, domain.ErrPostNotPublished
	}

	_ = s.eventBus.Publish("post.fetched", map[string]interface{}{
		"slug": slug,
	})

	return post, nil
}
