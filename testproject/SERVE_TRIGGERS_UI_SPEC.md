# Serve App: Triggers UI Mockups & Specification

## Overview

The SignalBox `serve` application needs a complete triggers management interface. This document provides UI mockups and implementation specifications.

---

## 1. Triggers Dashboard (`/triggers`)

### Purpose
Central hub for managing all triggers. Quick overview of trigger status, next execution time, and recent results.

### Mockup

```
╔═══════════════════════════════════════════════════════════════════════╗
║ SignalBox: Triggers Dashboard                                 ⚙️  👤   ║
╠═══════════════════════════════════════════════════════════════════════╣
║                                                                       ║
║  Triggers                                                             ║
║                                                                       ║
║  Filter: [All Triggers ▼]  [Active ▼]  [Search...]                  ║
║                                                                       ║
║  ┌────────────────────────────────────────────────────────────────┐  ║
║  │ ID: morning_review                                   [⋮] [Edit]│  ║
║  │ Type: Schedule  │  Pipeline: content_review                    │  ║
║  │ Status: 🟢 Active                                              │  ║
║  │ Next Run: Today at 9:00 AM  (5 hours 30 minutes)              │  ║
║  │ Last Run: Today at 9:00 AM  ✓ Success (2.3 seconds)           │  ║
║  │ [Run Now] [View History] [View Details] [Disable]             │  ║
║  └────────────────────────────────────────────────────────────────┘  ║
║                                                                       ║
║  ┌────────────────────────────────────────────────────────────────┐  ║
║  │ ID: pdf_upload_watcher                             [⋮] [Edit]│  ║
║  │ Type: File Watcher  │  Pipeline: process_pdf                  │  ║
║  │ Status: 🟢 Active                                              │  ║
║  │ Watching: ./uploads (*.pdf) every 60 seconds                  │  ║
║  │ Last Run: 15 minutes ago  ✓ Success (1.2 seconds)             │  ║
║  │ [Run Now] [View History] [View Details] [Disable]             │  ║
║  └────────────────────────────────────────────────────────────────┘  ║
║                                                                       ║
║  ┌────────────────────────────────────────────────────────────────┐  ║
║  │ ID: pending_tasks                                  [⋮] [Edit]│  ║
║  │ Type: Database Poll  │  Pipeline: process_task                │  ║
║  │ Status: 🟢 Active                                              │  ║
║  │ Query: SELECT * FROM tasks WHERE status='pending'  (5 min)   │  ║
║  │ Last Run: 2 minutes ago  ✓ Success (0.8 seconds)              │  ║
║  │ [Run Now] [View History] [View Details] [Disable]             │  ║
║  └────────────────────────────────────────────────────────────────┘  ║
║                                                                       ║
║  ┌────────────────────────────────────────────────────────────────┐  ║
║  │ ID: manual_review                                  [⋮] [Edit]│  ║
║  │ Type: Manual  │  Pipeline: content_review                     │  ║
║  │ Status: 🟢 Active                                              │  ║
║  │ Endpoint: POST 127.0.0.1:8080/triggers/manual_review          │  ║
║  │ Last Run: 1 hour ago  ✓ Success (1.5 seconds)                │  ║
║  │ [Run Now] [View History] [View Details] [Disable]             │  ║
║  └────────────────────────────────────────────────────────────────┘  ║
║                                                                       ║
║                                                                       ║
║                           [+ New Trigger]                            ║
║                                                                       ║
╚═══════════════════════════════════════════════════════════════════════╝
```

### Key Elements

| Element | Description |
|---------|-------------|
| Filter Bar | Filter by: All, Active, Inactive, Error. Search by ID or pipeline name |
| Trigger Card | Shows trigger info, status, next/last execution |
| Status Badge | 🟢 Active, 🟡 Inactive, 🔴 Error |
| Action Buttons | Run Now, View History, View Details, Edit, Disable |
| New Trigger | Link to create new trigger (opens form) |

### React Component Structure

