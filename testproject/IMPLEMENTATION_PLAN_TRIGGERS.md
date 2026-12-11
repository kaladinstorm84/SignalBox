# Implementation Plan: Trigger Types (Feature 1)

## Overview

Add trigger types to SignalBox to enable scheduled, event-driven, and polling-based execution. Currently SignalBox only supports CLI/HTTP manual triggers. All trigger types respect SignalBox's local-only design (no external visibility).

## Target Trigger Types

```yaml
# signalbox.yaml
triggers:
  schedule:
    enabled: true
  
  watch_directory:
    enabled: true
  
  database_poll:
    enabled: true
  
  manual:
    enabled: true  # POST to 127.0.0.1:8080/triggers/{id}
  
  kafka:
    enabled: true  # Phase 2, optional
```

---

## Architecture: Separate Triggers Configuration

Instead of embedding triggers in pipeline definitions, use a **`triggers.yaml`** (or **`schedule.yaml`**) file that maps:
- Trigger event → Pipeline to run → Input mapping

**Benefits**:
- ✅ Decouple triggers from pipelines
- ✅ Reuse same pipeline with different triggers
- ✅ Multiple triggers can run the same pipeline
- ✅ Central place to manage all trigger logic
- ✅ Complex input mapping per trigger

**Example Structure**:
```yaml
# triggers.yaml
triggers:
  - id: morning_review_schedule
    type: schedule
    cron: "0 9 * * *"
    pipeline: content_review
    input_mapping:
      source: "scheduled"
      
  - id: pdf_drop_watcher
    type: watch_directory
    directory: /data/inbox
    pattern: "*.pdf"
    pipeline: process_document
    input_mapping:
      document_path: "{{ trigger.file_path }}"
      
  - id: pending_tasks_poll
    type: database_poll
    query: "SELECT * FROM tasks WHERE status='pending'"
    pipeline: process_task
    input_mapping:
      task_id: "{{ trigger.id }}"
      description: "{{ trigger.description }}"

# Pipeline files are trigger-agnostic
# pipeline: process_document
agents:
  - id: analyze
    runtime: claude
    prompt: "Analyze: {{ input.document_path }}"
```

---

## Detailed Design

### Input Mapping: Template Expressions

Each trigger has an `input_mapping` that transforms trigger output into pipeline input using template expressions.

**Available Variables**:
```
{{ trigger.* }}     - Fields from the trigger event
{{ input.* }}       - From manual trigger payload (manual type only)
```

**Examples**:

**Schedule trigger** (no trigger data, static input):
```yaml
- id: morning_review
  type: schedule
  cron: "0 9 * * *"
  pipeline: content_review
  input_mapping:
    source: "scheduled"
    batch_size: 10
```

**File watcher** (use trigger file metadata):
```yaml
- id: pdf_processor
  type: watch_directory
  directory: /data/inbox
  pattern: "*.pdf"
  pipeline: process_pdf
  input_mapping:
    file_path: "{{ trigger.file_path }}"
    file_size: "{{ trigger.file_size }}"
    file_mtime: "{{ trigger.file_mtime }}"
```

**Database poll** (map query result fields):
```yaml
- id: task_processor
  type: database_poll
  query: "SELECT id, title, priority FROM tasks WHERE status='pending'"
  pipeline: process_task
  input_mapping:
    task_id: "{{ trigger.id }}"
    task_title: "{{ trigger.title }}"
    priority_level: "{{ trigger.priority }}"
```

**Manual trigger** (use payload + static values):
```yaml
- id: manual_review
  type: manual
  pipeline: content_review
  input_mapping:
    content: "{{ input.content }}"
    requester: "{{ input.requester }}"
    reviewed_at: "{{ now }}"
    source: "manual"
```

**Implementation**:
```go
// internal/triggers/base.go
func (t *Trigger) evaluateMapping(triggerContext map[string]interface{}) map[string]interface{} {
  result := make(map[string]interface{})
  
  for key, value := range t.Config.InputMapping {
    if str, ok := value.(string); ok {
      // Evaluate template: {{ trigger.field }}, {{ input.field }}, {{ now }}
      result[key] = evaluateTemplate(str, triggerContext)
    } else {
      // Static value
      result[key] = value
    }
  }
  
  return result
}
```

