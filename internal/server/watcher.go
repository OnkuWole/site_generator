package server

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/user/ssg/internal/builder"
	"github.com/user/ssg/internal/config"
)

// Watcher watches for file changes and triggers rebuilds
type Watcher struct {
	config     *config.Config
	watcher    *fsnotify.Watcher
	reloadChan chan bool
	mu         sync.Mutex
	debounce   *time.Timer
}

// NewWatcher creates a new file watcher
func NewWatcher(cfg *config.Config, reloadChan chan bool) (*Watcher, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	w := &Watcher{
		config:     cfg,
		watcher:    fsw,
		reloadChan: reloadChan,
	}

	return w, nil
}

// Start starts watching for file changes
func (w *Watcher) Start() error {
	// Add directories to watch
	dirs := []string{
		w.config.ContentPath(),
		w.config.TemplatePath(),
		w.config.AssetPath(),
	}

	for _, dir := range dirs {
		if err := w.addDir(dir); err != nil {
			fmt.Printf("Warning: failed to watch %s: %v\n", dir, err)
		}
	}

	go w.watch()
	return nil
}

// addDir recursively adds a directory to the watcher
func (w *Watcher) addDir(dir string) error {
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip errors
		}
		if info.IsDir() {
			return w.watcher.Add(path)
		}
		return nil
	})
}

// watch processes file system events
func (w *Watcher) watch() {
	for {
		select {
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}

			if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove) != 0 {
				w.handleChange(event.Name)
			}

		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			fmt.Printf("Watcher error: %v\n", err)
		}
	}
}

// handleChange handles a file change event
func (w *Watcher) handleChange(path string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	// Debounce rapid changes
	if w.debounce != nil {
		w.debounce.Stop()
	}

	w.debounce = time.AfterFunc(300*time.Millisecond, func() {
		fmt.Printf("Change detected: %s\n", path)
		fmt.Println("Rebuilding site...")

		// Rebuild the site
		b := builder.NewBuilder(w.config)
		if err := b.Build(); err != nil {
			fmt.Printf("Build error: %v\n", err)
			return
		}

		fmt.Println("✓ Rebuild complete")

		// Trigger reload
		select {
		case w.reloadChan <- true:
		default:
		}
	})
}

// Close closes the watcher
func (w *Watcher) Close() error {
	return w.watcher.Close()
}

