package ffx

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReload_InvalidConfigKeepsOldSnapshot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "flags.yaml")

	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write(`
flags:
  f1:
    enabled: true
`)

	e, err := NewEngine(Config{
		Path:     path,
		Watch:    false,
		Debounce: time.Millisecond, // avoid the watch-default heuristic
	})
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	defer e.Close()

	if got := e.IsEnabled(nil, "f1", Attributes{}); !got {
		t.Fatalf("expected initially enabled")
	}

	write(`
flags:
  f1:
    enabled: true
    bogus: 1
`)

	if err := e.Reload(); err == nil {
		t.Fatalf("expected reload error for invalid config")
	}

	// Old snapshot remains active.
	if got := e.IsEnabled(nil, "f1", Attributes{}); !got {
		t.Fatalf("expected old snapshot to remain enabled after invalid reload")
	}

	write(`
flags:
  f1:
    enabled: false
`)
	if err := e.Reload(); err != nil {
		t.Fatalf("expected reload success, got %v", err)
	}
	if got := e.IsEnabled(nil, "f1", Attributes{}); got {
		t.Fatalf("expected disabled after valid reload")
	}
}


