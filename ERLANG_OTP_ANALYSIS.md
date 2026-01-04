# Erlang/OTP Analysis and Implementation Plan for Fluxor

## Executive Summary

This document analyzes how to evolve Fluxor toward Erlang/OTP patterns and provides an implementation plan. Erlang/OTP is one of the most reliable platforms ever created, and its patterns are highly relevant for building fault-tolerant systems in Go.

---

## Current State Analysis

### What Fluxor Already Has (Erlang/OTP-like)

✅ **Verticles (Similar to Processes)**:
- Isolated deployment units
- Event-driven message processing
- Per-verticle event loops (sequential processing)
- Lifecycle management (Start/Stop)

✅ **Event Bus (Similar to Message Passing)**:
- Publish/subscribe messaging
- Request/reply patterns
- Decoupled communication
- No shared state between verticles

✅ **Deployment System (Similar to Process Registry)**:
- Verticle deployment and lifecycle
- State machine for deployment states
- Deployment ID tracking

✅ **Fail-Fast Philosophy**:
- Immediate error detection
- Input validation
- Error propagation

### What's Missing (Key Erlang/OTP Features)

❌ **Supervision Trees**:
- No automatic restart on failure
- No parent-child supervision relationships
- No restart strategies

❌ **"Let It Crash" Philosophy**:
- Currently errors stop the system
- No automatic recovery
- No isolation of failures

❌ **Supervisor Behaviors**:
- No supervisor processes
- No restart strategies (one-for-one, one-for-all, rest-for-one)
- No maximum restart frequency limits

❌ **Process Monitoring**:
- No link/monitor mechanisms
- No exit signals between processes
- No automatic cleanup on process death

❌ **GenServer/GenFSM Patterns**:
- No standardized server behaviors
- No state machine behaviors

❌ **Hot Code Reloading**:
- No code upgrade without restart
- No version management

❌ **Distributed Processes**:
- No built-in distribution
- No remote process registry

---

## Erlang/OTP Core Concepts

### 1. Supervision Trees

**Concept**: Parent processes supervise child processes. If a child crashes, the supervisor restarts it automatically.

**Erlang Example**:
```erlang
% Supervisor specification
init([]) ->
    SupervisorSpec = #{
        strategy => one_for_one,  % Restart strategy
        intensity => 5,            % Max 5 restarts
        period => 10,              % Within 10 seconds
        children => [
            #{id => worker1, start => {worker, start_link, []}},
            #{id => worker2, start => {worker, start_link, []}}
        ]
    },
    {ok, {SupervisorSpec, []}}.
```

**Fluxor Equivalent (Proposed)**:
```go
// Supervisor configuration
type SupervisorSpec struct {
    Strategy RestartStrategy  // one-for-one, one-for-all, rest-for-one
    Intensity int            // Max restarts
    Period time.Duration     // Within this period
    Children []ChildSpec     // Child verticles to supervise
}
```

### 2. "Let It Crash" Philosophy

**Concept**: Don't try to handle every possible error. Let processes crash, and let supervisors handle recovery.

**Erlang Approach**:
- Processes crash on unexpected errors
- Supervisors detect crashes and restart
- System continues operating despite failures

**Fluxor Approach (Current)**:
- Errors propagate and stop execution
- No automatic recovery
- System stops on critical errors

**Fluxor Approach (Proposed)**:
- Verticles can "crash" (return error from Start/Stop)
- Supervisors detect failures and restart
- System continues with other verticles running

### 3. Process Links and Monitors

**Concept**: Processes can link to each other. If one crashes, linked processes are notified.

**Erlang Mechanisms**:
- `link(Pid)`: Bidirectional link (both processes notified)
- `monitor(process, Pid)`: One-way monitor (only monitorer notified)
- `exit(Pid, Reason)`: Send exit signal

**Fluxor Equivalent (Proposed)**:
- Verticle links (bidirectional failure notification)
- Verticle monitors (one-way monitoring)
- Exit signals propagated through EventBus

### 4. Restart Strategies

**Concept**: Different strategies for restarting child processes when one fails.

**Strategies**:
1. **one-for-one**: Restart only the failed child
2. **one-for-all**: Restart all children when one fails
3. **rest-for-one**: Restart failed child and all children started after it

**Fluxor Equivalent (Proposed)**:
```go
type RestartStrategy string

const (
    RestartStrategyOneForOne  RestartStrategy = "one-for-one"
    RestartStrategyOneForAll  RestartStrategy = "one-for-all"
    RestartStrategyRestForOne RestartStrategy = "rest-for-one"
)
```

### 5. Maximum Restart Frequency

**Concept**: Limit restart frequency to prevent restart loops.

**Erlang Approach**:
- Max `intensity` restarts within `period` seconds
- If exceeded, supervisor shuts down all children and terminates

**Fluxor Equivalent (Proposed)**:
```go
type RestartConfig struct {
    MaxRestarts int           // Maximum number of restarts
    Within      time.Duration // Within this time period
}
```

---

## Implementation Plan

