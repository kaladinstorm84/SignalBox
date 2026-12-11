# Implementation Plan: Features 1, 2, 4 - Master Summary

## Overview

Detailed implementation plans for three features that expand SignalBox's workflow coverage:

1. **Trigger Types** (10 weeks) - Webhook, schedule, file watch, database poll
2. **Control Flow** (8 weeks) - Conditionals, loops, branching
3. **Error Handling Chains** (12 weeks) - Retry, fallback, escalate

**Total Timeline**: 30 weeks (~7 months)  
**Recommended Team**: 2-3 engineers  
**Risk Level**: Low-Medium

---

## Feature 1: Trigger Types (12 weeks)

### What Gets Built

| Component | Timeline | Complexity | Use Case |
|-----------|----------|-----------|----------|
| Trigger loader + base interface | 1 week | Low | Load triggers.yaml, trigger execution queue |
| Schedule (cron) | 2 weeks | Low | Morning reviews, daily reports |
| File watcher | 2 weeks | Medium | Watch directory for new files |
| Database poll | 2 weeks | High | Query DB for pending work |
| Manual trigger API | 1 week | Low | Local API endpoint (`127.0.0.1:8080/triggers/{id}`) |
| Input mapping (templating) | 1 week | Medium | Transform trigger data to pipeline input |
| Serve UI + Backend APIs | 2 weeks | Medium | Web interface for trigger management & monitoring |

### Key Design Decisions

- **Separate config file**: `triggers.yaml` decouples triggers from pipelines
- **Input mapping**: Template expressions map trigger output to pipeline input (`{{ trigger.field }}`)
- **Reusable pipelines**: Same pipeline can run from multiple triggers with different inputs
- **Schedule (cron)**: Use `github.com/robfig/cron/v3`, timezone-aware
- **File watcher**: Poll directory at interval (not native watchers due to cross-platform complexity)
- **Database poll**: Query, track processed rows, optionally mark as processed
- **Manual trigger**: Local HTTP POST to `127.0.0.1:8080/triggers/{id}` (no external access)
- **Serve UI**: Dashboard, trigger details, execution history, manual execution form

### YAML Preview

**signalbox.yaml**:
```yaml
project: my-project
runtimes:
  claude:
    type: claude
pipelines_dir: pipelines
triggers_file: triggers.yaml
state_dir: .signalbox
```

**triggers.yaml** (Separate configuration file):
```yaml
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
    pipeline: process_pdf
    input_mapping:
      filename: "{{ trigger.file_path }}"

  - id: pending_tasks
    type: database_poll
    query: "SELECT * FROM tasks WHERE status = 'pending' LIMIT 10"
    pipeline: process_task
    input_mapping:
      task_id: "{{ trigger.id }}"
      description: "{{ trigger.description }}"
    mark_processed: true
    update_query: "UPDATE tasks SET status = 'processing' WHERE id = ?"

  - id: manual_review
    type: manual
    pipeline: content_review
    input_mapping:
      content: "{{ input.content }}"
      requester: "{{ input.requester }}"
```

**Pipeline** (Triggers are decoupled):
```yaml
# pipelines/process_pdf.yaml
agents:
  - id: analyze_pdf
    runtime: claude
    prompt: "Process PDF: {{ input.filename }}"
```

### Effort Breakdown

| Task | Weeks | Owner |
|------|-------|-------|
| Schedule cron integration | 2 | Eng1 |
| File watcher implementation | 2 | Eng1 |
| Database poll implementation | 2 | Eng2 |
| Manual trigger API endpoint | 1 | Eng2 |
| Testing + docs | 2 | Eng1 |
| **Total** | **9** | |

### Success Criteria

