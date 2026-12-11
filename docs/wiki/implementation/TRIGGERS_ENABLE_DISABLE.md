# Trigger Enable/Disable Feature

## Overview

SignalBox now provides UI buttons and API endpoints to enable and disable triggers without having to edit the YAML configuration file. This allows for quick operational control over trigger execution.

## User Interface

### Triggers Page

The **Triggers** page in the web UI now displays an enable/disable button for each trigger:

```
Trigger: "my-trigger" ✓ Active ● Enabled
Pipeline: example-pipeline
Type: Schedule

[Execute] [History] [Disable]
```

Each trigger card shows:
- **Trigger ID** and status pill (Active/Error/Inactive)
- **Enable/Disable indicator** showing the current state
- **Execute** button to run the trigger immediately
- **History** button to view past executions
- **Enable/Disable button** to toggle the trigger state

### Toggle Behavior

- If a trigger is **enabled**, the button shows **"Disable"**
- If a trigger is **disabled**, the button shows **"Enable"**
- Clicking either button immediately refreshes the trigger list
- Status indicator updates to show current enabled/disabled state

## API Endpoints

### Enable Trigger

```
POST /api/triggers/{id}/enable
```

Enables a trigger, allowing it to execute based on its conditions.

**Response:**
```json
{
  "id": "my-trigger",
  "enabled": true,
  "status": "enabled"
}
```

### Disable Trigger

```
POST /api/triggers/{id}/disable
```

Disables a trigger, preventing it from executing automatically.

**Response:**
```json
{
  "id": "my-trigger",
  "enabled": false,
  "status": "disabled"
}
```

### Get Trigger Status

```
GET /api/triggers/{id}
```

Returns trigger details including the `enabled` field:

```json
{
  "id": "my-trigger",
  "type": "schedule",
  "pipeline": "example-pipeline",
  "enabled": true,
  "status": "active"
}
```

### List All Triggers

```
GET /api/triggers
```

Returns all triggers with their enabled status:

```json
{
  "triggers": [
    {
      "id": "schedule-trigger",
      "type": "schedule",
      "pipeline": "daily-job",
      "enabled": true,
      "status": "active"
    },
    {
      "id": "file-watcher",
      "type": "watch_directory",
      "pipeline": "process-uploads",
      "enabled": false,
      "status": "inactive"
    }
  ],
  "count": 2
}
```

## Programmatic Usage

### Enable a trigger via curl

```bash
curl -X POST http://localhost:8484/api/triggers/my-trigger/enable
```

### Disable a trigger via curl

```bash
curl -X POST http://localhost:8484/api/triggers/my-trigger/disable
```

### Check trigger status via curl

```bash
curl http://localhost:8484/api/triggers/my-trigger | jq '.enabled'
```

## Implementation Details

### Backend

**Changes to `internal/triggers/manager.go`:**
- Added `SetTriggerEnabled(triggerID string, enabled bool)` method
- Added `GetTriggerEnabled(triggerID string)` method
- Methods use in-memory state; changes persist only during the session

**Changes to `internal/server/server.go`:**
- Added `handleEnableTrigger()` handler
- Added `handleDisableTrigger()` handler
- Updated `handleGetTriggers()` to include `enabled` field in response

**New API routes:**
```go
mux.HandleFunc("POST /api/triggers/{id}/enable", s.handleEnableTrigger)
mux.HandleFunc("POST /api/triggers/{id}/disable", s.handleDisableTrigger)
```

### Frontend

**Changes to `internal/server/ui/index.html`:**
- Added enable/disable indicator pill to trigger cards
- Added toggle button to each trigger
- Added event listener for `data-trigger-toggle` buttons
- Automatically refreshes trigger list after toggling state

## Behavior Notes

1. **In-Memory State**: Enable/disable changes are stored in memory only. They do **not** persist to `triggers.yaml`.

2. **Session Persistence**: The enabled/disabled state persists for the duration of the SignalBox server session. When the server restarts, all triggers revert to their configured state in `triggers.yaml`.

3. **Execution Prevention**: Disabled triggers will not execute automatically based on their conditions (schedule, file watch, database poll, etc.).

4. **Manual Execution**: The **Execute** button still works for disabled triggers. This allows manual testing without permanently enabling a trigger.

5. **State on Reload**: If you reload the triggers file (via the **Reload** button), all enable/disable changes are lost and the configuration is reloaded from `triggers.yaml`.

## Use Cases

### Maintenance Windows

Disable triggers during maintenance:
```bash
# Temporarily disable file watcher
curl -X POST http://localhost:8484/api/triggers/file-watcher/disable

# Perform maintenance...

# Re-enable when done
curl -X POST http://localhost:8484/api/triggers/file-watcher/enable
```

### Operational Control

Quickly pause problematic triggers:
- If a trigger is causing issues, disable it from the UI
- Manually execute it to test
- Re-enable when the issue is resolved

### A/B Testing

Enable/disable triggers to control which pipelines execute:
- Run different variations of a workflow
- Compare results without code changes

## Related Documentation

- [Triggers Architecture](../architecture/TRIGGERS.md)
- [Triggers UI Specification](TRIGGERS_UI_SPEC.md)
- [Triggers UI Integration](TRIGGERS_UI_INTEGRATION.md)

## Future Enhancements

Potential improvements to this feature:

1. **Persistent Enable/Disable**: Save enable/disable state to `triggers.yaml`
2. **Scheduled Enable/Disable**: Set automatic enable/disable at specific times
3. **Trigger History**: View which triggers were enabled/disabled and when
4. **Bulk Operations**: Enable/disable multiple triggers at once
5. **Conditional Logic**: Enable triggers based on conditions (e.g., "only after 9 AM")
