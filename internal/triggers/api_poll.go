package triggers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// APIPollerRunner manages API poll triggers.
type APIPollerRunner struct {
	mu       sync.RWMutex
	manager  *Manager
	pollers  map[string]*apiPoller // TriggerID -> Poller
	client   *http.Client
	ctx      context.Context
	cancel   context.CancelFunc
	condEval *ConditionEvaluator
}

// apiPoller polls an API endpoint for trigger events.
type apiPoller struct {
	triggerID    string
	url          string
	method       string
	pollInterval time.Duration
	headers      map[string]string
	body         string
	jsonPath     string
	successCode  int
	timeout      time.Duration
	lastHash     string // Track response hash to detect changes
	done         chan struct{}
}

// NewAPIPollerRunner creates a new API poll runner.
func NewAPIPollerRunner(manager *Manager) *APIPollerRunner {
	ctx, cancel := context.WithCancel(context.Background())
	return &APIPollerRunner{
		manager: manager,
		pollers: make(map[string]*apiPoller),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		ctx:      ctx,
		cancel:   cancel,
		condEval: NewConditionEvaluator(),
	}
}

// Start starts the API poll runner.
func (apr *APIPollerRunner) Start() error {
	apr.mu.Lock()
	defer apr.mu.Unlock()

	triggers := apr.manager.GetTriggers()
	for triggerID, trigger := range triggers {
		if trigger.Type != TriggerTypeAPIPoll {
			continue
		}

		config, ok := trigger.Config.(*APIPollerConfig)
		if !ok {
			continue
		}

		// Set defaults
		method := config.Method
		if method == "" {
			method = "GET"
		}

		successCode := config.SuccessCode
		if successCode <= 0 {
			successCode = 200
		}

		timeout := time.Duration(config.Timeout) * time.Second
		if config.Timeout <= 0 {
			timeout = 30 * time.Second
		}

		poller := &apiPoller{
			triggerID:    triggerID,
			url:          config.URL,
			method:       strings.ToUpper(method),
			pollInterval: time.Duration(config.PollInterval) * time.Second,
			headers:      config.Headers,
			body:         config.Body,
			jsonPath:     config.JSONPath,
			successCode:  successCode,
			timeout:      timeout,
			lastHash:     "",
			done:         make(chan struct{}),
		}

		apr.pollers[triggerID] = poller

		// Start polling in a goroutine
		go apr.pollAPI(poller)
	}

	return nil
}

// Stop stops the API poll runner.
func (apr *APIPollerRunner) Stop() {
	apr.mu.Lock()
	defer apr.mu.Unlock()

	apr.cancel()

	for _, poller := range apr.pollers {
		close(poller.done)
	}

	apr.pollers = make(map[string]*apiPoller)
}

// pollAPI polls the API endpoint at regular intervals.
func (apr *APIPollerRunner) pollAPI(poller *apiPoller) {
	ticker := time.NewTicker(poller.pollInterval)
	defer ticker.Stop()

	// Poll immediately on start
	apr.executeAPIRequest(poller)

	for {
		select {
		case <-poller.done:
			return
		case <-apr.ctx.Done():
			return
		case <-ticker.C:
			apr.executeAPIRequest(poller)
		}
	}
}