- ✅ Schedule executes at correct time
- ✅ File watcher detects new files in directory
- ✅ Database poll queries and processes rows
- ✅ Manual trigger API works at 127.0.0.1:8080/triggers/{id}
- ✅ 90%+ test coverage
- ✅ Zero false positives (don't re-process same trigger)

---

## Feature 2: Control Flow (8 weeks)

### What Gets Built

| Component | Timeline | Complexity | Use Case |
|-----------|----------|-----------|----------|
| Expression evaluator | 1 week | Low | Jinja2-like syntax for conditions |
| Conditional routing | 1-2 weeks | Medium | if/then/else branching |
| DAG executor | 1-2 weeks | High | Manage dependencies, skip conditions |
| Foreach loop | 1-2 weeks | Medium | Process arrays |
| While/repeat loops | 1 week | Low | Polling, retries |
| Testing | 2 weeks | Medium | 50+ tests |

### Key Design Decisions

- **Expression language**: Use `github.com/antonmedv/expr` (small, safe, fast)
- **DAG execution**: Topological sort with condition filtering (can skip agents)
- **Loop state**: Available as `{{ loop.index }}`, `{{ loop.item }}`, `{{ loop.count }}`
- **Mutual exclusivity**: Warn if multiple `when:` conditions on same level

### YAML Preview

```yaml
agents:
  - id: check_quality
    runtime: claude
    prompt: "Review quality"

  - id: publish
    when: "{{ check_quality.output.verdict == 'approved' }}"
    depends_on: check_quality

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

### Effort Breakdown

| Task | Weeks | Owner |
|------|-------|-------|
| Expression evaluator | 1 | Eng1 |
| Conditional routing | 1-2 | Eng1 |
| DAG builder + executor | 1-2 | Eng1 |
| Foreach loop | 1-2 | Eng2 |
| While/repeat loops | 1 | Eng2 |
| Testing | 2 | Eng1 |
| **Total** | **8** | |

### Success Criteria

- ✅ Conditionals work with all comparison operators
- ✅ Loops process arrays correctly
- ✅ DAG respects dependencies
- ✅ Agents can be conditionally skipped
- ✅ Loop variables available in prompts
- ✅ 90%+ test coverage
- ✅ Existing linear pipelines unchanged

---

## Feature 3: Error Handling Chains (12 weeks)

### What Gets Built

| Component | Timeline | Complexity | Use Case |
|-----------|----------|-----------|----------|
| Error classification | 1 week | Low | timeout, rate_limit, invalid_input, etc. |
| Retry handler | 2 weeks | Medium | Exponential backoff, jitter |
| Fallback handler | 2 weeks | Medium | Try alternative agent |
| Escalation handler | 2 weeks | Medium | Send to human review |
| Error chain execution | 1 week | High | Chain handlers together |
| UI/Dashboard | 2 weeks | Medium | Show error handling flow |
| Testing | 2 weeks | Medium | 70+ tests |

### Key Design Decisions

- **Error types**: timeout, rate_limit, invalid_input, network, runtime_fault, unknown
- **Retriable detection**: Classify errors, only retry if Retriable=true
- **Backoff strategies**: linear, exponential, fibonacci (configurable)
- **Chain execution**: Handlers run in order (retry → fallback → escalate)
- **Condition-based**: Each handler has optional `when:` condition

### YAML Preview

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

### Effort Breakdown

| Task | Weeks | Owner |
|------|-------|-------|
| Error classification + logging | 1 | Eng1 |
| Retry handler + backoff | 2 | Eng1 |
| Fallback handler | 2 | Eng2 |
| Escalation handler | 2 | Eng2 |
| Error chain execution | 1 | Eng1 |
| UI/Dashboard integration | 2 | UI |
| Testing | 2 | Eng1 |
| **Total** | **12** | |

### Success Criteria

- ✅ Retry with exponential backoff works
- ✅ Fallback agents execute on condition match
- ✅ Escalation routes to human_approval
- ✅ Error types classified correctly
- ✅ Retry history visible in execution page
- ✅ 90%+ test coverage
- ✅ Existing auto-revision integrated into chain

---

## Combined Implementation Timeline

```
Months 1-2: Feature 1 (Triggers) - 12 weeks
  Week 1-2: Schedule
  Week 3-4: File watcher
  Week 5-6: Database poll
  Week 7-8: Manual trigger API + Input mapping
  Week 9-10: Serve UI + Backend APIs
  Week 11-12: Testing + documentation
  
Months 3-4: Feature 2 (Control Flow) - Parallel with testing
  Week 1-2: Expression evaluator
  Week 3-4: Conditional routing
  Week 5-6: Loops
  Week 7-8: Testing + documentation

Months 4-6: Feature 3 (Error Handling)
  Week 1-2: Error classification + Retry
  Week 3-4: Fallback handler
  Week 5-6: Escalation handler
  Week 7-8: Error chain execution
  Week 9-10: UI/Dashboard
  Week 11-12: Testing + documentation
```

**Critical Path**: 32 weeks total (8 months)

**Recommended Parallelization**:
- Triggers (Eng1 + Eng2 + UI): Weeks 1-12
- Control Flow (Eng1): Weeks 1-8 (can start immediately)
- Error Handling (Eng2): Weeks 9-20 (after triggers core)

**Better Parallelization** (3 engineers + 1 UI):
- Eng1: Triggers backend (weeks 1-10)
- Eng2: Control Flow (weeks 1-8)
- Eng3: Error Handling (weeks 1-12)
- UI: Serve UI (weeks 9-10)
- **Finish date**: Month 4 (week 12)

---

## Architecture Integration

### How They Work Together

```
Trigger fires → Agent executes → Condition check → Continue/Skip
                   ↓
              Error occurs
                   ↓
            Error classification
                   ↓
            Retry handler → Fallback → Escalate
                   ↓
            Continue execution
                   ↓
            Loop? Run again
                   ↓
            Check next condition
                   ↓
            Finish
```

### Shared Infrastructure

- **Expression language**: Used by conditionals AND error handlers
- **Variable context**: Shared across triggers, conditionals, loops, error handling
- **Execution context**: Accumulates variables throughout pipeline

### Code Reuse Opportunities

```go
// Shared between Features 1, 2, 3
internal/engine/expressions/     // Jinja2 evaluator
internal/engine/execution/       // Shared context
internal/triggers/base.go        // Trigger interface

// Feature 1
internal/triggers/webhook.go
internal/triggers/schedule.go
internal/triggers/file_watcher.go
internal/triggers/database_poll.go

// Feature 2
internal/engine/dag.go           // DAG execution
internal/engine/conditional.go   // when: routing
internal/engine/loop.go          // foreach, while, repeat

// Feature 3
internal/engine/errors.go        // Error classification
internal/engine/retry.go         // Retry handler
internal/engine/fallback.go      // Fallback handler
internal/engine/escalate.go      // Escalation handler
```

---

## Risk Mitigation

| Risk | Probability | Impact | Mitigation |
|------|-----------|--------|-----------|
| Expression evaluator is too slow | Low | Medium | Benchmark early, use optimized library |
| DAG execution has deadlocks | Low | High | Extensive unit tests for cycles |
| Triggers cause duplicate executions | Medium | High | Idempotency keys, dedup logic |
| Error handlers create infinite loops | Low | High | Max iteration limits, circuit breakers |
| Breaking changes to existing pipelines | Low | High | No new required fields, all opt-in |

---

## Backward Compatibility Checklist

| Feature | Breaking Changes? | Migration Path |
|---------|-------------------|-----------------|
| **Triggers** | ❌ No | New feature, fully optional |
| **Control Flow** | ❌ No | New feature, `when:` optional |
| **Error Handling** | ⚠️ Partial | Existing auto-revision → chain migration |

**Auto-revision migration** (Feature 3):
- Current: `max_revisions`, `max_reworks` on llm_gate
- New: `on_failure: [retry, fallback, escalate]`
- Backward compatible: Old syntax still works, internally converts to chain

---

## Testing Strategy

| Component | Unit Tests | Integration Tests | E2E Tests |
|-----------|-----------|-------------------|-----------|
| Triggers | 15 | 10 | 5 |
| Control Flow | 30 | 15 | 10 |
| Error Handling | 25 | 20 | 10 |
| **Total** | **70** | **45** | **25** |
| **Coverage** | 90%+ | 80%+ | Key flows |

**CI/CD Integration**:
- All tests run on PR
- Coverage gates (minimum 90%)
- Performance benchmarks
- Backward compatibility tests

---

## Documentation Plan

### User Documentation
- Trigger types guide (webhook, schedule, file watch, DB)
- Control flow patterns (if/then/else, loops, complex workflows)
- Error handling patterns (retry, fallback, escalate)
- Real-world examples for each feature

### Developer Documentation
- Trigger interface + adding new trigger type
- Expression language reference
- DAG execution model
- Error classification + adding new error type
- Error handler chain architecture

### Examples/Templates
- GitHub webhook → review → approve workflow
- Daily schedule → retrieve submissions → process loop → aggregate
- Database query → process with error handling + retry
- Complex: webhook + condition + loop + error handling

---

## Success Metrics

**After completing all three features**:

| Metric | Target | Measure |
|--------|--------|---------|
| Standalone workflows | 80% | Pipelines not needing n8n |
| User satisfaction | 4.5/5 | Community feedback |
| Support burden | Low | <10 issues/month on control flow |
| Performance | <1s startup | Measured with benchmarks |
| Test coverage | 90%+ | Automated gates |
| Documentation completeness | 100% | All features documented |

---

## Recommended Next Steps

1. **Week 1**: Finalize design docs (this document + feature-specific details)
2. **Week 2**: Set up CI/CD pipeline with benchmarks
3. **Week 3**: Start Feature 1 implementation (triggers)
4. **Week 1-3 (parallel)**: Design Feature 2 & 3 architecture details
5. **Week 4**: Start Feature 2 implementation (control flow)
6. **Week 5+**: Parallel work on all features

---

## Questions & Decisions

**Q: Should we parallelize work or sequence features?**  
A: Parallelize with 2-3 engineers (triggers week 1, control flow week 1, error handling week 11)

**Q: Which trigger type is most important?**  
A: Webhook (GitHub integrations) + Schedule (daily reports) are highest priority

**Q: Can loops be parallelized?**  
A: Yes, Phase 2 can add `parallel: true` and `max_concurrent` after MVP

**Q: Should we parallelize work or sequence features?**  
A: Parallelize with 2-3 engineers (triggers week 1, control flow week 1, error handling week 10)

**Q: Which trigger type is most important?**  
A: Schedule (daily reports, cron jobs) + File watcher (batch processing) are highest priority

**Q: Can loops be parallelized?**  
A: Yes, Phase 2 can add `parallel: true` and `max_concurrent` after MVP

**Q: Should error handlers integrate with n8n?**  
A: No webhooks needed—escalation to human_approval creates exit point without external visibility

**Q: Can manual triggers be used for testing?**  
A: Yes, `POST 127.0.0.1:8080/triggers/{id}` is perfect for local testing and CI/CD integration

---

**Document Version**: 1.0  
**Status**: Ready for implementation  
**Last Updated**: 2026-12-08  
**Next Review**: Weekly during implementation
