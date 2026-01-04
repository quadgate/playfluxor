export const FLUXOR_SPEC = `
Project: Fluxor — Enterprise Event-Driven Runtime for Go

## 1. WHAT THIS PROJECT IS / IS NOT
### This project IS:
* An **event-driven runtime engine**
* Enforces **structural concurrency**
* Designed for **enterprise backends**
* Focused on **robustness, predictability, and performance**

### This project IS NOT:
* A Go HTTP framework
* A CRUD/web library
* An API Gateway or APIM product
* A collection of helpers
Think **Vert.x / OTP**, not \`net/http\`.

## 2. CORE IDEA (NON-NEGOTIABLE)
Fluxor applies **Vert.x-style runtime semantics on top of Go**:
* event loops
* worker isolation
* event bus
* deployment model
* backpressure

## 3. HARD RUNTIME RULES
### Reactor (Event Loop)
* One reactor = one goroutine
* Sequential execution
* Bounded mailbox
* MUST NOT block
* Mailbox full ⇒ fast failure (ErrBackpressure)
* No goroutine per event

### WorkerPool (executeBlocking)
* Fixed-size pool
* Bounded queue
* Explicit usage for blocking / CPU-heavy work
* No unbounded goroutine spawning

### Event Bus
* In-process message bus
* publish / send / request-reply
* Handlers ALWAYS execute on reactors
* No shared mutable state
* Timeouts + correlation IDs required

### Runtime
* Deploy Components (Verticle-style)
* Each component bound to exactly one reactor
* Start / Stop executed on reactor
* Panic in a component MUST NOT crash the process

## 4. JSON MODEL (VERT.X STYLE)
JSON must be treated as a **runtime-native data structure**.
* Provide runtime type: \`type JSON map[string]any\`
* APIs: \`ctx.JSON\`, \`ctx.JSONCached\`, \`ctx.JSONBytes\`
* \`encoding/json\` is fallback only

## 5. PERFORMANCE GATE (MANDATORY)
* Endpoint: \`GET /ping\`
* Target: **≥ 100,000 requests/sec**
* Overload ⇒ HTTP 503 immediately
`;

export const MOCK_METRICS_HISTORY_LENGTH = 30;
export const TARGET_RPS = 100000;
