package ffx

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestConcurrentIsEnabledWhileReloading_NoRaces(t *testing.T) {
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

	write(true)

	e, err := NewEngine(Config{
		Path:     path,
		Watch:    false,
		Debounce: time.Millisecond, // avoid the watch-default heuristic
	})
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	defer e.Close()

	ctx := context.Background()
	attrs := Attributes{"user_id": "u_1"}

	var wg sync.WaitGroup
	stop := make(chan struct{})

	// Readers
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					_ = e.IsEnabled(ctx, "f1", attrs)
				}
			}
		}()
	}

	// Writer
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			write(i%2 == 0)
			_ = e.Reload()
		}
		close(stop)
	}()

	wg.Wait()
}


