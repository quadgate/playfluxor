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

package core_test

import (
	"sync"
	"testing"
	"time"

	"github.com/fluxorio/fluxor/pkg/lite/core"
)

func TestBus_PublishSubscribe(t *testing.T) {
	bus := core.NewBus()

	var (
		mu  sync.Mutex
		got []any
		wg  sync.WaitGroup
	)

	wg.Add(2)
	unsub1 := bus.Subscribe("topic", func(msg any) {
		mu.Lock()
		got = append(got, msg)
		mu.Unlock()
		wg.Done()
	})
	unsub2 := bus.Subscribe("topic", func(msg any) {
		mu.Lock()
		got = append(got, msg)
		mu.Unlock()
		wg.Done()
	})
	defer unsub1()
	defer unsub2()

	bus.Publish("topic", "hello")

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for subscribers")
	}

	mu.Lock()
	defer mu.Unlock()
	if len(got) != 2 {
		t.Fatalf("got %d messages, want 2", len(got))
	}
}
