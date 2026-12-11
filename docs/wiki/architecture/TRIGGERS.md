# SignalBox Triggers Architecture

## Concept: Decoupled Triggers & Pipelines

**Key Insight**: One pipeline, multiple triggers with different input mappings.

```
triggers.yaml (Trigger Configuration)
  ├─ morning_review (Schedule)
  ├─ pdf_drop (File Watcher)
  ├─ pending_tasks (Database Poll)
  └─ manual_review (Manual API)
           ↓ (each trigger maps its output)
       content_review (Pipeline)
           ├─ Agent 1: analyze
           ├─ Agent 2: decide
           └─ Agent 3: escalate
```

**Benefits**:
- ✅ Reuse same pipeline logic from different sources
- ✅ Central place to manage all trigger logic (`triggers.yaml`)
- ✅ Complex input transformations without duplicating pipelines
- ✅ Easy to add new triggers without modifying pipelines

---

## Example: Content Review Pipeline + 4 Triggers

### Directory Structure
```
project/
├── signalbox.yaml
├── triggers.yaml
├── pipelines/
│   └── content_review.yaml
└── uploads/
```

### 1. signalbox.yaml
```yaml
project: content-review-system

runtimes:
  claude:
    type: claude
    model: claude-3-5-sonnet-20241022

pipelines_dir: pipelines
triggers_file: triggers.yaml
state_dir: .signalbox
```

### 2. triggers.yaml
```yaml
# All triggers run the same pipeline: content_review
# But with different inputs based on the trigger source

triggers:
  # Trigger 1: Morning scheduled review
  - id: morning_review_schedule
    type: schedule
    cron: "0 9 * * MON-FRI"  # 9am weekdays
    timezone: "America/New_York"
    pipeline: content_review
    input_mapping:
      source: "scheduled"
      batch_id: "morning_batch"
      max_items: 20

  # Trigger 2: Monitor for uploaded PDFs
  - id: pdf_upload_watcher
    type: watch_directory
    directory: ./uploads
    pattern: "*.pdf"
    poll_interval: 60  # check every minute
    pipeline: content_review
    input_mapping:
      source: "file_upload"
      filename: "{{ trigger.file_path }}"
      file_size: "{{ trigger.file_size }}"
    action: move  # move to ./uploads/processed
    action_dir: ./uploads/processed

  # Trigger 3: Poll database for pending reviews
  - id: db_pending_reviews
    type: database_poll
    database: postgresql://localhost/reviews
    query: |
      SELECT id, title, content, priority, created_at
      FROM submissions
      WHERE status = 'pending'
      ORDER BY priority DESC
      LIMIT 15
    poll_interval: 300  # check every 5 minutes
    pipeline: content_review
    input_mapping:
      source: "database"
      submission_id: "{{ trigger.id }}"
      title: "{{ trigger.title }}"
      content: "{{ trigger.content }}"
      priority: "{{ trigger.priority }}"
      created_at: "{{ trigger.created_at }}"
    mark_processed: true
    update_query: "UPDATE submissions SET status = 'in_review' WHERE id = ?"

  # Trigger 4: Manual API for ad-hoc reviews
  - id: manual_review_request
    type: manual
    pipeline: content_review
    input_mapping:
      source: "manual"
      submission_id: "{{ input.submission_id }}"
      content: "{{ input.content }}"
      priority: "{{ input.priority }}"
      requester: "{{ input.requester }}"
      notes: "{{ input.notes }}"
```