```jsx
function TriggersPage() {
  const [triggers, setTriggers] = useState([]);
  const [filter, setFilter] = useState('all');
  const [search, setSearch] = useState('');

  return (
    <Layout>
      <div className="triggers-page">
        <h1>Triggers Dashboard</h1>
        
        <FilterBar 
          filter={filter} 
          setFilter={setFilter}
          search={search}
          setSearch={setSearch}
        />
        
        <div className="triggers-grid">
          {filteredTriggers.map(trigger => (
            <TriggerCard 
              key={trigger.id} 
              trigger={trigger}
              onRun={() => handleRun(trigger.id)}
              onEdit={() => navigate(`/triggers/${trigger.id}/edit`)}
              onViewHistory={() => navigate(`/triggers/${trigger.id}/executions`)}
            />
          ))}
        </div>
        
        <button onClick={() => navigate('/triggers/new')}>
          + New Trigger
        </button>
      </div>
    </Layout>
  );
}
```

---

## 2. Trigger Details Page (`/triggers/:id`)

### Purpose
View complete trigger configuration, execution history, and manually execute the trigger.

### Mockup

```
╔═══════════════════════════════════════════════════════════════════════╗
║ SignalBox: Trigger Detail - morning_review                   [⚙️]    ║
╠═══════════════════════════════════════════════════════════════════════╣
║                                                                       ║
║  ◄ Back to Triggers                                                  ║
║                                                                       ║
║  ┌─ Configuration ───────────────────────────────────────────────┐  ║
║  │                                                                │  ║
║  │ ID:          morning_review                                   │  ║
║  │ Type:        Schedule                                          │  ║
║  │ Pipeline:    content_review                                   │  ║
║  │ Status:      🟢 Active                                         │  ║
║  │ Cron:        0 9 * * MON-FRI                                 │  ║
║  │ Timezone:    America/New_York                                 │  ║
║  │                                                                │  ║
║  │ Input Mapping:                                                │  ║
║  │   source: "scheduled"                                         │  ║
║  │   batch_id: "morning_batch"                                   │  ║
║  │   max_items: 20                                               │  ║
║  │                                                                │  ║
║  │ [Edit Configuration] [Duplicate] [Delete] [Disable]          │  ║
║  └─────────────────────────────────────────────────────────────┘  ║
║                                                                       ║
║  ┌─ Execute Now ─────────────────────────────────────────────────┐  ║
║  │                                                                │  ║
║  │ No additional input needed for schedule triggers.             │  ║
║  │                                                                │  ║
║  │ [Execute Trigger Now]                                        │  ║
║  │                                                                │  ║
║  └─────────────────────────────────────────────────────────────┘  ║
║                                                                       ║
║  ┌─ Recent Executions ───────────────────────────────────────────┐  ║
║  │                                                                │  ║
║  │ Execution ID      Date        Status    Duration  Actions    │  ║
║  │ ─────────────────────────────────────────────────────────── │  ║
║  │ exec-morning-001  2026-12-08   ✓ OK     2.3s      [View]     │  ║
║  │ exec-morning-002  2026-12-07   ✓ OK     2.1s      [View]     │  ║
║  │ exec-morning-003  2026-12-06   ✓ OK     2.2s      [View]     │  ║
║  │ exec-morning-004  2026-12-05   ✗ ERROR  0.5s      [View]     │  ║
║  │                                                                │  ║
║  │ [View All History]                                           │  ║
║  └─────────────────────────────────────────────────────────────┘  ║
║                                                                       ║
╚═══════════════════════════════════════════════════════════════════════╝
```

### React Component

```jsx
function TriggerDetailPage({ triggerId }) {
  const [trigger, setTrigger] = useState(null);
  const [executions, setExecutions] = useState([]);

  useEffect(() => {
    // Load trigger details
    api.get(`/triggers/${triggerId}`)
      .then(setTrigger);
    
    // Load recent executions
    api.get(`/triggers/${triggerId}/executions?limit=5`)
      .then(setExecutions);
  }, [triggerId]);

  const handleExecute = async () => {
    const result = await api.post(`/triggers/${triggerId}/run`);
    // Redirect to execution detail
    navigate(`/triggers/${triggerId}/executions/${result.execution_id}`);
  };

  return (
    <Layout>
      <div className="trigger-detail">
        <h1>Trigger: {trigger?.id}</h1>
        
        <TriggerConfiguration trigger={trigger} />
        
        <ExecuteNowPanel 
          trigger={trigger}
          onExecute={handleExecute}
        />
        
        <ExecutionHistoryPanel 
          executions={executions}
          onViewAll={() => navigate(`/triggers/${triggerId}/executions`)}
        />
      </div>
    </Layout>
  );
}
```

