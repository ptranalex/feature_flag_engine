package ffx

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// Engine evaluates feature flags from an immutable in-memory snapshot.
//
// Reads are lock-free. Reload swaps snapshots atomically.
type Engine struct {
	cfg Config
	log Logger

	enableTrace bool

	reloadMu sync.Mutex
	st       atomic.Pointer[store]

	watcher *watcher
}

func NewEngine(cfg Config) (*Engine, error) {
	cfg = normalizeConfig(cfg)
	log := cfg.Logger

	st, err := loadStoreFromFile(cfg.Path)
	if err != nil {
		return nil, err
	}

	e := &Engine{
		cfg:         cfg,
		log:         log,
		enableTrace: cfg.EnableTrace,
	}
	e.st.Store(st)

	if cfg.Watch {
		w, err := newWatcher(cfg.Path, cfg.Debounce, log, e.Reload)
		if err != nil {
			return nil, err
		}
		e.watcher = w
	}

	return e, nil
}

func (e *Engine) IsEnabled(ctx context.Context, flag string, attrs Attributes) bool {
	_ = ctx // reserved for future (e.g., per-request overrides / tracing).
	s := e.st.Load()
	return isEnabled(s, e.enableTrace, e.log, flag, attrs)
}

// Reload re-reads and validates the config file and atomically swaps the active snapshot.
// On error, the last-known-good snapshot remains active.
func (e *Engine) Reload() error {
	e.reloadMu.Lock()
	defer e.reloadMu.Unlock()

	st, err := loadStoreFromFile(e.cfg.Path)
	if err != nil {
		e.log.Error("ffx: reload failed; keeping old snapshot", "error", err)
		return err
	}

	e.st.Store(st)
	e.log.Info("ffx: reloaded config", "path", e.cfg.Path)
	return nil
}

// Close stops the file watcher (if enabled).
func (e *Engine) Close() error {
	if e.watcher == nil {
		return nil
	}
	return e.watcher.Close()
}

func normalizeConfig(cfg Config) Config {
	origDebounce := cfg.Debounce
	origLogger := cfg.Logger
	origEnableTrace := cfg.EnableTrace

	// Default Watch to true for the "zero-value config" case.
	// This is a best-effort heuristic because bool has no explicit "unset" state.
	if cfg.Watch == false && origDebounce == 0 && origLogger == nil && origEnableTrace == false {
		cfg.Watch = true
	}

	if cfg.Debounce <= 0 {
		cfg.Debounce = 75 * time.Millisecond
	}
	cfg.Logger = defaultLogger(cfg.Logger)
	return cfg
}


