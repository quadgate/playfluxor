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

package tcp

import "testing"

func TestBackpressureController_FailFast_CapacityExceeded(t *testing.T) {
	t.Parallel()

	bc := NewBackpressureController(2, 3600)

	if !bc.TryAcquire() {
		t.Fatalf("expected first acquire to succeed")
	}
	if !bc.TryAcquire() {
		t.Fatalf("expected second acquire to succeed")
	}
	if bc.TryAcquire() {
		t.Fatalf("expected third acquire to fail-fast")
	}

	m := bc.GetMetrics()
	if m.RejectedCount < 1 {
		t.Fatalf("expected rejected count to be >= 1, got %d", m.RejectedCount)
	}

	bc.Release()
	if !bc.TryAcquire() {
		t.Fatalf("expected acquire to succeed after release")
	}
}