---

### 1. Scheduled Triggers (Cron)

**YAML Example** (in `triggers.yaml`):
```yaml
triggers:
  - id: morning_review
    type: schedule
    cron: "0 9 * * *"  # Every day at 9am
    pipeline: content_review
    input_mapping:
      source: "scheduled"
```

**Implementation**:

**Components**:
- `ScheduleTrigger` struct
- Cron parser (use github.com/robfig/cron/v3)
- Scheduler goroutine
- Timezone support

**Code Structure**:
```go
// internal/triggers/schedule.go
type ScheduleConfig struct {
  ID               string
  Cron             string
  Timezone         string  // "America/New_York", default UTC
  Pipeline         string  // which pipeline to run
  InputMapping     map[string]interface{}  // static inputs
  MaxParallel      int
}

type ScheduleTrigger struct {
  config ScheduleConfig
  cron   cron.EntryID
  engine *Engine
}

func (s *ScheduleTrigger) Start(engine *Engine) error {
  // 1. Parse cron expression
  // 2. Register with cron scheduler
  // 3. On tick: queue execution with input from InputMapping
}

func (s *ScheduleTrigger) Stop() error {
  // Cancel cron entry
}
```

**Integration Points**:
- Global scheduler goroutine (started in `server.go`)
- `signalbox.yaml` schema: add `triggers.schedule`
- Execution queue

**Testing**:
- Unit tests for cron parsing
- Integration test: advance clock → execution fired
- Test timezone conversions
- Test concurrent executions (max_parallel)

**Effort**: 2 weeks (1 engineer)

---

### 2. File Watcher Trigger

**YAML Example** (in `triggers.yaml`):
```yaml
triggers:
  - id: pdf_processor
    type: watch_directory
    directory: /data/inbox
    pattern: "*.pdf"
    poll_interval: 60
    pipeline: process_pdf
    input_mapping:
      file_path: "{{ trigger.file_path }}"
      file_size: "{{ trigger.file_size }}"
      action: "move_to_processed"  # optional
```

**Pipeline** (`process_pdf`):
```yaml
agents:
  - id: analyze_pdf
    runtime: claude
    prompt: "Analyze PDF at {{ input.file_path }} ({{ input.file_size }} bytes)"
```

**Implementation**:

**Components**:
- `FileWatcherTrigger` struct
- Directory poller (since cross-platform native watchers are complex)
- File pattern matching
- Payload mapping (file path, content, size, modified time)

**Code Structure**:
```go
// internal/triggers/file_watcher.go
type FileWatchConfig struct {
  ID               string
  Directory        string
  Pattern          string
  PollInterval     time.Duration
  Pipeline         string  // which pipeline to run
  InputMapping     map[string]interface{}  // e.g. file_path: "{{ trigger.file_path }}"
  Action           string  // "none", "move", "delete"
  ActionDir        string  // where to move/delete
}

type FileWatcherTrigger struct {
  config FileWatchConfig
  engine *Engine
  seen   map[string]time.Time  // track already-processed files
}

func (f *FileWatcherTrigger) Run() {
  ticker := time.NewTicker(f.config.PollInterval)
  for range ticker.C {
    files := f.listNewFiles()
    for _, file := range files {
      // Evaluate input_mapping with trigger context
      input := f.evaluateMapping(map[string]interface{}{
        "file_path": file.Path,
        "file_size": file.Size,
        "file_mtime": file.ModTime(),
      })
      f.engine.Queue(f.config.Pipeline, input)
    }
  }
}
```

**Integration Points**:
- `signalbox.yaml` schema: add `triggers.watch_directory`
- File system operations
- Execution queue

**Testing**:
- Create test files → verify execution queued
- Test glob patterns
- Test file movement/deletion
- Test concurrent processing

**Effort**: 2 weeks (1 engineer)

---

### 3. Database Poll Trigger

