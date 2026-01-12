---
name: Emphasize EventBus as Primary Service Pattern
overview: Update documentation, create a guide, and enhance examples to emphasize EventBus as the most stable and principled pattern for service communication in Fluxor, following Vert.x-style event-driven architecture principles.
todos:
  - id: create_guide
    content: Create EVENTBUS_SERVICE_PATTERN.md guide explaining EventBus as recommended pattern
    status: completed
  - id: update_base_service
    content: Update base_service.go to add EventBus emphasis in documentation comments
    status: completed
  - id: update_base_classes
    content: Update BASE_CLASSES.md to add Service Communication Patterns section
    status: completed
  - id: update_examples
    content: Reorganize base_example_test.go to prioritize EventBus examples
    status: completed
  - id: update_cursorrules
    content: Add EventBus recommendation note to .cursorrules
    status: completed
---

# Emphasize EventBus as Primary Service Pattern

## Overview

Fluxor is an event-driven runtime engine (like Vert.x), and EventBus is the core communication mechanism. This plan updates documentation and examples to emphasize EventBus as the **recommended, most stable, and principled** pattern for service communication.

## Why EventBus is Preferred

**EventBus advantages:**

- **Decoupling**: Services communicate via addresses, not direct references
- **Location transparency**: Services can be local or distributed (NATS/clustered)
- **Reactor isolation**: Handlers execute on reactors, maintaining event loop semantics
- **No shared mutable state**: Communication via immutable messages
- **Backpressure handling**: Built-in queue management and timeout handling
- **Testability**: Easy to mock/test by replacing EventBus implementation
- **Scalability**: Can swap to clustered EventBus without code changes

**Direct injection limitations:**

- Tight coupling between verticles and services
- Harder to test (requires real service instances)
- Cannot distribute services across nodes
- Violates event-driven principles
- Shared mutable state risks

## Changes

### 1. Update `pkg/core/base_service.go`

- Add prominent section at top explaining EventBus as the recommended pattern
- Add comparison table: EventBus vs Direct Injection
- Update examples to show EventBus as primary pattern
- Add note that direct injection is for simple cases only

**Key additions:**

```go
// BaseService provides a Java-style abstract base class for service verticles.
// Services typically handle request-reply patterns and provide business logic.
// Combines BaseVerticle with service-specific patterns.
//
// RECOMMENDED PATTERN: EventBus-Based Communication
//
// EventBus is the most stable and principled pattern for service communication:
// - Decoupling: Services communicate via addresses, not direct references
// - Location transparency: Can be local or distributed (NATS/clustered)
// - Reactor isolation: Handlers execute on event loops
// - No shared mutable state: Communication via immutable messages
// - Backpressure handling: Built-in queue management
// - Testability: Easy to mock/test
// - Scalability: Can distribute without code changes
//
// Direct injection (constructor/field injection) is acceptable for:
// - Simple, single-process applications
// - Tightly coupled components that never need distribution
// - Legacy code migration
// However, EventBus is preferred for production, scalable systems.
```

### 2. Create `pkg/core/EVENTBUS_SERVICE_PATTERN.md`

New guide explaining:

- Why EventBus is the recommended pattern
- Comparison: EventBus vs Direct Injection
- When to use each pattern
- Migration guide from direct injection to EventBus
- Best practices and anti-patterns

**Structure:**

- Introduction: EventBus as core principle
- EventBus Pattern (Recommended)
- Direct Injection Pattern (Acceptable for simple cases)
- Comparison Table
- Migration Guide
- Best Practices
- Examples

### 3. Update `pkg/core/BASE_CLASSES.md`

- Add section "Service Communication Patterns" after BaseService section
- Emphasize EventBus as recommended pattern
- Show EventBus examples first, direct injection as alternative
- Add note about when direct injection is acceptable

**Key additions:**

- New section: "Service Communication Patterns"
- EventBus pattern (recommended) with examples
- Direct injection pattern (acceptable for simple cases)
- Comparison and guidance

### 4. Update `pkg/core/base_example_test.go`

- Reorganize examples: EventBus examples first
- Add `ExampleServiceInjection_EventBus` (recommended pattern)
- Add `ExampleServiceInjection_Direct` (acceptable for simple cases)
- Add comments explaining why EventBus is preferred

**New examples:**

- `ExampleServiceInjection_EventBus` - Shows EventBus-based service injection (recommended)
- `ExampleServiceInjection_Direct` - Shows direct injection (acceptable for simple cases)
- Update existing examples with EventBus emphasis

### 5. Update `.cursorrules` (if needed)

- Add explicit note: "EventBus is the recommended pattern for service communication"
- Clarify that direct injection is acceptable but EventBus is preferred

## Files to Modify

1. `pkg/core/base_service.go` - Add EventBus emphasis in documentation
2. `pkg/core/BASE_CLASSES.md` - Add service communication patterns section
3. `pkg/core/EVENTBUS_SERVICE_PATTERN.md` - New guide (create)
4. `pkg/core/base_example_test.go` - Reorganize and add examples
5. `.cursorrules` - Add EventBus recommendation note

## Implementation Order

1. Create `EVENTBUS_SERVICE_PATTERN.md` guide first (foundation)
2. Update `base_service.go` documentation (core API)
3. Update `BASE_CLASSES.md` (user-facing docs)
4. Update `base_example_test.go` examples (practical examples)
5. Update `.cursorrules` (project rules)

## Success Criteria

- EventBus is clearly presented as the recommended pattern
- Direct injection is documented as acceptable but not preferred
- Clear guidance on when to use each pattern
- Examples prioritize EventBus patterns
- Documentation explains why EventBus is more stable and principled