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

- Minimal `Logger` interface; default is no-op.
- When `EnableTrace` is true, `IsEnabled` emits debug logs describing decisions.
- When false, `IsEnabled` avoids trace allocations.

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


