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

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type testVerticle struct {
	mu      sync.RWMutex
	started bool
	stopped bool
}

func (v *testVerticle) Start(ctx FluxorContext) error {
	v.mu.Lock()
	v.started = true
	v.mu.Unlock()
	return nil
}

func (v *testVerticle) Stop(ctx FluxorContext) error {
	v.mu.Lock()
	v.stopped = true
	v.mu.Unlock()
	return nil
}

func (v *testVerticle) isStarted() bool {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.started
}

func (v *testVerticle) isStopped() bool {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.stopped
}

func TestGoCMD_DeployVerticle(t *testing.T) {
	ctx := context.Background()
	gocmd := NewGoCMD(ctx)
	defer gocmd.Close()

	// Test fail-fast: nil verticle
	_, err := gocmd.DeployVerticle(nil)
	if err == nil {
		t.Error("DeployVerticle() with nil verticle should fail")
	}

	// Test valid deployment
	verticle := &testVerticle{}
	deploymentID, err := gocmd.DeployVerticle(verticle)
	if err != nil {
		t.Errorf("DeployVerticle() error = %v", err)
	}
	if deploymentID == "" {
		t.Error("DeployVerticle() returned empty deployment ID")
	}

	// Start() is now synchronous, so verticle should be started immediately
	if !verticle.isStarted() {
		t.Error("Verticle should be started")
	}
}

func TestGoCMD_UndeployVerticle(t *testing.T) {
	ctx := context.Background()
	gocmd := NewGoCMD(ctx)
	defer gocmd.Close()

	// Test fail-fast: empty deployment ID
	err := gocmd.UndeployVerticle("")
	if err == nil {
		t.Error("UndeployVerticle() with empty ID should fail")
	}

	// Test fail-fast: non-existent deployment
	err = gocmd.UndeployVerticle("non-existent")
	if err == nil {
		t.Error("UndeployVerticle() with non-existent ID should fail")
	}

	// Deploy and undeploy
	verticle := &testVerticle{}
	deploymentID, err := gocmd.DeployVerticle(verticle)
	if err != nil {
		t.Fatalf("DeployVerticle() error = %v", err)
	}

	// Start() is now synchronous, so verticle should be started immediately
	if !verticle.isStarted() {
		t.Error("Verticle should be started")
	}

	err = gocmd.UndeployVerticle(deploymentID)
	if err != nil {
		t.Errorf("UndeployVerticle() error = %v", err)
	}

	// Wait for async stop to complete (Stop() is still async in goroutine)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if verticle.isStopped() {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !verticle.isStopped() {
		t.Error("Verticle should be stopped")
	}
}

func TestGoCMD_EventBus(t *testing.T) {
	ctx := context.Background()
	gocmd := NewGoCMD(ctx)
	defer gocmd.Close()

	eb := gocmd.EventBus()
	if eb == nil {
		t.Error("EventBus() should not return nil")
	}
}

func TestGoCMD_GetDeploymentState(t *testing.T) {
	ctx := context.Background()
	gocmd := NewGoCMD(ctx)
	defer gocmd.Close()

	// Test fail-fast: empty deployment ID
	state, err := gocmd.GetDeploymentState("")
	if err == nil {
		t.Error("GetDeploymentState() with empty ID should fail")
	}
	if state != StatePending {
		t.Errorf("GetDeploymentState() with empty ID should return StatePending, got %v", state)
	}
	if err != nil {
		if e, ok := err.(*EventBusError); ok {
			if e.Code != "INVALID_DEPLOYMENT_ID" {
				t.Errorf("Error code = %v, want 'INVALID_DEPLOYMENT_ID'", e.Code)
			}
		} else {
			t.Errorf("Expected EventBusError, got %T", err)
		}
	}

	// Test fail-fast: non-existent deployment
	state, err = gocmd.GetDeploymentState("non-existent")
	if err == nil {
		t.Error("GetDeploymentState() with non-existent ID should fail")
	}
	if state != StatePending {
		t.Errorf("GetDeploymentState() with non-existent ID should return StatePending, got %v", state)
	}
	if err != nil {
		if e, ok := err.(*EventBusError); ok {
			if e.Code != "DEPLOYMENT_NOT_FOUND" {
				t.Errorf("Error code = %v, want 'DEPLOYMENT_NOT_FOUND'", e.Code)
			}
		} else {
			t.Errorf("Expected EventBusError, got %T", err)
		}
	}

	// Test valid deployment
	verticle := &testVerticle{}
	deploymentID, err := gocmd.DeployVerticle(verticle)
	if err != nil {
		t.Fatalf("DeployVerticle() error = %v", err)
	}

	// Wait a bit for deployment to start
	time.Sleep(50 * time.Millisecond)

	state, err = gocmd.GetDeploymentState(deploymentID)
	if err != nil {
		t.Errorf("GetDeploymentState() error = %v", err)
	}
	if state != StateRunning {
		t.Errorf("Expected deployment state RUNNING, got %v", state)
	}
}

func TestNewGoCMDWithOptions_FailFast_EventBusFactoryErrorCancelsContext(t *testing.T) {
	parent := context.Background()

	wantErr := errors.New("factory failed")
	var factoryCtx context.Context

	vx, err := NewGoCMDWithOptions(parent, GoCMDOptions{
		EventBusFactory: func(ctx context.Context, _ GoCMD) (EventBus, error) {
			factoryCtx = ctx
			return nil, wantErr
		},
	})
	if err == nil {
		t.Fatalf("NewGoCMDWithOptions() expected error, got nil (vx=%v)", vx)
	}
	if !errors.Is(err, wantErr) {
		t.Fatalf("NewGoCMDWithOptions() error = %v, want %v", err, wantErr)
	}
	if factoryCtx == nil {
		t.Fatalf("expected factory to be invoked and capture ctx")
	}

	select {
	case <-factoryCtx.Done():
		// ok: fail-fast cleanup should cancel internal ctx
	case <-time.After(250 * time.Millisecond):
		t.Fatalf("expected internal context to be cancelled on factory error")
	}
}

type failingStartVerticle struct{}

func (v *failingStartVerticle) Start(ctx FluxorContext) error { return errors.New("start failed") }
func (v *failingStartVerticle) Stop(ctx FluxorContext) error  { return nil }

func TestGoCMD_DeployVerticle_FailFast_StartError(t *testing.T) {
	ctx := context.Background()
	gocmd := NewGoCMD(ctx)
	defer gocmd.Close()

	// Note: Start() runs in a goroutine, so DeployVerticle() returns successfully
	// even if Start() fails. The deployment state will be FAILED, but DeployVerticle
	// returns the deployment ID immediately.
	id, err := gocmd.DeployVerticle(&failingStartVerticle{})
	if err != nil {
		t.Fatalf("DeployVerticle() should return successfully (Start() runs async), got error: %v", err)
	}
	if id == "" {
		t.Fatalf("DeployVerticle() should return deployment ID, got empty")
	}

	// Wait a bit for Start() to fail in goroutine
	time.Sleep(100 * time.Millisecond)

	// Check deployment state - should be FAILED
	state, err := gocmd.GetDeploymentState(id)
	if err != nil {
		t.Fatalf("GetDeploymentState() error = %v", err)
	}
	if state != StateFailed {
		t.Errorf("Expected deployment state FAILED, got %v", state)
	}

	// Deployment should still be in map (not removed on async failure)
	if gocmd.DeploymentCount() != 1 {
		t.Errorf("expected 1 deployment (failed but still tracked), got %d", gocmd.DeploymentCount())
	}
}
