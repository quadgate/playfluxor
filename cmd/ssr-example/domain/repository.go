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

import "context"

// PostRepository defines the interface for post storage operations
// This interface belongs to the domain layer (dependency inversion)
type PostRepository interface {
	// FindAll finds all posts matching the query
	FindAll(ctx context.Context, query *PostQuery) ([]*Post, error)

	// FindByID finds a post by ID
	FindByID(ctx context.Context, id int) (*Post, error)

	// FindBySlug finds a post by slug
	FindBySlug(ctx context.Context, slug string) (*Post, error)
}
