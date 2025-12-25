# Feature Flag Engine (FFX)

FFX is a lightweight, in-process feature flag system for Go backend services. It supports fast flag evaluation, user targeting, deterministic percentage rollouts, and hot reload from a local YAML/JSON file.

## Config format

FFX accepts YAML (`.yaml`/`.yml`) or JSON (`.json`) with this schema:

```yaml
flags:
  new_checkout:
    enabled: true
    rollout:
      percentage: 30
    rules:
      - attribute: country
        operator: in
        values: ["VN", "SG"]
```

### Fields

- `flags`: map of `flag_name` → flag definition
- Flag definition:
  - `enabled` (bool, required)
  - `rollout.percentage` (int 0–100, optional; default 0)
  - `rules` (list, optional)
- Rule:
  - `attribute` (string, required)
  - `operator` (`equals` | `in` | `not_in`, required)
  - `values` (list of string, required)
    - For `equals`, `values` must contain exactly 1 item.

## Evaluation semantics (authoritative)

`IsEnabled(ctx, flagName, attrs)` evaluates in this order:

1. Missing flag → `false`
2. `enabled: false` → `false`
3. Rules (allow-list):
   - If no rules: continue
   - If rules exist: **any** rule matching is required (OR). If none match → `false`
4. Percentage rollout:
   - If `rollout.percentage` is unset or `0` → `true` (fully enabled once above checks pass)
   - If `rollout.percentage == 100` → `true`
   - Else requires `attrs["user_id"]`:
     - Missing/empty `user_id` → `false` (conservative)
     - Otherwise, compute deterministic bucket from `flagName + "\x00" + user_id` and compare to threshold

## Hot reload contract

- If enabled, FFX watches the config file for changes and reloads automatically (with debounce).
- Reload swaps the in-memory flag snapshot atomically; readers never block.
- Invalid config on reload is logged and ignored; the last-known-good snapshot remains active.

## Usage

```go
engine, err := ffx.NewEngine(ffx.Config{
    Path:     "flags.yaml",
    Watch:    true,
    Debounce: 75 * time.Millisecond,
})
if err != nil {
    log.Fatal(err)
}
defer engine.Close()

enabled := engine.IsEnabled(ctx, "new_checkout", ffx.Attributes{
    "user_id":     "u_123",
    "country":     "VN",
    "environment": "prod",
})
```
