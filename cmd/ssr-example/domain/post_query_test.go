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
)

func TestPostQuery_Validate(t *testing.T) {
	tests := []struct {
		name    string
		query   *PostQuery
		wantPage int
		wantPerPage int
		wantOrder string
	}{
		{"default values", &PostQuery{}, 1, 10, "desc"},
		{"zero page", &PostQuery{Page: 0}, 1, 10, "desc"},
		{"negative page", &PostQuery{Page: -1}, 1, 10, "desc"},
		{"zero per page", &PostQuery{PerPage: 0}, 1, 10, "desc"},
		{"negative per page", &PostQuery{PerPage: -1}, 1, 10, "desc"},
		{"too large per page", &PostQuery{PerPage: 200}, 1, 100, "desc"},
		{"invalid order", &PostQuery{Order: "invalid"}, 1, 10, "desc"},
		{"valid asc order", &PostQuery{Order: "asc"}, 1, 10, "asc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.query.Validate()
			if tt.query.Page != tt.wantPage {
				t.Errorf("Page = %v, want %v", tt.query.Page, tt.wantPage)
			}
			if tt.query.PerPage != tt.wantPerPage {
				t.Errorf("PerPage = %v, want %v", tt.query.PerPage, tt.wantPerPage)
			}
			if tt.query.Order != tt.wantOrder {
				t.Errorf("Order = %v, want %v", tt.query.Order, tt.wantOrder)
			}
		})
	}
}

func TestPostQuery_Offset(t *testing.T) {
	tests := []struct {
		name   string
		query  *PostQuery
		want   int
	}{
		{"page 1", &PostQuery{Page: 1, PerPage: 10}, 0},
		{"page 2", &PostQuery{Page: 2, PerPage: 10}, 10},
		{"page 3", &PostQuery{Page: 3, PerPage: 20}, 40},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.query.Offset(); got != tt.want {
				t.Errorf("Offset() = %v, want %v", got, tt.want)
			}
		})
	}
}
