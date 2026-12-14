package triggers

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Manager manages triggers: loading, storing, and querying.
type Manager struct {
	mu             sync.RWMutex
	triggers       map[string]*Trigger
	executions     map[string][]*TriggerExecution // TriggerID -> Executions
	loader         *Loader
	evaluator      *Evaluator
	projectRoot    string
	triggersFile   string
	executionQueue chan *TriggerExecution
	errorHandler   ErrorHandler
}

// ErrorHandler is called when a trigger execution fails.
type ErrorHandler interface {
	HandleError(trigger *Trigger, exec *TriggerExecution, err error)
}

// NewManager creates a new trigger manager.
func NewManager(projectRoot, triggersFile string) *Manager {
	if triggersFile == "" {
		triggersFile = "triggers.yaml"
	}

	return &Manager{
		triggers:       make(map[string]*Trigger),
		executions:     make(map[string][]*TriggerExecution),
		loader:         NewLoader(projectRoot, triggersFile),
		evaluator:      NewEvaluator(),
		projectRoot:    projectRoot,
		triggersFile:   triggersFile,
		executionQueue: make(chan *TriggerExecution, 100),
	}
}

// SetErrorHandler sets the error handler for failed executions.
func (m *Manager) SetErrorHandler(handler ErrorHandler) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.errorHandler = handler
}

// Load loads all triggers from the triggers file.
func (m *Manager) Load() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	triggers, err := m.loader.Load()
	if err != nil {
		return fmt.Errorf("failed to load triggers: %w", err)
	}

	m.triggers = triggers
	for _, t := range triggers {
		if t.IsEnabled() {
			m.checkSourcePath(t)
		}
	}
	return nil
}

func (m *Manager) checkSourcePath(t *Trigger) {
	switch cfg := t.Config.(type) {
	case *FileWatcherConfig:
		t.pollError = checkPath(m.resolvePath(cfg.Directory), true)
	case *DatabasePollConfig:
		t.pollError = checkPath(m.resolvePath(cfg.Database), false)
	}
}

func (m *Manager) resolvePath(path string) string {
	if path == "" || filepath.IsAbs(path) || path == ":memory:" {
		return path
	}
	return filepath.Join(m.projectRoot, path)
}

func checkPath(path string, directory bool) string {
	kind := "database file"
	if directory {
		kind = "watch directory"
	} else if path == ":memory:" {
		return ""
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Sprintf("Cannot access %s: %v", kind, err)
	}
	if directory && !info.IsDir() || !directory && !info.Mode().IsRegular() {
		return fmt.Sprintf("Expected a %s at %s", kind, path)
	}
	return ""
}

// Poll health is independent of pipeline results: recovery must not mask a failed run.
func (m *Manager) setPollError(id, message string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t := m.triggers[id]; t != nil {
		t.pollError = message
	}
}

func (t *Trigger) snapshot() *Trigger {
	if t == nil {
		return nil
	}
	copy := *t
	if !t.IsEnabled() {
		copy.Status, copy.NextExecution = StatusInactive, nil
	} else if t.pollError != "" {
		copy.Status, copy.LastError = StatusError, t.pollError
	}
	return &copy
}

// GetTriggers returns all loaded triggers.
func (m *Manager) GetTriggers() map[string]*Trigger {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Return a copy to prevent external modification
	result := make(map[string]*Trigger)
	for id, trigger := range m.triggers {
		result[id] = trigger.snapshot()
	}
	return result
}

// GetTrigger returns a single trigger by ID.
func (m *Manager) GetTrigger(triggerID string) *Trigger {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.triggers[triggerID].snapshot()
}

// QueueExecution queues a trigger execution for processing.
func (m *Manager) QueueExecution(exec *TriggerExecution) error {
	m.mu.Lock()
	trigger := m.triggers[exec.TriggerID]
	m.mu.Unlock()

	if trigger == nil {
		return fmt.Errorf("trigger not found: %s", exec.TriggerID)
	}

	select {
	case m.executionQueue <- exec:
		// Record in execution history
		m.mu.Lock()
		m.executions[exec.TriggerID] = append(m.executions[exec.TriggerID], exec)
		m.mu.Unlock()
		return nil
	default:
		return fmt.Errorf("execution queue full")
	}
}

// ExecutionQueue returns the execution queue channel.
func (m *Manager) ExecutionQueue() <-chan *TriggerExecution {
	return m.executionQueue
}

