# Implementation Plan: Control Flow (Feature 2)

## Overview

Add conditional routing, loops, and branching to SignalBox pipelines. Currently pipelines are strictly linear (sequential agents only).

## Target Features

```yaml
# Conditional routing
agents:
  - id: check_quality
    runtime: claude
    prompt: "Review quality"
  
  - id: publish
    when: "{{ check_quality.passed == true }}"
    depends_on: check_quality
  
  - id: revise
    when: "{{ check_quality.passed == false }}"
    depends_on: check_quality
    runtime: claude

# Loops
agents:
  - id: process_items
    type: loop
    foreach: "{{ input.items }}"
    max_iterations: 10
    agent:
      id: process_item
      runtime: claude
      prompt: "Process: {{ item }}"

# Error handling
agents:
  - id: main_task
    runtime: claude
    on_failure:
      - retry:
          max_attempts: 3
          backoff: exponential
      - fallback:
          agent: backup_processor
      - escalate:
          agent: human_review
```

---

## 1. Conditional Routing (when: "expression")

### Design

**YAML Syntax**:
```yaml
agents:
  - id: quality_check
    runtime: claude
    prompt: "Review..."
    output:
      schema: quality_verdict  # Output is validated JSON

  - id: publish
    when: "{{ quality_check.output.verdict == 'approved' }}"
    depends_on: quality_check
    runtime: mock
    prompt: "Publish to production"

  - id: escalate
    when: "{{ quality_check.output.verdict == 'needs_review' }}"
    depends_on: quality_check
    runtime: mock
    prompt: "Send to human for review"

  - id: revise
    when: "{{ quality_check.output.verdict == 'needs_revision' }}"
    depends_on: quality_check
    runtime: claude
    prompt: "Fix the issues: {{ quality_check.output.feedback }}"
```

### Implementation

**Components**:
- Expression evaluator (Jinja2 or simple expressions)
- Condition checker in engine
- Directed acyclic graph (DAG) execution

**Code Structure**:
```go
// internal/engine/condition.go
type Condition struct {
  Expression string  // "{{ check.output.verdict == 'approved' }}"
}

func (c *Condition) Evaluate(ctx ExecutionContext) (bool, error) {
  // 1. Parse template
  // 2. Resolve variables (input, previous outputs, etc.)
  // 3. Evaluate boolean result
  // 4. Return true/false
}

// internal/engine/engine.go (modified)
func (e *Engine) executeAgent(agent *Agent, ctx ExecutionContext) error {
  // 1. Check if agent has `when` condition
  if agent.When != nil {
    result, err := agent.When.Evaluate(ctx)
    if err != nil {
      return err
    }
    if !result {
      // Skip this agent
      return nil
    }
  }
  
  // 2. Execute normally
  return e.executeAgentNormal(agent, ctx)
}

// internal/execution/execution.go (modified)
type Agent struct {
  ID        string
  Prompt    string
  Runtime   string
  When      *Condition    // NEW
  DependsOn []string      // existing
}
```

### Expression Language

**Supported**:
- Variable access: `{{ variable_name }}`
- Field access: `{{ output.field }}`
- Comparisons: `==`, `!=`, `<`, `>`, `<=`, `>=`
- Boolean logic: `and`, `or`, `not`
- String operations: contains, startswith, endswith
- Array operations: length, in

**Example expressions**:
```
{{ output.verdict == 'approved' }}
{{ input.priority > 5 and output.score >= 0.8 }}
{{ previous.output contains 'error' }}
{{ not output.rejected }}
```

**Implementation**: Use Jinja2 (Python) or expr library (Go):
- Recommend: `github.com/antonmedv/expr` (small, fast, safe)
- Alternative: Implement simple expression parser

### DAG Execution

Current execution is strictly linear (topological sort of `depends_on`).

Need to extend to handle:
- Multiple agents depending on same parent
- Branching paths (agent A leads to either B or C)
- Joining paths (B and C converge to D)

```
       ┌─── B (if approved)
       │
A ─────┤
       │
       └─── C (if rejected)
       
       Both B and C → D
```

**Code Change**:
```go
// internal/engine/dag.go (new file)
type DAG struct {
  nodes map[string]*Agent
  edges map[string][]string  // node_id -> [dependencies]
}

func (d *DAG) ExecutionOrder() ([][]string, error) {
  // Topological sort with condition filtering
  // Returns layers (layer 0, 1, 2, ...) where nodes in same layer can run parallel
}

// internal/engine/engine.go (modified)
func (e *Engine) Run(pipeline *Pipeline) error {
  dag := pipeline.BuildDAG()
  layers := dag.ExecutionOrder()
  
  for _, layer := range layers {
    // Execute agents in layer (can be parallel)
    for _, agentID := range layer {
      agent := pipeline.GetAgent(agentID)
      ctx := e.ExecutionContext()
      
      // Check condition
      if agent.When != nil {
        result, _ := agent.When.Evaluate(ctx)
        if !result {
          ctx.SkipAgent(agentID)
          continue
        }
      }
      
      // Execute
      err := e.executeAgent(agent, ctx)
      ctx.RecordRun(agentID, err)
    }
  }
}
```

