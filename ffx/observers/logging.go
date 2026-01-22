package observers

import (
	"time"

	"feature_flag_engine/ffx"
)

// LoggingLifecycleObserver logs lifecycle events using the FFX logger interface.
// This is useful for debugging and operational visibility into reload behavior.
type LoggingLifecycleObserver struct {
	log ffx.Logger
}

// NewLoggingLifecycleObserver creates a lifecycle observer that logs events.
func NewLoggingLifecycleObserver(log ffx.Logger) *LoggingLifecycleObserver {
	return &LoggingLifecycleObserver{log: log}
}

// OnReloadStart logs when a reload operation begins.
func (l *LoggingLifecycleObserver) OnReloadStart() {
	l.log.Info("ffx: reload starting")
}

// OnReloadSuccess logs successful reload with snapshot details.
func (l *LoggingLifecycleObserver) OnReloadSuccess(duration time.Duration, snapshot ffx.SnapshotInfo) {
	l.log.Info(
		"ffx: reload succeeded",
		"duration_ms", duration.Milliseconds(),
		"flags", snapshot.FlagCount,
		"rules", snapshot.RuleCount,
		"rollouts", snapshot.RolloutCount,
	)
}

// OnReloadFailure logs reload failures with error details.
func (l *LoggingLifecycleObserver) OnReloadFailure(duration time.Duration, err error) {
	l.log.Error(
		"ffx: reload failed",
		"duration_ms", duration.Milliseconds(),
		"error", err,
	)
}
