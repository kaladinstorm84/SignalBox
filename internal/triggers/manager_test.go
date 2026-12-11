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
			triggerData:  make(map[string]interface{}),
			pipelineIn:   make(map[string]interface{}),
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

func TestConditionEvaluation(t *testing.T) {
	eval := NewConditionEvaluator()

	tests := []struct {
		name      string
		condition string
		data      map[string]interface{}
		expected  bool
		wantErr   bool
	}{
		{
			name:      "empty condition always passes",
			condition: "",
			data:      map[string]interface{}{},
			expected:  true,
			wantErr:   false,
		},
		{
			name:      "numeric greater than",
			condition: "count > 5",
			data:      map[string]interface{}{"count": 10},
			expected:  true,
			wantErr:   false,
		},
		{
			name:      "numeric greater than fails",
			condition: "count > 20",
			data:      map[string]interface{}{"count": 10},
			expected:  false,
			wantErr:   false,
		},
		{
			name:      "numeric equals",
			condition: "count == 10",
			data:      map[string]interface{}{"count": 10},
			expected:  true,
			wantErr:   false,
		},
		{
			name:      "string equals with quotes",
			condition: "status == 'active'",
			data:      map[string]interface{}{"status": "active"},
			expected:  true,
			wantErr:   false,
		},
		{
			name:      "string not equals",
			condition: "status != 'completed'",
			data:      map[string]interface{}{"status": "active"},
			expected:  true,
			wantErr:   false,
		},
		{
			name:      "field not found with !=",
			condition: "missing != 'value'",
			data:      map[string]interface{}{},
			expected:  true,
			wantErr:   false,
		},
		{
			name:      "field not found with ==",
			condition: "missing == 'value'",
			data:      map[string]interface{}{},
			expected:  false,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := eval.Evaluate(tt.condition, tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("got error %v, wantErr %v", err, tt.wantErr)
			}
			if result != tt.expected {
				t.Errorf("got %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestTriggerEnabled(t *testing.T) {
	tests := []struct {
		name     string
		enabled  *bool
		expected bool
	}{
		{
			name:     "nil enabled field defaults to true",
			enabled:  nil,
			expected: true,
		},
		{
			name:     "explicit true",
			enabled:  boolPtr(true),
			expected: true,
		},
		{
			name:     "explicit false",
			enabled:  boolPtr(false),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trigger := &Trigger{
				ID:       "test",
				Type:     TriggerTypeManual,
				Pipeline: "test-pipeline",
				Enabled:  tt.enabled,
			}

			if trigger.IsEnabled() != tt.expected {
				t.Errorf("got %v, expected %v", trigger.IsEnabled(), tt.expected)
			}
		})
	}
}

func boolPtr(b bool) *bool {
	return &b
}
