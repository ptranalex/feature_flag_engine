package ffx

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// mockEvaluationObserver captures evaluation events for testing.
type mockEvaluationObserver struct {
	calls []EvaluationResult
}

func (m *mockEvaluationObserver) OnEvaluation(ctx context.Context, result EvaluationResult) {
	m.calls = append(m.calls, result)
}

// mockLifecycleObserver captures lifecycle events for testing.
type mockLifecycleObserver struct {
	reloadStarts   int
	reloadSuccesses []SnapshotInfo
	reloadFailures []error
}

func (m *mockLifecycleObserver) OnReloadStart() {
	m.reloadStarts++
}

func (m *mockLifecycleObserver) OnReloadSuccess(duration time.Duration, snapshot SnapshotInfo) {
	m.reloadSuccesses = append(m.reloadSuccesses, snapshot)
}

func (m *mockLifecycleObserver) OnReloadFailure(duration time.Duration, err error) {
	m.reloadFailures = append(m.reloadFailures, err)
}

func TestEvaluationObserver_IsCalledOnEvaluation(t *testing.T) {
	cfg := writeTestConfig(t, `
flags:
  test_flag:
    enabled: true
`)

	observer := &mockEvaluationObserver{}
	engine, err := NewEngine(Config{
		Path:               cfg,
		Watch:              false,
		EvaluationObserver: observer,
	})
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	// Evaluate flag.
	result := engine.IsEnabled(context.Background(), "test_flag", Attributes{"user_id": "u123"})
	if !result {
		t.Fatalf("expected flag to be enabled")
	}

	// Verify observer was called.
	if len(observer.calls) != 1 {
		t.Fatalf("expected 1 observer call, got %d", len(observer.calls))
	}

	call := observer.calls[0]
	if call.Flag != "test_flag" {
		t.Errorf("expected flag=test_flag, got %s", call.Flag)
	}
	if !call.Enabled {
		t.Errorf("expected enabled=true, got false")
	}
	if call.Reason != ReasonEnabled {
		t.Errorf("expected reason=ReasonEnabled, got %s", call.Reason)
	}
	if call.UserID != "u123" {
		t.Errorf("expected user_id=u123, got %s", call.UserID)
	}
	if call.Duration <= 0 {
		t.Errorf("expected duration > 0, got %v", call.Duration)
	}
}

func TestEvaluationObserver_CapturesReason(t *testing.T) {
	cfg := writeTestConfig(t, `
flags:
  missing_test:
    enabled: false
  disabled_test:
    enabled: false
  rule_test:
    enabled: true
    rules:
      - attribute: country
        operator: equals
        values: ["US"]
  rollout_test:
    enabled: true
    rollout:
      percentage: 1
`)

	observer := &mockEvaluationObserver{}
	engine, err := NewEngine(Config{
		Path:               cfg,
		Watch:              false,
		EvaluationObserver: observer,
	})
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx := context.Background()

	// Test missing flag.
	engine.IsEnabled(ctx, "nonexistent", Attributes{})
	if len(observer.calls) != 1 || observer.calls[0].Reason != ReasonMissingFlag {
		t.Errorf("expected ReasonMissingFlag")
	}

	// Test disabled flag.
	observer.calls = nil
	engine.IsEnabled(ctx, "disabled_test", Attributes{})
	if len(observer.calls) != 1 || observer.calls[0].Reason != ReasonDisabled {
		t.Errorf("expected ReasonDisabled")
	}

	// Test rule mismatch.
	observer.calls = nil
	engine.IsEnabled(ctx, "rule_test", Attributes{"country": "CA"})
	if len(observer.calls) != 1 || observer.calls[0].Reason != ReasonRuleMismatch {
		t.Errorf("expected ReasonRuleMismatch")
	}

	// Test rollout miss (no user_id).
	observer.calls = nil
	engine.IsEnabled(ctx, "rollout_test", Attributes{})
	if len(observer.calls) != 1 || observer.calls[0].Reason != ReasonRolloutMiss {
		t.Errorf("expected ReasonRolloutMiss, got %s", observer.calls[0].Reason)
	}
}

func TestEvaluationObserver_NilSafe(t *testing.T) {
	cfg := writeTestConfig(t, `
flags:
  test_flag:
    enabled: true
`)

	// Create engine without observer (should not panic).
	engine, err := NewEngine(Config{
		Path:  cfg,
		Watch: false,
	})
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	// Should not panic with nil observer.
	result := engine.IsEnabled(context.Background(), "test_flag", Attributes{})
	if !result {
		t.Fatalf("expected flag to be enabled")
	}
}

