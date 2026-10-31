// Package watch notifies when a repository's refs, HEAD or index change.
package watch

import (
	"io/fs"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

const debounce = 200 * time.Millisecond

// Watcher calls onChange (debounced) whenever git metadata changes.
type Watcher struct {
	fsw *fsnotify.Watcher
}

// Start watches gitDir and every directory below gitDir/refs. fsnotify is not
// recursive, so ref directories created later (e.g. "feature/") are added as
// they appear.
func Start(gitDir string, onChange func()) (*Watcher, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	if err := fsw.Add(gitDir); err != nil {
		fsw.Close()
		return nil, err
	}
	refs := filepath.Join(gitDir, "refs")
	filepath.WalkDir(refs, func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			fsw.Add(path)
		}
		return nil
	})

	go func() {
		var timer *time.Timer
		for {
			select {
			case ev, ok := <-fsw.Events:
				if !ok {
					return
				}
				if strings.HasSuffix(ev.Name, ".lock") {
					continue // git renames the lock file into place; we see that event
				}
				if ev.Has(fsnotify.Create) && strings.HasPrefix(ev.Name, refs) {
					fsw.Add(ev.Name) // no-op unless it is a new directory
				}
				if timer == nil {
					timer = time.AfterFunc(debounce, onChange)
				} else {
					timer.Reset(debounce)
				}
			case err, ok := <-fsw.Errors:
				if !ok {
					return
				}
				log.Printf("watch: %v", err)
			}
		}
	}()
	return &Watcher{fsw: fsw}, nil
}

// Close stops watching.
func (w *Watcher) Close() error { return w.fsw.Close() }
