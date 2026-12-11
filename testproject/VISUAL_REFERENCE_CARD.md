# SignalBox Features 1, 2, 4: Visual Reference Card

## 🎯 At a Glance

### Feature 1: Trigger Types (12 weeks)
Runs pipelines automatically based on events

```
TRIGGERS.YAML:
├─ Schedule Trigger (Cron)
│  └─ 0 9 * * * → content_review pipeline @ 9am
│
├─ File Watcher (Directory Poll)
│  └─ ./uploads/*.pdf → process_pdf pipeline
│
├─ Database Poll (Query Results)
│  └─ SELECT * FROM tasks WHERE pending → process_task
│
└─ Manual API (HTTP POST)
   └─ /triggers/manual_review → content_review

SERVE UI PAGES:
├─ /triggers ..................... Dashboard
├─ /triggers/:id ................ Details
├─ /triggers/:id/executions ..... History
├─ /triggers/:id/executions/:id. Detail
└─ /triggers/:id/run ............ Manual Form
```

---

### Feature 2: Control Flow (8 weeks)
Conditional branching & loops in pipelines

```
CONDITIONAL BRANCHING:
  when: "{{ check_quality.output.verdict == 'approved' }}"
  
LOOPS:
  foreach: "{{ input.items }}"
  while: "{{ loop.count < 10 }}"
  repeat: 5
  
EXPRESSIONS:
  {{ trigger.file_path }}  - Trigger data
  {{ input.content }}      - Pipeline input
  {{ loop.index }}         - Loop counter
  {{ error.type }}         - Error info
```

---

### Feature 3: Error Handling (12 weeks)
Automatic recovery when agents fail

```
ON FAILURE HANDLERS (In Order):
  1. RETRY with exponential backoff
     └─ Max 3 attempts, 1-2-4 second wait
     
  2. FALLBACK to alternative agent
     └─ Try backup_llm if rate limited
     
  3. ESCALATE to human
     └─ Route to human_review agent
```

---

## 📊 Timeline at a Glance

```
MONTH 1          MONTH 2          MONTH 3          MONTH 4
├─ Triggers ─────────┤
├─────────────────────── Control Flow ──────┤
                               ├─ Error Handling ───────────┤

Week:  1    5    10    15   20    25   30    35   40
      └────────────────────────────────────────────────┘
      32 weeks (Optimal: 12 weeks critical path)
```

---

## 🏗️ Architecture Diagram

### Triggers System

```
┌─────────────────────────────────────────────────┐
│                 TRIGGERS.YAML                   │
├─────────────────────────────────────────────────┤
│                                                 │
│  Trigger 1: Schedule                           │
│    ├─ cron: "0 9 * * *"                        │
│    ├─ pipeline: "content_review"               │
│    └─ input_mapping: { source: "scheduled" }   │
│                                                 │
│  Trigger 2: File Watcher                       │
│    ├─ directory: "./uploads"                   │
│    ├─ pipeline: "content_review"               │
│    └─ input_mapping: { file: "{{ trigger... }}"│
│                                                 │
│  Trigger 3: Database Poll                      │
│    ├─ query: "SELECT * FROM tasks..."          │
│    ├─ pipeline: "content_review"               │
│    └─ input_mapping: { task: "{{ trigger... }}"│
│                                                 │
│  Trigger 4: Manual API                         │
│    ├─ type: "manual"                           │
│    ├─ pipeline: "content_review"               │
│    └─ input_mapping: { data: "{{ input... }}"  │
│                                                 │
└─────────────────────────────────────────────────┘
              ↓ All trigger to same pipeline
        ┌─────────────────────────────────────┐
        │  PIPELINE: content_review.yaml      │
        │                                     │
        │  agents:                            │
        │    - analyze_content                │
        │    - decide                         │
        │    - escalate                       │
        │                                     │
        │  (Uses {{ input.* }} from trigger)  │
        └─────────────────────────────────────┘
```

---

## 🎮 Control Flow Example

```
PIPELINE WITH CONDITIONALS & LOOPS:

agents:
  - id: check_quality
    output: { verdict: string }
    
  - id: approve
    when: "{{ check_quality.output.verdict == 'approved' }}"
    
  - id: revise
    when: "{{ check_quality.output.verdict == 'needs_revision' }}"
    
  - id: process_items
    type: loop
    foreach: "{{ input.items }}"
    max_iterations: 100
    agent:
      id: process_one
      prompt: "Item {{ loop.index }}: {{ item }}"


EXECUTION FLOW:
1. Run: check_quality
   └─ Output: { verdict: "needs_revision" }
   
2. Skip: approve (when condition failed)
   
3. Run: revise (when condition passed)
   
4. Run: process_items (loop)
   ├─ Iteration 1: process_one (item 1)
   ├─ Iteration 2: process_one (item 2)
   └─ Iteration 3: process_one (item 3)
   
5. Done
```

---

## 🛡️ Error Handling Example

