package ffx

import (
	"context"
	"testing"
)

// BenchmarkIsEnabled_NoObserver benchmarks evaluation without any observers.
func BenchmarkIsEnabled_NoObserver(b *testing.B) {
	cfg := writeTestConfig(b, `
flags:
  bench_flag:
    enabled: true
    rollout:
      percentage: 50
`)

	engine, err := NewEngine(Config{
		Path:  cfg,
		Watch: false,
	})
	if err != nil {
		b.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx := context.Background()
	attrs := Attributes{"user_id": "bench_user"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		engine.IsEnabled(ctx, "bench_flag", attrs)
	}
}

// BenchmarkIsEnabled_WithObserver benchmarks evaluation with an observer.
func BenchmarkIsEnabled_WithObserver(b *testing.B) {
	cfg := writeTestConfig(b, `
flags:
  bench_flag:
    enabled: true
    rollout:
      percentage: 50
`)

	observer := &mockEvaluationObserver{}
	engine, err := NewEngine(Config{
		Path:               cfg,
		Watch:              false,
		EvaluationObserver: observer,
	})
	if err != nil {
		b.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx := context.Background()
	attrs := Attributes{"user_id": "bench_user"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		engine.IsEnabled(ctx, "bench_flag", attrs)
	}
}

// BenchmarkIsEnabled_SimpleFlag benchmarks a simple enabled flag without rules or rollout.
func BenchmarkIsEnabled_SimpleFlag(b *testing.B) {
	cfg := writeTestConfig(b, `
flags:
  simple_flag:
    enabled: true
`)

	engine, err := NewEngine(Config{
		Path:  cfg,
		Watch: false,
	})
	if err != nil {
		b.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx := context.Background()
	attrs := Attributes{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		engine.IsEnabled(ctx, "simple_flag", attrs)
	}
}

// BenchmarkIsEnabled_WithRules benchmarks flag evaluation with rules.
func BenchmarkIsEnabled_WithRules(b *testing.B) {
	cfg := writeTestConfig(b, `
flags:
  rules_flag:
    enabled: true
    rules:
      - attribute: country
        operator: in
        values: ["US", "CA", "UK", "AU", "DE"]
      - attribute: environment
        operator: equals
        values: ["production"]
`)

	engine, err := NewEngine(Config{
		Path:  cfg,
		Watch: false,
	})
	if err != nil {
		b.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx := context.Background()
	attrs := Attributes{"country": "US", "environment": "production"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		engine.IsEnabled(ctx, "rules_flag", attrs)
	}
}

// BenchmarkIsEnabled_MissingFlag benchmarks evaluation of a non-existent flag.
func BenchmarkIsEnabled_MissingFlag(b *testing.B) {
	cfg := writeTestConfig(b, `
flags:
  some_flag:
    enabled: true
`)

	engine, err := NewEngine(Config{
		Path:  cfg,
		Watch: false,
	})
	if err != nil {
		b.Fatalf("failed to create engine: %v", err)
	}
	defer engine.Close()

	ctx := context.Background()
	attrs := Attributes{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		engine.IsEnabled(ctx, "nonexistent", attrs)
	}
}

// writeTestConfig is defined in observer_test.go but we need it here too for benchmarks.
// Go test files in the same package share functions, but for clarity we document it.