**YAML Example** (in `triggers.yaml`):
```yaml
triggers:
  - id: pending_tasks
    type: database_poll
    database: production
    query: "SELECT id, content FROM submissions WHERE status='pending' LIMIT 10"
    poll_interval: 300
    pipeline: review_submission
    input_mapping:
      submission_id: "{{ trigger.id }}"
      content: "{{ trigger.content }}"
    mark_processed: true
    update_query: "UPDATE submissions SET status='processing' WHERE id=?"
```

**Pipeline** (`review_submission`):
```yaml
agents:
  - id: review
    runtime: claude
    prompt: "Review submission {{ input.submission_id }}: {{ input.content }}"
```

**Implementation**:

**Components**:
- `DatabasePollTrigger` struct
- Database connection pooling
- Query execution
- Processed record tracking

**Code Structure**:
```go
// internal/triggers/database_poll.go
type DatabasePollConfig struct {
  ID               string
  Database         string
  Query            string
  PollInterval     time.Duration
  Pipeline         string  // which pipeline to run
  InputMapping     map[string]interface{}  // e.g. submission_id: "{{ trigger.id }}"
  MarkProcessed    bool
  UpdateQuery      string
  MaxRowsPerPoll   int
}

type DatabasePollTrigger struct {
  config DatabasePollConfig
  db     *sql.DB
  engine *Engine
  seen   map[interface{}]bool  // track processed IDs
}

func (d *DatabasePollTrigger) Poll() error {
  rows, err := d.db.Query(d.config.Query)
  if err != nil {
    return err
  }
  defer rows.Close()
  
  for rows.Next() {
    trigger := map[string]interface{}{}
    // Scan row into trigger
    
    // Evaluate input_mapping with trigger context
    input := d.evaluateMapping(trigger)
    
    d.engine.Queue(d.config.Pipeline, input)
    
    if d.config.MarkProcessed {
      d.db.Exec(d.config.UpdateQuery, trigger["id"])
    }
  }
}
```

**Integration Points**:
- Database connection management
- Query validation
- `signalbox.yaml` schema: add `triggers.database_poll`
- Secret management (DB credentials)

**Testing**:
- Mock database with test data
- Verify queries execute
- Test duplicate prevention
- Test UPDATE after processing

**Effort**: 2 weeks (1 engineer)

---

### 4. Manual Trigger API (Always Available)

**Description**: Local HTTP endpoint at `127.0.0.1:8080/triggers/{trigger-id}` for manual execution. Perfect for local testing, CI/CD integration, and other local automation tools.

**YAML Example** (in `triggers.yaml`):
```yaml
triggers:
  - id: manual_review_request
    type: manual
    pipeline: content_review
    input_mapping:
      content: "{{ input.content }}"
      requester: "{{ input.requester }}"
```

**Usage**:
```bash
curl -X POST http://127.0.0.1:8080/triggers/manual_review_request \
  -H "Content-Type: application/json" \
  -d '{
    "content": "Review this text",
    "requester": "user@example.com"
  }'

# Response: {"execution_id": "uuid", "status": "queued"}
```

**Implementation**:
```go
// internal/triggers/manual.go
type ManualConfig struct {
  ID               string
  Pipeline         string  // which pipeline to run
  InputMapping     map[string]interface{}
}

func (s *Server) HandleManualTrigger(w http.ResponseWriter, r *http.Request) {
  id := mux.Vars(r)["id"]
  trigger, err := s.loadTrigger(id)
  if err != nil {
    http.Error(w, "Trigger not found", 404)
    return
  }
  
  var payload map[string]interface{}
  json.NewDecoder(r.Body).Decode(&payload)
  
  // Evaluate input_mapping with provided payload
  input := trigger.evaluateMapping(payload)
  
  exec, err := s.engine.Queue(trigger.Pipeline, input)
  if err != nil {
    http.Error(w, err.Error(), 400)
    return
  }
  
  w.Header().Set("Content-Type", "application/json")
  json.NewEncoder(w).Encode(map[string]interface{}{
    "execution_id": exec.ID,
    "status": "queued",
  })
}
```

**Integration Points**:
- Existing HTTP server (already running)
- Execution queue
- No configuration needed

