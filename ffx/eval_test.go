package ffx

import "testing"

func TestIsEnabled_MissingFlagFalse(t *testing.T) {
	s := &store{flags: map[string]*compiledFlag{}}
	if got := isEnabled(s, false, nopLogger{}, "nope", Attributes{"user_id": "u"}); got.enabled {
		t.Fatalf("expected false for missing flag, got true")
	}
}

func TestIsEnabled_DisabledFlagFalse(t *testing.T) {
	s := &store{flags: map[string]*compiledFlag{
		"f": {enabled: false},
	}}
	if got := isEnabled(s, false, nopLogger{}, "f", Attributes{"user_id": "u"}); got.enabled {
		t.Fatalf("expected false for disabled flag, got true")
	}
}

func TestIsEnabled_RulesAreOR(t *testing.T) {
	s := &store{flags: map[string]*compiledFlag{
		"f": {
			enabled: true,
			rules: []compiledRule{
				{attribute: "country", operator: OperatorEquals, equalsValue: "VN"},
				{attribute: "environment", operator: OperatorEquals, equalsValue: "prod"},
			},
		},
	}}

	if got := isEnabled(s, false, nopLogger{}, "f", Attributes{"country": "VN"}); !got.enabled {
		t.Fatalf("expected true when any rule matches (country)")
	}
	if got := isEnabled(s, false, nopLogger{}, "f", Attributes{"environment": "prod"}); !got.enabled {
		t.Fatalf("expected true when any rule matches (environment)")
	}
	if got := isEnabled(s, false, nopLogger{}, "f", Attributes{"country": "SG", "environment": "staging"}); got.enabled {
		t.Fatalf("expected false when no rules match")
	}
}

func TestIsEnabled_RuleMissingAttrFailsGracefully(t *testing.T) {
	s := &store{flags: map[string]*compiledFlag{
		"f": {
			enabled: true,
			rules: []compiledRule{
				{attribute: "country", operator: OperatorEquals, equalsValue: "VN"},
			},
		},
	}}
	if got := isEnabled(s, false, nopLogger{}, "f", Attributes{}); got.enabled {
		t.Fatalf("expected false when attribute missing")
	}
}

func TestRolloutPct0_IsFullyEnabled(t *testing.T) {
	s := &store{flags: map[string]*compiledFlag{
		"f": {enabled: true, rolloutPc: 0},
	}}
	if got := isEnabled(s, false, nopLogger{}, "f", Attributes{}); !got.enabled {
		t.Fatalf("expected true for rollout percentage 0")
	}
}

func TestRolloutPct100_IsFullyEnabled(t *testing.T) {
	s := &store{flags: map[string]*compiledFlag{
		"f": {enabled: true, rolloutPc: 100},
	}}
	if got := isEnabled(s, false, nopLogger{}, "f", Attributes{}); !got.enabled {
		t.Fatalf("expected true for rollout percentage 100")
	}
}

func TestRolloutRequiresUserIDWhenPartial(t *testing.T) {
	s := &store{flags: map[string]*compiledFlag{
		"f": {enabled: true, rolloutPc: 1},
	}}
	if got := isEnabled(s, false, nopLogger{}, "f", Attributes{}); got.enabled {
		t.Fatalf("expected false when user_id missing for partial rollout")
	}
}

func TestRolloutBucket_IsDeterministic(t *testing.T) {
	// Precomputed with the same FNV-1a logic, and should remain stable.
	if got := rolloutBucket("new_checkout", "u_123"); got != 6610 {
		t.Fatalf("unexpected bucket: got %d want %d", got, 6610)
	}
	if got := rolloutBucket("testflag", "u_1"); got != 68 {
		t.Fatalf("unexpected bucket: got %d want %d", got, 68)
	}
}

func TestRolloutDecision_KnownUsers(t *testing.T) {
	// For flagName=\"roll\": user u325 hashes into bucket 39 (< 100), u616 -> 9954 (>= 100).
	s := &store{flags: map[string]*compiledFlag{
		"roll": {enabled: true, rolloutPc: 1},
	}}

	if got := isEnabled(s, false, nopLogger{}, "roll", Attributes{"user_id": "u325"}); !got.enabled {
		t.Fatalf("expected true for user_id u325 at 1%% rollout")
	}
	if got := isEnabled(s, false, nopLogger{}, "roll", Attributes{"user_id": "u616"}); got.enabled {
		t.Fatalf("expected false for user_id u616 at 1%% rollout")
	}
}