---

## 3. Execution History Page (`/triggers/:id/executions`)

### Purpose
View full execution history with filtering, pagination, and detailed execution info.

### Mockup

```
╔═══════════════════════════════════════════════════════════════════════╗
║ SignalBox: Executions - morning_review                       [⚙️]    ║
╠═══════════════════════════════════════════════════════════════════════╣
║                                                                       ║
║  ◄ Back to Trigger                                                   ║
║                                                                       ║
║  Filters: [Date Range: Last 7 days ▼] [Status: All ▼] [Search...]   ║
║                                                                       ║
║  ┌────────────────────────────────────────────────────────────────┐  ║
║  │ Exec ID          Date        Time    Status  Duration  Input  │  ║
║  │ ────────────────────────────────────────────────────────────── │  ║
║  │ exec-morning-001 2026-12-08  09:00   ✓ OK    2.3s      [View] │  ║
║  │ exec-morning-002 2026-12-07  09:00   ✓ OK    2.1s      [View] │  ║
║  │ exec-morning-003 2026-12-06  09:00   ✓ OK    2.2s      [View] │  ║
║  │ exec-morning-004 2026-12-05  09:00   ✗ ERR   0.5s      [View] │  ║
║  │ exec-morning-005 2026-12-04  09:00   ✓ OK    2.0s      [View] │  ║
║  │ exec-morning-006 2026-12-03  09:00   ✓ OK    2.3s      [View] │  ║
║  │ exec-morning-007 2026-12-02  09:00   ✓ OK    2.1s      [View] │  ║
║  │                                                                │  ║
║  └────────────────────────────────────────────────────────────────┘  ║
║                                                                       ║
║  Pagination: [◄ Previous] [1] [2] [3] [4] [Next ►]                  ║
║                                                                       ║
║  [Download as CSV] [Download as JSON] [Export Logs]                 ║
║                                                                       ║
╚═══════════════════════════════════════════════════════════════════════╝
```

### React Component

```jsx
function ExecutionHistoryPage({ triggerId }) {
  const [executions, setExecutions] = useState([]);
  const [page, setPage] = useState(1);
  const [dateRange, setDateRange] = useState('7days');
  const [status, setStatus] = useState('all');

  useEffect(() => {
    api.get(`/triggers/${triggerId}/executions`, {
      page,
      date_range: dateRange,
      status
    }).then(setExecutions);
  }, [page, dateRange, status, triggerId]);

  return (
    <Layout>
      <div className="execution-history">
        <h1>Executions: {triggerId}</h1>
        
        <FilterBar 
          dateRange={dateRange}
          setDateRange={setDateRange}
          status={status}
          setStatus={setStatus}
        />
        
        <ExecutionTable 
          executions={executions}
          onViewExecution={(id) => navigate(`/triggers/${triggerId}/executions/${id}`)}
        />
        
        <Pagination 
          page={page}
          setPage={setPage}
          totalPages={Math.ceil(executions.total / 50)}
        />
        
        <ExportOptions triggerId={triggerId} />
      </div>
    </Layout>
  );
}
```

---

## 4. Execution Detail Page (`/triggers/:id/executions/:exec_id`)

### Purpose
View complete execution details: input, output, logs, and errors.

### Mockup

