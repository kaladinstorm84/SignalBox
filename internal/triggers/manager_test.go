package triggers

import (
	"testing"
	"time"
)

func TestEvaluatorBasicTemplates(t *testing.T) {
	eval := NewEvaluator()

	tests := []struct {
		name         string
		mapping      map[string]interface{}
		triggerData  map[string]interface{}
		pipelineIn   map[string]interface{}
		expectedKeys []string
	}{
		{
			name: "static values",
			mapping: map[string]interface{}{
				"source": "scheduled",
				"count":  10,
			},
			triggerData: make(map[string]interface{}),
			pipelineIn:  make(map[string]interface{}),
			expectedKeys: []string{"source", "count"},
		},
		{
			name: "trigger field reference",
			mapping: map[string]interface{}{
				"filename": "{{ trigger.file_path }}",
			},
			triggerData: map[string]interface{}{
				"file_path": "/uploads/test.pdf",
				"file_size": 1024,
			},
			pipelineIn:   make(map[string]interface{}),
			expectedKeys: []string{"filename"},
		},
		{
			name: "input field reference",
			mapping: map[string]interface{}{
				"content": "{{ input.data }}",
			},
			triggerData: make(map[string]interface{}),
			pipelineIn: map[string]interface{}{
				"data": "test content",
			},
			expectedKeys: []string{"content"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := eval.Evaluate(tt.mapping, tt.triggerData, tt.pipelineIn)
			if err != nil {
				t.Fatalf("Evaluate failed: %v", err)
			}

			for _, key := range tt.expectedKeys {
				if _, ok := result[key]; !ok {
					t.Errorf("missing key in result: %s", key)
				}
			}
		})
	}
}

func TestEvaluatorTemplateExpression(t *testing.T) {
	eval := NewEvaluator()

	mapping := map[string]interface{}{
		"filename": "{{ trigger.file_path }}",
	}

	triggerData := map[string]interface{}{
		"file_path": "/data/file.txt",
	}

	result, err := eval.Evaluate(mapping, triggerData, make(map[string]interface{}))
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	filename := result["filename"].(string)
	if filename != "/data/file.txt" {
		t.Errorf("unexpected filename: %s", filename)
	}
}

func TestManagerLoad(t *testing.T) {
	// Create a manager (without loading from file, as we don't have a test file yet)
	manager := NewManager(".", "triggers.yaml")

	if manager == nil {
		t.Fatal("failed to create manager")
	}

	triggers := manager.GetTriggers()
	if triggers == nil {
		t.Fatal("triggers should not be nil")
	}
}

func TestManagerQueueExecution(t *testing.T) {
	manager := NewManager(".", "")

	// Add a manual trigger
	trigger := &Trigger{
		ID:       "test-trigger",
		Type:     TriggerTypeManual,
		Pipeline: "test-pipeline",
		Status:   StatusActive,
		Config:   &struct{}{},
	}

	manager.mu.Lock()
	manager.triggers["test-trigger"] = trigger
	manager.mu.Unlock()

	// Create an execution
	exec := &TriggerExecution{
		ID:        "exec-1",
		TriggerID: "test-trigger",
		Status:    "queued",
		Input:     map[string]interface{}{"data": "test"},
		StartedAt: time.Now(),
	}

	// Queue the execution
	err := manager.QueueExecution(exec)
	if err != nil {
		t.Fatalf("QueueExecution failed: %v", err)
	}

	// Should be in execution history
	executions := manager.GetExecutions("test-trigger", 0)
	if len(executions) != 1 {
		t.Errorf("expected 1 execution, got %d", len(executions))
	}
}

func TestManagerRecordExecution(t *testing.T) {
	manager := NewManager(".", "")

	trigger := &Trigger{
		ID:       "test-trigger",
		Type:     TriggerTypeManual,
		Pipeline: "test-pipeline",
		Status:   StatusActive,
		Config:   &struct{}{},
	}

	manager.mu.Lock()
	manager.triggers["test-trigger"] = trigger
	manager.mu.Unlock()

	exec := &TriggerExecution{
		ID:        "exec-1",
		TriggerID: "test-trigger",
		Status:    "success",
		Input:     map[string]interface{}{},
		StartedAt: time.Now(),
	}

	manager.RecordExecution(exec)

	// Check that trigger was updated
	updated := manager.GetTrigger("test-trigger")
	if updated.LastExecution == nil {
		t.Fatal("LastExecution should not be nil")
	}

	if updated.LastExecution.ID != "exec-1" {
		t.Errorf("unexpected execution ID: %s", updated.LastExecution.ID)
	}
}

func TestCreateManualExecution(t *testing.T) {
	manager := NewManager(".", "")

	trigger := &Trigger{
		ID:           "test-trigger",
		Type:         TriggerTypeManual,
		Pipeline:     "test-pipeline",
		Status:       StatusActive,
		Config:       &struct{}{},
		InputMapping: map[string]interface{}{"content": "{{ input.data }}"},
	}

	manager.mu.Lock()
	manager.triggers["test-trigger"] = trigger
	manager.mu.Unlock()

	pipelineInput := map[string]interface{}{"data": "test content"}

	exec, err := manager.CreateManualExecution("test-trigger", pipelineInput)
	if err != nil {
		t.Fatalf("CreateManualExecution failed: %v", err)
	}

	if exec == nil {
		t.Fatal("execution should not be nil")
	}

	if exec.TriggerID != "test-trigger" {
		t.Errorf("unexpected trigger ID: %s", exec.TriggerID)
	}

	if exec.Input["content"] != "test content" {
		t.Errorf("unexpected input content: %v", exec.Input["content"])
	}
}
