# Implementation Summary: Features 1, 2, 4

## Quick Overview

Three major features to expand SignalBox's workflow coverage:

| Feature | Timeline | Complexity | Value |
|---------|----------|-----------|-------|
| **1: Trigger Types** | 12 weeks | Medium | Run pipelines on schedule, file events, DB queries, manual API |
| **2: Control Flow** | 8 weeks | Medium | Conditionals, loops, branching |
| **3: Error Handling** | 12 weeks | Medium | Retry, fallback, escalate chains |
| **TOTAL** | **32 weeks** | — | Full workflow automation platform |

---

## Feature 1: Trigger Types (12 weeks)

### What It Enables

```
triggers.yaml
├─ morning_review (Schedule)        → Run daily at 9am
├─ pdf_upload_watcher (File)        → Process PDFs as they arrive
├─ pending_tasks (Database Poll)    → Check DB for pending work
└─ manual_review (Manual API)       → HTTP endpoint for manual execution

All trigger to same or different pipelines with different inputs!
```

### Core Components

1. **Trigger System** (Base infrastructure)
   - `triggers.yaml` configuration file
   - Input mapping with template expressions (`{{ trigger.field }}`)
   - Trigger execution queue
   
2. **Trigger Types**
   - **Schedule**: Cron-based (e.g., `0 9 * * MON-FRI`)
   - **File Watcher**: Poll directory for new files
   - **Database Poll**: Query DB for pending rows
   - **Manual API**: HTTP POST to `127.0.0.1:8080/triggers/{id}`

3. **Serve UI** (New pages in web app)
   - Triggers Dashboard: View all triggers + status
   - Trigger Details: Config + execution history
   - Execution History: Paginated list with filtering
   - Manual Executor: Form to run triggers from UI

### Example

```yaml
# triggers.yaml
triggers:
  - id: morning_review
    type: schedule
    cron: "0 9 * * *"
    pipeline: content_review
    input_mapping:
      source: "scheduled"

  - id: pdf_drop
    type: watch_directory
    directory: ./uploads
    pattern: "*.pdf"
    pipeline: content_review
    input_mapping:
      filename: "{{ trigger.file_path }}"

  - id: manual_review
    type: manual
    pipeline: content_review
    input_mapping:
      content: "{{ input.content }}"

# Same pipeline runs from 3 different triggers!
```

### Success Metrics

✅ Schedules run at correct time  
✅ File watcher detects new files  
✅ Database poll queries + marks processed  
✅ Manual API works at 127.0.0.1  
✅ Serve UI shows all triggers & history  
✅ 90%+ test coverage  

---

## Feature 2: Control Flow (8 weeks)

### What It Enables

```
Pipeline agents can now:
- Branch based on conditions: if/then/else
- Loop over arrays: foreach, while
- Skip agents conditionally
- Complex orchestration patterns
```

### Core Components

1. **Expression Evaluator**
   - Jinja2-like template syntax
   - Use `github.com/antonmedv/expr` library
   - Supports: `{{ variable == "value" }}`, `{{ array | length }}`

2. **Conditional Routing**
   - `when:` field on agents (optional)
   - Skip agent if condition is false
   - Supports: comparison ops, logical operators

3. **DAG Executor**
   - Topological sort with condition filtering
   - Agents can be skipped if condition fails
   - Variable context accumulates through execution

4. **Loops**
   - `foreach`: Loop over arrays
   - `while`: Loop with condition
   - `repeat`: Fixed iterations
   - Loop variables: `{{ loop.index }}`, `{{ loop.item }}`

### Example

```yaml
agents:
  - id: check_quality
    runtime: claude
    prompt: "Review quality"
    output:
      verdict: string

  - id: publish
    when: "{{ check_quality.output.verdict == 'approved' }}"
    depends_on: check_quality
    runtime: claude
    prompt: "Publish content"

  - id: revise
    when: "{{ check_quality.output.verdict == 'needs_revision' }}"
    depends_on: check_quality
    runtime: claude
    prompt: "Fix issues: {{ check_quality.output.feedback }}"

  - id: process_items
    type: loop
    foreach: "{{ input.items }}"
    max_iterations: 100
    agent:
      id: process_one
      runtime: claude
      prompt: "Process item {{ loop.index }}: {{ item }}"
```

