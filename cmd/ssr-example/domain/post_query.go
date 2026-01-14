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

package domain

// PostQuery represents query options for fetching posts
// This is a value object in the domain layer
type PostQuery struct {
	Page       int
	PerPage    int
	Search     string
	Categories []int
	Tags       []int
	OrderBy    string
	Order      string
	Status     string // Filter by status (default: "publish")
}

// DefaultPostQuery returns a default PostQuery
func DefaultPostQuery() *PostQuery {
	return &PostQuery{
		Page:    1,
		PerPage: 10,
		OrderBy: "date",
		Order:   "desc",
		Status:  "publish", // Only published posts by default
	}
}

// Validate validates the query options
func (q *PostQuery) Validate() error {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PerPage < 1 {
		q.PerPage = 10
	}
	if q.PerPage > 100 {
		q.PerPage = 100 // Max limit
	}
	if q.OrderBy == "" {
		q.OrderBy = "date"
	}
	if q.Order != "asc" && q.Order != "desc" {
		q.Order = "desc"
	}
	if q.Status == "" {
		q.Status = "publish"
	}
	return nil
}

// Offset calculates the offset for pagination
func (q *PostQuery) Offset() int {
	return (q.Page - 1) * q.PerPage
}
