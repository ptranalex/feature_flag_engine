package observers

import (
	"context"
	"sync"
	"time"

	"feature_flag_engine/ffx"
)

// PrometheusMetrics defines the interface for Prometheus-style metrics collection.
// This allows the observer to work with any Prometheus client library
// (github.com/prometheus/client_golang, go-kit/kit/metrics, etc.).
type PrometheusMetrics interface {
	// IncCounter increments a counter metric with labels.
	IncCounter(metric string, labels map[string]string)

	// ObserveHistogram records a histogram observation with labels.
	ObserveHistogram(metric string, value float64, labels map[string]string)

	// SetGauge sets a gauge metric with labels.
	SetGauge(metric string, value float64, labels map[string]string)
}

// PrometheusObserver is a combined observer that exports metrics to Prometheus.
// It implements both EvaluationObserver and LifecycleObserver.
type PrometheusObserver struct {
	metrics PrometheusMetrics

	// Optional: track per-flag metrics (WARNING: high cardinality).
	trackPerFlag bool

	// For snapshot gauge metrics.
	mu              sync.RWMutex
	lastSnapshot    ffx.SnapshotInfo
	lastReloadStart time.Time
}

// NewPrometheusObserver creates a new Prometheus metrics observer.
//
// Parameters:
//   - metrics: Implementation of PrometheusMetrics interface
//   - trackPerFlag: If true, tracks per-flag evaluation metrics (high cardinality)
func NewPrometheusObserver(metrics PrometheusMetrics, trackPerFlag bool) *PrometheusObserver {
	return &PrometheusObserver{
		metrics:      metrics,
		trackPerFlag: trackPerFlag,
	}
}

// OnEvaluation records evaluation metrics to Prometheus.
func (p *PrometheusObserver) OnEvaluation(ctx context.Context, result ffx.EvaluationResult) {
	labels := map[string]string{
		"reason":  result.Reason.String(),
		"enabled": boolString(result.Enabled),
	}

	// Optional: add per-flag label (high cardinality warning).
	if p.trackPerFlag {
		labels["flag"] = result.Flag
	}

	// Increment evaluation counter.
	p.metrics.IncCounter("ffx_evaluations_total", labels)

	// Record duration if available.
	if result.Duration > 0 {
		p.metrics.ObserveHistogram(
			"ffx_evaluation_duration_seconds",
			result.Duration.Seconds(),
			labels,
		)
	}
}

// OnReloadStart marks the start of a reload operation.
func (p *PrometheusObserver) OnReloadStart() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lastReloadStart = time.Now()
}

// OnReloadSuccess records a successful reload to Prometheus.
func (p *PrometheusObserver) OnReloadSuccess(duration time.Duration, snapshot ffx.SnapshotInfo) {
	p.mu.Lock()
	p.lastSnapshot = snapshot
	p.mu.Unlock()

	labels := map[string]string{"status": "success"}

	// Increment reload counter.
	p.metrics.IncCounter("ffx_reloads_total", labels)

	// Record reload duration.
	p.metrics.ObserveHistogram("ffx_reload_duration_seconds", duration.Seconds(), labels)

	// Update snapshot gauges.
	p.metrics.SetGauge("ffx_flags_total", float64(snapshot.FlagCount), nil)
	p.metrics.SetGauge("ffx_rules_total", float64(snapshot.RuleCount), nil)
	p.metrics.SetGauge("ffx_rollouts_total", float64(snapshot.RolloutCount), nil)
	p.metrics.SetGauge("ffx_last_reload_timestamp_seconds", float64(snapshot.LoadedAt.Unix()), nil)
}

// OnReloadFailure records a failed reload to Prometheus.
func (p *PrometheusObserver) OnReloadFailure(duration time.Duration, err error) {
	labels := map[string]string{"status": "failure"}

	// Increment reload counter with failure label.
	p.metrics.IncCounter("ffx_reloads_total", labels)

	// Record reload duration even on failure.
	p.metrics.ObserveHistogram("ffx_reload_duration_seconds", duration.Seconds(), labels)
}

// GetLastSnapshot returns the most recent snapshot info (thread-safe).
func (p *PrometheusObserver) GetLastSnapshot() ffx.SnapshotInfo {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.lastSnapshot
}

func boolString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