### 3. pipelines/content_review.yaml
```yaml
# This pipeline doesn't know about triggers!
# It just processes {{ input.* }} variables
# Same logic regardless of trigger source

agents:
  - id: analyze_content
    runtime: claude
    prompt: |
      Analyze this content for quality and appropriateness:
      
      Source: {{ input.source }}
      Priority: {{ input.priority }}
      
      Content: {{ input.content }}
      
      Provide:
      1. Quality score (1-10)
      2. Issues found
      3. Recommendation (approve/revise/reject)
    
    output:
      quality_score: number
      issues: string
      recommendation: string

  - id: make_decision
    depends_on: analyze_content
    runtime: claude
    prompt: |
      Decision maker: {{ input.source }} submission from {{ input.requester }}
      
      Analysis:
      - Quality: {{ analyze_content.output.quality_score }}/10
      - Issues: {{ analyze_content.output.issues }}
      - Recommendation: {{ analyze_content.output.recommendation }}
      
      Make final decision:
      - Approve
      - Request Revision
      - Reject
    
    output:
      decision: string
      reason: string

  - id: escalate_if_needed
    depends_on: make_decision
    runtime: claude
    when: "{{ make_decision.output.decision == 'Request Revision' }}"
    prompt: |
      Submission {{ input.submission_id }} needs revision.
      
      Quality issues: {{ analyze_content.output.issues }}
      Reason for revision: {{ make_decision.output.reason }}
      
      Prepare escalation message for requester: {{ input.requester }}
    
    output:
      escalation_message: string
```

---

## Execution Scenarios

### Scenario 1: Schedule Trigger Fires (9am Monday)

```
1. Trigger: morning_review_schedule fires
   
2. Input mapping evaluated:
   {
     "source": "scheduled",
     "batch_id": "morning_batch",
     "max_items": 20
   }

3. Pipeline executed with this input:
   - analyze_content: processes "scheduled" batch
   - make_decision: decides on each item
   - escalate_if_needed: handles revisions
   
4. Result logged to execution history
   Execution ID: exec-2026-12-08-morning-001
```

### Scenario 2: PDF Uploaded

```
1. Trigger: pdf_upload_watcher detects new file
   File: /uploads/contract_review.pdf
   
2. Input mapping evaluated:
   {
     "source": "file_upload",
     "filename": "/uploads/contract_review.pdf",
     "file_size": 2548576
   }

3. Pipeline executed:
   - analyze_content: analyzes the PDF
   - make_decision: decides on the PDF
   - escalate_if_needed: if revision needed
   
4. File moved to: /uploads/processed/contract_review.pdf
   Execution ID: exec-2026-12-08-pdf-upload-001
```

### Scenario 3: Database Query Returns Rows

```
1. Trigger: db_pending_reviews polls database
   Query returns: [
     {id: 1001, title: "Blog post", content: "...", priority: 1, created_at: "2026-12-08T10:00:00Z"},
     {id: 1002, title: "Press release", content: "...", priority: 2, created_at: "2026-12-08T09:30:00Z"},
   ]

2. For each row, input mapping evaluated:
   Row 1001:
   {
     "source": "database",
     "submission_id": "1001",
     "title": "Blog post",
     "content": "...",
     "priority": 1,
     "created_at": "2026-12-08T10:00:00Z"
   }

3. Pipeline executed for each row
   
4. After completion, database updated:
   UPDATE submissions SET status = 'in_review' WHERE id = 1001;
   
   Execution IDs:
   - exec-2026-12-08-db-poll-1001
   - exec-2026-12-08-db-poll-1002
```

### Scenario 4: Manual API Call

```
1. HTTP Request:
   POST http://127.0.0.1:8080/triggers/manual_review_request
   
   Body:
   {
     "submission_id": "manual-123",
     "content": "Review this proposal",
     "priority": 1,
     "requester": "john@example.com",
     "notes": "Urgent client request"
   }

2. Input mapping evaluated:
   {
     "source": "manual",
     "submission_id": "manual-123",
     "content": "Review this proposal",
     "priority": 1,
     "requester": "john@example.com",
     "notes": "Urgent client request"
   }

3. Pipeline executed
   
4. Response:
   {
     "execution_id": "exec-2026-12-08-manual-123",
     "status": "queued"
   }
```

---

## Input Mapping Features

### Template Expressions

```yaml
input_mapping:
  # Static values
  source: "scheduled"
  
  # Trigger field references ({{ trigger.* }})
  filename: "{{ trigger.file_path }}"
  file_size: "{{ trigger.file_size }}"
  
  # Manual input references ({{ input.* }})
  requester: "{{ input.requester }}"
  
  # Built-in functions
  reviewed_at: "{{ now }}"
  batch_id: "{{ uuid }}"
```

### Available Variables

**For Schedule triggers**:
- `{{ trigger.fire_time }}` - When the cron fired
- `{{ trigger.next_fire_time }}` - When next run is scheduled
- Static values only (no file/DB data)

