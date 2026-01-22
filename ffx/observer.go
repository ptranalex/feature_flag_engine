package ffx

import (
	"context"
	"time"
)

// EvaluationObserver is called on each flag evaluation (HOT PATH).
// Implementations MUST be non-blocking and low-latency.
// The engine calls this with a nil-safe pattern: overhead is zero when not configured.
type EvaluationObserver interface {
	OnEvaluation(ctx context.Context, result EvaluationResult)
}

// LifecycleObserver is called on engine lifecycle events (COLD PATH).
// These are low-frequency operational events like config reloads.
type LifecycleObserver interface {
	OnReloadStart()
	OnReloadSuccess(duration time.Duration, snapshot SnapshotInfo)
	OnReloadFailure(duration time.Duration, err error)
}

// EvaluationResult contains the context and outcome of a flag evaluation.
// This is an immutable value object passed to observers.
type EvaluationResult struct {
	// Flag is the name of the flag being evaluated.
	Flag string

	// Enabled is the evaluation result (true/false).
	Enabled bool

	// Reason describes why this decision was made.
	Reason EvaluationReason

	// UserID is the user_id from attributes, if present.
	// Empty string if not provided or not used in evaluation.
	UserID string

	// Duration is the evaluation latency, if performance tracking is enabled.
	// Zero if performance tracking is disabled.
	Duration time.Duration
}

// EvaluationReason is an enum describing why a flag evaluation returned its result.
// Using an enum instead of strings prevents cardinality explosion in metrics.
type EvaluationReason int

const (
	// ReasonMissingFlag indicates the flag was not found in the configuration.
	ReasonMissingFlag EvaluationReason = iota

	// ReasonDisabled indicates the flag exists but enabled=false.
	ReasonDisabled

	// ReasonRuleMismatch indicates rules exist but none matched the attributes.
	ReasonRuleMismatch

	// ReasonRolloutMiss indicates the user fell outside the rollout percentage.
	ReasonRolloutMiss

	// ReasonRolloutHit indicates the user fell inside the rollout percentage.
	ReasonRolloutHit

	// ReasonEnabled indicates the flag is enabled with no rollout restrictions.
	ReasonEnabled
)

// String returns a human-readable name for the evaluation reason.
func (r EvaluationReason) String() string {
	switch r {
	case ReasonMissingFlag:
		return "missing_flag"
	case ReasonDisabled:
		return "disabled"
	case ReasonRuleMismatch:
		return "rule_mismatch"
	case ReasonRolloutMiss:
		return "rollout_miss"
	case ReasonRolloutHit:
		return "rollout_hit"
	case ReasonEnabled:
		return "enabled"
	default:
		return "unknown"
	}
}

// SnapshotInfo contains metadata about a loaded configuration snapshot.
// This is an immutable value object passed to observers.
type SnapshotInfo struct {
	// FlagCount is the total number of flags in the snapshot.
	FlagCount int

	// RuleCount is the total number of rules across all flags.
	RuleCount int

	// RolloutCount is the number of flags with rollout configured.
	RolloutCount int

	// LoadedAt is the timestamp when this snapshot was loaded.
	LoadedAt time.Time
}

// nopEvaluationObserver is a no-op implementation for the Liskov Substitution Principle.
type nopEvaluationObserver struct{}

func (nopEvaluationObserver) OnEvaluation(context.Context, EvaluationResult) {}

// nopLifecycleObserver is a no-op implementation for the Liskov Substitution Principle.
type nopLifecycleObserver struct{}

func (nopLifecycleObserver) OnReloadStart()                              {}
func (nopLifecycleObserver) OnReloadSuccess(time.Duration, SnapshotInfo) {}
func (nopLifecycleObserver) OnReloadFailure(time.Duration, error)        {}
