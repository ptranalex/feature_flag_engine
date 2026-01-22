package main

import (
	"context"
	"fmt"
	"log"

	"feature_flag_engine/ffx"
	"feature_flag_engine/ffx/observers"
)

// This example demonstrates the observability features of FFX:
// 1. AggregatingObserver for cardinality-safe metrics
// 2. LoggingLifecycleObserver for operational visibility
// 3. How to use observers without impacting performance

func main() {
	// Create an aggregating observer to track evaluation metrics.
	// This observer aggregates by reason to control cardinality.
	evalObserver := observers.NewAggregatingObserver()

	// Create a lifecycle observer for operational visibility.
	lifecycleObserver := observers.NewLoggingLifecycleObserver(&simpleLogger{})

	// Create engine with observers.
	engine, err := newEngine(evalObserver, lifecycleObserver)
	if err != nil {
		log.Fatalf("Failed to create engine: %v", err)
	}
	defer engine.Close()

	fmt.Println("=== FFX Observability Example ===")
	fmt.Println()

	// Simulate various flag evaluations.
	ctx := context.Background()
	evaluateFlags(ctx, engine)

	// Display aggregated metrics.
	displayMetrics(evalObserver)

	fmt.Println()
	fmt.Println("=== Demonstrating Reload Observability ===")
	fmt.Println()

	// Trigger a reload to demonstrate lifecycle observability.
	fmt.Println("Triggering config reload...")
	if err := engine.Reload(); err != nil {
		log.Printf("Reload failed: %v", err)
	}

	// Display metrics again to show the impact.
	fmt.Println("\nMetrics after reload:")
	displayMetrics(evalObserver)

	fmt.Println("\n=== Example Complete ===")
}

func newEngine(evalObs ffx.EvaluationObserver, lifecycleObs ffx.LifecycleObserver) (*ffx.Engine, error) {
	return ffx.NewEngine(ffx.Config{
		Path:               "flags.yaml",
		Watch:              false, // Disable auto-watch for this demo
		EvaluationObserver: evalObs,
		LifecycleObserver:  lifecycleObs,
		Logger:             &simpleLogger{},
	})
}

func evaluateFlags(ctx context.Context, engine *ffx.Engine) {
	fmt.Println("Evaluating various flags to demonstrate observability:")
	fmt.Println()

	// Test 1: Simple enabled flag
	result := engine.IsEnabled(ctx, "new_ui", ffx.Attributes{"user_id": "user_123"})
	fmt.Printf("✓ new_ui for user_123: %v\n", result)

	// Test 2: Flag with rules (country-based targeting)
	result = engine.IsEnabled(ctx, "premium_features", ffx.Attributes{
		"user_id": "user_456",
		"country": "US",
	})
	fmt.Printf("✓ premium_features for US user: %v\n", result)

	// Test 3: Flag with rollout percentage
	result = engine.IsEnabled(ctx, "beta_search", ffx.Attributes{"user_id": "user_789"})
	fmt.Printf("✓ beta_search for user_789: %v\n", result)

	// Test 4: Missing flag (to demonstrate ReasonMissingFlag)
	result = engine.IsEnabled(ctx, "nonexistent_flag", ffx.Attributes{"user_id": "user_000"})
	fmt.Printf("✓ nonexistent_flag: %v\n", result)

	// Test 5: Rule mismatch (user not in target country)
	result = engine.IsEnabled(ctx, "premium_features", ffx.Attributes{
		"user_id": "user_999",
		"country": "CA", // Not in allowed list
	})
	fmt.Printf("✓ premium_features for CA user: %v\n", result)

	// Test 6: Multiple evaluations of the same flag (demonstrate aggregation)
	for i := 0; i < 5; i++ {
		userID := fmt.Sprintf("user_%d", i)
		engine.IsEnabled(ctx, "beta_search", ffx.Attributes{"user_id": userID})
	}
	fmt.Printf("✓ Evaluated beta_search 5 more times\n")
}

func displayMetrics(obs *observers.AggregatingObserver) {
	counts := obs.GetEvaluationCounts()

	fmt.Println("\n--- Aggregated Metrics ---")
	fmt.Println("Evaluation counts by reason:")

	total := int64(0)
	for reason, count := range counts {
		fmt.Printf("  %s: %d\n", reason.String(), count)
		total += count
	}
	fmt.Printf("  TOTAL: %d\n", total)

	// Display duration histogram
	buckets, histCounts := obs.GetDurationHistogram()
	fmt.Println("\nEvaluation duration histogram:")
	for i, bucket := range buckets {
		if histCounts[i] > 0 {
			fmt.Printf("  ≤%v: %d\n", bucket, histCounts[i])
		}
	}
	if histCounts[len(buckets)] > 0 {
		fmt.Printf("  >%v: %d\n", buckets[len(buckets)-1], histCounts[len(buckets)])
	}
}

// simpleLogger is a basic logger implementation for the demo.
type simpleLogger struct{}

func (l *simpleLogger) Debug(msg string, kv ...any) {
	fmt.Printf("[DEBUG] %s %v\n", msg, kv)
}

func (l *simpleLogger) Info(msg string, kv ...any) {
	fmt.Printf("[INFO] %s %v\n", msg, kv)
}

func (l *simpleLogger) Warn(msg string, kv ...any) {
	fmt.Printf("[WARN] %s %v\n", msg, kv)
}

func (l *simpleLogger) Error(msg string, kv ...any) {
	fmt.Printf("[ERROR] %s %v\n", msg, kv)
}