**Testing**:
- POST to endpoint → execution queued
- Malformed JSON handling
- Missing pipeline handling

**Effort**: 1 week (included in core work)

---

### 5. Kafka/Message Queue Trigger (Optional, Phase 2)

**YAML Example**:
```yaml
trigger:
  type: kafka
  brokers: ["localhost:9092"]
  topic: "content_submissions"
  group: "signalbox-consumer"
  offset: "latest"  # or "earliest"
```

**Implementation Note**: Similar pattern to database poll, but using Kafka client library.

**Effort**: 2 weeks (Phase 2, optional)

---

## Serve App: Triggers UI

The `serve` web application needs new pages and features for trigger management and monitoring.

### New Pages

#### 1. Triggers Dashboard (`/triggers`)

**Purpose**: Overview of all triggers and their status

**Features**:
- List all triggers with status (active/inactive)
- Show next execution time for schedule triggers
- Show last execution time and result
- Quick actions: Run now, disable, edit

**UI Components**:
```
┌─────────────────────────────────────────────────────────────┐
│ Triggers Dashboard                                          │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│ Filter: [All] [Active] [Inactive] [Failed]                │
│                                                             │
│ ┌─ morning_review (Schedule)                              │
│ │  Pipeline: content_review                               │
│ │  Status: Active  Next run: Today 9:00 AM                │
│ │  Last run: Today 7:00 AM (success)                      │
│ │  [Run Now] [View History] [Edit] [Disable]              │
│ │                                                          │
│ ├─ pdf_upload_watcher (File Watcher)                      │
│ │  Pipeline: process_pdf                                  │
│ │  Status: Active  Watching: ./uploads (*.pdf)            │
│ │  Last run: 10 min ago (success)                         │
│ │  [Run Now] [View History] [Edit] [Disable]              │
│ │                                                          │
│ ├─ pending_tasks (Database Poll)                          │
│ │  Pipeline: process_task                                 │
│ │  Status: Active  Poll interval: 5 min                   │
│ │  Last run: 2 min ago (success)                          │
│ │  [Run Now] [View History] [Edit] [Disable]              │
│ │                                                          │
│ └─ manual_review (Manual)                                 │
│    Pipeline: content_review                               │
│    Status: Active  Endpoint: /triggers/manual_review      │
│    Last run: 1 hour ago (success)                         │
│    [Run Now] [View History] [Edit] [Disable]              │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

**Data displayed**:
- Trigger ID, Type, Pipeline
- Status (Active/Inactive/Error)
- Next execution (schedules)
- Last execution info
- Action buttons

---

#### 2. Trigger Details (`/triggers/:id`)

**Purpose**: View detailed trigger configuration and execution history

**Features**:
- Full trigger configuration (YAML)
- Input mapping template
- Execution history (last 20)
- Trigger test/manual execution
- Edit trigger configuration

**UI Components**:

**Configuration Panel**:
```
┌─ Trigger: morning_review                                  │
│                                                             │
│ Type: Schedule                                             │
│ Pipeline: content_review                                  │
│ Cron: 0 9 * * MON-FRI                                     │
│ Timezone: America/New_York                                │
│ Status: Active                                            │
│                                                             │
│ Input Mapping:                                            │
│   source: "scheduled"                                     │
│   batch_id: "morning_batch"                               │
│   max_items: 20                                           │
│                                                             │
│ [Edit Configuration] [Disable Trigger] [Delete]           │
└─────────────────────────────────────────────────────────────┘
```

**Execution History**:
```
┌─ Recent Executions                                         │
│                                                             │
│ Time              Status    Pipeline       Duration  Input │
│ 2026-12-08 9:00   ✓ Success content_review  2.3s     {...} │
│ 2026-12-07 9:00   ✓ Success content_review  2.1s     {...} │
│ 2026-12-06 9:00   ✓ Success content_review  2.2s     {...} │
│ 2026-12-05 9:00   ✗ Failed  content_review  0.5s     {...} │
│                                                             │
│ [Show all] [Export logs]                                  │
└─────────────────────────────────────────────────────────────┘
```

---

#### 3. Trigger Execution History (`/triggers/:id/executions`)

**Purpose**: Detailed history of all executions for a trigger

**Features**:
- Paginated list (50 per page)
- Filter by status (success/failed)
- View execution details:
  - Input mapping results
  - Pipeline output
  - Logs
  - Errors (if any)
- Export history (CSV, JSON)

**UI Components**:
```
┌─ Executions for morning_review                           │
│                                                             │
│ Date Range: [Last 7 days ▼]  Filter: [All ▼]            │
│                                                             │
│ Execution ID         Date       Status  Input  Duration  │
│ ─────────────────────────────────────────────────────────│
│ exec-morning-001     2026-12-08  ✓ OK    {...}  2.3s    │
│ exec-morning-002     2026-12-07  ✓ OK    {...}  2.1s    │
│ exec-morning-003     2026-12-06  ✓ OK    {...}  2.2s    │
│ exec-morning-004     2026-12-05  ✗ ERR   {...}  0.5s    │
│                                                             │
│ [Previous] [1] [2] [3] [Next]                            │
│ [Download CSV] [Download JSON]                           │
└─────────────────────────────────────────────────────────────┘
```

**Detail View** (click on execution):
```
┌─ Execution: exec-morning-001                            │
│                                                             │
│ Trigger:  morning_review                                 │
│ Pipeline: content_review                                 │
│ Status:   ✓ Success                                      │
│ Started:  2026-12-08 09:00:00 UTC                        │
│ Ended:    2026-12-08 09:00:02.3s UTC                     │
│                                                             │
│ Input (from mapping):                                    │
│ {                                                         │
│   "source": "scheduled",                                 │
│   "batch_id": "morning_batch",                           │
│   "max_items": 20                                        │
│ }                                                         │
│                                                             │
│ Pipeline Output:                                         │
│ [Show pipeline graph]                                    │
│ [View agent outputs]                                     │
│ [View logs]                                              │
│                                                             │
│ [Download logs] [Re-run] [Copy execution ID]             │
└─────────────────────────────────────────────────────────────┘
```

---

#### 4. Manual Trigger Executor (`/triggers/:id/run`)

**Purpose**: Execute a manual trigger from the UI

**Features**:
- Form to input trigger payload
- Show input mapping template
- Execute trigger immediately
- View execution result

**UI Components**:
```
┌─ Execute Trigger: manual_review                         │
│                                                             │
│ Trigger Type: Manual                                     │
│ Pipeline: content_review                                 │
│                                                             │
│ Input Mapping Template:                                  │
│   source: "manual"                                       │
│   submission_id: "{{ input.submission_id }}"             │
│   content: "{{ input.content }}"                         │
│   requester: "{{ input.requester }}"                     │
│                                                             │
│ Provide Input:                                           │
│                                                             │
│ submission_id: [______________]                          │
│ content:       [______________]                          │
│ requester:     [______________]                          │
│                                                             │
│ [Execute] [Cancel]                                       │
│                                                             │
│ Result (after execution):                                │
│ Execution ID: exec-manual-123                           │
│ Status: Queued                                           │
│ [View Execution Details]                                │
└─────────────────────────────────────────────────────────────┘
```

---

### Implementation: Serve Backend Changes

**New routes** (Express/router):

```go
// internal/serve/routes/triggers.go

