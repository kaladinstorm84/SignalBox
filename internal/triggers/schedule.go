package triggers

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
	// Embed the IANA timezone database; Windows has no system copy for LoadLocation.
	_ "time/tzdata"

	"github.com/robfig/cron/v3"
)

// ScheduleRunner manages schedule-based triggers using cron.
type ScheduleRunner struct {
	mu       sync.RWMutex
	manager  *Manager
	cron     *cron.Cron
	entries  map[string]cron.EntryID // TriggerID -> EntryID
	timezone *time.Location
	ctx      context.Context
	cancel   context.CancelFunc
	done     chan struct{}
}

// NewScheduleRunner creates a new schedule runner.
func NewScheduleRunner(manager *Manager) (*ScheduleRunner, error) {
	// Use UTC by default
	loc, err := time.LoadLocation("UTC")
	if err != nil {
		return nil, fmt.Errorf("failed to load UTC timezone: %w", err)
	}

	runner := &ScheduleRunner{
		manager:  manager,
		cron:     cron.New(cron.WithLocation(loc)),
		entries:  make(map[string]cron.EntryID),
		timezone: loc,
		done:     make(chan struct{}),
	}

	runner.ctx, runner.cancel = context.WithCancel(context.Background())
	return runner, nil
}

// Start starts the schedule runner.
func (sr *ScheduleRunner) Start() error {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	triggers := sr.manager.GetTriggers()
	for triggerID, trigger := range triggers {
		if trigger.Type != TriggerTypeSchedule {
			continue
		}

		config, ok := trigger.Config.(*ScheduleConfig)
		if !ok {
			continue
		}

		spec, err := scheduleSpec(config)
		if err != nil {
			return fmt.Errorf("invalid timezone for trigger %s: %w", triggerID, err)
		}

		// Add cron entry for this trigger
		entryID, err := sr.cron.AddFunc(spec, func(id string) func() {
			return func() {
				sr.fireTrigger(id)
			}
		}(triggerID))
		if err != nil {
			return fmt.Errorf("failed to add cron entry for trigger %s: %w", triggerID, err)
		}

		sr.entries[triggerID] = entryID

		// Calculate next execution (before cron.Start())
		sr.updateNextExecution(triggerID)
	}

	sr.cron.Start()

	// Update next execution times now that cron has started
	for triggerID := range sr.entries {
		sr.updateNextExecution(triggerID)
	}

	return nil
}

// scheduleSpec returns the cron expression with the trigger's timezone applied.
// A CRON_TZ=/TZ= prefix written in the cron field itself takes precedence.
func scheduleSpec(config *ScheduleConfig) (string, error) {
	tz := strings.TrimSpace(config.Timezone)
	expr := strings.TrimSpace(config.Cron)
	if tz == "" || strings.HasPrefix(expr, "CRON_TZ=") || strings.HasPrefix(expr, "TZ=") {
		return expr, nil
	}
	if _, err := time.LoadLocation(tz); err != nil {
		return "", err
	}
	return "CRON_TZ=" + tz + " " + expr, nil
}

// Stop stops the schedule runner.
func (sr *ScheduleRunner) Stop() {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	sr.cancel()
	sr.cron.Stop()
	close(sr.done)
}

// fireTrigger fires a trigger immediately.
func (sr *ScheduleRunner) fireTrigger(triggerID string) {
	trigger := sr.manager.GetTrigger(triggerID)
	if trigger == nil {
		return
	}

	if trigger.Status == StatusInactive || !trigger.IsEnabled() {
		return
	}

	// Create execution
	exec := &TriggerExecution{
		ID:        generateExecutionID(),
		TriggerID: triggerID,
		Status:    "queued",
		Input:     make(map[string]interface{}),
		StartedAt: time.Now().UTC(),
	}

	// Evaluate input mapping
	input, err := sr.manager.EvaluateInputMapping(triggerID, make(map[string]interface{}), make(map[string]interface{}))
	if err != nil {
		exec.Status = "failed"
		exec.Error = err.Error()
	} else {
		exec.Input = input
	}

	// Queue execution
	sr.manager.QueueExecution(exec)

	// Update next execution
	sr.mu.Lock()
	sr.updateNextExecution(triggerID)
	sr.mu.Unlock()
}

// updateNextExecution calculates and updates the next execution time for a trigger.
func (sr *ScheduleRunner) updateNextExecution(triggerID string) {
	entryID, exists := sr.entries[triggerID]
	if !exists {
		return
	}

	entry := sr.cron.Entry(entryID)
	if entry.ID == 0 {
		return
	}

	sr.manager.mu.Lock()
	defer sr.manager.mu.Unlock()
	if trigger := sr.manager.triggers[triggerID]; trigger != nil {
		trigger.NextExecution = &entry.Next
	}
}

// UpdateTrigger updates a trigger's schedule (dynamic updates).
func (sr *ScheduleRunner) UpdateTrigger(triggerID string, config *ScheduleConfig) error {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	// Remove old entry
	if entryID, exists := sr.entries[triggerID]; exists {
		sr.cron.Remove(entryID)
		delete(sr.entries, triggerID)
	}

	spec, err := scheduleSpec(config)
	if err != nil {
		return fmt.Errorf("invalid timezone for trigger %s: %w", triggerID, err)
	}

	// Add new entry
	entryID, err := sr.cron.AddFunc(spec, func(id string) func() {
		return func() {
			sr.fireTrigger(id)
		}
	}(triggerID))
	if err != nil {
		return fmt.Errorf("failed to update trigger %s: %w", triggerID, err)
	}

	sr.entries[triggerID] = entryID
	sr.updateNextExecution(triggerID)
	return nil
}

// DisableTrigger disables a trigger's schedule.
func (sr *ScheduleRunner) DisableTrigger(triggerID string) {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	if entryID, exists := sr.entries[triggerID]; exists {
		sr.cron.Remove(entryID)
		delete(sr.entries, triggerID)

		sr.manager.mu.Lock()
		defer sr.manager.mu.Unlock()
		trigger := sr.manager.triggers[triggerID]
		if trigger != nil {
			trigger.NextExecution = nil
		}
	}
}

// EnableTrigger enables a trigger's schedule.
func (sr *ScheduleRunner) EnableTrigger(triggerID string) error {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	trigger := sr.manager.GetTrigger(triggerID)
	if trigger == nil {
		return fmt.Errorf("trigger not found: %s", triggerID)
	}

	config, ok := trigger.Config.(*ScheduleConfig)
	if !ok {
		return fmt.Errorf("trigger is not a schedule trigger: %s", triggerID)
	}

	spec, err := scheduleSpec(config)
	if err != nil {
		return fmt.Errorf("invalid timezone for trigger %s: %w", triggerID, err)
	}

	entryID, err := sr.cron.AddFunc(spec, func(id string) func() {
		return func() {
			sr.fireTrigger(id)
		}
	}(triggerID))
	if err != nil {
		return fmt.Errorf("failed to enable trigger %s: %w", triggerID, err)
	}

	sr.entries[triggerID] = entryID
	sr.updateNextExecution(triggerID)
	return nil
}

// TriggerNow immediately triggers the schedule trigger.
func (sr *ScheduleRunner) TriggerNow(triggerID string) {
	sr.mu.RLock()
	defer sr.mu.RUnlock()
	sr.fireTrigger(triggerID)
}
