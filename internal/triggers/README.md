# Trigger Runners Implementation

This document describes the trigger runners that execute scheduled, file-watched, and database-polled triggers in SignalBox.

## Overview

The trigger system is composed of:

1. **Manager** (`manager.go`) - Central orchestrator that loads triggers, queues executions, and records results
2. **Loader** (`loader.go`) - YAML parser for `triggers.yaml` configuration files
3. **Evaluator** (`evaluator.go`) - Template expression processor for input mappings (e.g., `{{ trigger.field }}`)
4. **Runners** - Specialized components that execute different trigger types:
   - **ScheduleRunner** (`schedule.go`) - Cron-based scheduling using robfig/cron/v3
   - **FileWatcherRunner** (`file_watcher.go`) - Directory polling for file changes
   - **DatabasePollRunner** (`database_poll.go`) - SQL query polling with row tracking
5. **Orchestrator** (`orchestrator.go`) - Manages all runners and processes execution queue

## Trigger YAML Format

Triggers are defined in a `triggers.yaml` file with the following structure:

```yaml
triggers:
  - id: daily-report
    type: schedule
    pipeline: generate_report
    cron: "0 9 * * *"
    timezone: America/New_York
    input_mapping:
      report_date: "{{ now }}"
      
  - id: pdf-processor
    type: watch_directory
    pipeline: process_pdf
    directory: /uploads
    pattern: "*.pdf"
    poll_interval: 5
    action: move
    action_dir: /processed
    input_mapping:
      filename: "{{ trigger.file_name }}"
      filepath: "{{ trigger.file_path }}"
      
  - id: invoice-sync
    type: database_poll
    pipeline: sync_invoices
    database: /data/app.db
    query: "SELECT id, customer_id, amount FROM invoices WHERE status = 'pending' LIMIT 10"
    poll_interval: 60
    mark_processed: true
    update_query: "UPDATE invoices SET status = 'processed' WHERE id = ?"
    input_mapping:
      invoice_id: "{{ trigger.id }}"
      customer_id: "{{ trigger.customer_id }}"
      amount: "{{ trigger.amount }}"
      
  - id: manual-trigger
    type: manual
    pipeline: on_demand_job
    input_mapping:
      user_input: "{{ input.data }}"
```

### Trigger Fields

- **id**: Unique trigger identifier
- **type**: `schedule`, `watch_directory`, `database_poll`, or `manual`
- **pipeline**: Name of the pipeline to execute
- **input_mapping**: Template expressions that map trigger data to pipeline inputs
- **enabled**: Enable or disable the trigger (default: true if omitted)
  - Set to `false` to temporarily disable without removing configuration
  - Useful for testing or pausing automation without deleting the trigger
  - Example: `enabled: false`

### Type-Specific Configuration

**Schedule Triggers:**
- `cron`: Cron expression (standard 5-field format)
- `timezone`: IANA timezone (default: UTC)

**File Watcher Triggers:**
- `directory`: Path to watch
- `pattern`: Glob pattern (e.g., `*.pdf`, `*.{csv,xlsx}`)
- `poll_interval`: Poll frequency in seconds
- `action`: Post-process action: `none`, `move`, or `delete`
- `action_dir`: Destination directory for `move` action

**Database Poll Triggers:**
- `database`: Path to SQLite database
- `query`: SQL query to fetch new rows
- `poll_interval`: Poll frequency in seconds
- `mark_processed`: Whether to mark processed rows (default: false)
- `update_query`: SQL update query to mark rows as processed
- `max_rows_per_poll`: Maximum rows to process per poll (default: 10)

**Manual Triggers:**
- No type-specific config required
- Triggered via HTTP POST to `/triggers/{id}/execute`

## Input Mapping Template Expressions

Input mappings use template expressions to transform trigger data into pipeline inputs:

```yaml
input_mapping:
  field_name: "{{ source.field_path }}"
```

### Template Sources

| Prefix | Description | Example |
|--------|-------------|---------|
| `trigger.*` | Data from the trigger event | `{{ trigger.file_name }}` |
| `input.*` | User-provided data (manual triggers) | `{{ input.user_id }}` |
| `now` | Current timestamp (RFC3339) | `{{ now }}` |
| `uuid` | Generated UUID | `{{ uuid }}` |

### Nested Field Access

Use dot notation for nested objects:

```yaml
input_mapping:
  customer_name: "{{ trigger.customer.name }}"
```

## Trigger Conditions

Conditions allow you to filter trigger events based on data values. When a condition is set, the pipeline only executes if the condition evaluates to true.