// GET /api/triggers
// List all triggers with status
router.GET("/api/triggers", handlers.ListTriggers)

// GET /api/triggers/:id
// Get trigger details
router.GET("/api/triggers/:id", handlers.GetTrigger)

// POST /api/triggers/:id/run
// Execute trigger manually (for file, DB, manual types)
router.POST("/api/triggers/:id/run", handlers.ExecuteTrigger)

// GET /api/triggers/:id/executions
// Get execution history for trigger
router.GET("/api/triggers/:id/executions", handlers.GetExecutions)

// GET /api/triggers/:id/executions/:exec_id
// Get execution details
router.GET("/api/triggers/:id/executions/:exec_id", handlers.GetExecution)

// PUT /api/triggers/:id
// Update trigger configuration
router.PUT("/api/triggers/:id", handlers.UpdateTrigger)

// DELETE /api/triggers/:id
// Disable/delete trigger
router.DELETE("/api/triggers/:id", handlers.DeleteTrigger)
```

**Handler example**:

```go
// Get all triggers with current status
func (h *Handlers) ListTriggers(w http.ResponseWriter, r *http.Request) {
  triggers := h.engine.GetAllTriggers()
  
  response := []map[string]interface{}{}
  for _, t := range triggers {
    response = append(response, map[string]interface{}{
      "id": t.ID,
      "type": t.Type,
      "pipeline": t.PipelineName,
      "status": t.Status,  // active/inactive/error
      "last_execution": map[string]interface{}{
        "time": t.LastExecution.Time,
        "status": t.LastExecution.Status,  // success/failed
        "duration": t.LastExecution.Duration,
      },
      "next_execution": t.NextExecution,  // for schedules
    })
  }
  
  w.Header().Set("Content-Type", "application/json")
  json.NewEncoder(w).Encode(response)
}
```

---

### Implementation: Frontend (React/Vue)

**New components**:

```
src/pages/
├── TriggersPage.jsx           # Main dashboard
├── TriggerDetailPage.jsx      # Trigger details & history
├── TriggerExecutionsPage.jsx  # Execution history (paginated)
├── TriggerRunPage.jsx         # Manual execution form
└── components/
    ├── TriggersList.jsx       # Reusable trigger list
    ├── TriggerStatusBadge.jsx # Status indicator
    ├── ExecutionHistory.jsx   # Paginated executions
    └── InputMappingDisplay.jsx # Show template + results