```
AGENT WITH ERROR RECOVERY:

agents:
  - id: main_llm
    prompt: "Process data"
    
    on_failure:
      - retry:
          max_attempts: 3
          backoff: exponential
          backoff_seconds: 1
          
      - fallback:
          agent: backup_llm
          when: "{{ error.type == 'rate_limit' }}"
          
      - escalate:
          agent: human_review
          message: "Failed: {{ error.message }}"


ERROR RECOVERY FLOW:
1. main_llm fails → timeout error
   └─ Retriable: true
   
2. RETRY handler activates
   ├─ Attempt 1: Wait 1s → Retry
   ├─ Attempt 2: Wait 2s → Retry
   ├─ Attempt 3: Wait 4s → Retry
   └─ All failed
   
3. FALLBACK handler activates
   └─ Since error type ≠ rate_limit, skip
   
4. ESCALATE handler activates
   └─ Route to human_review agent
   
5. Human reviews and decides
```

---

## 📱 Serve App UI Flow

```
TRIGGERS DASHBOARD
├─ [Morning Review] 🟢 Active
│  Next: Today 9:00 AM
│  Last: Today 9:00 AM ✓
│  [Run Now] [Details] [History] [Edit]
│
├─ [PDF Upload] 🟢 Active
│  Watching: ./uploads (*.pdf)
│  Last: 15 min ago ✓
│  [Run Now] [Details] [History] [Edit]
│
└─ [Manual Review] 🟢 Active
   Endpoint: /triggers/manual_review
   Last: 1 hour ago ✓
   [Run Now] [Details] [History] [Edit]

CLICK [Details] →
├─ Configuration
│  ├─ Trigger ID: morning_review
│  ├─ Type: Schedule
│  ├─ Cron: 0 9 * * MON-FRI
│  └─ Pipeline: content_review
│
├─ Input Mapping
│  ├─ source: "scheduled"
│  ├─ batch_id: "morning_batch"
│  └─ max_items: 20
│
└─ Recent Executions (5 shown)
   ├─ exec-001 2026-12-08 ✓ 2.3s
   ├─ exec-002 2026-12-07 ✓ 2.1s
   ├─ exec-003 2026-12-06 ✓ 2.2s
   ├─ exec-004 2026-12-05 ✗ 0.5s
   └─ [View All]

CLICK [View All] →
├─ Paginated history (50 per page)
├─ Filter: Date range, Status
├─ Export: CSV, JSON
└─ Click exec → Full details
```

---

## 💾 Configuration Examples

### triggers.yaml
```yaml
triggers:
  - id: morning_review
    type: schedule
    cron: "0 9 * * MON-FRI"
    timezone: "America/New_York"
    pipeline: content_review
    input_mapping:
      source: "scheduled"
      batch_id: "morning_batch"
      max_items: 20

  - id: pdf_upload
    type: watch_directory
    directory: ./uploads
    pattern: "*.pdf"
    poll_interval: 60
    pipeline: process_pdf
    input_mapping:
      filename: "{{ trigger.file_path }}"
      file_size: "{{ trigger.file_size }}"

  - id: pending_tasks
    type: database_poll
    query: "SELECT * FROM tasks WHERE status='pending'"
    poll_interval: 300
    pipeline: process_task
    input_mapping:
      task_id: "{{ trigger.id }}"
      description: "{{ trigger.description }}"
    mark_processed: true
    update_query: "UPDATE tasks SET status='processing' WHERE id=?"

  - id: manual_review
    type: manual
    pipeline: content_review
    input_mapping:
      content: "{{ input.content }}"
      requester: "{{ input.requester }}"
```

---

## 🎯 Success Metrics

### Feature 1: Triggers
- ✅ Schedules execute at correct time
- ✅ File watcher detects new files
- ✅ Database poll processes rows
- ✅ Manual API functional
- ✅ Serve UI complete
- ✅ 90%+ test coverage

### Feature 2: Control Flow
- ✅ Conditionals work (all operators)
- ✅ Loops process arrays
- ✅ DAG respects dependencies
- ✅ Agents conditionally skipped
- ✅ Existing pipelines unchanged

### Feature 3: Error Handling
- ✅ Retry with backoff works
- ✅ Fallback agents execute
- ✅ Escalation routes to human
- ✅ Error types classified
- ✅ Full chain execution

---

## 📈 Effort Summary

| Component | Weeks | Complexity |
|-----------|-------|-----------|
| Triggers (backend) | 10 | Medium |
| Triggers (UI) | 2 | Medium |
| Control Flow | 8 | Medium |
| Error Handling | 12 | Medium |
| Testing & Docs | 2 | Low |
| **TOTAL** | **32** | — |

**Optimal Team**: 3 engineers + 1 UI developer  
**Critical Path**: 12 weeks (with parallelization)

---

## 🚀 Getting Started

1. **Quick Overview** (10 min)
   - Read: IMPLEMENTATION_SUMMARY.md

2. **Detailed Plan** (30 min)
   - Read: IMPLEMENTATION_MASTER_PLAN.md

3. **Architecture** (45 min)
   - Read: TRIGGERS_ARCHITECTURE.md

4. **Implementation** (Varies)
   - Read: Relevant feature specification
   - Follow: Implementation checklist

---

**Ready to build? Let's go! 🚀**