### Condition Syntax

Conditions use a simple `field operator value` format:

```yaml
triggers:
  - id: order-processor
    type: database_poll
    pipeline: process_orders
    database: ./data/app.db
    query: "SELECT id, amount FROM orders LIMIT 10"
    condition: "amount > 100"  # Only fire for orders over $100
    poll_interval: 60
    input_mapping:
      order_id: "{{ trigger.id }}"
      amount: "{{ trigger.amount }}"
```

### Supported Operators

| Operator | Usage | Example |
|----------|-------|---------|
| `==` | Equal to | `status == 'active'` |
| `!=` | Not equal to | `status != 'completed'` |
| `>` | Greater than (numeric) | `amount > 1000` |
| `<` | Less than (numeric) | `retries < 3` |
| `>=` | Greater or equal (numeric) | `priority >= 5` |
| `<=` | Less or equal (numeric) | `attempts <= 10` |

### Condition Examples

**Numeric Comparisons:**
```yaml
condition: "count > 0"           # Non-zero counts only
condition: "amount >= 1000"      # Large amounts
condition: "retries < 5"         # Failed items with retry budget
```

**String Comparisons:**
```yaml
condition: "status == 'pending'"      # Specific status
condition: "status != 'completed'"    # Exclude completed items
condition: "priority == 'high'"       # High priority only
```

**API Response Filtering:**
```yaml
- id: api-monitor
  type: api_poll
  pipeline: handle-failures
  url: "http://localhost:8080/api/status"
  json_path: "items"
  condition: "status != 'success'"
```

**Database Row Filtering:**
```yaml
- id: bulk-processor
  type: database_poll
  pipeline: process-items
  database: ./data.db
  query: "SELECT id, value FROM items LIMIT 100"
  condition: "value > 500"
```

### Condition Evaluation