### Success Metrics

✅ Conditionals with all comparison operators  
✅ Loops process arrays correctly  
✅ DAG respects dependencies  
✅ Agents conditionally skipped  
✅ Loop variables available in prompts  
✅ Existing linear pipelines unchanged  

---

## Feature 3: Error Handling Chains (12 weeks)

### What It Enables

```
When an agent fails:
1. Retry with exponential backoff
2. Try fallback agent
3. Escalate to human if all fail
```

### Core Components

1. **Error Classification**
   - Error types: timeout, rate_limit, invalid_input, network, runtime_fault, unknown
   - Each error has: type, message, retriable flag

2. **Retry Handler**
   - Max attempts, backoff strategy (linear, exponential, fibonacci)
   - Jitter to avoid thundering herd
   - Only retry if error is `Retriable: true`

3. **Fallback Handler**
   - Try alternative agent on specific error types
   - Conditional fallback: `when: "{{ error.type == 'rate_limit' }}"`
   - Multiple fallbacks possible

4. **Escalation Handler**
   - Route to human review agent
   - Pass error message and context
   - Create exit point for manual intervention

5. **Error Chain Execution**
   - Handlers run in order: retry → fallback → escalate
   - Each handler can have conditions
   - Logging at each step

### Example

```yaml
agents:
  - id: main_llm
    runtime: claude
    prompt: "Process data"
    
    on_failure:
      - retry:
          max_attempts: 3
          backoff: exponential
          backoff_seconds: 1
          jitter: true

      - fallback:
          agent: backup_llm
          when: "{{ error.type == 'rate_limit' }}"

      - escalate:
          agent: human_review
          message: "Failed after retries. Error: {{ error.message }}"
```

### Success Metrics

✅ Retry with exponential backoff works  
✅ Fallback agents execute on condition  
✅ Escalation routes to human_approval  
✅ Error types classified correctly  
✅ Retry history visible in execution  
✅ 90%+ test coverage  

---

## Implementation Strategy

### Phase 1: Triggers (Weeks 1-12)

**Team**: 2 engineers + 1 UI developer

| Week | Task | Owner |
|------|------|-------|
| 1 | Trigger loader + base interface | Eng1 |
| 2-3 | Schedule cron integration | Eng1 |
| 4-5 | File watcher | Eng2 |
| 6-7 | Database poll | Eng2 |
| 8 | Manual trigger API | Eng2 |
| 8 | Input mapping templating | Eng1 |
| 9-10 | Serve UI + Backend APIs | UI + Eng1 |
| 11-12 | Testing + documentation | Eng1 |

**Deliverable**: Triggers system fully functional in `serve` app

---

### Phase 2: Control Flow (Weeks 1-8, in parallel)

**Team**: 1 engineer

| Week | Task | Owner |
|------|------|-------|
| 1 | Expression evaluator | Eng3 |
| 2-3 | Conditional routing | Eng3 |
| 4-5 | DAG executor | Eng3 |
| 6-7 | Loops (foreach, while, repeat) | Eng3 |
| 8 | Testing + documentation | Eng3 |

**Deliverable**: Complex workflow logic (branches, loops)

---

### Phase 3: Error Handling (Weeks 1-12, can start after triggers)

**Team**: 1 engineer

| Week | Task | Owner |
|------|------|-------|
| 1 | Error classification + logging | Eng2 |
| 2-3 | Retry handler | Eng2 |
| 4-5 | Fallback handler | Eng2 |
| 6-7 | Escalation handler | Eng2 |
| 8-9 | Error chain execution | Eng2 |
| 10-11 | UI/Dashboard | UI |
| 12 | Testing + documentation | Eng2 |

**Deliverable**: Robust error recovery chains

---

## Optimal Execution (3 engineers + 1 UI)

```
Timeline: 12 weeks from start to finish

Week 1-8:   Triggers backend (Eng1 + Eng2) + Control Flow (Eng3)
Week 9-10:  Triggers UI (UI) + Error Handling starts (Eng2)
Week 11-12: Error Handling (Eng2 + Eng3) + UI (UI)

Finish date: Month 4, all features complete
```

---

## Key Architecture Decisions

