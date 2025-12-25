package ffx

const (
	fnvOffset64 uint64 = 14695981039346656037
	fnvPrime64  uint64 = 1099511628211
)

func isEnabled(s *store, enableTrace bool, log Logger, flagName string, attrs Attributes) bool {
	if s == nil {
		return false
	}
	f := s.flags[flagName]
	if f == nil {
		if enableTrace {
			log.Debug("ffx: flag missing", "flag", flagName)
		}
		return false
	}
	if !f.enabled {
		if enableTrace {
			log.Debug("ffx: flag disabled", "flag", flagName)
		}
		return false
	}

	if len(f.rules) > 0 {
		matched := false
		for i := range f.rules {
			if ruleMatches(&f.rules[i], attrs) {
				matched = true
				break
			}
		}
		if !matched {
			if enableTrace {
				log.Debug("ffx: rules did not match", "flag", flagName)
			}
			return false
		}
	}

	pc := f.rolloutPc
	if pc <= 0 {
		if enableTrace {
			log.Debug("ffx: enabled (no rollout)", "flag", flagName)
		}
		return true
	}
	if pc >= 100 {
		if enableTrace {
			log.Debug("ffx: enabled (100% rollout)", "flag", flagName)
		}
		return true
	}

	userID := attrs["user_id"]
	if userID == "" {
		if enableTrace {
			log.Debug("ffx: rollout requires user_id", "flag", flagName)
		}
		return false
	}

	bucket := rolloutBucket(flagName, userID) // [0, 9999]
	threshold := uint64(pc) * 100             // pc% of 10000
	enabled := bucket < threshold

	if enableTrace {
		log.Debug(
			"ffx: rollout decision",
			"flag", flagName,
			"user_id", userID,
			"percentage", pc,
			"bucket", bucket,
			"threshold", threshold,
			"enabled", enabled,
		)
	}

	return enabled
}

func ruleMatches(r *compiledRule, attrs Attributes) bool {
	val := attrs[r.attribute]
	if val == "" {
		// Missing/empty attribute fails gracefully.
		return false
	}

	switch r.operator {
	case OperatorEquals:
		return val == r.equalsValue
	case OperatorIn:
		_, ok := r.set[val]
		return ok
	case OperatorNotIn:
		_, ok := r.set[val]
		return !ok
	default:
		return false
	}
}

func rolloutBucket(flagName, userID string) uint64 {
	h := fnvOffset64
	for i := 0; i < len(flagName); i++ {
		h ^= uint64(flagName[i])
		h *= fnvPrime64
	}
	// separator to avoid ambiguous concatenations.
	h ^= 0
	h *= fnvPrime64
	for i := 0; i < len(userID); i++ {
		h ^= uint64(userID[i])
		h *= fnvPrime64
	}
	return h % 10000
}


