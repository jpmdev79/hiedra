// Package watch notifies about changes in a repository: its .git metadata
// (refs, HEAD, index) and, optionally, the working tree files.
package watch

import (
	"io/fs"
	"log"
	"os"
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
				if ev.Has(fsnotify.Chmod) && !ev.Has(fsnotify.Write) && !ev.Has(fsnotify.Create) {
					// kqueue (macOS) watches every file in the directory and
					// reports atime updates as Chmod, so our own git reads
					// would trigger a refresh, which reads again, forever.
					continue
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

// StartTree watches every directory of a working tree for file changes,
// skipping directories for which skipDir returns true (.git, ignored build
// output, node_modules...). created is true for directories that appeared
// after watching began, which haven't been checked against .gitignore yet.
func StartTree(root string, skipDir func(rel string, created bool) bool, onChange func()) (*Watcher, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	full := false // inotify watch limit reached; stop trying
	addTree := func(dir string, created bool) {
		filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || !d.IsDir() || full {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			if rel != "." && skipDir(filepath.ToSlash(rel), created) {
				return filepath.SkipDir
			}
			if err := fsw.Add(path); err != nil {
				log.Printf("watch: %v (working tree changes may need a manual refresh)", err)
				full = true
				return filepath.SkipAll
			}
			return nil
		})
	}
	addTree(root, false)

	go func() {
		var timer *time.Timer
		for {
			select {
			case ev, ok := <-fsw.Events:
				if !ok {
					return
				}
				if ev.Has(fsnotify.Chmod) {
					continue // editors and indexers touch metadata constantly
				}
				if ev.Has(fsnotify.Create) {
					if fi, err := os.Stat(ev.Name); err == nil && fi.IsDir() {
						addTree(ev.Name, true)
					}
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
