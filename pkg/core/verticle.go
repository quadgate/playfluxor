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
// For licensing inquiries, please contact: caokhang91@gmail.com

package core

// Verticle represents a unit of deployment in Fluxor
// Similar to Vert.x verticles, these are isolated units of work
type Verticle interface {
	// Start is called when the verticle is deployed
	Start(ctx FluxorContext) error

	// Stop is called when the verticle is undeployed
	Stop(ctx FluxorContext) error
}

// AsyncVerticle represents a verticle that handles asynchronous operations
type AsyncVerticle interface {
	Verticle

	// AsyncStart is called asynchronously when the verticle is deployed
	AsyncStart(ctx FluxorContext, resultHandler func(error))

	// AsyncStop is called asynchronously when the verticle is undeployed
	AsyncStop(ctx FluxorContext, resultHandler func(error))
}
