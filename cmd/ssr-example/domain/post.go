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

import (
	"time"
)

// Post represents a blog post in the domain
// This is a domain entity with business rules
type Post struct {
	ID          int
	Title       string
	Slug        string
	Content     string
	Excerpt     string
	Link        string
	Date        time.Time
	Modified    time.Time
	Author      int
	Categories  []int
	Tags        []int
	Status      string
	Type        string
	FeaturedMedia int
}

// IsPublished returns true if the post is published
func (p *Post) IsPublished() bool {
	return p.Status == "publish"
}

// IsPublic returns true if the post is public and published
func (p *Post) IsPublic() bool {
	return p.IsPublished() && p.Type == "post"
}

// Validate validates the post entity
func (p *Post) Validate() error {
	if p.ID <= 0 {
		return ErrInvalidPostID
	}
	if p.Title == "" {
		return &DomainError{
			Code:    "INVALID_TITLE",
			Message: "Post title cannot be empty",
		}
	}
	if p.Slug == "" {
		return &DomainError{
			Code:    "INVALID_SLUG",
			Message: "Post slug cannot be empty",
		}
	}
	return nil
}

// NewPost creates a new Post entity
func NewPost(
	id int,
	title string,
	slug string,
	content string,
	excerpt string,
	link string,
	date time.Time,
	modified time.Time,
	author int,
	categories []int,
	tags []int,
	status string,
	postType string,
	featuredMedia int,
) *Post {
	return &Post{
		ID:           id,
		Title:        title,
		Slug:         slug,
		Content:      content,
		Excerpt:      excerpt,
		Link:         link,
		Date:         date,
		Modified:     modified,
		Author:       author,
		Categories:   categories,
		Tags:         tags,
		Status:       status,
		Type:         postType,
		FeaturedMedia: featuredMedia,
	}
}
