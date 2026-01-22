package ffx

import "time"

// Attributes are inputs for rule and rollout evaluation.
//
// Reserved keys (by convention): user_id, country, environment.
type Attributes map[string]string

type Operator string

const (
	OperatorEquals Operator = "equals"
	OperatorIn     Operator = "in"
	OperatorNotIn  Operator = "not_in"
)

// Config configures the Engine.
type Config struct {
	// Path is the YAML/JSON file containing flag definitions.
	Path string

	// Watch enables a filesystem watcher to auto-reload on changes.
	// Default: true.
	Watch bool

	// Debounce controls reload coalescing when Watch is enabled.
	// Default: 75ms.
	Debounce time.Duration

	// Logger receives reload and (optional) trace output.
	// Default: NopLogger.
	Logger Logger

	// EnableTrace enables debug tracing for IsEnabled decisions.
	// When false, IsEnabled should avoid trace allocations.
	EnableTrace bool

	// EvaluationObserver receives evaluation events (hot path).
	// Optional: nil-safe, zero overhead when not configured.
	EvaluationObserver EvaluationObserver

	// LifecycleObserver receives lifecycle events (reload start/success/failure).
	// Optional: nil-safe, zero overhead when not configured.
	LifecycleObserver LifecycleObserver
}

type fileConfig struct {
	Flags map[string]flagConfig `yaml:"flags" json:"flags"`
}

type flagConfig struct {
	Enabled bool          `yaml:"enabled" json:"enabled"`
	Rollout rolloutConfig `yaml:"rollout,omitempty" json:"rollout,omitempty"`
	Rules   []ruleConfig  `yaml:"rules,omitempty" json:"rules,omitempty"`
}

type rolloutConfig struct {
	Percentage int `yaml:"percentage,omitempty" json:"percentage,omitempty"`
}

type ruleConfig struct {
	Attribute string   `yaml:"attribute" json:"attribute"`
	Operator  Operator `yaml:"operator" json:"operator"`
	Values    []string `yaml:"values" json:"values"`
}


