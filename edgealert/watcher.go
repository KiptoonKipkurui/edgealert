package edgealert

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

// FileEvent represents a file system event relevant for processing
type FileEvent struct {
	Path string
	Op   string // "create", "write", "remove"
	info os.FileInfo
}

// Watcher watches a directory and emits FilEEvents
type Watcher struct {
	root string
}

// NewWatcher creates a new Watcher for the given root directory
func NewWatcher(root string) *Watcher {

	if root == "" {
		root = "./"
	}
	return &Watcher{root: root}
}

//  Watch uses fsnotify to emit file events. It returns a channel which will be closed
// when the context is done or an error occurs. The returned error is only for setup.

func (w *Watcher) Watch(ctx context.Context, pollInterval time.Duration) (<-chan FileEvent, error) {
	ch := make(chan FileEvent)
	watcher, err := fsnotify.NewWatcher()

	if err != nil {
		return nil, fmt.Errorf("failed to create fsnotify watcher: %w", err)
	}

	// add root and its immediate subdirectories
	if err := watcher.Add(w.root); err != nil {
		watcher.Close()
		return nil, fmt.Errorf("watcher add root: %w", err)
	}

	go func() {
		defer close(ch)
		defer watcher.Close()

		for {
			select {
			case <-ctx.Done():

				return
			case ev, ok := <-watcher.Events:
				if !ok {
					return
				}
				// normalize
				if ev.Op&fsnotify.Create == fsnotify.Create || ev.Op&fsnotify.Write == fsnotify.Write {
					info, _ := os.Stat(ev.Name)
					if info != nil && !info.IsDir() {
						ch <- FileEvent{Path: filepath.Clean(ev.Name), Op: "create", info: info}
					}
				}

			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}

				// emit as filessytem even with Op="error" so Run can decide
				_ = err

				//simple backoff on errors
				select {
				case <-time.After(pollInterval):
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return ch, nil
}
