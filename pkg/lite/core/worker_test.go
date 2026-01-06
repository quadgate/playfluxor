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

package core_test

import (
	"testing"
	"time"

	"github.com/fluxorio/fluxor/pkg/lite/core"
)

func TestWorkerPool_Submit(t *testing.T) {
	wp := core.NewWorkerPool(1, 10)
	defer wp.Shutdown()

	done := make(chan struct{})
	wp.Submit(func() {
		close(done)
	})

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for task")
	}
}
