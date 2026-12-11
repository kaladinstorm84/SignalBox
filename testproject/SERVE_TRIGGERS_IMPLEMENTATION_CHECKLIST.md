# Implementation Checklist: Triggers UI in Serve App

## Overview

The `serve` app needs a complete UI for managing triggers. This checklist covers all required pages, components, and API endpoints.

---

## UI Pages to Implement

### ✓ 1. Triggers Dashboard (`/triggers`)

**Purpose**: Central hub for all triggers

**Components**:
- [ ] Filter bar (by type, status, search)
- [ ] Trigger cards/list view
- [ ] Status badge (🟢 Active, 🟡 Inactive, 🔴 Error)
- [ ] Next execution time (for schedules)
- [ ] Last execution info (time, status, duration)
- [ ] Action buttons (Run Now, Edit, View History, Disable)
- [ ] "New Trigger" button

**Data to Display**:
```
- Trigger ID, Type, Pipeline
- Status (Active/Inactive/Error)
- Next run time (schedules only)
- Last run: time, status, duration
```

**API Endpoints**:
- `GET /api/triggers` - List all triggers

---

### ✓ 2. Trigger Details Page (`/triggers/:id`)

**Purpose**: View complete trigger configuration and manual execute

**Sections**:
- [ ] Configuration panel
  - Display trigger config (YAML)
  - Input mapping template
  - Status & actions (Edit, Delete, Disable)
  
- [ ] Execute Now section
  - If schedule/file/DB: just a button
  - If manual: form to input payload
  
- [ ] Recent Executions section
  - Last 5-10 executions
  - [View All] link

**Data to Display**:
```
Configuration:
- Trigger ID, Type, Pipeline
- Type-specific config (cron, directory, query, etc.)
- Input mapping (key: value pairs)
- Status

Executions:
- Exec ID, Date, Status, Duration
- Input values used
```

**API Endpoints**:
- `GET /api/triggers/:id` - Get trigger details
- `POST /api/triggers/:id/run` - Execute manually

---

### ✓ 3. Execution History Page (`/triggers/:id/executions`)

**Purpose**: Paginated execution history with filtering

**Features**:
- [ ] Filter bar (date range, status)
- [ ] Paginated table (50 per page)
- [ ] Columns: Exec ID, Date, Time, Status, Duration, [View]
- [ ] Export options (CSV, JSON)
- [ ] Click row → see details

**Data to Display**:
```
Per Execution:
- Execution ID
- Date & Time
- Status (Success/Failed)
- Duration
- Input (preview)
```

**API Endpoints**:
- `GET /api/triggers/:id/executions?page=1&limit=50` - List executions
- Optionally: `GET /api/triggers/:id/executions?date_range=7days&status=success`

---

### ✓ 4. Execution Detail Page (`/triggers/:id/executions/:exec_id`)

**Purpose**: Full execution details

**Sections**:
- [ ] Execution Summary
  - Trigger ID, Pipeline, Status, Timing
  
- [ ] Input (from mapping)
  - Show JSON/key-value
  - Show mapping template
  
- [ ] Pipeline Execution
  - Agent graph/flow
  - Each agent's status & duration
  