### Phase 1: Core Supervision (Priority: High)

**Goal**: Implement basic supervision trees with restart capabilities.

#### 1.1 Supervisor Verticle

**File**: `pkg/core/supervisor.go`

```go
type SupervisorVerticle struct {
    *BaseVerticle
    spec SupervisorSpec
    children map[ChildID]*SupervisedChild
    restartCount map[ChildID]int
    lastRestart map[ChildID]time.Time
    mu sync.RWMutex
}

type SupervisorSpec struct {
    Strategy RestartStrategy
    Config   RestartConfig
    Children []ChildSpec
}

type ChildSpec struct {
    ID      ChildID
    Verticle Verticle
    Restart RestartType  // permanent, temporary, transient
}

type SupervisedChild struct {
    ID        ChildID
    Verticle  Verticle
    DeploymentID string
    State     ChildState
}
```

**Key Features**:
- Start children on supervisor start
- Monitor children for failures
- Restart children according to strategy
- Track restart frequency
- Shutdown children on supervisor stop

#### 1.2 Child Monitoring

**Mechanism**: Extend deployment system to notify supervisors of child failures.

**Approach**:
- Supervisor subscribes to child deployment state changes
- Deployment system publishes state change events
- Supervisor handles failures and restarts

#### 1.3 Restart Strategies

**Implementation**:
- `one-for-one`: Restart only failed child
- `one-for-all`: Restart all children
- `rest-for-one`: Restart failed child + subsequent children

#### 1.4 Restart Frequency Limits

**Implementation**:
- Track restart count per child
- Track restart timestamps
- If limit exceeded, shutdown supervisor (escalate to parent)

### Phase 2: Process Links and Monitors (Priority: Medium)

**Goal**: Implement link and monitor mechanisms for process failure notification.

#### 2.1 Verticle Links

**File**: `pkg/core/link.go`

```go
type LinkManager struct {
    links map[DeploymentID][]DeploymentID  // bidirectional links
    monitors map[DeploymentID]map[DeploymentID]bool  // one-way monitors
}

func (v *BaseVerticle) Link(target DeploymentID) error
func (v *BaseVerticle) Unlink(target DeploymentID) error
func (v *BaseVerticle) Monitor(target DeploymentID) MonitorRef
func (v *BaseVerticle) Demonitor(ref MonitorRef) error
```

#### 2.2 Exit Signals

**Implementation**:
- When verticle fails, send exit signals to linked verticles
- Monitor refs deliver exit notifications
- Linked verticles can handle or crash based on exit reason

### Phase 3: GenServer Pattern (Priority: Medium)

**Goal**: Implement GenServer-like behavior for stateful servers.

#### 3.1 GenServer Verticle

**File**: `pkg/core/genserver.go`

```go
type GenServerVerticle struct {
    *BaseVerticle
    state interface{}
    callHandlers map[string]CallHandler
    castHandlers map[string]CastHandler
}

type CallHandler func(ctx context.Context, state interface{}, msg interface{}) (interface{}, interface{}, error)
type CastHandler func(ctx context.Context, state interface{}, msg interface{}) interface{}

func (gs *GenServerVerticle) Call(address string, msg interface{}, timeout time.Duration) (interface{}, error)
func (gs *GenServerVerticle) Cast(address string, msg interface{}) error
```

**Features**:
- Synchronous calls (request/reply)
- Asynchronous casts (fire-and-forget)
- State management
- Generic message handling

### Phase 4: Hot Code Reloading (Priority: Low)

**Goal**: Enable code upgrades without full restart.

**Approach**:
- Version management for verticles
- Code module loading
- State preservation during upgrade
- Rollback capability

**Note**: This is complex in Go (compiled language) and may not be feasible without significant architectural changes.

### Phase 5: Distributed Processes (Priority: Low)

**Goal**: Built-in support for distributed verticles.

**Approach**:
- Remote deployment registry
- Distributed EventBus (NATS/JetStream)
- Network transparency for verticle communication
- Node discovery and clustering

**Note**: Partially exists (clustered EventBus via NATS), but needs expansion.

---

## Detailed Design: Supervision System

### Architecture

```mermaid
flowchart TD
    Root[Root Supervisor] --> SV1[Supervisor Verticle 1]
    Root --> SV2[Supervisor Verticle 2]
    SV1 --> V1[Worker Verticle 1]
    SV1 --> V2[Worker Verticle 2]
    SV1 --> V3[Worker Verticle 3]
    SV2 --> V4[Worker Verticle 4]
    
    V2 -.crash.-> SV1
    SV1 -.restart.-> V2
    
    style V2 fill:#ffcccc
    style SV1 fill:#ccffcc
```

### Supervisor Lifecycle

1. **Start**: Supervisor starts all children
2. **Monitor**: Supervisor monitors child states
3. **Failure Detection**: Child failure detected via deployment state
4. **Restart Decision**: Check restart strategy and frequency limits
5. **Restart**: Restart child(ren) according to strategy
6. **Escalation**: If restart limit exceeded, supervisor shuts down

### Integration with Deployment System