**For File Watcher triggers**:
- `{{ trigger.file_path }}` - Full path to file
- `{{ trigger.file_name }}` - Just filename
- `{{ trigger.file_size }}` - Size in bytes
- `{{ trigger.file_mtime }}` - Modified time
- `{{ trigger.file_content }}` - File content (if text)

**For Database Poll triggers**:
- `{{ trigger.field_name }}` - Any column from query result
- Example: `{{ trigger.id }}`, `{{ trigger.title }}`, `{{ trigger.priority }}`

**For Manual triggers**:
- `{{ input.field_name }}` - Any field from POST body
- Example: `{{ input.content }}`, `{{ input.requester }}`

**Built-ins** (all triggers):
- `{{ now }}` - Current timestamp
- `{{ uuid }}` - Generate UUID
- `{{ env.VAR_NAME }}` - Environment variable

---

## Pipeline-Trigger Relationship Matrix

| Pipeline | Trigger | Input Type | Use Case |
|----------|---------|-----------|----------|
| `content_review` | `morning_review_schedule` | Scheduled batch | Daily morning review run |
| `content_review` | `pdf_upload_watcher` | File event | Real-time PDF reviews |
| `content_review` | `db_pending_reviews` | DB rows | Continuous polling |
| `content_review` | `manual_review_request` | Manual input | On-demand reviews |

**Result**: One pipeline logic, four different data sources.

---

## Trigger Execution Order

When multiple triggers are configured:

1. **Schedule**: Run at specified times
2. **File watcher**: Poll at interval
3. **Database poll**: Poll at interval
4. **Manual**: Execute on HTTP request

**All independent**: No ordering between trigger types. Each has its own scheduler/poller.

---

## Managing Trigger State

### Track Processed Items

**File Watcher**:
```go
// Remember which files we've already processed
seen["/uploads/file1.pdf"] = time.Now()

// Only process new files
if _, exists := seen[filePath]; !exists {
  // Process this file
}
```

**Database Poll**:
```yaml
# Mark rows as processed
mark_processed: true
update_query: "UPDATE submissions SET status = 'in_review' WHERE id = ?"
```

**Schedule**:
- No state needed (fires at fixed times)

**Manual**:
- No state needed (driven by user)

---

## Serve App: Web Dashboard & UI

SignalBox's `serve` web interface includes complete trigger management:

### Pages

1. **Triggers Dashboard** (`/triggers`)
   - List all triggers with status (Active/Inactive/Error)
   - Show next execution time (schedules)
   - Show last execution result & duration
   - Quick action buttons: Run Now, Edit, View History, Disable

2. **Trigger Details** (`/triggers/:id`)
   - Full trigger configuration (displayed as YAML)
   - Input mapping template with field descriptions
   - Execution history (last 20 executions)
   - Manual trigger execution form
   - Edit/delete options

3. **Execution History** (`/triggers/:id/executions`)
   - Paginated list (50 per page)
   - Filter by date range and status (success/failed)
   - View execution details:
     - Input mapping results (what values were passed)
     - Pipeline execution graph
     - Agent outputs
     - Logs & errors
   - Export options (CSV, JSON)

4. **Manual Executor** (`/triggers/:id/run`)
   - Form with fields from input mapping template
   - Shows example values
   - Execute trigger immediately
   - View queued execution result

### Key Features

- 🟢 **Real-time Status**: WebSocket updates for trigger status
- 📊 **Status Badges**: Active (green), Inactive (gray), Error (red)
- 🔍 **Search & Filter**: By type, status, pipeline name
- 📥 **Export**: Execution history to CSV/JSON
- 🔄 **Re-run**: Re-execute failed jobs
- 📋 **Logs**: View full execution logs & agent outputs
- ⏱️ **Scheduling Info**: Next run time countdown for schedules

### API Endpoints

Backend API for `serve` to call:

```
GET  /api/triggers                     - List all triggers with status
GET  /api/triggers/:id                 - Get trigger details & config
POST /api/triggers/:id/run             - Execute trigger (queue execution)
GET  /api/triggers/:id/executions      - Get paginated execution history
GET  /api/triggers/:id/executions/:id  - Get execution details with output
PUT  /api/triggers/:id                 - Update trigger configuration
DELETE /api/triggers/:id               - Disable/delete trigger
GET  /api/triggers/:id/status          - Get current status (for polling)
```

