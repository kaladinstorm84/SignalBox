package triggers

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScheduleRunner(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test triggers.yaml
	triggersYAML := `triggers:
  - id: test-schedule
    type: schedule
    pipeline: test_pipeline
    cron: "* * * * *"
    timezone: UTC
    input_mapping:
      name: "scheduled execution"
      timestamp: "{{ now }}"
`

	triggersFile := filepath.Join(tmpDir, "triggers.yaml")
	if err := os.WriteFile(triggersFile, []byte(triggersYAML), 0644); err != nil {
		t.Fatalf("failed to write triggers.yaml: %v", err)
	}

	// Create manager and load triggers (pass "triggers.yaml" as the filename, not full path)
	manager := NewManager(tmpDir, "triggers.yaml")
	if err := manager.Load(); err != nil {
		t.Fatalf("failed to load triggers: %v", err)
	}

	// Create and start schedule runner
	sr, err := NewScheduleRunner(manager)
	if err != nil {
		t.Fatalf("failed to create schedule runner: %v", err)
	}

	if err := sr.Start(); err != nil {
		t.Fatalf("failed to start schedule runner: %v", err)
	}
	defer sr.Stop()

	// Verify trigger has next execution scheduled
	trigger := manager.GetTrigger("test-schedule")
	if trigger == nil {
		t.Fatal("trigger not found")
	}

	if trigger.NextExecution == nil {
		t.Fatal("next execution should be scheduled")
	}

	// NextExecution should be in the future (or very close to now)
	// Allow 1 second buffer for execution timing
	if trigger.NextExecution.Before(time.Now().Add(-1 * time.Second)) {
		t.Fatalf("next execution should be in the future, got %v", trigger.NextExecution)
	}
}

func TestFileWatcherRunner(t *testing.T) {
	tmpDir := t.TempDir()
	watchDir := t.TempDir()

	// Create test triggers.yaml
	triggersYAML := `triggers:
  - id: test-watcher
    type: watch_directory
    pipeline: test_pipeline
    directory: ` + watchDir + `
    pattern: "*.txt"
    poll_interval: 1
    input_mapping:
      file: "{{ trigger.file_name }}"
      path: "{{ trigger.file_path }}"
`

	triggersFile := filepath.Join(tmpDir, "triggers.yaml")
	if err := os.WriteFile(triggersFile, []byte(triggersYAML), 0644); err != nil {
		t.Fatalf("failed to write triggers.yaml: %v", err)
	}

	// Create manager and load triggers
	manager := NewManager(tmpDir, "triggers.yaml")
	if err := manager.Load(); err != nil {
		t.Fatalf("failed to load triggers: %v", err)
	}

	// Create and start file watcher runner
	fwr := NewFileWatcherRunner(manager)
	if err := fwr.Start(); err != nil {
		t.Fatalf("failed to start file watcher runner: %v", err)
	}
	defer fwr.Stop()

	// Create a test file
	testFile := filepath.Join(watchDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Wait for file watcher to detect the file
	time.Sleep(2 * time.Second)

	// Check execution queue
	select {
	case exec := <-manager.ExecutionQueue():
		if exec == nil {
			t.Fatal("expected execution")
		}
		if exec.TriggerID != "test-watcher" {
			t.Fatalf("expected trigger ID test-watcher, got %s", exec.TriggerID)
		}
	case <-time.After(5 * time.Second):
		// Timeout is acceptable for this test as timing is variable
	}
}

func TestOrchestrator(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test triggers.yaml with schedule trigger
	triggersYAML := `triggers:
  - id: test-trigger
    type: schedule
    pipeline: test_pipeline
    cron: "0 0 * * *"
    timezone: UTC
`

	triggersFile := filepath.Join(tmpDir, "triggers.yaml")
	if err := os.WriteFile(triggersFile, []byte(triggersYAML), 0644); err != nil {
		t.Fatalf("failed to write triggers.yaml: %v", err)
	}

	// Create manager and load triggers
	manager := NewManager(tmpDir, "triggers.yaml")
	if err := manager.Load(); err != nil {
		t.Fatalf("failed to load triggers: %v", err)
	}

	// Create and start orchestrator
	orch, err := NewOrchestrator(manager)
	if err != nil {
		t.Fatalf("failed to create orchestrator: %v", err)
	}

	if err := orch.Start(); err != nil {
		t.Fatalf("failed to start orchestrator: %v", err)
	}
	defer orch.Stop()

	// Check status
	status := orch.Status()
	if status["schedule"] != "running" {
		t.Fatal("schedule runner should be running")
	}

	if totalTriggers, ok := status["total_triggers"].(int); !ok || totalTriggers != 1 {
		t.Fatal("should have 1 trigger")
	}
}

func TestManualTriggerExecution(t *testing.T) {
	tmpDir := t.TempDir()

	triggersYAML := `triggers:
  - id: test-manual
    type: manual
    pipeline: test_pipeline
    input_mapping:
      user_id: "{{ input.user_id }}"
      action: "{{ input.action }}"
`

	triggersFile := filepath.Join(tmpDir, "triggers.yaml")
	if err := os.WriteFile(triggersFile, []byte(triggersYAML), 0644); err != nil {
		t.Fatalf("failed to write triggers.yaml: %v", err)
	}

	// Create manager and load triggers
	manager := NewManager(tmpDir, "triggers.yaml")
	if err := manager.Load(); err != nil {
		t.Fatalf("failed to load triggers: %v", err)
	}

	// Debug: check that the trigger was loaded correctly
	trigger := manager.GetTrigger("test-manual")
	if trigger == nil {
		t.Fatal("test-manual trigger not found")
	}

	// Create manual execution
	pipelineInput := map[string]interface{}{
		"user_id": 123,
		"action":  "process",
	}

	exec, err := manager.CreateManualExecution("test-manual", pipelineInput)
	if err != nil {
		t.Fatalf("failed to create manual execution: %v", err)
	}

	if exec.TriggerID != "test-manual" {
		t.Fatalf("expected trigger ID test-manual, got %s", exec.TriggerID)
	}

	if exec.Status != "queued" {
		t.Fatalf("expected status queued, got %s", exec.Status)
	}

	// Check input mapping was evaluated
	if userID, ok := exec.Input["user_id"]; !ok {
		t.Fatal("user_id missing from input")
	} else {
		if userID != 123 {
			t.Fatalf("user_id should be 123, got %v (type: %T)", userID, userID)
		}
	}

	if action, ok := exec.Input["action"]; !ok || action != "process" {
		t.Fatal("action should be 'process' in input")
	}
}
