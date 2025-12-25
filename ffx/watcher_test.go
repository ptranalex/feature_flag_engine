package ffx

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWatcher_HotReloadUpdatesSnapshot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "flags.yaml")

	write := func(enabled bool) {
		t.Helper()
		val := "false"
		if enabled {
			val = "true"
		}
		if err := os.WriteFile(path, []byte(`
flags:
  f1:
    enabled: `+val+`
`), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write(false)

	e, err := NewEngine(Config{
		Path:     path,
		Watch:    true,
		Debounce: 10 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	defer e.Close()

	ctx := context.Background()
	if got := e.IsEnabled(ctx, "f1", Attributes{}); got {
		t.Fatalf("expected initially disabled")
	}

	write(true)

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if e.IsEnabled(ctx, "f1", Attributes{}) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for watcher reload to enable flag")
}


