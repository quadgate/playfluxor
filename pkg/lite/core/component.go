// Copyright (c) 2024-2026 Fluxor Framework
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
// For licensing inquiries, please contact: caokhang91@gmail.com

package core

// Component is the basic runtime unit (similar to a Verticle).
//
// This minimal API is intentionally dependency-free (no imports) to keep the
// dependency graph acyclic.
type Component interface {
	OnStart(ctx *FluxorContext) error
	OnStop() error
}
