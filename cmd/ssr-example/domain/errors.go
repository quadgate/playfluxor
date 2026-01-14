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

import "fmt"

// DomainError represents a domain-specific error
type DomainError struct {
	Code    string
	Message string
}

func (e *DomainError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Domain error codes
var (
	ErrPostNotFound = &DomainError{
		Code:    "POST_NOT_FOUND",
		Message: "Post not found",
	}

	ErrInvalidPostID = &DomainError{
		Code:    "INVALID_POST_ID",
		Message: "Invalid post ID",
	}

	ErrInvalidSlug = &DomainError{
		Code:    "INVALID_SLUG",
		Message: "Invalid post slug",
	}

	ErrPostNotPublished = &DomainError{
		Code:    "POST_NOT_PUBLISHED",
		Message: "Post is not published",
	}
)
