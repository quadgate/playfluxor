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
	"testing"
	"time"
)

func TestPost_IsPublished(t *testing.T) {
	tests := []struct {
		name   string
		status string
		want   bool
	}{
		{"published", "publish", true},
		{"draft", "draft", false},
		{"private", "private", false},
		{"pending", "pending", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			post := NewPost(
				1, "Test", "test", "content", "excerpt", "link",
				time.Now(), time.Now(), 1, []int{}, []int{},
				tt.status, "post", 0,
			)
			if got := post.IsPublished(); got != tt.want {
				t.Errorf("IsPublished() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPost_IsPublic(t *testing.T) {
	tests := []struct {
		name   string
		status string
		postType string
		want   bool
	}{
		{"published post", "publish", "post", true},
		{"draft post", "draft", "post", false},
		{"published page", "publish", "page", false},
		{"published attachment", "publish", "attachment", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			post := NewPost(
				1, "Test", "test", "content", "excerpt", "link",
				time.Now(), time.Now(), 1, []int{}, []int{},
				tt.status, tt.postType, 0,
			)
			if got := post.IsPublic(); got != tt.want {
				t.Errorf("IsPublic() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPost_Validate(t *testing.T) {
	tests := []struct {
		name    string
		post    *Post
		wantErr bool
	}{
		{"valid post", NewPost(1, "Title", "slug", "content", "excerpt", "link",
			time.Now(), time.Now(), 1, []int{}, []int{}, "publish", "post", 0), false},
		{"invalid ID", NewPost(0, "Title", "slug", "content", "excerpt", "link",
			time.Now(), time.Now(), 1, []int{}, []int{}, "publish", "post", 0), true},
		{"empty title", NewPost(1, "", "slug", "content", "excerpt", "link",
			time.Now(), time.Now(), 1, []int{}, []int{}, "publish", "post", 0), true},
		{"empty slug", NewPost(1, "Title", "", "content", "excerpt", "link",
			time.Now(), time.Now(), 1, []int{}, []int{}, "publish", "post", 0), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.post.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