// RecordExecution records the result of a trigger execution.
func (m *Manager) RecordExecution(exec *TriggerExecution) {
	m.mu.Lock()
	defer m.mu.Unlock()

	trigger := m.triggers[exec.TriggerID]
	if trigger == nil {
		return
	}

	// Update last execution
	now := time.Now()
	exec.EndedAt = &now
	exec.Duration = now.Sub(exec.StartedAt).Seconds()
	trigger.LastExecution = exec
	trigger.UpdatedAt = now

	// Update status based on execution result
	if exec.Status == "failed" {
		trigger.Status = StatusError
		trigger.LastError = exec.Error
		if m.errorHandler != nil {
			m.errorHandler.HandleError(trigger, exec, fmt.Errorf("%s", exec.Error))
		}
	} else {
		trigger.Status = StatusActive
		trigger.LastError = ""
	}
}

// GetExecutions returns execution history for a trigger.
func (m *Manager) GetExecutions(triggerID string, limit int) []*TriggerExecution {
	m.mu.RLock()
	defer m.mu.RUnlock()

	execs := m.executions[triggerID]
	if limit > 0 && len(execs) > limit {
		// Return most recent N executions
		return execs[len(execs)-limit:]
	}
	return execs
}

// GetAllExecutions returns all executions (optionally filtered by status).
func (m *Manager) GetAllExecutions(status string) []*TriggerExecution {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*TriggerExecution
	for _, execs := range m.executions {
		for _, exec := range execs {
			if status == "" || exec.Status == status {
				result = append(result, exec)
			}
		}
	}
	return result
}

// EvaluateInputMapping evaluates the input mapping for a trigger.
func (m *Manager) EvaluateInputMapping(
	triggerID string,
	triggerData map[string]interface{},
	pipelineInput map[string]interface{},
) (map[string]interface{}, error) {
	m.mu.RLock()
	trigger := m.triggers[triggerID]
	m.mu.RUnlock()

	if trigger == nil {
		return nil, fmt.Errorf("trigger not found: %s", triggerID)
	}

	if trigger.InputMapping == nil {
		return make(map[string]interface{}), nil
	}

	return m.evaluator.Evaluate(trigger.InputMapping, triggerData, pipelineInput)
}

// CreateManualExecution creates an execution for a manual trigger.
// pipelineInput is the data provided by the user.
func (m *Manager) CreateManualExecution(triggerID string, pipelineInput map[string]interface{}) (*TriggerExecution, error) {
	m.mu.RLock()
	trigger := m.triggers[triggerID]
	m.mu.RUnlock()

	if trigger == nil {
		return nil, fmt.Errorf("trigger not found: %s", triggerID)
	}

	// Evaluate input mapping with the user-provided input
	input, err := m.EvaluateInputMapping(triggerID, make(map[string]interface{}), pipelineInput)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate input mapping: %w", err)
	}

	exec := &TriggerExecution{
		ID:        generateExecutionID(),
		TriggerID: triggerID,
		Status:    "queued",
		Input:     input,
		StartedAt: time.Now().UTC(),
	}

	return exec, nil
}

// Close closes the manager and execution queue.
// Reload reloads triggers from the triggers file.
func (m *Manager) Reload() error {
	return m.Load()
}

func (m *Manager) Close() error {
	close(m.executionQueue)
	return nil
}

// SetTriggerEnabled enables or disables a trigger and persists to triggers.yaml.
func (m *Manager) SetTriggerEnabled(triggerID string, enabled bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	trigger := m.triggers[triggerID]
	if trigger == nil {
		return fmt.Errorf("trigger not found: %s", triggerID)
	}

	previous := trigger.Enabled
	trigger.Enabled = &enabled
	if err := m.loader.Save(m.triggers); err != nil {
		trigger.Enabled = previous
		return fmt.Errorf("failed to save trigger: %w", err)
	}
	trigger.UpdatedAt = time.Now()
	if enabled {
		m.checkSourcePath(trigger)
	}
	return nil
}

// GetTriggerEnabled returns whether a trigger is enabled.
func (m *Manager) GetTriggerEnabled(triggerID string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	trigger := m.triggers[triggerID]
	if trigger == nil {
		return false, fmt.Errorf("trigger not found: %s", triggerID)
	}

	return trigger.IsEnabled(), nil
}

// generateExecutionID generates a unique execution ID.
func generateExecutionID() string {
	return fmt.Sprintf("exec-%d", time.Now().UnixNano())
}
