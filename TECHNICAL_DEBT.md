# Technical Debt Tracker

This document tracks all known technical debt, improvements, and deferred work items in the Fluxor project.

**Last Updated**: 2025-01-01  
**Total Items**: TBD

---

## Table of Contents

1. [High Priority](#high-priority)
2. [Medium Priority](#medium-priority)
3. [Low Priority](#low-priority)
4. [Code Quality](#code-quality)
5. [Performance](#performance)
6. [Architecture](#architecture)
7. [Documentation](#documentation)
8. [Testing](#testing)
9. [Security](#security)
10. [Dependencies](#dependencies)

---

## High Priority

### 🔴 Critical Issues

#### 1. Error Handling in API Gateway
- **Location**: `examples/fluxor-project/api-gateway/verticles/api_gateway.go:103`
- **Issue**: Server start errors are logged but not propagated, causing silent failures
- **Impact**: Verticle deployment may appear successful when server fails to start
- **Fix**: Return error or use error channel to propagate failures
- **Status**: 🔴 Open
- **Assigned**: TBD

#### 2. Unused Worker Pool
- **Location**: `pkg/web/fasthttp_server.go:350-444`
- **Issue**: Workers are started but not used (synchronous processing in `handleRequest`)
- **Impact**: Wasted resources (100 idle goroutines)
- **Fix**: 
  - Option 1: Remove unused workers
  - Option 2: Document why they're kept for future async processing
  - Option 3: Scale workers based on resource utilization (CPU, RAM, disk)
- **Status**: 🔴 Open
- **Assigned**: TBD

#### 3. Direct RequestCtx Access
- **Location**: `examples/fluxor-project/api-gateway/verticles/api_gateway.go:39-42`
- **Issue**: Bypassing wrapper methods (`c.JSON()`, `c.Text()`) loses abstraction
- **Impact**: Missing validation, error handling, and consistency
- **Fix**: Use wrapper methods consistently
- **Status**: 🔴 Open
- **Assigned**: TBD

---

## Medium Priority

### 🟡 Code Quality Improvements

#### 4. Duplicate Worker Start
- **Location**: `pkg/web/fasthttp_server.go:202` and `:214`
- **Issue**: Workers started twice (constructor and `doStart()`), redundant despite `sync.Once`
- **Fix**: Remove one call, prefer keeping in `doStart()`
- **Status**: 🟡 Open

#### 5. Code Duplication - Panic Recovery
- **Location**: Multiple handlers
- **Issue**: Panic recovery code duplicated across handlers
- **Fix**: Extract to helper function
- **Status**: 🟡 Open

#### 6. Error Response Standardization
- **Location**: Various handlers
- **Issue**: Inconsistent error response formats
- **Fix**: Create standard error response format and helper
- **Status**: 🟡 Open

#### 7. Request ID Propagation in EventBus
- **Location**: `pkg/core/eventbus_impl.go`
- **Issue**: Request IDs not automatically propagated in EventBus messages
- **Fix**: Add automatic request ID extraction and propagation
- **Status**: 🟡 Open

#### 8. Refactor `handleRequest` for SRP
- **Location**: `pkg/web/fasthttp_server.go`
- **Issue**: `handleRequest` method violates Single Responsibility Principle
- **Fix**: Break down into smaller, focused methods
- **Status**: 🟡 Open

---

## Low Priority

### 🟢 Nice-to-Have Improvements

#### 9. Debug Logs Management
- **Location**: Various files
- **Issue**: Debug logs scattered, not conditional
- **Fix**: Make debug logs conditional (DEBUG level) or remove
- **Status**: 🟢 Open

#### 10. Metrics for Request Processing Time
- **Location**: `pkg/web/fasthttp_server.go`
- **Issue**: Missing detailed request processing time metrics
- **Fix**: Add timing metrics for request processing stages
- **Status**: 🟢 Open

#### 11. Document Trade-offs of Synchronous Processing
- **Location**: `pkg/web/fasthttp_server.go`
- **Issue**: Trade-offs of synchronous vs async processing not documented
- **Fix**: Add documentation explaining design decisions
- **Status**: 🟢 Open

#### 12. Consider Async Processing for Higher Throughput
- **Location**: `pkg/web/fasthttp_server.go`
- **Issue**: Current synchronous processing may limit throughput
- **Fix**: Evaluate async processing with proper RequestCtx handling
- **Status**: 🟢 Open

---

## Code Quality

### Refactoring Needs

#### 13. Extract Common Patterns
- **Issue**: Repeated patterns across codebase
- **Examples**:
  - Panic recovery
  - Error handling
  - Context propagation
- **Status**: 🟡 Open

#### 14. Reduce Cyclomatic Complexity
- **Location**: `pkg/web/fasthttp_server.go:handleRequest`
- **Issue**: High cyclomatic complexity (many branches)
- **Fix**: Refactor into smaller functions
- **Status**: 🟡 Open

#### 15. Standardize Error Handling
- **Issue**: Inconsistent error handling patterns
- **Fix**: Create error handling utilities and patterns
- **Status**: 🟡 Open

### Code Smells

#### 16. Magic Numbers
- **Location**: Various files
- **Issue**: Hardcoded values (timeouts, sizes, limits)
- **Fix**: Extract to constants or configuration
- **Status**: 🟢 Open

#### 17. Long Functions
- **Location**: Various handlers and methods
- **Issue**: Some functions exceed recommended length
- **Fix**: Break down into smaller functions
- **Status**: 🟢 Open

---

## Performance

### Optimization Opportunities

#### 18. JSON Encoding Performance
- **Location**: `pkg/core/json.go`
- **Issue**: Using standard library JSON (adequate but not fastest)
- **Note**: Documented as swappable behind `core.JSONEncode/JSONDecode`
- **Fix**: Consider high-performance JSON codec (Sonic, when Go 1.24 compatible)
- **Status**: 🟢 Open

#### 19. Memory Allocation Optimization
- **Location**: Request handling paths
- **Issue**: Potential for allocation reduction
- **Fix**: Profile and optimize hot paths
- **Status**: 🟢 Open

#### 20. Connection Pool Tuning
- **Location**: Database and external service connections
- **Issue**: Pool sizes may need tuning based on load
- **Fix**: Add dynamic pool sizing or better defaults
- **Status**: 🟢 Open

#### 21. Worker Pool Scaling
- **Location**: `pkg/web/fasthttp_server.go`
- **Issue**: Fixed worker pool size, not adaptive
- **Fix**: Implement dynamic worker scaling based on load
- **Status**: 🟡 Open

---

## Architecture

### Design Improvements

#### 22. Context Ownership Documentation
- **Location**: `pkg/core/vertx.go:196-200`
- **Issue**: Unclear ownership of `FluxorContext` in deployment struct
- **Fix**: Add clear documentation about context lifecycle
- **Status**: 🟡 Open (partially addressed)

#### 23. EventBus Message Validation
- **Location**: `pkg/core/eventbus_impl.go`
- **Issue**: Message validation could be more comprehensive
- **Fix**: Add schema validation or stronger type checking
- **Status**: 🟢 Open

#### 24. Configuration Hot-Swap
- **Location**: Configuration management
- **Issue**: No runtime configuration updates
- **Fix**: Implement config hot-swap mechanism
- **Status**: 🟢 Open (Future Enhancement)

#### 25. Supervision Strategies
- **Location**: Verticle deployment
- **Issue**: No automatic restart strategies for failed verticles
- **Fix**: Implement supervision patterns (restart, backoff)
- **Status**: 🟢 Open (Future Enhancement)

---

## Documentation

### Documentation Gaps

#### 26. API Documentation
- **Issue**: Some packages lack comprehensive API docs
- **Fix**: Add godoc comments for all public APIs
- **Status**: 🟡 Open

#### 27. Architecture Decision Records (ADRs)
- **Issue**: Design decisions not documented
- **Fix**: Create ADR format and document key decisions
- **Status**: 🟢 Open

#### 28. Migration Examples
- **Issue**: Limited migration examples from other frameworks
- **Fix**: Add more migration examples (Spring Boot, Express.js, etc.)
- **Status**: 🟢 Open

#### 29. Performance Tuning Guide
- **Issue**: Performance tuning not fully documented
- **Fix**: Expand PERFORMANCE.md with more tuning scenarios
- **Status**: 🟡 Open

#### 30. Troubleshooting Guide
- **Issue**: Common issues and solutions not centralized
- **Fix**: Create comprehensive troubleshooting guide
- **Status**: 🟡 Open

---

## Testing

### Test Coverage Gaps

#### 31. Integration Test Coverage
- **Issue**: Limited integration tests
- **Fix**: Add integration tests for:
  - EventBus request-reply
  - Verticle lifecycle
  - HTTP server with middleware
  - Database operations
- **Status**: 🟡 Open

#### 32. Load Test Automation
- **Issue**: Load tests not automated in CI
- **Fix**: Add automated load testing to CI pipeline
- **Status**: 🟢 Open

#### 33. Concurrency Test Coverage
- **Issue**: Limited tests for concurrent scenarios
- **Fix**: Add race condition tests, concurrent access tests
- **Status**: 🟡 Open

#### 34. Error Path Testing
- **Issue**: Some error paths not fully tested
- **Fix**: Add tests for error scenarios and edge cases
- **Status**: 🟡 Open

---

## Security

### Security Improvements

#### 35. Rate Limiting Per IP
- **Location**: `pkg/web/fasthttp_server.go`
- **Issue**: Only global backpressure, no per-IP rate limiting
- **Fix**: Add IP-based rate limiting middleware
- **Status**: 🟡 Open (Partially implemented in middleware)

#### 36. Request Size Limits
- **Location**: Request handling
- **Issue**: No explicit request size limits
- **Fix**: Add configurable request size limits
- **Status**: 🟡 Open

#### 37. CORS Headers
- **Location**: HTTP server
- **Issue**: CORS not enabled by default (if needed)
- **Fix**: Add CORS middleware or document when needed
- **Status**: 🟢 Open (Middleware exists, needs documentation)

#### 38. Input Sanitization
- **Location**: Request handlers
- **Issue**: Input sanitization not standardized
- **Fix**: Create input validation/sanitization utilities
- **Status**: 🟡 Open

#### 39. Secret Management
- **Location**: Configuration
- **Issue**: Secrets in config files (should use env vars or secret manager)
- **Fix**: Document secret management best practices
- **Status**: 🟡 Open

#### 40. Secret Decryption Implementation
- **Location**: `pkg/config/secrets.go:52`
- **Issue**: `TODO: Implement decryption` - Secret decryption not implemented
- **Fix**: Implement decryption logic for encrypted secrets
- **Status**: 🟡 Open

#### 41. AsyncVerticle Test Support
- **Location**: `pkg/core/deployment_state_test.go:128, 179, 289`
- **Issue**: Tests disabled with `TODO: Re-enable when AsyncVerticle support is restored`
- **Fix**: Restore AsyncVerticle support and re-enable tests
- **Status**: 🟡 Open

---

## Dependencies

### Dependency Management

#### 42. Go Version Compatibility
- **Issue**: Need to verify compatibility with Go 1.24+
- **Fix**: Test and document supported Go versions
- **Status**: 🟡 Open

#### 43. Dependency Updates
- **Issue**: Some dependencies may be outdated
- **Fix**: Regular dependency audits and updates
- **Status**: 🟢 Open (Ongoing)

#### 44. Optional Dependencies
- **Issue**: Some features require optional dependencies
- **Fix**: Document optional dependencies and their use cases
- **Status**: 🟢 Open

---

## Intentional TODOs (Not Debt)

The following TODOs are **intentional placeholders** for application-specific logic:

- **Line 573**: `TODO: Validate credentials against database` - Application-specific
- **Line 610**: `TODO: Create user in database` - Application-specific
- **Line 611**: `TODO: Send welcome email via event bus` - Application-specific
- **Line 639**: `TODO: Fetch from database` - Application-specific

These are left for developers to implement their specific business logic. The framework patterns are in place.

---

## Metrics & Tracking

### Debt Metrics

- **Total Items**: 44
- **High Priority**: 3
- **Medium Priority**: 10
- **Low Priority**: 4
- **Code Quality**: 5
- **Performance**: 4
- **Architecture**: 4
- **Documentation**: 5
- **Testing**: 4
- **Security**: 6
- **Dependencies**: 3

### Resolution Status

- 🔴 **Critical**: 3 items
- 🟡 **Medium**: 20 items
- 🟢 **Low**: 15 items
- ✅ **Resolved**: 0 items (track as resolved)

---

## How to Use This Document

1. **Adding New Debt**: Add items with clear description, location, impact, and fix
2. **Updating Status**: Update status when working on or resolving items
3. **Prioritization**: Review and update priorities quarterly
4. **Resolution**: Mark as ✅ Resolved when complete, add resolution notes

---

## Review Schedule

- **Weekly**: Review high-priority items
- **Monthly**: Review medium-priority items
- **Quarterly**: Full review and prioritization update
- **Before Major Releases**: Debt reduction sprint

---

**Note**: This document is a living document. Update it regularly as new debt is identified and items are resolved.