- [ ] Tabs
  - Logs (full text logs)
  - Agent Outputs (each agent's output)
  
- [ ] Actions
  - [Re-run], [Download Logs], [Copy Exec ID]

**Data to Display**:
```
Summary:
- Execution ID, Trigger, Pipeline
- Status, Start/End times, Duration

Input:
- Key-value pairs from trigger mapping

Pipeline:
- Agent execution times
- Status (success/failed)
- DAG graph

Logs:
- Full execution logs (streamed or paginated)
```

**API Endpoints**:
- `GET /api/triggers/:id/executions/:exec_id` - Get execution details
- `GET /api/triggers/:id/executions/:exec_id/logs` - Get logs (optional separate endpoint)

---

### ✓ 5. Manual Trigger Executor (`/triggers/:id/run`) [IF TYPE = MANUAL]

**Purpose**: Form to execute manual trigger from UI

**Features**:
- [ ] Display input mapping template
- [ ] Dynamic form fields (based on input_mapping)
- [ ] Example values per field
- [ ] [Execute] button
- [ ] Result display (Execution ID, status)
- [ ] [View Execution] link after execution

**Data to Display**:
```
Per Input Field:
- Field name
- Description (from mapping)
- Example value
- Input type (text, number, json, etc.)
```

**API Endpoints**:
- `POST /api/triggers/:id/run` - Execute with payload

---

## Backend API Specification

### GET /api/triggers
List all triggers with current status

```json
{
  "triggers": [
    {
      "id": "morning_review",
      "type": "schedule",
      "pipeline": "content_review",
      "status": "active",
      "last_execution": {
        "time": "2026-12-08T09:00:00Z",
        "status": "success",
        "duration": 2.3
      },
      "next_execution": "2026-12-09T09:00:00Z"
    }
  ]
}
```

### GET /api/triggers/:id
Get complete trigger configuration

```json
{
  "id": "morning_review",
  "type": "schedule",
  "pipeline": "content_review",
  "status": "active",
  "config": {
    "cron": "0 9 * * MON-FRI",
    "timezone": "America/New_York"
  },
  "input_mapping": {
    "source": "scheduled",
    "batch_id": "morning_batch",
    "max_items": 20
  },
  "last_execution": {
    "time": "2026-12-08T09:00:00Z",
    "status": "success",
    "duration": 2.3
  }
}
```

### POST /api/triggers/:id/run
Execute a trigger (queue execution)

**Request**:
```json
{
  "payload": {
    "submission_id": "sub-123",
    "content": "Review this"
  }
}
```

**Response**:
```json
{
  "execution_id": "exec-manual-001",
  "status": "queued",
  "queued_at": "2026-12-08T13:45:30Z"
}
```

### GET /api/triggers/:id/executions
List executions for a trigger (paginated)

**Query Parameters**:
- `page` (default 1)
- `limit` (default 50)
- `date_range` (optional: "7days", "30days", "all")
- `status` (optional: "success", "failed", "all")

**Response**:
```json
{
  "executions": [
    {
      "id": "exec-morning-001",
      "trigger_id": "morning_review",
      "status": "success",
      "started_at": "2026-12-08T09:00:00Z",
      "ended_at": "2026-12-08T09:00:02.3Z",
      "duration": 2.3,
      "input": {
        "source": "scheduled",
        "batch_id": "morning_batch"
      }
    }
  ],
  "total": 150,
  "page": 1,
  "per_page": 50,
  "total_pages": 3
}
```

### GET /api/triggers/:id/executions/:exec_id
Get complete execution details

```json
{
  "id": "exec-morning-001",
  "trigger_id": "morning_review",
  "trigger_type": "schedule",
  "pipeline_id": "content_review",
  "status": "success",
  "started_at": "2026-12-08T09:00:00Z",
  "ended_at": "2026-12-08T09:00:02.3Z",
  "duration": 2.3,
  "input": {
    "source": "scheduled",
    "batch_id": "morning_batch",
    "max_items": 20
  },
  "pipeline_execution": {
    "agents": [
      {
        "id": "analyze_content",
        "status": "success",
        "duration": 1.1,
        "output": {
          "quality_score": 8.5,
          "issues": "Minor formatting"
        }
      },
      {
        "id": "make_decision",
        "status": "success",
        "duration": 0.8,
        "output": {
          "decision": "Approved",
          "reason": "Good quality"
        }
      }
    ]
  }
}
```

### GET /api/triggers/:id/executions/:exec_id/logs
Get execution logs (optional separate endpoint)

```json
{
  "logs": [
    "[09:00:00] Starting execution exec-morning-001",
    "[09:00:00] Loading trigger: morning_review",
    "[09:00:00] Loaded pipeline: content_review",
    "[09:00:00] Starting agent: analyze_content",
    "[09:00:01] Agent analyze_content completed",
    "[09:00:01] Starting agent: make_decision",
    "[09:00:02] Agent make_decision completed",
    "[09:00:02] Execution completed successfully"
  ]
}
```

### PUT /api/triggers/:id
Update trigger configuration

```json
{
  "config": {
    "cron": "0 10 * * *"  // Change time
  },
  "input_mapping": {
    "source": "scheduled",
    "batch_id": "new_batch_id"
  }
}
```

### DELETE /api/triggers/:id
Disable/delete a trigger

```json
{
  "status": "deleted"
}
```

---

## React Components to Create

### Pages
- [ ] `TriggersPage.jsx` - Dashboard
- [ ] `TriggerDetailPage.jsx` - Trigger details
- [ ] `ExecutionHistoryPage.jsx` - Paginated history
- [ ] `ExecutionDetailPage.jsx` - Full execution info
- [ ] `ManualTriggerExecutorPage.jsx` - Manual execution form

### Components
- [ ] `TriggerCard.jsx` - Card for single trigger
- [ ] `TriggersList.jsx` - List of triggers
- [ ] `TriggerStatusBadge.jsx` - Status indicator
- [ ] `FilterBar.jsx` - Date range, status filters
- [ ] `ExecutionTable.jsx` - Paginated execution table
- [ ] `ExecutionDetail.jsx` - Full execution modal
- [ ] `InputMappingForm.jsx` - Dynamic form from mapping
- [ ] `PipelineGraph.jsx` - Agent execution graph
- [ ] `LogViewer.jsx` - Scrollable log display
- [ ] `Pagination.jsx` - Page navigation

---

## Routes to Add (Backend)

```go
// internal/serve/routes/triggers.go

router.GET("/api/triggers", handlers.ListTriggers)
router.GET("/api/triggers/:id", handlers.GetTrigger)
router.POST("/api/triggers/:id/run", handlers.ExecuteTrigger)
router.GET("/api/triggers/:id/executions", handlers.ListExecutions)
router.GET("/api/triggers/:id/executions/:exec_id", handlers.GetExecution)
router.GET("/api/triggers/:id/executions/:exec_id/logs", handlers.GetLogs)
router.PUT("/api/triggers/:id", handlers.UpdateTrigger)
router.DELETE("/api/triggers/:id", handlers.DeleteTrigger)
```

---

## Styling & Theming

- [ ] Follow existing SignalBox theme
- [ ] Dark mode support
- [ ] Mobile responsive
- [ ] Status colors: 🟢 (success), 🟡 (pending), 🔴 (error)
- [ ] Monospace font for IDs, timestamps, JSON

---

## Performance Optimizations

- [ ] Paginate execution history (50 per page)
- [ ] Lazy load logs (fetch on demand)
- [ ] Cache trigger configs (TTL: 30 seconds)
- [ ] Debounce search inputs (300ms)
- [ ] WebSocket for real-time status (optional)

---

## Testing

### Unit Tests
- [ ] API handlers (list, get, run, delete)
- [ ] React components (render, state, events)
- [ ] Input validation
- [ ] Error handling

### Integration Tests
- [ ] Trigger execution flow
- [ ] Execution history retrieval
- [ ] Pagination
- [ ] Filtering

### E2E Tests (Cypress/Playwright)
- [ ] Dashboard loads
- [ ] Can execute trigger
- [ ] Can view execution details
- [ ] Can filter history
- [ ] Manual form works

---

## Implementation Priority

**Phase 1 (MVP)**:
1. [ ] Dashboard (`/triggers`)
2. [ ] Trigger details (`/triggers/:id`)
3. [ ] Execution history (`/triggers/:id/executions`)
4. [ ] Basic API endpoints

**Phase 2 (Polish)**:
1. [ ] Execution details (`/triggers/:id/executions/:exec_id`)
2. [ ] Manual executor form
3. [ ] Logs viewer
4. [ ] Edit/delete triggers UI

**Phase 3 (Advanced)**:
1. [ ] WebSocket real-time updates
2. [ ] Export history (CSV, JSON)
3. [ ] Trigger creation UI
4. [ ] Performance optimizations

---

## Effort Estimation

| Task | Hours | Owner |
|------|-------|-------|
| Pages & routing | 16 | Frontend |
| API handlers | 16 | Backend |
| Components | 20 | Frontend |
| Testing | 20 | QA |
| **Total** | **72 hours** | 2 weeks |

---

## Definition of Done

- [ ] All pages render correctly
- [ ] All API endpoints functional
- [ ] Mobile responsive
- [ ] 90%+ test coverage
- [ ] Error handling (network, validation)
- [ ] Loading states
- [ ] Empty states
- [ ] Real-time updates (if WebSocket)
- [ ] Documentation (API, UI)
- [ ] Code review passed

---

**Version**: 1.0  
**Status**: Specification  
**Next**: Implementation
