package observers

import (
	"context"
	"sync"
	"time"

	"feature_flag_engine/ffx"
)

// AggregatingObserver aggregates evaluation metrics by reason to control cardinality.
// This implementation is thread-safe and suitable for high-frequency evaluation scenarios.
//
// Use this pattern when you need to track overall system behavior without per-flag
// cardinality explosion in your metrics backend.
type AggregatingObserver struct {
	mu sync.RWMutex

	// Evaluation metrics aggregated by reason (not by flag name).
	evalCounts map[ffx.EvaluationReason]int64

	// Duration histogram buckets for performance tracking.
	durationBuckets []time.Duration
	durationCounts  []int64
}

// NewAggregatingObserver creates a new aggregating observer with default histogram buckets.
func NewAggregatingObserver() *AggregatingObserver {
	return &AggregatingObserver{
		evalCounts: make(map[ffx.EvaluationReason]int64),
		// Default buckets: 100µs, 500µs, 1ms, 5ms, 10ms, 50ms, 100ms
		durationBuckets: []time.Duration{
			100 * time.Microsecond,
			500 * time.Microsecond,
			1 * time.Millisecond,
			5 * time.Millisecond,
			10 * time.Millisecond,
			50 * time.Millisecond,
			100 * time.Millisecond,
		},
		durationCounts: make([]int64, 8), // 7 buckets + 1 overflow
	}
}

// OnEvaluation records an evaluation event aggregated by reason.
func (a *AggregatingObserver) OnEvaluation(ctx context.Context, result ffx.EvaluationResult) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Increment counter for this reason.
	a.evalCounts[result.Reason]++

	// Record duration in histogram buckets.
	if result.Duration > 0 {
		bucketIdx := len(a.durationBuckets) // Default to overflow bucket
		for i, threshold := range a.durationBuckets {
			if result.Duration <= threshold {
				bucketIdx = i
				break
			}
		}
		a.durationCounts[bucketIdx]++
	}
}

// GetEvaluationCounts returns a snapshot of evaluation counts by reason.
// Thread-safe for concurrent reads while evaluations are happening.
func (a *AggregatingObserver) GetEvaluationCounts() map[ffx.EvaluationReason]int64 {
	a.mu.RLock()
	defer a.mu.RUnlock()

	snapshot := make(map[ffx.EvaluationReason]int64, len(a.evalCounts))
	for reason, count := range a.evalCounts {
		snapshot[reason] = count
	}
	return snapshot
}

// GetDurationHistogram returns the duration histogram data.
func (a *AggregatingObserver) GetDurationHistogram() (buckets []time.Duration, counts []int64) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	buckets = make([]time.Duration, len(a.durationBuckets))
	copy(buckets, a.durationBuckets)

	counts = make([]int64, len(a.durationCounts))
	copy(counts, a.durationCounts)

	return buckets, counts
}

// Reset clears all accumulated metrics. Useful for testing or periodic resets.
func (a *AggregatingObserver) Reset() {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.evalCounts = make(map[ffx.EvaluationReason]int64)
	a.durationCounts = make([]int64, len(a.durationBuckets)+1)
}
