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

package handlers

import (
	"fmt"

	"github.com/fluxorio/fluxor/pkg/web"
	"github.com/fluxorio/fluxor/cmd/ssr-example/services"
)

// PostsHandler handles HTTP requests for posts
type PostsHandler struct {
	queryService *services.PostQueryService
}

// NewPostsHandler creates a new posts handler
func NewPostsHandler(queryService *services.PostQueryService) *PostsHandler {
	return &PostsHandler{
		queryService: queryService,
	}
}

// HandleListPosts handles GET /api/wordpress/posts
func (h *PostsHandler) HandleListPosts(ctx *web.FastRequestContext) error {
	// Parse query parameters
	opts := parseListPostsOptions(ctx)

	// Call query service
	result, err := h.queryService.ListPosts(ctx.Context(), opts)
	if err != nil {
		ctx.Error(fmt.Sprintf("Failed to fetch posts: %v", err), 500)
		return err
	}

	// Set cache headers
	ctx.RequestCtx.Response.Header.Set("Cache-Control", "public, max-age=300") // 5 minutes
	ctx.RequestCtx.Response.Header.Set("X-Cache-Status", "HIT")

	// Return JSON response
	return ctx.JSON(200, result)
}

// HandleGetPost handles GET /api/wordpress/posts/:id
func (h *PostsHandler) HandleGetPost(ctx *web.FastRequestContext) error {
	// Get post ID from path parameters
	postIDStr := ctx.Param("id")
	if postIDStr == "" {
		ctx.Error("Post ID is required", 400)
		return fmt.Errorf("post ID is required")
	}

	var postID int
	if _, err := fmt.Sscanf(postIDStr, "%d", &postID); err != nil {
		ctx.Error("Invalid post ID", 400)
		return fmt.Errorf("invalid post ID")
	}

	// Call query service
	post, err := h.queryService.GetPost(ctx.Context(), postID)
	if err != nil {
		ctx.Error(fmt.Sprintf("Failed to fetch post: %v", err), 500)
		return err
	}

	// Set cache headers
	ctx.RequestCtx.Response.Header.Set("Cache-Control", "public, max-age=300") // 5 minutes

	// Transform to API response format
	apiPost := map[string]interface{}{
		"id":         post.ID,
		"title":      post.Title,
		"content":    post.Content,
		"excerpt":    post.Excerpt,
		"link":       post.Link,
		"date":       post.Date.Format("2006-01-02T15:04:05"),
		"modified":   post.Modified.Format("2006-01-02T15:04:05"),
		"author":     post.Author,
		"categories": post.Categories,
		"tags":       post.Tags,
	}

	return ctx.JSON(200, apiPost)
}

// HandleGetPostBySlug handles GET /api/wordpress/posts/slug/:slug
func (h *PostsHandler) HandleGetPostBySlug(ctx *web.FastRequestContext) error {
	// Get slug from path parameters
	slug := ctx.Param("slug")
	if slug == "" {
		ctx.Error("Post slug is required", 400)
		return fmt.Errorf("post slug is required")
	}

	// Call query service
	post, err := h.queryService.GetPostBySlug(ctx.Context(), slug)
	if err != nil {
		ctx.Error(fmt.Sprintf("Failed to fetch post: %v", err), 500)
		return err
	}

	// Set cache headers
	ctx.RequestCtx.Response.Header.Set("Cache-Control", "public, max-age=300") // 5 minutes

	// Transform to API response format
	apiPost := map[string]interface{}{
		"id":         post.ID,
		"title":      post.Title,
		"content":    post.Content,
		"excerpt":    post.Excerpt,
		"link":       post.Link,
		"slug":       post.Slug,
		"date":       post.Date.Format("2006-01-02T15:04:05"),
		"modified":   post.Modified.Format("2006-01-02T15:04:05"),
		"author":     post.Author,
		"categories": post.Categories,
		"tags":       post.Tags,
	}

	return ctx.JSON(200, apiPost)
}

// parseListPostsOptions parses query parameters into ListPostsOptions
func parseListPostsOptions(ctx *web.FastRequestContext) services.ListPostsOptions {
	opts := services.ListPostsOptions{
		Page:    1,
		PerPage: 10,
		OrderBy: "date",
		Order:   "desc",
	}

	if pageStr := string(ctx.RequestCtx.QueryArgs().Peek("page")); pageStr != "" {
		if p := ctx.RequestCtx.QueryArgs().GetUintOrZero("page"); p > 0 {
			opts.Page = int(p)
		}
	}

	if perPageStr := string(ctx.RequestCtx.QueryArgs().Peek("per_page")); perPageStr != "" {
		if pp := ctx.RequestCtx.QueryArgs().GetUintOrZero("per_page"); pp > 0 {
			opts.PerPage = int(pp)
		}
	}

	if searchStr := string(ctx.RequestCtx.QueryArgs().Peek("search")); searchStr != "" {
		opts.Search = searchStr
	}

	// Parse categories (comma-separated)
	if categoriesStr := string(ctx.RequestCtx.QueryArgs().Peek("categories")); categoriesStr != "" {
		// Simple parsing - can be enhanced
		var categories []int
		// For now, just parse single category
		if catID := ctx.RequestCtx.QueryArgs().GetUintOrZero("categories"); catID > 0 {
			categories = append(categories, int(catID))
		}
		opts.Categories = categories
	}

	if orderByStr := string(ctx.RequestCtx.QueryArgs().Peek("orderby")); orderByStr != "" {
		opts.OrderBy = orderByStr
	}

	if orderStr := string(ctx.RequestCtx.QueryArgs().Peek("order")); orderStr != "" {
		opts.Order = orderStr
	}

	return opts
}