```

**Example: TriggersList component**:

```jsx
function TriggersList({ triggers, onRun, onEdit }) {
  return (
    <div className="triggers-list">
      {triggers.map(trigger => (
        <div key={trigger.id} className="trigger-card">
          <h3>{trigger.id}</h3>
          <p>Type: {trigger.type} | Pipeline: {trigger.pipeline}</p>
          <p>Status: 
            {trigger.status === 'active' ? (
              <span className="badge badge-success">Active</span>
            ) : (
              <span className="badge badge-danger">Inactive</span>
            )}
          </p>
          
          {trigger.type === 'schedule' && (
            <p>Next run: {new Date(trigger.next_execution).toLocaleString()}</p>
          )}
          
          <p>Last run: {new Date(trigger.last_execution.time).toLocaleString()}
             ({trigger.last_execution.status})
          </p>
          
          <div className="actions">
            <button onClick={() => onRun(trigger.id)}>Run Now</button>
            <button onClick={() => onEdit(trigger.id)}>Edit</button>
            <a href={`/triggers/${trigger.id}`}>View Details</a>
          </div>
        </div>
      ))}
    </div>
  );
}
```

---

### UI/UX Features

#### Real-time Updates
- WebSocket connection for live status updates
- Execution history updates as triggers run
- Next execution time countdown

#### Trigger Status Indicators

```
🟢 Active     - Trigger is running normally
🟡 Inactive   - Trigger disabled
🔴 Error      - Last execution failed
⏳ Running    - Trigger execution in progress
```

#### Filtering & Search

```
Filters:
- By type: Schedule, File Watcher, Database Poll, Manual
- By status: Active, Inactive, Error
- By pipeline: Show triggers for specific pipeline
- Search: By trigger ID or pipeline name
```

#### Export & Integration

```
Export options:
- Execution history (CSV, JSON)
- Trigger configuration (YAML)
- Execution logs (TXT, JSON)