func TestLifecycleObserver_CalledOnInit(t *testing.T) {
	cfg := writeTestConfig(t, `
flags:
  f1:
    enabled: true
  f2:
    enabled: true
    rules:
      - attribute: country
        operator: equals
        values: ["US"]
`)

	observer := &mockLifecycleObserver{}
	engine, err := NewEngine(Config{
		Path:              cfg,
		Watch:             false,
		LifecycleObserver: observer,
	})
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	// Initial load should trigger OnReloadSuccess.
	if len(observer.reloadSuccesses) != 1 {
		t.Fatalf("expected 1 reload success on init, got %d", len(observer.reloadSuccesses))
	}

	snapshot := observer.reloadSuccesses[0]
	if snapshot.FlagCount != 2 {
		t.Errorf("expected 2 flags, got %d", snapshot.FlagCount)
	}
	if snapshot.RuleCount != 1 {
		t.Errorf("expected 1 rule, got %d", snapshot.RuleCount)
	}
}

func TestLifecycleObserver_CalledOnReloadSuccess(t *testing.T) {
	cfg := writeTestConfig(t, `
flags:
  test_flag:
    enabled: true
`)

	observer := &mockLifecycleObserver{}
	engine, err := NewEngine(Config{
		Path:              cfg,
		Watch:             false,
		LifecycleObserver: observer,
	})
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	// Clear initial load.
	observer.reloadSuccesses = nil
	observer.reloadStarts = 0

	// Trigger reload.
	err = engine.Reload()
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}

	// Verify observer calls.
	if observer.reloadStarts != 1 {
		t.Errorf("expected 1 reload start, got %d", observer.reloadStarts)
	}
	if len(observer.reloadSuccesses) != 1 {
		t.Fatalf("expected 1 reload success, got %d", len(observer.reloadSuccesses))
	}
	if len(observer.reloadFailures) != 0 {
		t.Errorf("expected 0 reload failures, got %d", len(observer.reloadFailures))
	}
}

func TestLifecycleObserver_CalledOnReloadFailure(t *testing.T) {
	cfg := writeTestConfig(t, `
flags:
  test_flag:
    enabled: true
`)

	observer := &mockLifecycleObserver{}
	engine, err := NewEngine(Config{
		Path:              cfg,
		Watch:             false,
		LifecycleObserver: observer,
	})
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	// Clear initial load.
	observer.reloadSuccesses = nil
	observer.reloadStarts = 0

	// Write invalid config.
	if err := os.WriteFile(cfg, []byte("invalid yaml: [[["), 0644); err != nil {
		t.Fatalf("failed to write invalid config: %v", err)
	}

	// Trigger reload (should fail).
	err = engine.Reload()
	if err == nil {
		t.Fatalf("expected reload to fail with invalid config")
	}

	// Verify observer calls.
	if observer.reloadStarts != 1 {
		t.Errorf("expected 1 reload start, got %d", observer.reloadStarts)
	}
	if len(observer.reloadSuccesses) != 0 {
		t.Errorf("expected 0 reload successes, got %d", len(observer.reloadSuccesses))
	}
	if len(observer.reloadFailures) != 1 {
		t.Fatalf("expected 1 reload failure, got %d", len(observer.reloadFailures))
	}
	if observer.reloadFailures[0] == nil {
		t.Errorf("expected non-nil error in reload failure")
	}
}

func TestLifecycleObserver_NilSafe(t *testing.T) {
	cfg := writeTestConfig(t, `
flags:
  test_flag:
    enabled: true
`)

	// Create engine without lifecycle observer (should not panic).
	engine, err := NewEngine(Config{
		Path:  cfg,
		Watch: false,
	})
	if err != nil {
		t.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	// Should not panic on reload with nil observer.
	err = engine.Reload()
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
}

func TestEvaluationReason_String(t *testing.T) {
	tests := []struct {
		reason   EvaluationReason
		expected string
	}{
		{ReasonMissingFlag, "missing_flag"},
		{ReasonDisabled, "disabled"},
		{ReasonRuleMismatch, "rule_mismatch"},
		{ReasonRolloutMiss, "rollout_miss"},
		{ReasonRolloutHit, "rollout_hit"},
		{ReasonEnabled, "enabled"},
		{EvaluationReason(999), "unknown"},
	}

	for _, tt := range tests {
		if got := tt.reason.String(); got != tt.expected {
			t.Errorf("reason.String() = %q, expected %q", got, tt.expected)
		}
	}
}

// writeTestConfig writes a YAML config to a temp file and returns the path.
// Accepts testing.TB to work with both tests and benchmarks.
func writeTestConfig(tb testing.TB, content string) string {
	tb.Helper()
	dir := tb.TempDir()
	path := filepath.Join(dir, "flags.yaml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		tb.Fatalf("failed to write test config: %v", err)
	}
	return path
}
