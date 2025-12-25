package ffx

import (
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

type watcher struct {
	path string
	dir  string
	base string

	debounce time.Duration
	log      Logger
	reload   func() error

	done chan struct{}
	wg   sync.WaitGroup

	fsw *fsnotify.Watcher
}

func newWatcher(path string, debounce time.Duration, log Logger, reload func() error) (*watcher, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	w := &watcher{
		path:     path,
		dir:      filepath.Dir(path),
		base:     filepath.Base(path),
		debounce: debounce,
		log:      log,
		reload:   reload,
		done:     make(chan struct{}),
		fsw:      fsw,
	}

	// Watch parent dir to handle atomic replace patterns (write temp + rename).
	if err := fsw.Add(w.dir); err != nil {
		_ = fsw.Close()
		return nil, err
	}
	// Best-effort: also watch the file directly when supported.
	_ = fsw.Add(w.path)

	w.wg.Add(1)
	go w.run()

	return w, nil
}

func (w *watcher) Close() error {
	select {
	case <-w.done:
		return nil
	default:
	}
	close(w.done)
	_ = w.fsw.Close()
	w.wg.Wait()
	return nil
}

func (w *watcher) run() {
	defer w.wg.Done()

	timer := time.NewTimer(time.Hour)
	timer.Stop()
	timerArmed := false

	for {
		select {
		case <-w.done:
			if timerArmed {
				timer.Stop()
			}
			return

		case err, ok := <-w.fsw.Errors:
			if !ok {
				return
			}
			w.log.Warn("ffx: watcher error", "error", err)

		case ev, ok := <-w.fsw.Events:
			if !ok {
				return
			}
			if !w.isRelevantEvent(ev) {
				continue
			}
			if !timerArmed {
				timerArmed = true
				resetTimer(timer, w.debounce)
				continue
			}
			resetTimer(timer, w.debounce)

		case <-timer.C:
			timerArmed = false
			if err := w.reload(); err != nil {
				// Reload already logs and keeps old snapshot; this is just extra context.
				w.log.Error("ffx: reload failed (watcher)", "error", err)
			}
		}
	}
}

func (w *watcher) isRelevantEvent(ev fsnotify.Event) bool {
	// When watching the directory, Name will be the full path of the touched entry.
	if filepath.Base(ev.Name) != w.base && ev.Name != w.path {
		return false
	}
	// We treat any change-like op as a signal to reload (debounced).
	if ev.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename|fsnotify.Remove|fsnotify.Chmod) == 0 {
		return false
	}
	return true
}

func resetTimer(t *time.Timer, d time.Duration) {
	if !t.Stop() {
		select {
		case <-t.C:
		default:
		}
	}
	t.Reset(d)
}