```
╔═══════════════════════════════════════════════════════════════════════╗
║ SignalBox: Execution - exec-morning-001                      [⚙️]    ║
╠═══════════════════════════════════════════════════════════════════════╣
║                                                                       ║
║  ◄ Back to Executions                                                ║
║                                                                       ║
║  ┌─ Execution Summary ───────────────────────────────────────────┐  ║
║  │                                                                │  ║
║  │ Execution ID: exec-morning-001                                │  ║
║  │ Trigger:      morning_review                                  │  ║
║  │ Pipeline:     content_review                                  │  ║
║  │ Status:       ✓ Success                                       │  ║
║  │ Started:      2026-12-08 09:00:00 UTC                         │  ║
║  │ Ended:        2026-12-08 09:00:02.3 UTC                       │  ║
║  │ Duration:     2.3 seconds                                     │  ║
║  │                                                                │  ║
║  └─────────────────────────────────────────────────────────────┘  ║
║                                                                       ║
║  ┌─ Input (from trigger mapping) ────────────────────────────────┐  ║
║  │                                                                │  ║
║  │ {                                                              │  ║
║  │   "source": "scheduled",                                       │  ║
║  │   "batch_id": "morning_batch",                                 │  ║
║  │   "max_items": 20                                              │  ║
║  │ }                                                              │  ║
║  │                                                                │  ║
║  └─────────────────────────────────────────────────────────────┘  ║
║                                                                       ║
║  ┌─ Pipeline Execution ──────────────────────────────────────────┐  ║
║  │                                                                │  ║
║  │   ┌──────────────┐      ┌──────────────┐     ┌──────────────┐ │  ║
║  │   │  analyze     │  ──> │   decide     │ ──> │  escalate    │ │  ║
║  │   │  content     │      │   if needed  │     │  if needed   │ │  ║
║  │   │              │      │              │     │              │ │  ║
║  │   │ ✓ OK (1.1s)  │      │ ✓ OK (0.8s)  │     │ ✓ OK (0.4s)  │ │  ║
║  │   └──────────────┘      └──────────────┘     └──────────────┘ │  ║
║  │                                                                │  ║
║  │ [View Agent Outputs] [View Logs]                             │  ║
║  │                                                                │  ║
║  └─────────────────────────────────────────────────────────────┘  ║
║                                                                       ║
║  ┌─ Actions ────────────────────────────────────────────────────┐  ║
║  │                                                                │  ║
║  │ [Re-run] [View Logs] [Download Logs] [Copy Exec ID]          │  ║
║  │                                                                │  ║
║  └─────────────────────────────────────────────────────────────┘  ║
║                                                                       ║
╚═══════════════════════════════════════════════════════════════════════╝
```

### React Component

```jsx
function ExecutionDetailPage({ triggerId, executionId }) {
  const [execution, setExecution] = useState(null);
  const [logs, setLogs] = useState(null);

  useEffect(() => {
    api.get(`/triggers/${triggerId}/executions/${executionId}`)
      .then(setExecution);
    
    api.get(`/triggers/${triggerId}/executions/${executionId}/logs`)
      .then(setLogs);
  }, [triggerId, executionId]);

  return (
    <Layout>
      <div className="execution-detail">
        <h1>Execution: {executionId}</h1>
        
        <ExecutionSummary execution={execution} />
        
        <ExecutionInput execution={execution} />
        
        <PipelineGraph execution={execution} />
        
        <Tabs>
          <Tab label="Logs">
            <LogViewer logs={logs} />
          </Tab>
          <Tab label="Agent Outputs">
            <AgentOutputs execution={execution} />
          </Tab>
        </Tabs>
        
        <Actions 
          execution={execution}
          onRerun={() => handleRerun(executionId)}
        />
      </div>
    </Layout>
  );
}
```

---

## 5. Manual Trigger Executor (`/triggers/:id/run`)

### Purpose
Execute a manual trigger from the UI with custom input.

### Mockup

