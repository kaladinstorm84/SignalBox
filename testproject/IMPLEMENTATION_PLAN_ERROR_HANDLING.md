# Implementation Plan: Error Handling Chains (Feature 4)

## Overview

Enhance error handling with configurable retry, fallback, and escalation paths. Currently SignalBox has basic retry via `llm_gate` auto-revision, but lacks explicit error handling chains for general agent failures.

## Target Features

```yaml
agents:
  - id: main_task
    runtime: claude
    timeout_seconds: 30
    
    on_failure:
      - retry:
          max_attempts: 3
          backoff: exponential
          backoff_seconds: 5
          jitter: true
          on_failure: fallback
      
      - fallback:
          agent: backup_processor
          when: "{{ error.type == 'timeout' }}"
          on_failure: escalate
      
      - escalate:
          agent: human_review
          when: "{{ retry.attempts_exhausted }}"
          message: "Main task and fallback both failed: {{ error.message }}"
```

---

## 1. Error Classification

### Error Types

```go
// internal/engine/errors.go
type ErrorType string

const (
  ErrorTypeTimeout      ErrorType = "timeout"
  ErrorTypeRateLimit    ErrorType = "rate_limit"
  ErrorTypeInvalidInput ErrorType = "invalid_input"
  ErrorTypeRuntimeFault ErrorType = "runtime_fault"
  ErrorTypeNetwork      ErrorType = "network"
  ErrorTypeUnknown      ErrorType = "unknown"
)

type ExecutionError struct {
  Type      ErrorType
  Message   string
  Retriable bool  // Can this error be retried?
  Code      string
  Timestamp time.Time
  Source    string  // "runtime", "validation", "network"
}
```

### Error Categorization

```
Retriable errors (retry makes sense):
  - Timeout
  - Rate limit (429)
  - Transient network errors
  - Temporary service unavailable (503)
  - LLM overloaded

Non-retriable errors (escalate/fallback):
  - Invalid input
  - Authentication failure
  - Malformed response
  - Permanent service errors (404, 410)
  - Cancelled by user
```

---

## 2. Retry Handler

### YAML Syntax

```yaml
agents:
  - id: llm_call
    runtime: claude
    prompt: "Process the data"
    
    on_failure:
      - retry:
          max_attempts: 3
          backoff: exponential
          backoff_seconds: 1
          max_backoff_seconds: 60
          jitter: true
          on_retriable: true  # only retry retriable errors
          on_failure: fallback
```

### Implementation

**Code Structure**:
```go
// internal/engine/retry.go
type RetryConfig struct {
  MaxAttempts         int
  Backoff            string  // "linear", "exponential", "fibonacci"
  BackoffSeconds     int
  MaxBackoffSeconds  int
  Jitter             bool    // add randomness to backoff
  OnRetriable        bool    // only retry categorized retriable errors
  OnFailure          string  // "fallback", "escalate", "fail"
}

type RetryHandler struct {
  config RetryConfig
  engine *Engine
}

func (r *RetryHandler) Handle(agent *Agent, err ExecutionError, ctx ExecutionContext) error {
  // 1. Check if error is retriable
  if r.config.OnRetriable && !err.Retriable {
    return err  // Not retriable, skip retry
  }
  
  // 2. Retry loop
  for attempt := 1; attempt <= r.config.MaxAttempts; attempt++ {
    // 3. Calculate backoff
    backoff := r.calculateBackoff(attempt)
    if backoff > 0 {
      time.Sleep(backoff)
    }
    
    // 4. Log retry attempt
    ctx.LogRetryAttempt(agent.ID, attempt, err)
    
    // 5. Retry the agent
    retryErr := r.engine.executeAgent(agent, ctx)
    if retryErr == nil {
      return nil  // Success!
    }
    
    err = retryErr.(ExecutionError)
  }
  
  // 6. All retries exhausted
  return fmt.Errorf("retry exhausted after %d attempts: %w", r.config.MaxAttempts, err)
}

func (r *RetryHandler) calculateBackoff(attempt int) time.Duration {
  var base float64
  
  switch r.config.Backoff {
  case "linear":
    base = float64(attempt * r.config.BackoffSeconds)
  case "exponential":
    base = math.Pow(2, float64(attempt-1)) * float64(r.config.BackoffSeconds)
  case "fibonacci":
    base = float64(fibonacci(attempt) * r.config.BackoffSeconds)
  default:
    base = float64(r.config.BackoffSeconds)
  }
  
  // Cap at max
  if base > float64(r.config.MaxBackoffSeconds) {
    base = float64(r.config.MaxBackoffSeconds)
  }
  
  // Add jitter
  if r.config.Jitter {
    jitter := rand.Float64() * base * 0.1  // 10% jitter
    base += jitter
  }
  
  return time.Duration(base) * time.Second
}
```

