package triggers

import (
	"context"
	"fmt"
	"sync"
)

// Orchestrator manages all trigger runners (schedule, file watcher, database poll).
type Orchestrator struct {
	mu          sync.RWMutex
	manager     *Manager
	schedule    *ScheduleRunner
	fileWatcher *FileWatcherRunner
	databasePoll *DatabasePollRunner
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
}

// NewOrchestrator creates a new trigger orchestrator.
func NewOrchestrator(manager *Manager) (*Orchestrator, error) {
	schedule, err := NewScheduleRunner(manager)
	if err != nil {
		return nil, fmt.Errorf("failed to create schedule runner: %w", err)
	}

	fileWatcher := NewFileWatcherRunner(manager)
	databasePoll := NewDatabasePollRunner(manager)

	ctx, cancel := context.WithCancel(context.Background())
	return &Orchestrator{
		manager:      manager,
		schedule:     schedule,
		fileWatcher:  fileWatcher,
		databasePoll: databasePoll,
		ctx:          ctx,
		cancel:       cancel,
	}, nil
}

// Start starts all trigger runners.
func (o *Orchestrator) Start() error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if err := o.schedule.Start(); err != nil {
		return fmt.Errorf("failed to start schedule runner: %w", err)
	}

	if err := o.fileWatcher.Start(); err != nil {
		return fmt.Errorf("failed to start file watcher runner: %w", err)
	}

	if err := o.databasePoll.Start(); err != nil {
		return fmt.Errorf("failed to start database poll runner: %w", err)
	}

	// Start a goroutine to consume execution queue
	o.wg.Add(1)
	go o.processExecutionQueue()

	return nil
}

// Stop stops all trigger runners.
func (o *Orchestrator) Stop() {
	o.mu.Lock()
	defer o.mu.Unlock()

	o.cancel()
	o.schedule.Stop()
	o.fileWatcher.Stop()
	o.databasePoll.Stop()

	// Wait for processExecutionQueue to finish
	done := make(chan struct{})
	go func() {
		o.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-o.ctx.Done():
	}
}

// processExecutionQueue processes trigger executions from the queue.
// This is a placeholder that records executions; the actual engine integration
// will be responsible for executing pipelines.
func (o *Orchestrator) processExecutionQueue() {
	defer o.wg.Done()

	queue := o.manager.ExecutionQueue()
	for {
		select {
		case <-o.ctx.Done():
			return
		case exec, ok := <-queue:
			if !ok {
				return
			}

			if exec != nil {
				// Record execution completion
				o.manager.RecordExecution(exec)
			}
		}
	}
}

// GetScheduleRunner returns the schedule runner.
func (o *Orchestrator) GetScheduleRunner() *ScheduleRunner {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.schedule
}

// GetFileWatcherRunner returns the file watcher runner.
func (o *Orchestrator) GetFileWatcherRunner() *FileWatcherRunner {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.fileWatcher
}

// GetDatabasePollRunner returns the database poll runner.
func (o *Orchestrator) GetDatabasePollRunner() *DatabasePollRunner {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.databasePoll
}

// Status returns the status of all runners.
func (o *Orchestrator) Status() map[string]interface{} {
	o.mu.RLock()
	defer o.mu.RUnlock()

	return map[string]interface{}{
		"schedule":        "running",
		"file_watcher":    "running",
		"database_poll":   "running",
		"total_triggers":  len(o.manager.GetTriggers()),
		"active_triggers": o.countActiveTriggers(),
	}
}

// countActiveTriggers counts the number of active triggers.
func (o *Orchestrator) countActiveTriggers() int {
	triggers := o.manager.GetTriggers()
	count := 0
	for _, trigger := range triggers {
		if trigger.Status == StatusActive {
			count++
		}
	}
	return count
}