**Current**: Deployment system manages verticle lifecycle independently.

**Proposed**: Supervision layer wraps deployment system:

```
Supervisor
  └──> DeployVerticle(child)
        └──> Deployment System
              └──> Start child
              └──> Monitor state
              └──> Notify supervisor on failure
```

### Failure Detection

**Mechanism**: EventBus notifications from deployment system

```go
// Deployment system publishes state changes
eventBus.Publish("deployment.state.changed", map[string]interface{}{
    "deploymentID": id,
    "state": "FAILED",
    "error": err,
})

// Supervisor subscribes
supervisor.Consumer("deployment.state.changed").Handler(func(msg Message) {
    // Handle child failure
})
```

---

## Example: Supervisor Usage

### Before (Current)

```go
func main() {
    app, _ := entrypoint.NewMainVerticle("config.json")
    
    // Manual deployment, no supervision
    app.DeployVerticle(NewWorkerVerticle())
    app.DeployVerticle(NewWorkerVerticle())
    
    app.Start()
}
```

### After (With Supervision)

```go
func main() {
    app, _ := entrypoint.NewMainVerticle("config.json")
    
    // Create supervisor
    supervisor := core.NewSupervisor(core.SupervisorSpec{
        Strategy: core.RestartStrategyOneForOne,
        Config: core.RestartConfig{
            MaxRestarts: 5,
            Within: 10 * time.Second,
        },
        Children: []core.ChildSpec{
            {
                ID: "worker1", 
                Factory: func() core.Verticle { return NewWorkerVerticle() },
                Restart: core.RestartPermanent,
            },
            {
                ID: "worker2", 
                Factory: func() core.Verticle { return NewWorkerVerticle() },
                Restart: core.RestartPermanent,
            },
        },
    })
    
    app.DeployVerticle(supervisor)
    app.Start()
}
```

### Nested Supervision

```go
// Root supervisor
rootSupervisor := NewSupervisor(SupervisorSpec{
    Strategy: RestartStrategyOneForOne,
    Children: []ChildSpec{
        {ID: "worker-supervisor", Verticle: workerSupervisor, Restart: RestartPermanent},
        {ID: "api-supervisor", Verticle: apiSupervisor, Restart: RestartPermanent},
    },
})

// Worker supervisor (nested)
workerSupervisor := NewSupervisor(SupervisorSpec{
    Strategy: RestartStrategyOneForAll,
    Children: []ChildSpec{
        {ID: "worker1", Verticle: NewWorker(), Restart: RestartPermanent},
        {ID: "worker2", Verticle: NewWorker(), Restart: RestartPermanent},
    },
})
```

---

## Migration Path

### Step 1: Add Supervision (Non-Breaking)

- Add supervisor as optional feature
- Existing code continues to work
- New code can use supervision

### Step 2: Default Supervision

- Make supervision default for new deployments
- Existing code can opt-out
- Migration guide provided

### Step 3: Full Supervision (Future)

- All verticles under supervision by default
- Supervision trees for all applications
- "Let it crash" philosophy fully adopted

---

## Benefits of Erlang/OTP Approach

### 1. Fault Tolerance

- **Before**: Single failure stops the system
- **After**: Failures isolated, system continues operating

### 2. Self-Healing

- **Before**: Manual intervention required for failures
- **After**: Automatic recovery via supervisors

### 3. Reliability

- **Before**: 99.9% uptime (requires manual intervention)
- **After**: 99.99%+ uptime (automatic recovery)

### 4. Developer Experience

- **Before**: Defensive coding for every error
- **After**: "Let it crash" - write simpler code

### 5. Production Operations

- **Before**: On-call engineers needed 24/7
- **After**: System self-heals, reduced on-call burden

---

## Implementation Priority

### High Priority (Phase 1)

1. ✅ Basic supervisor verticle
2. ✅ Child monitoring and failure detection
3. ✅ Restart strategies (one-for-one, one-for-all, rest-for-one)
4. ✅ Restart frequency limits
5. ✅ Integration with deployment system

### Medium Priority (Phase 2-3)

6. ✅ Process links and monitors
7. ✅ GenServer pattern
8. ✅ Exit signal propagation

### Low Priority (Phase 4-5)

9. ⚠️ Hot code reloading (may not be feasible)
10. ⚠️ Distributed processes (partially exists)

---

## Next Steps

1. **Design Review**: Review supervision architecture
2. **Prototype**: Implement basic supervisor
3. **Testing**: Test supervision with various failure scenarios
4. **Documentation**: Document supervision patterns
5. **Examples**: Create example applications with supervision
6. **Migration**: Provide migration guide for existing code

---

## References

- [Erlang/OTP Design Principles](https://erlang.org/doc/design_principles/des_princ.html)
- [Supervisor Behaviours](https://erlang.org/doc/design_principles/sup_princ.html)
- [GenServer Behaviours](https://erlang.org/doc/design_principles/gen_server_concepts.html)
- Fluxor DEVX_EXPERIENCE.md (Principle 4: Build Self-Healing Systems)