### Retry Logging

```go
// internal/execution/execution.go
type RetryRecord struct {
  AgentID    string
  Attempt    int
  Error      ExecutionError
  Backoff    time.Duration
  Timestamp  time.Time
  Result     string  // "success", "failed", "skipped"
}

type Execution struct {
  // ... existing fields
  RetryHistory []RetryRecord  // Track all retry attempts
}
```

### Testing

```go
func TestExponentialBackoff(t *testing.T) {
  // Verify backoff calculation
  h := &RetryHandler{config: RetryConfig{
    Backoff: "exponential",
    BackoffSeconds: 1,
  }}
  
  tests := []struct{
    attempt int
    expected time.Duration
  }{
    {1, 1 * time.Second},   // 2^0 * 1 = 1
    {2, 2 * time.Second},   // 2^1 * 1 = 2
    {3, 4 * time.Second},   // 2^2 * 1 = 4
  }
}

func TestRetryWithJitter(t *testing.T) {
  // Verify jitter doesn't exceed bounds
}

func TestRetryNonRetriable(t *testing.T) {
  // Set OnRetriable: true
  // Try to retry non-retriable error
  // Verify it skips retry
}
```

### Effort

- Retry handler: 1-2 weeks
- Error classification: 1 week
- Logging + UI: 1 week
- **Total: 3 weeks**

---

## 3. Fallback Handler

### YAML Syntax

```yaml
agents:
  - id: main_llm
    runtime: claude
    prompt: "Process data"
    
    on_failure:
      - fallback:
          agent: backup_llm
          when: "{{ error.type in ['timeout', 'rate_limit'] }}"
          on_failure: escalate
          input_mapping:
            original_error: "{{ error.message }}"
            retry_count: "{{ retry.attempts }}"
```

### Implementation

**Code Structure**:
```go
// internal/engine/fallback.go
type FallbackConfig struct {
  AgentID      string      // Which agent to call
  When         *Condition  // Optional condition to match
  InputMapping map[string]interface{}  // Map variables to fallback input
  OnFailure    string      // "escalate", "fail"
}

type FallbackHandler struct {
  config FallbackConfig
  engine *Engine
}

func (f *FallbackHandler) Handle(failedAgent *Agent, err ExecutionError, ctx ExecutionContext) error {
  // 1. Check condition
  if f.config.When != nil {
    matches, _ := f.config.When.Evaluate(ctx)
    if !matches {
      return err  // Condition not met, don't fallback
    }
  }
  
  // 2. Get fallback agent
  fallbackAgent := ctx.Pipeline().GetAgent(f.config.AgentID)
  if fallbackAgent == nil {
    return fmt.Errorf("fallback agent %s not found", f.config.AgentID)
  }
  
  // 3. Map input
  fallbackInput := f.mapInput(ctx, err)
  
  // 4. Execute fallback agent
  fallbackCtx := ctx.WithInput(fallbackInput)
  fallbackErr := f.engine.executeAgent(fallbackAgent, fallbackCtx)
  
  if fallbackErr != nil {
    return fmt.Errorf("fallback also failed: %w", fallbackErr)
  }
  
  // 5. Success! Return fallback output
  return nil
}

func (f *FallbackHandler) mapInput(ctx ExecutionContext, err ExecutionError) map[string]interface{} {
  mapped := make(map[string]interface{})
  
  for key, value := range f.config.InputMapping {
    // Resolve template variable
    resolved, _ := ctx.ResolveTemplate(value.(string))
    mapped[key] = resolved
  }
  
  return mapped
}
```

### Example: Fallback to Alternative LLM

```yaml
agents:
  - id: gpt4_analysis
    runtime: openai
    model: gpt-4o
    prompt: "Analyze: {{ input.text }}"
    
    on_failure:
      - fallback:
          agent: claude_analysis
          when: "{{ error.type == 'rate_limit' }}"
          input_mapping:
            text: "{{ input.text }}"
            reason: "GPT-4 rate limited, using Claude fallback"

  - id: claude_analysis
    runtime: claude
    model: opus
    prompt: "Analyze: {{ input.text }}\nNote: {{ input.reason }}"
```

### Testing

```go
func TestFallbackConditionMatches(t *testing.T) {
  // Set When condition to match
  // Verify fallback executes
}

func TestFallbackConditionNotMatches(t *testing.T) {
  // Set When condition NOT to match
  // Verify fallback skipped
  // Verify error returned
}

func TestFallbackInputMapping(t *testing.T) {
  // Execute fallback with input mapping
  // Verify mapped values passed correctly
}
```