Integrations:
- Copy curl command for manual triggers
- Copy trigger ID for API usage
```

---

### Implementation Timeline

This is part of **Feature 1 (Triggers)** implementation:

| Task | Weeks | Owner |
|------|-------|-------|
| Trigger loader + base interface | 1 | Eng1 |
| Schedule cron integration | 2 | Eng1 |
| File watcher implementation | 2 | Eng2 |
| Database poll implementation | 2 | Eng2 |
| Manual trigger API | 1 | Eng2 |
| Input mapping (templating) | 1 | Eng1 |
| **Serve UI + Backend** | **2** | **UI + Eng1** |
| Testing + docs | 1 | Eng1 |
| **Total** | **12 weeks** | |

---

### Success Criteria for Serve UI

- ✅ View all triggers with status
- ✅ See last execution and next execution time
- ✅ Execute manual trigger from UI
- ✅ View execution history (paginated)
- ✅ View execution details (input mapping results, pipeline output)
- ✅ Enable/disable triggers
- ✅ Real-time updates of trigger status
- ✅ Export execution history
- ✅ Responsive design (mobile-friendly)

```
Trigger fires (schedule, file, database, manual)
  ↓
Evaluate input_mapping (e.g., {{ trigger.file_path }} → /data/inbox/doc.pdf)
  ↓
Queue execution: Engine.Queue(pipeline_name, input)
  ↓
Engine picks up from queue
  ↓
Run pipeline normally (agents use {{ input.* }} variables)
  ↓
On completion: apply trigger action (move file, mark DB row, etc.)
  ↓
Return to waiting state
  ↓
Trigger fires again (cycle repeats)
```

---

## signalbox.yaml Schema Extension

```yaml
project: my-project

# Existing config
runtimes:
  claude:
    type: claude

pipelines_dir: pipelines
triggers_file: triggers.yaml  # NEW: points to triggers config
state_dir: .signalbox
```

**New file: `triggers.yaml`**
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
    directory: /data/inbox
    pattern: "*.pdf"
    pipeline: process_pdf
    input_mapping:
      path: "{{ trigger.file_path }}"
      
  - id: pending_work
    type: database_poll
    query: "SELECT * FROM tasks WHERE status='pending'"
    pipeline: process_task
    input_mapping:
      task_id: "{{ trigger.id }}"
      
  - id: manual_review
    type: manual
    pipeline: content_review
    input_mapping:
      content: "{{ input.content }}"
```

---

## CLI Commands

```bash
# List active triggers
signalbox triggers list

# Trigger info
signalbox triggers show webhook

# Manual test webhook
signalbox triggers test webhook --payload '{"action":"push"}'

# View trigger executions
signalbox executions --trigger webhook
```

---

## Testing Strategy

**Unit Tests** (40%):
- Cron parsing
- Glob pattern matching
- Signature verification
- Payload mapping

**Integration Tests** (40%):
- Webhook POST → execution queued
- Schedule fired → execution at correct time
- File added to directory → execution queued
- DB poll → new rows queued
- Duplicate prevention

**E2E Tests** (20%):
- Full pipeline from trigger to completion
- Trigger action execution (move file, mark DB)

---

## Rollout Plan

### Phase 1 (Weeks 1-8)
- **Week 1-2**: Webhook trigger
- **Week 3-4**: Schedule trigger
- **Week 5-6**: File watcher trigger
- **Week 7-8**: Database poll trigger

### Phase 2 (Optional)
- Kafka trigger
- Other message queue systems

---

## Backward Compatibility

✅ **Fully backward compatible**:
- Triggers are optional (`enabled: false` by default)
- Existing CLI/manual triggers unchanged
- No schema breaking changes

---

## Metrics & Monitoring

Track per-trigger:
- Executions queued
- Executions completed
- Average execution time
- Failure rate
- Last execution time

---

## Documentation

**User Docs**:
- Webhook trigger guide (GitHub, GitLab examples)
- Schedule trigger examples
- File watcher patterns
- Database poll integration

**Developer Docs**:
- Trigger interface design
- Adding new trigger type
- Testing triggers

---

## Effort Summary

| Trigger | Effort | Complexity | Priority |
|---------|--------|-----------|----------|
| Schedule | 2 weeks | Low | High |
| File watcher | 2 weeks | Medium | High |
| Database poll | 2 weeks | High | High |
| Manual API | 1 week | Low | High |
| Kafka | 2 weeks | High | Low (Phase 2) |
| **Total** | **9 weeks** | | |

**Recommended team**: 1-2 engineers working in parallel

---

**Status**: Planning  
**Assigned to**: TBD  
**Start date**: TBD  
**Deadline**: TBD
