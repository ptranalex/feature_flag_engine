package ffx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

func loadStoreFromFile(path string) (*store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("ffx: config path is required")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("ffx: read config: %w", err)
	}

	cfg, err := decodeConfig(path, data)
	if err != nil {
		return nil, err
	}

	if err := validateConfig(cfg); err != nil {
		return nil, err
	}

	st, err := compileStore(cfg)
	if err != nil {
		return nil, err
	}
	return st, nil
}

func decodeConfig(path string, data []byte) (*fileConfig, error) {
	ext := strings.ToLower(filepath.Ext(path))
	var cfg fileConfig

	switch ext {
	case ".yaml", ".yml":
		dec := yaml.NewDecoder(bytes.NewReader(data))
		dec.KnownFields(true)
		if err := dec.Decode(&cfg); err != nil {
			return nil, fmt.Errorf("ffx: parse yaml: %w", err)
		}
		// Ensure there isn't trailing junk (rare, but keeps parity with strictness).
		if err := dec.Decode(&struct{}{}); err != nil && !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("ffx: parse yaml (trailing data): %w", err)
		}

	case ".json":
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&cfg); err != nil {
			return nil, fmt.Errorf("ffx: parse json: %w", err)
		}
		if err := dec.Decode(&struct{}{}); err != io.EOF {
			if err == nil {
				return nil, errors.New("ffx: parse json: trailing data")
			}
			return nil, fmt.Errorf("ffx: parse json (trailing data): %w", err)
		}

	default:
		return nil, fmt.Errorf("ffx: unsupported config extension %q (use .yaml/.yml/.json)", ext)
	}

	return &cfg, nil
}

func validateConfig(cfg *fileConfig) error {
	if cfg == nil {
		return errors.New("ffx: config is nil")
	}
	if cfg.Flags == nil {
		return errors.New("ffx: config missing required root field: flags")
	}

	for flagName, f := range cfg.Flags {
		if strings.TrimSpace(flagName) == "" {
			return errors.New("ffx: flag name cannot be empty")
		}

		if f.Rollout.Percentage < 0 || f.Rollout.Percentage > 100 {
			return fmt.Errorf("ffx: flag %q rollout.percentage must be in [0,100]", flagName)
		}

		for i, r := range f.Rules {
			if strings.TrimSpace(r.Attribute) == "" {
				return fmt.Errorf("ffx: flag %q rule[%d] attribute is required", flagName, i)
			}
			switch r.Operator {
			case OperatorEquals, OperatorIn, OperatorNotIn:
			default:
				return fmt.Errorf("ffx: flag %q rule[%d] operator %q is invalid", flagName, i, r.Operator)
			}
			if len(r.Values) == 0 {
				return fmt.Errorf("ffx: flag %q rule[%d] values must be non-empty", flagName, i)
			}
			if r.Operator == OperatorEquals && len(r.Values) != 1 {
				return fmt.Errorf("ffx: flag %q rule[%d] values must have exactly 1 item for equals", flagName, i)
			}
		}
	}

	return nil
}

func compileStore(cfg *fileConfig) (*store, error) {
	flags := make(map[string]*compiledFlag, len(cfg.Flags))

	for name, f := range cfg.Flags {
		cf := &compiledFlag{
			enabled:   f.Enabled,
			rolloutPc: f.Rollout.Percentage,
			rules:     make([]compiledRule, 0, len(f.Rules)),
		}

		for _, r := range f.Rules {
			cr := compiledRule{
				attribute: r.Attribute,
				operator:  r.Operator,
			}
			switch r.Operator {
			case OperatorEquals:
				cr.equalsValue = r.Values[0]
			case OperatorIn, OperatorNotIn:
				cr.set = make(map[string]struct{}, len(r.Values))
				for _, v := range r.Values {
					cr.set[v] = struct{}{}
				}
			default:
				return nil, fmt.Errorf("ffx: unknown operator %q (should have been validated)", r.Operator)
			}
			cf.rules = append(cf.rules, cr)
		}

		flags[name] = cf
	}

	return &store{flags: flags}, nil
}