- **Missing Fields**: If a field referenced in the condition doesn't exist in trigger data:
  - `==` returns false (field doesn't match)
  - `!=` returns true (field is different from value)
  - Numeric operators return false

- **Empty Conditions**: Triggers without a condition field always execute

- **Quoted Strings**: Use single or double quotes for string values:
  ```yaml
  condition: "status == 'active'"   # single quotes
  condition: "status == \"active\"" # double quotes
  ```

- **Type Coercion**: Numeric values are automatically converted:
  ```yaml
  condition: "amount > 100"    # Works with numeric types
  condition: "count == 5"      # Converts strings to numbers if possible
  ```

### Use Cases

**High-Value Order Processing:**
```yaml
- id: order-processor
  type: database_poll
  condition: "total > 5000"  # Only process high-value orders
```

**Failure Monitoring:**
```yaml
- id: api-monitor
  type: api_poll
  condition: "status != 'success'"  # Alert on failures only
```

**Selective File Processing:**
```yaml
- id: file-processor
  type: watch_directory
  # Note: Conditions not currently supported for file watchers
  # but can be implemented in pipeline logic
```

## Trigger Enable/Disable

Triggers can be temporarily disabled without removing their configuration from the YAML file.

### Disabling a Trigger

```yaml
- id: hourly-sync
  type: schedule
  pipeline: sync-job
  cron: "0 * * * *"
  enabled: false  # Trigger is disabled
  input_mapping:
    sync_id: "{{ uuid }}"
```

### How It Works

- **Enabled** (default when omitted): Trigger fires normally according to its configuration
- **Disabled** (enabled: false): Trigger is loaded but never fires
  - Polling still runs (to track state)
  - Fire conditions are checked
  - **But execution is skipped**

### Use Cases

**Testing:**
```yaml
- id: test-trigger
  type: schedule
  pipeline: test-job
  enabled: false  # Disabled during development
  cron: "0 * * * *"
```

**Pausing Automation:**
```yaml
- id: production-sync
  type: api_poll
  pipeline: sync-data
  enabled: false  # Temporarily paused
  url: "http://api.example.com/data"
  poll_interval: 60
```

**Maintenance:**
```yaml
- id: backup-job
  type: schedule
  pipeline: backup
  enabled: false  # Disabled during maintenance window
  cron: "0 2 * * *"
```

### Runtime Status

Triggers have three runtime statuses (not in YAML):

| Status | Meaning | Behavior |
|--------|---------|----------|
| `active` | Trigger is running normally | Fires based on configuration |
| `inactive` | Trigger is disabled or stopped | Never fires |
| `error` | Last execution failed | Fires but was unable to queue execution |

## Runners

### ScheduleRunner

Manages cron-based triggers using the `robfig/cron/v3` library.

**Lifecycle:**
1. Creates a cron scheduler with the trigger's timezone
2. Registers each schedule trigger with its cron expression
3. Calculates and stores the next execution time
4. Fires triggers when the cron schedule matches

**Features:**
- Timezone support per trigger
- Dynamic enable/disable of triggers
- Next execution time calculation
- Automatic status updates

**Example Usage:**
```go
runner, err := NewScheduleRunner(manager)
runner.Start()
defer runner.Stop()

// Update a trigger's schedule
runner.UpdateTrigger("daily-report", &ScheduleConfig{
    Cron: "0 10 * * *",
    Timezone: "UTC",
})
```

### FileWatcherRunner

Polls a directory for new or modified files matching a pattern.

**Lifecycle:**
1. For each file watcher trigger, creates a file tracker with seen files
2. Polls the directory at the specified interval
3. Detects new/modified files by comparing modification times
4. Fires trigger with file information
5. Optionally moves, deletes, or leaves the file

**Features:**
- Glob pattern matching
- Tracks seen files to prevent duplicates
- Post-processing actions (move, delete)
- File metadata passed to pipeline (name, path, timestamp)

**Example Trigger Data:**
```go
{
  "file_name": "invoice_2024.pdf",
  "file_path": "/uploads/invoice_2024.pdf",
  "timestamp": 1733686800,
}
```

### DatabasePollRunner

Executes SQL queries and fires triggers for new/unprocessed rows.

**Lifecycle:**
1. Opens connection to the database
2. Periodically executes the configured query
3. For each row, fires a trigger with column values
4. Optionally marks rows as processed using the update query
5. Tracks processed rows to avoid re-processing

**Features:**
- SQLite support (extensible to other databases)
- Configurable row limit per poll (prevents flooding)
- Mark-as-processed workflow
- Row data passed as map to pipeline

**Example Trigger Data:**
```go
{
  "id": "INV-123",
  "customer_id": 456,
  "amount": 1000.00,
  "status": "pending",
}
```

### Orchestrator

Manages all runners and coordinates execution flow.

**Responsibilities:**
- Initializes all runner types
- Starts/stops runners in coordinated manner
- Consumes execution queue and records results
- Provides unified status reporting

**Example Usage:**
```go
orch, err := NewOrchestrator(manager)
orch.Start()

// Get status
status := orch.Status()
// {
//   "schedule": "running",
//   "file_watcher": "running",
//   "database_poll": "running",
//   "total_triggers": 10,
//   "active_triggers": 8,
// }

orch.Stop()
```

## Execution Flow

1. **Trigger Fires**: Runner detects trigger condition (cron time, file detected, row found, etc.)
2. **Gather Data**: Runner creates trigger data map with event details
3. **Evaluate Mapping**: Manager evaluates input_mapping templates to create pipeline input
4. **Queue Execution**: Manager queues a TriggerExecution with status "queued"
5. **Record Results**: Engine executes pipeline and records final status
6. **Update Trigger**: Manager updates trigger's LastExecution and Status

## Error Handling

Errors are captured at multiple levels:

- **Parsing Errors**: YAML errors during loader.Load() return early
- **Trigger Errors**: Invalid trigger configs are skipped with error logged
- **Execution Errors**: Input mapping failures set execution status to "failed"
- **Status Tracking**: Triggers enter "error" status if execution fails

## Testing

Run the test suite:

```bash
go test -v ./internal/triggers/... -timeout 15s
```

Tests cover:
- YAML parsing with various trigger types
- Schedule runner cron calculations
- File watcher detection and tracking
- Input mapping template evaluation
- Manual trigger execution
- Orchestrator lifecycle

## Configuration Notes

- **Polling Intervals**: Shorter intervals increase responsiveness but consume more resources
- **Mark Processed**: For database polls, ensure the update_query works correctly to avoid re-processing
- **File Patterns**: Use glob patterns supported by filepath.Match
- **Timezones**: Use IANA timezone names (e.g., "America/New_York", "Europe/London")
- **Cron Expressions**: Follow standard 5-field format: `minute hour day month day-of-week`

## Future Enhancements

- Kafka trigger support (Phase 2)
- Webhook triggers (Phase 2, security-gated to localhost only)
- Trigger execution persistence (database storage)
- Trigger history with filtering and search
- Dynamic trigger updates without restart
- Trigger rate limiting and backpressure
- Complex conditions (AND/OR logic, nested field comparisons)
