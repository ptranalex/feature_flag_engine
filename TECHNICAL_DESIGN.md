# FFX v1 Technical Design

This document describes the implementation design for Feature Flag Engine (FFX) v1.

## Goals (v1)

- In-process evaluation for Go services
- Runtime config reload without restart
- Thread-safe, low latency, lock-free reads
- User targeting via simple rules
- Deterministic percentage rollouts

Non-goals (v1): UI, distributed propagation, persistence, experimentation framework.

## Public API

FFX exposes a small SDK-like API:

```go
type Engine struct {}

func NewEngine(cfg Config) (*Engine, error)
func (e *Engine) IsEnabled(ctx context.Context, flag string, attrs Attributes) bool
func (e *Engine) Reload() error
func (e *Engine) Close() error
```

Key types:

```go
type Attributes map[string]string
```

Config is file-backed:

```go
type Config struct {
  Path string
  Watch bool
  Debounce time.Duration
  Logger Logger
  EnableTrace bool
  EvaluationObserver EvaluationObserver  // optional
  LifecycleObserver LifecycleObserver    // optional
}
```

## Architecture overview

FFX is built from these components:

- **Loader**: reads YAML/JSON from disk, strictly decodes and validates.
- **Compiler**: converts decoded config to an immutable, evaluation-ready snapshot.
- **Store**: the immutable snapshot (`*store`) referenced atomically by the engine.
- **Evaluator**: pure evaluation logic (rules + rollout hashing).
- **Watcher**: fsnotify-based file watcher with debounce that triggers reload.

## Package / file layout

- `ffx/engine.go`: `Engine` lifecycle, atomic snapshot swap, public API
- `ffx/types.go`: config schema structs, `Attributes`, operators
- `ffx/loader.go`: strict decoding + validation + compilation entrypoint
- `ffx/store.go`: compiled immutable store types
- `ffx/eval.go`: `isEnabled`, rule evaluation, rollout hashing
- `ffx/watcher.go`: fsnotify watcher + debounce + `Close`
- `ffx/logger.go`: logger interface + no-op default
- `ffx/observer.go`: observer interfaces, value objects, no-op implementations
- `ffx/observers/aggregating.go`: cardinality-safe aggregating observer
- `ffx/observers/prometheus.go`: Prometheus metrics exporter
- `ffx/observers/logging.go`: lifecycle event logger

## Data model

### Decoded config (loader input)

Decoded into a `fileConfig` with:

- `flags: map[string]flagConfig`
- `flagConfig`: `enabled`, `rollout.percentage`, `rules[]`
- `ruleConfig`: `attribute`, `operator`, `values[]`

Strictness:

- YAML: `yaml.v3.Decoder` with `KnownFields(true)`
- JSON: `encoding/json.Decoder` with `DisallowUnknownFields()`

### Compiled store (evaluation input)

The compiler converts config to an immutable snapshot:

- `store.flags: map[string]*compiledFlag`
- `compiledFlag`: `enabled`, `rolloutPc`, `rules[]`
- `compiledRule`:
  - `attribute`, `operator`
  - `equalsValue` (for `equals`)
  - `set map[string]struct{}` (for `in` / `not_in` membership tests)

This shifts work out of the hot path: evaluation does map lookups and simple comparisons only.

## Evaluation semantics

See `README.md` for authoritative semantics. In brief:

1. Missing flag → false
2. `enabled: false` → false
3. If rules exist: **any** rule must match (OR) else false
4. Rollout:
   - percentage 0/unset → true
   - percentage 100 → true
   - otherwise requires `attrs["user_id"]`; missing/empty → false
5. Deterministic hashing decides bucket membership

## Concurrency model

### Lock-free reads

- Engine holds `atomic.Pointer[store]`.
- `IsEnabled` does:
  - `s := e.st.Load()`
  - evaluate against immutable data
- No locks on the read/eval path.

### Reload path

