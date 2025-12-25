package ffx

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadYAML_StrictUnknownFields(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "flags.yaml")
	if err := os.WriteFile(path, []byte(`
flags:
  f1:
    enabled: true
    bogus: 1
`), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := loadStoreFromFile(path); err == nil {
		t.Fatalf("expected error for unknown field in YAML")
	}
}

func TestLoadJSON_StrictUnknownFields(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "flags.json")
	if err := os.WriteFile(path, []byte(`{
  "flags": {
    "f1": {
      "enabled": true,
      "bogus": 1
    }
  }
}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := loadStoreFromFile(path); err == nil {
		t.Fatalf("expected error for unknown field in JSON")
	}
}

func TestLoadYAML_ValidCompiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "flags.yaml")
	if err := os.WriteFile(path, []byte(`
flags:
  f1:
    enabled: true
    rollout:
      percentage: 25
    rules:
      - attribute: country
        operator: in
        values: ["VN","SG"]
`), 0o644); err != nil {
		t.Fatal(err)
	}

	st, err := loadStoreFromFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	f := st.flags["f1"]
	if f == nil {
		t.Fatalf("expected compiled flag f1")
	}
	if !f.enabled || f.rolloutPc != 25 || len(f.rules) != 1 {
		t.Fatalf("unexpected compiled flag: %+v", f)
	}
	if f.rules[0].operator != OperatorIn || f.rules[0].set == nil {
		t.Fatalf("expected compiled set for in operator")
	}
}

func TestValidate_EqualsMustHaveSingleValue(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "flags.yaml")
	if err := os.WriteFile(path, []byte(`
flags:
  f1:
    enabled: true
    rules:
      - attribute: country
        operator: equals
        values: ["VN","SG"]
`), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := loadStoreFromFile(path); err == nil {
		t.Fatalf("expected validation error for equals with multiple values")
	}
}