```
╔═══════════════════════════════════════════════════════════════════════╗
║ SignalBox: Run Trigger - manual_review                       [⚙️]    ║
╠═══════════════════════════════════════════════════════════════════════╣
║                                                                       ║
║  ◄ Back to Trigger                                                   ║
║                                                                       ║
║  ┌─ Execute Trigger ─────────────────────────────────────────────┐  ║
║  │                                                                │  ║
║  │ Trigger:  manual_review                                       │  ║
║  │ Pipeline: content_review                                      │  ║
║  │ Type:     Manual                                              │  ║
║  │                                                                │  ║
║  │ Input Mapping Template:                                       │  ║
║  │   source: "manual"                                            │  ║
║  │   submission_id: "{{ input.submission_id }}"                 │  ║
║  │   content: "{{ input.content }}"                             │  ║
║  │   requester: "{{ input.requester }}"                         │  ║
║  │                                                                │  ║
║  │ Provide Input:                                                │  ║
║  │                                                                │  ║
║  │ submission_id: [________________________]                    │  ║
║  │               Example: "sub-12345"                           │  ║
║  │                                                                │  ║
║  │ content: [_____________________________]                     │  ║
║  │          [                              ]                     │  ║
║  │          [________________________]                           │  ║
║  │          Example: "Review this document carefully"           │  ║
║  │                                                                │  ║
║  │ requester: [________________________]                        │  ║
║  │            Example: "john@example.com"                      │  ║
║  │                                                                │  ║
║  │ [Execute] [Clear] [Cancel]                                  │  ║
║  │                                                                │  ║
║  └─────────────────────────────────────────────────────────────┘  ║
║                                                                       ║
║  ┌─ Result (after execution) ────────────────────────────────────┐  ║
║  │                                                                │  ║
║  │ Execution ID: exec-manual-001                                │  ║
║  │ Status: Queued                                                │  ║
║  │ Queued at: 2026-12-08 13:45:30 UTC                           │  ║
║  │                                                                │  ║
║  │ [View Execution] [Close]                                     │  ║
║  │                                                                │  ║
║  └─────────────────────────────────────────────────────────────┘  ║
║                                                                       ║
╚═══════════════════════════════════════════════════════════════════════╝
```

### React Component

```jsx
function ManualTriggerExecutorPage({ triggerId }) {
  const [trigger, setTrigger] = useState(null);
  const [input, setInput] = useState({});
  const [executing, setExecuting] = useState(false);
  const [result, setResult] = useState(null);

  useEffect(() => {
    api.get(`/triggers/${triggerId}`)
      .then(setTrigger);
  }, [triggerId]);

  const handleExecute = async (e) => {
    e.preventDefault();
    setExecuting(true);
    
    try {
      const response = await api.post(
        `/triggers/${triggerId}/run`,
        { payload: input }
      );
      setResult(response);
    } finally {
      setExecuting(false);
    }
  };

  return (
    <Layout>
      <div className="manual-executor">
        <h1>Execute: {triggerId}</h1>
        
        <form onSubmit={handleExecute}>
          <TriggerInfo trigger={trigger} />
          
          <InputMappingTemplate 
            trigger={trigger}
            input={input}
            setInput={setInput}
          />
          
          <div className="actions">
            <button type="submit" disabled={executing}>
              {executing ? 'Executing...' : 'Execute'}
            </button>
            <button type="reset">Clear</button>
            <button type="button" onClick={() => navigate(-1)}>
              Cancel
            </button>
          </div>
        </form>
        
        {result && (
          <ExecutionResult 
            result={result}
            onViewExecution={() => navigate(
              `/triggers/${triggerId}/executions/${result.execution_id}`
            )}
          />
        )}
      </div>
    </Layout>
  );
}
```

---

## Implementation Details

### Backend API Specification

#### GET /api/triggers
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

#### GET /api/triggers/:id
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
  }
}
```

#### POST /api/triggers/:id/run
```json
// Request
{
  "payload": {
    "submission_id": "sub-123",
    "content": "Review this"
  }
}

// Response
{
  "execution_id": "exec-manual-001",
  "status": "queued",
  "queued_at": "2026-12-08T13:45:30Z"
}
```

#### GET /api/triggers/:id/executions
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
  "per_page": 50
}
```

---

## Styling & Theme

- **Colors**: Follow existing SignalBox theme
- **Status**: 🟢 Green (success), 🟡 Yellow (pending), 🔴 Red (error)
- **Font**: Monospace for execution IDs, timestamps, JSON output
- **Layout**: Responsive grid for wide and narrow local desktop windows

---

## Performance Considerations

- Paginate execution history (50 per page)
- Lazy load logs (fetch on demand)
- WebSocket for real-time status updates
- Debounce search inputs (300ms)
- Cache trigger configs (30 seconds)

---

**Version**: 1.0  
**Status**: Specification  
**Next**: Implementation