- `Reload()` is serialized with a `reloadMu` to avoid concurrent reload work.
- Reload steps:
  1. read file
  2. strict decode
  3. validate
  4. compile new immutable store
  5. `atomic.Store(newStore)`

### Failure handling

- If decode/validate/compile fails:
  - log error
  - keep last-known-good snapshot (no state regression)
  - return error from `Reload()`

## Hot reload watcher

- Uses `github.com/fsnotify/fsnotify`.
- Watches:
  - parent directory (to handle atomic replace patterns like temp+rename)
  - file path best-effort
- Debounce coalesces bursts of filesystem events into a single `Reload()`.
- `Close()` stops the goroutine and closes the fsnotify watcher.

## Rollout hashing

- Deterministic, zero external state.
- Hash input: `flagName + "\x00" + user_id`
- Hash: FNV-1a 64-bit (implemented locally for speed and dependency-free hashing)
- Bucket: `hash % 10000`
- Threshold: `percentage * 100`
- Enabled when `bucket < threshold`.

## Observability

FFX provides comprehensive observability through a composable observer pattern that follows SOLID principles.

### Observer Interfaces

**EvaluationObserver** (hot path instrumentation):
- Called on every flag evaluation
- Receives `EvaluationResult` with flag name, enabled status, reason, user ID, and duration
- Implementations MUST be non-blocking and low-latency
- Zero overhead when not configured (nil-safe)

**LifecycleObserver** (operational events):
- `OnReloadStart()`: Called when reload begins
- `OnReloadSuccess(duration, snapshot)`: Called on successful reload with metadata
- `OnReloadFailure(duration, error)`: Called when reload fails
- Provides visibility into config reload behavior

### Design Principles

**Interface Segregation (ISP)**:
- Separate interfaces for evaluation vs lifecycle concerns
- Users implement only what they need
- No forced dependencies on unused methods

**Performance-First**:
- Nil-safe: zero overhead when observers not configured
- No allocations on hot path unless opted-in
- Benchmarks show ~13ns for simple flags, ~310ns with observer overhead

**Cardinality Control**:
- `EvaluationReason` enum prevents string explosion
- Implementations can aggregate by reason (low cardinality) vs per-flag (high cardinality)
- Example implementations demonstrate both patterns

**Value Objects**:
- Immutable `EvaluationResult`, `EvaluationReason`, `SnapshotInfo`
- Clean separation between instrumentation and collection

### Provided Implementations

**AggregatingObserver** (`ffx/observers`):
- Aggregates metrics by reason (cardinality-safe)
- Includes duration histogram tracking
- Thread-safe for concurrent evaluations
- Use for overall system behavior tracking

**PrometheusObserver** (`ffx/observers`):
- Exports to Prometheus-compatible metrics systems
- Implements both EvaluationObserver and LifecycleObserver
- Optional per-flag tracking (high cardinality warning)
- Tracks: evaluations_total, evaluation_duration_seconds, reloads_total, reload_duration_seconds, flags_total, rules_total, rollouts_total

**LoggingLifecycleObserver** (`ffx/observers`):
- Logs reload events with structured context
- Useful for operational debugging

### Legacy Trace Logging

- Minimal `Logger` interface; default is no-op
- When `EnableTrace` is true, `IsEnabled` emits debug logs describing decisions
- When false, `IsEnabled` avoids trace allocations
- Consider using observers for structured instrumentation instead

## Testing strategy

Implemented in `ffx/*_test.go`:

- Unit:
  - operators and OR semantics
  - missing attrs
  - rollout determinism and boundary conditions
- Integration:
  - reload fallback (invalid config keeps old snapshot)
  - watcher-based hot reload
- Concurrency:
  - concurrent readers with repeated reloads (use with `go test -race`)
- Observability:
  - observer nil-safety (zero overhead when not configured)
  - evaluation observer captures all decision reasons
  - lifecycle observer tracks reload success/failure
  - performance benchmarks demonstrate overhead characteristics