### UI Components (React/Vue)

```
src/pages/
├── TriggersPage.jsx           # Main dashboard
├── TriggerDetailPage.jsx      # Trigger configuration & history
├── TriggerExecutionsPage.jsx  # Paginated execution history
├── TriggerRunPage.jsx         # Manual execution form
└── components/
    ├── TriggersList.jsx       # Reusable trigger card list
    ├── TriggerStatusBadge.jsx # Status indicator component
    ├── ExecutionTable.jsx     # Paginated execution table
    ├── ExecutionDetail.jsx    # Full execution info modal
    └── InputMappingForm.jsx   # Dynamic form from mapping template
```

### Implementation Timeline

Part of **Feature 1 (Triggers)** - 2 weeks additional effort:

| Task | Weeks | Owner |
|------|-------|-------|
| Serve backend APIs | 1 | Eng1 |
| Serve UI pages & components | 1 | UI/Frontend |

This is added to the core trigger implementation (Schedule, File Watcher, Database Poll, Manual API).

---

## Serve App: Web Dashboard & UI

1. Execution is queued
2. If pipeline fails, error logged to execution history
3. Trigger continues polling/running
4. No automatic retry (use error handlers in pipeline)

```
Trigger fires → Queue execution → Pipeline runs → Error → Log & continue
```

---

## Performance Considerations

### File Watcher
- Poll interval: `60` seconds (adjustable)
- Directory with 10,000 files: ~100ms per check
- Scale: Monitor 1-100 directories effectively

### Database Poll
- Poll interval: `300` seconds (5 minutes)
- Query: Use `LIMIT` to cap rows per check
- Scale: 100+ concurrent polls per instance

### Schedule
- Runs in-memory cron scheduler
- No I/O overhead
- Scale: 1000+ schedules per instance

### Manual
- HTTP handler, executes immediately
- No polling overhead
- Scale: 100+ requests/second

---

## Migration Example: From Pipeline Trigger to Triggers.yaml

### Before (Trigger embedded in pipeline)
```yaml
# pipelines/content_review.yaml
trigger:
  type: schedule
  cron: "0 9 * * *"

agents:
  - id: analyze_content
    runtime: claude
    prompt: "Review content"
```

### After (Trigger in separate file)
```yaml
# signalbox.yaml
triggers_file: triggers.yaml

# triggers.yaml
triggers:
  - id: morning_review
    type: schedule
    cron: "0 9 * * *"
    pipeline: content_review
    input_mapping: {}

# pipelines/content_review.yaml
agents:
  - id: analyze_content
    runtime: claude
    prompt: "Review content"
```

**Benefits**:
- Multiple triggers for same pipeline
- Trigger logic separate from pipeline logic
- Easier to test pipelines without triggers
- Easier to modify triggers without changing pipelines

---

## CLI Commands

```bash
# List all triggers
signalbox triggers list

# Show trigger details
signalbox triggers show morning_review_schedule

# View trigger execution history
signalbox executions --trigger morning_review_schedule

# Manual trigger (via API)
curl -X POST http://127.0.0.1:8080/triggers/manual_review_request \
  -H "Content-Type: application/json" \
  -d '{"submission_id":"123","content":"Text"}'

# View execution
signalbox executions show exec-2026-12-08-manual-123
```

---

## Q&A

**Q: Can a trigger run multiple pipelines?**  
A: No, each trigger runs one pipeline. Create multiple triggers if you need to run different pipelines from the same event.

**Q: Can a pipeline run from multiple triggers?**  
A: Yes, that's the whole point! Multiple triggers → one pipeline → different inputs.

**Q: What if a trigger produces an error?**  
A: Logged to execution history. Use pipeline-level error handlers for retry/fallback logic.

**Q: Can triggers run in parallel?**  
A: Yes, each trigger runs independently on its own schedule/poll.

**Q: How do I debug a trigger?**  
A: Check execution history with `signalbox executions show <id>`. See input mapping results and pipeline output.

---

**Version**: 1.0  
**Status**: Architecture Proposal  
**Next**: Implement Feature 1 (Triggers)