// executeAPIRequest performs a single API request and fires triggers for each item.
func (apr *APIPollerRunner) executeAPIRequest(poller *apiPoller) {
	if t := apr.manager.GetTrigger(poller.triggerID); t == nil || !t.IsEnabled() || t.Status == StatusInactive {
		return
	}
	// Create request
	var body io.Reader
	if poller.body != "" {
		body = bytes.NewBufferString(poller.body)
	}

	req, err := http.NewRequestWithContext(apr.ctx, poller.method, poller.url, body)
	if err != nil {
		apr.recordAPIError(poller, "failed to create API request; check method and URL")
		return
	}

	// Set headers
	for key, value := range poller.headers {
		req.Header.Set(key, value)
	}

	// Set Content-Type for requests with body
	if body != nil && poller.headers["Content-Type"] == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	// Execute request with timeout
	ctx, cancel := context.WithTimeout(apr.ctx, poller.timeout)
	defer cancel()
	req = req.WithContext(ctx)

	resp, err := apr.client.Do(req)
	if err != nil {
		if apr.ctx.Err() != nil {
			return
		}
		// Keep the network cause but not the request URL (which can contain credentials).
		message := "API request failed; check endpoint and connectivity"
		var networkError *net.OpError
		if errors.As(err, &networkError) {
			message = "API request failed: " + networkError.Error()
		} else if errors.Is(err, context.DeadlineExceeded) {
			message = "API request timed out"
		}
		apr.recordAPIError(poller, message)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != poller.successCode {
		apr.recordAPIError(poller, fmt.Sprintf("API returned status %d (expected %d)", resp.StatusCode, poller.successCode))
		return
	}

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		apr.recordAPIError(poller, fmt.Sprintf("failed to read response body: %v", err))
		return
	}

	// Parse JSON response
	var data interface{}
	if err := json.Unmarshal(respBody, &data); err != nil {
		apr.recordAPIError(poller, fmt.Sprintf("failed to parse JSON response: %v", err))
		return
	}

	// A valid response can have no items matching the trigger's condition.
	apr.manager.setPollError(poller.triggerID, "")
	items := apr.extractItems(data, poller.jsonPath)

	// Fire trigger for each item
	for _, item := range items {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		apr.fireAPITrigger(poller, itemMap)
	}
}

// extractItems extracts an array from JSON response using jsonPath.
func (apr *APIPollerRunner) extractItems(data interface{}, jsonPath string) []interface{} {
	if jsonPath == "" {
		// If no path specified, expect data to be an array
		if arr, ok := data.([]interface{}); ok {
			return arr
		}
		// Or wrap single object in array
		return []interface{}{data}
	}

	// Navigate to the specified path
	current := data
	parts := strings.Split(jsonPath, ".")

	for _, part := range parts {
		if part == "" {
			continue
		}

		switch v := current.(type) {
		case map[string]interface{}:
			current = v[part]
		default:
			return nil
		}
	}

	// Extract array
	if arr, ok := current.([]interface{}); ok {
		return arr
	}

	return nil
}

// fireAPITrigger creates and queues a trigger execution for an API response item.
func (apr *APIPollerRunner) fireAPITrigger(poller *apiPoller, itemData map[string]interface{}) {
	trigger := apr.manager.GetTrigger(poller.triggerID)
	if trigger == nil {
		return
	}

	if !trigger.IsEnabled() {
		return
	}

	// Check condition if set
	config, ok := trigger.Config.(*APIPollerConfig)
	if ok && config.Condition != "" {
		passes, err := apr.condEval.Evaluate(config.Condition, itemData)
		if err != nil {
			apr.recordAPIError(poller, fmt.Sprintf("condition evaluation failed: %v", err))
			return
		}
		if !passes {
			return // Condition not met, don't fire
		}
	}

	// Evaluate input mapping with item data
	input, err := apr.manager.EvaluateInputMapping(poller.triggerID, itemData, make(map[string]interface{}))
	if err != nil {
		apr.recordAPIError(poller, fmt.Sprintf("failed to evaluate input mapping: %v", err))
		return
	}

	// Create execution
	exec := &TriggerExecution{
		ID:        generateExecutionID(),
		TriggerID: poller.triggerID,
		Status:    "queued",
		Input:     input,
		StartedAt: time.Now().UTC(),
	}

	// Queue execution
	if err := apr.manager.QueueExecution(exec); err != nil {
		apr.recordAPIError(poller, fmt.Sprintf("failed to queue execution: %v", err))
	}
}

// recordAPIError records an error for the API poller.
func (apr *APIPollerRunner) recordAPIError(poller *apiPoller, errMsg string) {
	apr.manager.setPollError(poller.triggerID, errMsg)
}

// TriggerNow immediately triggers a poll for the given trigger.
func (apr *APIPollerRunner) TriggerNow(triggerID string) {
	apr.mu.RLock()
	poller, exists := apr.pollers[triggerID]
	apr.mu.RUnlock()

	if !exists {
		return
	}

	apr.executeAPIRequest(poller)
}