### Effort

- Fallback handler: 1-2 weeks
- Condition matching: 1 week (shared with control flow)
- Testing: 1 week
- **Total: 2-3 weeks**

---

## 4. Escalation Handler

### YAML Syntax

```yaml
agents:
  - id: auto_processor
    runtime: claude
    prompt: "Process automatically"
    
    on_failure:
      - escalate:
          agent: human_review
          when: "{{ retry.attempts_exhausted and error.severity == 'high' }}"
          message: |
            Task failed after {{ retry.attempts }} attempts.
            Error: {{ error.message }}
            Please review and handle manually.
          message_vars:
            input: "{{ input }}"
            error_details: "{{ error }}"
            retry_history: "{{ retry.history }}"
```

### Implementation

**Code Structure**:
```go
// internal/engine/escalate.go
type EscalateConfig struct {
  AgentID    string
  When       *Condition
  Message    string  // Message to send with escalation
  MessageVars map[string]interface{}
}

type EscalationHandler struct {
  config EscalateConfig
  engine *Engine
}

func (es *EscalationHandler) Handle(failedAgent *Agent, err ExecutionError, ctx ExecutionContext) error {
  // 1. Check condition
  if es.config.When != nil {
    matches, _ := es.config.When.Evaluate(ctx)
    if !matches {
      return err
    }
  }
  
  // 2. Get escalation agent (usually human_approval)
  escalateAgent := ctx.Pipeline().GetAgent(es.config.AgentID)
  if escalateAgent == nil {
    return fmt.Errorf("escalation agent %s not found", es.config.AgentID)
  }
  
  // 3. Prepare escalation message
  message := es.formatMessage(ctx, err)
  
  // 4. Create escalation input
  escalationInput := map[string]interface{}{
    "original_error": err.Message,
    "escalation_message": message,
    "original_input": ctx.Input(),
    "failed_agent": failedAgent.ID,
  }
  
  // 5. Route to escalation agent (human approval)
  escalateCtx := ctx.WithInput(escalationInput)
  return es.engine.executeAgent(escalateAgent, escalateCtx)
}

func (es *EscalationHandler) formatMessage(ctx ExecutionContext, err ExecutionError) string {
  tmpl, _ := template.New("escalation").Parse(es.config.Message)
  
  vars := map[string]interface{}{
    "error": err,
    "retry": ctx.RetryHistory(),
    "input": ctx.Input(),
  }
  
  // Add custom vars
  for k, v := range es.config.MessageVars {
    resolved, _ := ctx.ResolveTemplate(v.(string))
    vars[k] = resolved
  }
  
  buf := &bytes.Buffer{}
  tmpl.Execute(buf, vars)
  return buf.String()
}
```

### Escalation Types

```
Escalate to:
  - human_approval (pauses pipeline, waits for human decision)
  - slack_notification (sends alert to team)
  - email_notification (sends error report)
  - incident_tracking (creates Jira ticket)
  - logging (logs to external service)
```

### Testing

```go
func TestEscalateToApproval(t *testing.T) {
  // Execute escalation to human_approval
  // Verify pipeline paused for approval
}

func TestEscalateMessageFormatting(t *testing.T) {
  // Check message contains error details
  // Verify variables substituted
}
```

### Effort

- Escalation handler: 1-2 weeks
- Message formatting: 1 week
- Testing: 1 week
- **Total: 2-3 weeks**

---

## 5. Error Handling Chain Execution

### Execution Flow

```
Agent fails
  ↓
ClassifyError (timeout? rate_limit? invalid_input? etc.)
  ↓
Check on_failure handlers (in order):
  
  1. retry:
       └→ attempt 1 → fail → attempt 2 → fail → attempt 3 → FAIL
  
  2. fallback:
       └→ condition matches? → execute fallback agent → success!
  
  3. escalate:
       └→ condition matches? → send to human → await decision
  
  If all handlers exhausted: return error
```

### Code

```go
// internal/engine/error_handler.go
type ErrorChain struct {
  handlers []ErrorHandler  // retry, fallback, escalate, ...
}

type ErrorHandler interface {
  Handle(agent *Agent, err ExecutionError, ctx ExecutionContext) error
  Next() ErrorHandler  // Chain pattern
}

func (ec *ErrorChain) Execute(agent *Agent, err ExecutionError, ctx ExecutionContext) error {
  for _, handler := range ec.handlers {
    result := handler.Handle(agent, err, ctx)
    
    if result == nil {
      return nil  // Handler succeeded
    }
    
    err = result  // Pass error to next handler
  }
  
  // All handlers exhausted
  return err
}
```

