package watcher

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
)

type Watcher struct {
	root    string
	watcher *fsnotify.Watcher
	events  chan struct{}
	logger  *slog.Logger
}

func New(root string, logger *slog.Logger) (*Watcher, error) {

	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	wt := &Watcher{
		root:    root,
		watcher: w,
		events:  make(chan struct{}, 1),
		logger:  logger,
	}

	err = wt.addRecursive(root)
	if err != nil {
		return nil, err
	}

	return wt, nil
}

func (w *Watcher) Events() <-chan struct{} {
	return w.events
}

func (w *Watcher) Start() {
	go func() {
		for {
			select {

			case event, ok := <-w.watcher.Events:
				if !ok {
					return
				}

				w.logger.Debug("filesystem event", "event", event)

				// new directory created
				if event.Op&fsnotify.Create == fsnotify.Create {
					info, err := os.Stat(event.Name)
					if err == nil && info.IsDir() {
						w.addRecursive(event.Name)
					}
				}

				if w.shouldTrigger(event.Name) {
					select {
					case w.events <- struct{}{}:
					default:
					}
				}

			case err, ok := <-w.watcher.Errors:
				if !ok {
					return
				}
				w.logger.Error("watcher error", "error", err)
			}
		}
	}()
}

func (w *Watcher) Close() {
	w.watcher.Close()
}

func (w *Watcher) addRecursive(root string) error {

	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {

		if err != nil {
			return nil
		}

		if d.IsDir() {

			if w.ignoreDir(path) {
				return filepath.SkipDir
			}

			err = w.watcher.Add(path)
			if err != nil {
				w.logger.Warn("failed to watch directory", "dir", path)
			} else {
				w.logger.Debug("watching directory", "dir", path)
			}
		}

		return nil
	})
}

func (w *Watcher) ignoreDir(path string) bool {

	ignored := []string{
		".git",
		"node_modules",
		"bin",
		"tmp",
	}

	for _, ig := range ignored {
		if strings.Contains(path, ig) {
			return true
		}
	}

	return false
}

func (w *Watcher) shouldTrigger(path string) bool {

	if w.ignoreDir(path) {
		return false
	}

	// ignore temporary editor files
	if strings.HasSuffix(path, "~") ||
		strings.HasSuffix(path, ".swp") ||
		strings.HasSuffix(path, ".tmp") {
		return false
	}

	return true
}