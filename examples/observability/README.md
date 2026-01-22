# Observability Example

This example demonstrates FFX's observability features using the observer pattern.

## What This Example Shows

1. **AggregatingObserver**: Tracks evaluation metrics aggregated by decision reason (cardinality-safe)
2. **LoggingLifecycleObserver**: Logs reload events for operational visibility
3. **Performance**: Zero overhead when observers are not configured

## Running the Example

```bash
go run main.go
```

## Key Features Demonstrated

### Evaluation Observability

The `AggregatingObserver` tracks:
- Evaluation counts by reason (missing_flag, disabled, rule_mismatch, rollout_miss, rollout_hit, enabled)
- Duration histograms for performance analysis
- Thread-safe aggregation for high-frequency scenarios

### Lifecycle Observability

The `LoggingLifecycleObserver` provides:
- Reload start notifications
- Reload success with snapshot metadata (flag count, rule count, rollout count)
- Reload failure with error details

### Design Principles

This implementation follows SOLID principles:

- **Interface Segregation**: Separate interfaces for evaluation vs lifecycle
- **Single Responsibility**: Each observer has one focused purpose
- **Dependency Inversion**: Engine depends on observer abstractions
- **Performance-First**: Nil-safe, zero overhead when not configured

## Extending This Example

You can create custom observers by implementing the interfaces:

```go
type EvaluationObserver interface {
    OnEvaluation(ctx context.Context, result EvaluationResult)
}

type LifecycleObserver interface {
    OnReloadStart()
    OnReloadSuccess(duration time.Duration, snapshot SnapshotInfo)
    OnReloadFailure(duration time.Duration, err error)
}
```

See `ffx/observers/prometheus.go` for an example of exporting to Prometheus metrics.