### 1. Triggers are Decoupled

```yaml
# WRONG: Trigger in pipeline
pipeline: content_review
trigger:
  type: schedule
  cron: "0 9 * * *"
agents: ...

# RIGHT: Trigger in separate file
# triggers.yaml
- id: morning_review
  type: schedule
  pipeline: content_review

# pipelines/content_review.yaml
agents: ...  # No trigger knowledge!
```

**Benefit**: Same pipeline can be triggered multiple ways

### 2. Input Mapping with Templates

```yaml
# Trigger data → Pipeline input
input_mapping:
  filename: "{{ trigger.file_path }}"
  source: "{{ trigger.type }}"
  priority: 1  # Static value
```

**Benefit**: Complex transformations without code

### 3. Local-First Design

```
Webhooks: ❌ No (requires external visibility)
Triggers: ✅ All local
  - Schedule: Native cron
  - File Watcher: Local filesystem
  - Database Poll: Local DB
  - Manual API: 127.0.0.1 only
```

**Benefit**: No authentication, no remote access risk

### 4. Expression Language

```yaml
when: "{{ check_quality.output.verdict == 'approved' }}"
retry:
  when: "{{ error.type == 'rate_limit' }}"
```

**Benefit**: DSL-free pipeline logic (pure data)

---

## Success Criteria (All Features)

### After Feature 1 (Triggers)
- ✅ Pipelines run on schedule
- ✅ Pipelines run on file events
- ✅ Pipelines run on DB queries
- ✅ Serve UI shows all triggers & history
- ✅ 90%+ test coverage

### After Feature 2 (Control Flow)
- ✅ Pipelines branch on conditions
- ✅ Pipelines loop over data
- ✅ Complex DAG orchestration works
- ✅ Existing linear pipelines unchanged

### After Feature 3 (Error Handling)
- ✅ Automatic retry with backoff
- ✅ Fallback to alternative agents
- ✅ Escalation to humans
- ✅ Full error recovery chains

### Overall
- ✅ 90%+ test coverage
- ✅ Zero false positives (duplicate prevention)
- ✅ Responsive Serve UI
- ✅ Comprehensive documentation
- ✅ Community-ready examples

---

## Documentation Artifacts

📄 **Created**:
1. [IMPLEMENTATION_MASTER_PLAN.md](file:///C:/Users/Matt.Anderson/source/repos/signalbox/SignalBox/testproject/IMPLEMENTATION_MASTER_PLAN.md)
2. [IMPLEMENTATION_PLAN_TRIGGERS.md](file:///C:/Users/Matt.Anderson/source/repos/signalbox/SignalBox/testproject/IMPLEMENTATION_PLAN_TRIGGERS.md)
3. [IMPLEMENTATION_PLAN_CONTROL_FLOW.md](file:///C:/Users/Matt.Anderson/source/repos/signalbox/SignalBox/testproject/IMPLEMENTATION_PLAN_CONTROL_FLOW.md)
4. [IMPLEMENTATION_PLAN_ERROR_HANDLING.md](file:///C:/Users/Matt.Anderson/source/repos/signalbox/SignalBox/testproject/IMPLEMENTATION_PLAN_ERROR_HANDLING.md)
5. [TRIGGERS_ARCHITECTURE.md](file:///C:/Users/Matt.Anderson/source/repos/signalbox/SignalBox/testproject/TRIGGERS_ARCHITECTURE.md) - Architecture + examples
6. [SERVE_TRIGGERS_UI_SPEC.md](file:///C:/Users/Matt.Anderson/source/repos/signalbox/SignalBox/testproject/SERVE_TRIGGERS_UI_SPEC.md) - UI mockups + React components

---

## Questions for Stakeholders

1. **Team Size**: Can we allocate 3-4 people (2 backend, 1 control flow, 1 UI)?
2. **Timeline**: Is 8 months acceptable (12 weeks critical path)?
3. **Priority**: Which feature matters most? (Triggers > Control Flow > Error Handling)
4. **Testing**: Should we aim for 90%+ coverage from the start?
5. **Documentation**: Example pipelines for each feature?

---

**Status**: Planning Complete  
**Ready for**: Engineering Review & Resource Allocation  
**Next**: Start Feature 1 (Triggers)
