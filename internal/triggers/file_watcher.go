package triggers

import (
	"context"
	"io/ioutil"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// FileWatcherRunner manages file watcher triggers.
type FileWatcherRunner struct {
	mu       sync.RWMutex
	manager  *Manager
	watchers map[string]*fileWatcher // TriggerID -> Watcher
	ctx      context.Context
	cancel   context.CancelFunc
}

// fileWatcher tracks a directory for file changes.
type fileWatcher struct {
	mu           sync.Mutex
	triggerID    string
	directory    string
	pattern      string
	pollInterval time.Duration
	action       string
	actionDir    string
	seenFiles    map[string]time.Time // filename -> last seen time
	done         chan struct{}
}

// NewFileWatcherRunner creates a new file watcher runner.
func NewFileWatcherRunner(manager *Manager) *FileWatcherRunner {
	ctx, cancel := context.WithCancel(context.Background())
	return &FileWatcherRunner{
		manager:  manager,
		watchers: make(map[string]*fileWatcher),
		ctx:      ctx,
		cancel:   cancel,
	}
}

// Start starts the file watcher runner.
func (fwr *FileWatcherRunner) Start() error {
	fwr.mu.Lock()
	defer fwr.mu.Unlock()

	triggers := fwr.manager.GetTriggers()
	for triggerID, trigger := range triggers {
		if trigger.Type != TriggerTypeFileWatcher {
			continue
		}

		config, ok := trigger.Config.(*FileWatcherConfig)
		if !ok {
			continue
		}

		watcher := &fileWatcher{
			triggerID:    triggerID,
			directory:    fwr.manager.resolvePath(config.Directory),
			pattern:      config.Pattern,
			pollInterval: time.Duration(config.PollInterval) * time.Second,
			action:       config.Action,
			actionDir:    fwr.manager.resolvePath(config.ActionDir),
			seenFiles:    make(map[string]time.Time),
			done:         make(chan struct{}),
		}

		fwr.watchers[triggerID] = watcher

		// Start polling in a goroutine
		go fwr.pollDirectory(watcher)
	}

	return nil
}

// Stop stops the file watcher runner.
func (fwr *FileWatcherRunner) Stop() {
	fwr.mu.Lock()
	defer fwr.mu.Unlock()

	fwr.cancel()

	for _, watcher := range fwr.watchers {
		close(watcher.done)
	}
}

// pollDirectory polls a directory for new files matching the pattern.
func (fwr *FileWatcherRunner) pollDirectory(watcher *fileWatcher) {
	ticker := time.NewTicker(watcher.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-fwr.ctx.Done():
			return
		case <-watcher.done:
			return
		case <-ticker.C:
			fwr.checkDirectory(watcher)
		}
	}
}

// checkDirectory checks the directory for new files.
func (fwr *FileWatcherRunner) checkDirectory(watcher *fileWatcher) {
	watcher.mu.Lock()
	defer watcher.mu.Unlock()
	if t := fwr.manager.GetTrigger(watcher.triggerID); t == nil || !t.IsEnabled() || t.Status == StatusInactive {
		return
	}
	files, err := ioutil.ReadDir(watcher.directory)
	if err != nil {
		fwr.manager.setPollError(watcher.triggerID, "Cannot read watch directory: "+err.Error())
		return
	}
	fwr.manager.setPollError(watcher.triggerID, "")

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		// Check if file matches pattern
		matched, err := filepath.Match(watcher.pattern, file.Name())
		if err != nil || !matched {
			continue
		}

		fullPath := filepath.Join(watcher.directory, file.Name())
		modTime := file.ModTime()

		// Check if we've seen this file before with the same modification time
		if lastSeen, seen := watcher.seenFiles[file.Name()]; seen {
			if lastSeen.Equal(modTime) {
				continue // File hasn't changed
			}
		}

		// New file or updated file
		watcher.seenFiles[file.Name()] = modTime

		// Fire trigger with file information
		fwr.fireFileWatcher(watcher, fullPath, file.Name())

		// Handle post-processing action
		fwr.handleFileAction(watcher, fullPath)
	}
}

// fireFileWatcher fires a trigger for a file event.
func (fwr *FileWatcherRunner) fireFileWatcher(watcher *fileWatcher, fullPath, fileName string) {
	trigger := fwr.manager.GetTrigger(watcher.triggerID)
	if trigger == nil {
		return
	}

	if trigger.Status == StatusInactive || !trigger.IsEnabled() {
		return
	}

	// Create trigger data with file information
	triggerData := map[string]interface{}{
		"file_name": fileName,
		"file_path": fullPath,
		"timestamp": time.Now().UTC().Unix(),
	}

	// Create execution
	exec := &TriggerExecution{
		ID:        generateExecutionID(),
		TriggerID: watcher.triggerID,
		Status:    "queued",
		StartedAt: time.Now().UTC(),
	}

	// Evaluate input mapping with file info
	input, err := fwr.manager.EvaluateInputMapping(watcher.triggerID, triggerData, make(map[string]interface{}))
	if err != nil {
		exec.Status = "failed"
		exec.Error = err.Error()
	} else {
		exec.Input = input
	}

	// Queue execution
	fwr.manager.QueueExecution(exec)
}

// handleFileAction performs post-processing on the file.
func (fwr *FileWatcherRunner) handleFileAction(watcher *fileWatcher, fullPath string) {
	switch watcher.action {
	case "move":
		if watcher.actionDir == "" {
			return
		}
		fileName := filepath.Base(fullPath)
		destPath := filepath.Join(watcher.actionDir, fileName)
		if err := moveFile(fullPath, destPath); err != nil {
			// Log but don't fail trigger
		}
	case "delete":
		if err := removeFile(fullPath); err != nil {
			// Log but don't fail trigger
		}
	}
}

// AddWatcher adds a new file watcher at runtime.
func (fwr *FileWatcherRunner) AddWatcher(triggerID string, config *FileWatcherConfig) error {
	fwr.mu.Lock()
	defer fwr.mu.Unlock()

	watcher := &fileWatcher{
		triggerID:    triggerID,
		directory:    fwr.manager.resolvePath(config.Directory),
		pattern:      config.Pattern,
		pollInterval: time.Duration(config.PollInterval) * time.Second,
		action:       config.Action,
		actionDir:    fwr.manager.resolvePath(config.ActionDir),
		seenFiles:    make(map[string]time.Time),
		done:         make(chan struct{}),
	}

	fwr.watchers[triggerID] = watcher

	// Start polling in a goroutine
	go fwr.pollDirectory(watcher)
	return nil
}

// RemoveWatcher removes a file watcher at runtime.
func (fwr *FileWatcherRunner) RemoveWatcher(triggerID string) {
	fwr.mu.Lock()
	defer fwr.mu.Unlock()

	if watcher, exists := fwr.watchers[triggerID]; exists {
		close(watcher.done)
		delete(fwr.watchers, triggerID)
	}
}

// TriggerNow immediately triggers a poll for the given trigger.
func (fwr *FileWatcherRunner) TriggerNow(triggerID string) {
	fwr.mu.RLock()
	watcher, exists := fwr.watchers[triggerID]
	fwr.mu.RUnlock()

	if !exists {
		return
	}

	fwr.checkDirectory(watcher)
}

// moveFile moves a file from src to dest.
func moveFile(src, dest string) error {
	data, err := ioutil.ReadFile(src)
	if err != nil {
		return err
	}

	if err := ioutil.WriteFile(dest, data, 0644); err != nil {
		return err
	}

	return removeFile(src)
}

// removeFile removes a file.
func removeFile(path string) error {
	return os.Remove(path)
}