### Testing

```go
// internal/engine/condition_test.go
func TestConditionEvaluation(t *testing.T) {
  tests := []struct{
    expression string
    context ExecutionContext
    expected bool
  }{
    {
      expression: `{{ output.verdict == 'approved' }}`,
      context: mockContext(map[string]interface{}{
        "output": map[string]interface{}{"verdict": "approved"},
      }),
      expected: true,
    },
  }
}

// internal/engine/dag_test.go
func TestDAGExecutionOrder(t *testing.T) {
  // Create pipeline with branching
  // Verify execution order respects dependencies
  // Verify conditional skipping
}
```

### Effort

- Expression evaluator: 1 week
- DAG builder + executor: 1-2 weeks
- Testing: 1 week
- **Total: 3-4 weeks**

---

## 2. Loops (foreach, while, repeat)

### Design

**YAML Syntax**:
```yaml
agents:
  - id: process_all
    type: loop
    mode: foreach  # or "while", "repeat"
    
    # For foreach
    foreach: "{{ input.items }}"
    
    # For while
    # while: "{{ loop.count < 10 and not loop.break }}"
    
    # For repeat
    # repeat: 5
    
    max_iterations: 100  # safety limit
    timeout_seconds: 3600
    break_on: "{{ output.success == true }}"  # optional early exit
    
    agent:
      id: process_item
      runtime: claude
      prompt: "Process item {{ loop.index }}: {{ item }}"
      timeout_seconds: 300
```

### Implementation

**Components**:
- Loop executor (foreach, while, repeat)
- Item iteration
- Loop state tracking (index, count, item, accumulated output)
- Early termination (break_on condition)

**Code Structure**:
```go
// internal/engine/loop.go
type LoopMode string
const (
  ForeachMode LoopMode = "foreach"
  WhileMode   LoopMode = "while"
  RepeatMode  LoopMode = "repeat"
)

type LoopAgent struct {
  Mode           LoopMode
  Foreach        string  // variable path
  While          *Condition
  Repeat         int
  MaxIterations  int
  BreakOn        *Condition
  InnerAgent     *Agent
}

type LoopState struct {
  Index    int
  Count    int
  Item     interface{}
  Break    bool
  Outputs  []interface{}  // accumulated from each iteration
}

func (e *Engine) executeLoop(loopAgent *LoopAgent, ctx ExecutionContext) error {
  items := e.resolveItems(loopAgent.Foreach, ctx)
  loopState := &LoopState{}
  
  for loopState.Index = 0; loopState.Index < len(items); loopState.Index++ {
    if loopState.Index >= loopAgent.MaxIterations {
      return fmt.Errorf("max iterations %d exceeded", loopAgent.MaxIterations)
    }
    
    item := items[loopState.Index]
    loopState.Item = item
    loopState.Count++
    
    // Add to context
    loopCtx := ctx.WithLoop(loopState)
    
    // Execute inner agent
    err := e.executeAgent(loopAgent.InnerAgent, loopCtx)
    loopState.Outputs = append(loopState.Outputs, loopCtx.Output())
    
    // Check break condition
    if loopAgent.BreakOn != nil {
      shouldBreak, _ := loopAgent.BreakOn.Evaluate(loopCtx)
      if shouldBreak {
        loopState.Break = true
        break
      }
    }
  }
  
  // Store accumulated output
  ctx.SetOutput("loop_outputs", loopState.Outputs)
  return nil
}
```

### Loop Variables

Inside loop agent, can access:
```
{{ loop.index }}      # 0, 1, 2, ...
{{ loop.count }}      # 1, 2, 3, ...
{{ loop.item }}       # current item
{{ loop.break }}      # true if break_on matched
{{ loop.outputs }}    # accumulated outputs so far
```

### Parallelization (Optional, Phase 2)

```yaml
agents:
  - id: process_parallel
    type: loop
    foreach: "{{ input.items }}"
    parallel: true
    max_concurrent: 5  # process 5 items at a time
    agent:
      id: process_item
      runtime: claude
```

### Testing

```go
func TestForeachLoop(t *testing.T) {
  // Create pipeline with foreach
  // Verify each item processed
  // Verify outputs accumulated
}

func TestLoopBreakCondition(t *testing.T) {
  // Set break_on condition
  // Verify loop terminates early
}

func TestLoopMaxIterations(t *testing.T) {
  // Exceed max_iterations
  // Verify error returned
}
```

