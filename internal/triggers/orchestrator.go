package triggers

import (
	"context"
	"fmt"
	"sync"
)

// ExecutionCallback is called when a trigger execution should start a pipeline.
type ExecutionCallback func(exec *TriggerExecution) error

// Orchestrator manages all trigger runners (schedule, file watcher, database poll, API poll).
type Orchestrator struct {
	reloadMu     sync.Mutex
	mu           sync.RWMutex
	manager      *Manager
	schedule     *ScheduleRunner
	fileWatcher  *FileWatcherRunner
	databasePoll *DatabasePollRunner
	apiPoller    *APIPollerRunner
	ctx          context.Context
	cancel       context.CancelFunc
	wg           sync.WaitGroup
	executor     ExecutionCallback
}

// NewOrchestrator creates a new trigger orchestrator.
func NewOrchestrator(manager *Manager) (*Orchestrator, error) {
	schedule, err := NewScheduleRunner(manager)
	if err != nil {
		return nil, fmt.Errorf("failed to create schedule runner: %w", err)
	}

	fileWatcher := NewFileWatcherRunner(manager)
	databasePoll := NewDatabasePollRunner(manager)
	apiPoller := NewAPIPollerRunner(manager)

	ctx, cancel := context.WithCancel(context.Background())
	return &Orchestrator{
		manager:      manager,
		schedule:     schedule,
		fileWatcher:  fileWatcher,
		databasePoll: databasePoll,
		apiPoller:    apiPoller,
		ctx:          ctx,
		cancel:       cancel,
	}, nil
}

// SetExecutor sets the callback for executing pipelines when triggers fire.
func (o *Orchestrator) SetExecutor(executor ExecutionCallback) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.executor = executor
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

	if err := o.apiPoller.Start(); err != nil {
		return fmt.Errorf("failed to start API poll runner: %w", err)
	}

	// Start a goroutine to consume execution queue
	o.wg.Add(1)
	go o.processExecutionQueue()

	return nil
}

// Stop stops all trigger runners.
func (o *Orchestrator) Stop() {
	o.mu.Lock()

	o.cancel()
	o.schedule.Stop()
	o.fileWatcher.Stop()
	o.databasePoll.Stop()
	o.apiPoller.Stop()
	o.mu.Unlock()
	o.wg.Wait()
}

// Restart stops and restarts all trigger runners.
// This is used when triggers are reloaded from the file.
func (o *Orchestrator) Restart() error {
	o.reloadMu.Lock()
	defer o.reloadMu.Unlock()
	fresh, err := NewOrchestrator(o.manager)
	if err != nil {
		return err
	}
	o.Stop()

	// Each runner owns its own canceled context and closed channels.
	o.mu.Lock()
	o.ctx, o.cancel = fresh.ctx, fresh.cancel
	o.schedule, o.fileWatcher = fresh.schedule, fresh.fileWatcher
	o.databasePoll, o.apiPoller = fresh.databasePoll, fresh.apiPoller
	o.mu.Unlock()

	return o.Start()
}

// processExecutionQueue processes trigger executions from the queue.
// It starts pipelines via the registered executor and records the execution.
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
				// Execute the pipeline if executor is set
				o.mu.RLock()
				executor := o.executor
				o.mu.RUnlock()

				if executor != nil {
					// Execute pipeline in background to avoid blocking the queue processor
					go executor(exec)
				} else {
					// If no executor is set, just record the execution as completed
					o.manager.RecordExecution(exec)
				}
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

// GetAPIPollerRunner returns the API poll runner.
func (o *Orchestrator) GetAPIPollerRunner() *APIPollerRunner {
	o.mu.RLock()
	defer o.mu.RUnlock()
	return o.apiPoller
}

// Status returns the status of all runners.
func (o *Orchestrator) Status() map[string]interface{} {
	o.mu.RLock()
	defer o.mu.RUnlock()

	return map[string]interface{}{
		"schedule":        "running",
		"file_watcher":    "running",
		"database_poll":   "running",
		"api_poll":        "running",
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