### Context Variables for Error Handling

Inside handlers, access:
```
{{ error.type }}          # "timeout", "rate_limit", etc.
{{ error.message }}       # Error message
{{ error.code }}          # Error code (if applicable)
{{ retry.attempts }}      # Number of retry attempts
{{ retry.attempts_exhausted }}  # true/false
{{ retry.last_backoff }}  # Last backoff duration
{{ previous.output }}     # Output from failed agent
```

---

## 6. signalbox.yaml Integration (Optional Global Defaults)

```yaml
# signalbox.yaml
defaults:
  error_handling:
    max_retries: 3
    backoff: exponential
    backoff_seconds: 1
    jitter: true
```

Pipelines can override per-agent.

---

## 7. UI/Dashboard Integration

### Execution Page

Show error chain execution:
```
Agent: main_processor
Status: Failed
Error: timeout

Error Handling Chain:
  [1] Retry: 3 attempts → all failed
  [2] Fallback to backup_processor: success ✓
  
Final Status: Success (via fallback)
```

### Execution History

Track per-execution:
- Error type
- Retry attempts + backoff durations
- Fallback agents used
- Escalations triggered

---

## 8. CLI Commands

```bash
# Show error handling config
signalbox pipeline describe --show-error-handling

# Analyze error chain for agent
signalbox pipeline analyze --agent main_processor --show-errors

# Replay with different error handling
signalbox execution retry <id> --override-error-handling '{"max_retries":5}'
```

---

## Testing Strategy

| Component | Effort | Tests |
|-----------|--------|-------|
| Error classification | 1 week | 10 unit tests |
| Retry handler | 1-2 weeks | 15 unit tests |
| Fallback handler | 1-2 weeks | 10 unit tests |
| Escalation handler | 1 week | 8 unit tests |
| Error chain execution | 1 week | 20 integration tests |
| UI/Dashboard | 1-2 weeks | 5 E2E tests |
| **Total** | **6-8 weeks** | **~70 tests** |

---

## Rollout Plan

### Phase 1 (Weeks 1-2)
- Error classification
- Error logging infrastructure

### Phase 2 (Weeks 3-5)
- Retry handler
- Backoff calculations
- Testing

### Phase 3 (Weeks 6-7)
- Fallback handler
- Escalation handler

### Phase 4 (Week 8)
- Error chain execution integration
- UI/dashboard

### Phase 5 (Optional)
- Global default error handling
- Advanced recovery strategies

---

## Backward Compatibility

✅ **Fully backward compatible**:
- Error handling chains are optional (`on_failure` not required)
- Existing auto-revision still works (now integrated into error chain)
- Existing execution history not affected
- No breaking schema changes

**Migration Path**:
- Existing `llm_gate.max_reworks` → becomes retry/fallback/escalate chain
- Transparent to users who don't use error chains

---

## Documentation

**User Docs**:
- Error handling patterns (retry, fallback, escalate)
- Error types and when to use each handler
- Real-world examples (rate limits, timeouts, fallback LLMs)
- Debugging error chains

**Developer Docs**:
- Error classification architecture
- Adding new error types
- Creating custom handlers
- Error chain execution model

---

## Effort Summary

| Component | Effort | Priority |
|-----------|--------|----------|
| Error classification | 1 week | High |
| Retry handler | 2 weeks | High |
| Fallback handler | 2 weeks | High |
| Escalation handler | 2 weeks | High |
| Error chain execution | 1 week | High |
| Testing | 2 weeks | High |
| UI/Dashboard | 1-2 weeks | Medium |
| **Total** | **11-12 weeks** | |

**Recommended team**: 1-2 engineers (1 on handlers, 1 on testing + UI)

---

## Integration with Features 1 & 2

**How error handling chains work WITH triggers and control flow**:

```yaml
trigger:
  type: webhook
  path: /process

agents:
  - id: main
    runtime: claude
    
    on_failure:
      - retry: { max_attempts: 3 }
      - fallback: { agent: backup }
      - escalate: { agent: manual_review }

  - id: publish
    when: "{{ main.passed }}"
    depends_on: main
    
  - id: notify
    runtime: mock
```

**Flow**:
1. Webhook received
2. main agent runs
3. If fails: retry → fallback → escalate
4. If succeeds: check condition "main.passed"
5. publish agent runs (or skipped if condition false)
6. notify agent runs

---

**Status**: Planning  
**Assigned to**: TBD  
**Start date**: TBD  
**Deadline**: TBD