### Effort

- Foreach loop: 1-2 weeks
- While loop: 1 week
- Repeat loop: 1 week
- Parallelization (Phase 2): 2 weeks
- **Total: 3-4 weeks (without parallelization)**

---

## 3. Control Flow Validation

### Pipeline Validation Rules

**At load time, check**:
- All referenced variables exist in context
- Conditions reference valid paths
- No circular dependencies
- Loop termination is guaranteed (max_iterations)
- All `when:` conditions are mutually exclusive OR have else handling

**Example**:
```
Pipeline validation errors:
- Agent B: condition references undefined variable "output.verdict"
- Agent C: depends on agent B but B is conditionally skipped
- Agent D: when condition always false (dead code)
```

### Code

```go
// internal/pipeline/validator.go (extend existing)
func (p *Pipeline) ValidateControlFlow() []error {
  var errors []error
  
  for _, agent := range p.Agents {
    // Check conditions
    if agent.When != nil {
      errs := validateExpression(agent.When.Expression, p)
      errors = append(errors, errs...)
    }
    
    // Check dependencies
    for _, dep := range agent.DependsOn {
      if !p.HasAgent(dep) {
        errors = append(errors, fmt.Errorf(
          "agent %s depends on non-existent agent %s",
          agent.ID, dep,
        ))
      }
    }
    
    // Check loops
    if agent.Type == "loop" {
      errs := validateLoop(agent, p)
      errors = append(errors, errs...)
    }
  }
  
  return errors
}
```

---

## Expression Language Details

### Implementation Choice

**Option A: Use `github.com/antonmedv/expr`**
- Pros: Small, fast, safe (no arbitrary code execution)
- Cons: Limited syntax
- **Recommended**

**Option B: Use Jinja2 (Python)**
- Pros: Full template language
- Cons: Python dependency, security concerns

**Option C: Implement custom parser**
- Pros: Full control
- Cons: Maintenance burden

**Recommendation**: Use `expr` library

### Supported Functions

```
string functions:
  contains(str, substr)
  startswith(str, prefix)
  endswith(str, suffix)
  length(str)
  upper(str)
  lower(str)

array functions:
  length(arr)
  contains(arr, item)
  empty(arr)
  
comparison operators:
  ==, !=, <, >, <=, >=
  
boolean operators:
  and, or, not
```

---

## signalbox.yaml Schema Extension

No changes needed (control flow is pipeline-level, not project-level).

---

## CLI Commands

```bash
# Validate pipeline with control flow
signalbox validate

# Show execution DAG
signalbox pipeline describe my-pipeline --show-dag

# Trace execution path
signalbox execution history <execution-id> --show-flow
```

---

## Testing Strategy

| Test Type | Coverage | Effort |
|-----------|----------|--------|
| Unit: Expression evaluation | 20% | 1 week |
| Unit: DAG execution order | 20% | 1 week |
| Integration: Branching | 30% | 1 week |
| Integration: Loops | 20% | 1 week |
| E2E: Complex workflows | 10% | 1 week |
| **Total** | **100%** | **5 weeks** |

---

## Rollout Plan

### Phase 1 (Weeks 1-4)
- Week 1: Expression evaluator (`expr` library)
- Week 2: Conditional routing (when:)
- Week 3: DAG builder + executor
- Week 4: Testing + documentation

### Phase 2 (Weeks 5-8)
- Week 5: Foreach loop
- Week 6: While + repeat loops
- Week 7: Loop variables + break_on
- Week 8: Testing + documentation

### Phase 3 (Optional)
- Parallel loops (max_concurrent)
- Advanced control flow (try/catch)

---

## Backward Compatibility

✅ **Fully backward compatible**:
- Control flow is optional (when: not required)
- Existing linear pipelines unchanged
- No breaking schema changes
- Existing execution history not affected

---

## Documentation

**User Docs**:
- Conditional routing examples (if/then/else patterns)
- Loop patterns (process arrays, polling)
- Expression syntax reference
- Debugging control flow

**Developer Docs**:
- DAG execution model
- Expression evaluator architecture
- Adding new control flow types

---

## Effort Summary

| Component | Effort | Priority |
|-----------|--------|----------|
| Expression evaluator | 1 week | High |
| Conditional routing | 1-2 weeks | High |
| DAG execution | 1-2 weeks | High |
| Loops (foreach) | 1-2 weeks | High |
| Loops (while/repeat) | 1 week | Medium |
| Testing | 2 weeks | High |
| **Total** | **8 weeks** | |

**Recommended team**: 2 engineers (1 on expressions+DAG, 1 on loops)

---

**Status**: Planning  
**Assigned to**: TBD  
**Start date**: TBD  
**Deadline**: TBD
