# Triggers UI Integration

## ✅ Menu Link Added

The **Triggers** menu item has been added to the SignalBox web interface navigation bar.

**Location:** Between "Watchers" and "Settings" in the left sidebar menu

## Implementation Details

### UI Changes Made

**File:** `internal/server/ui/index.html`

1. **Menu Item (Line 430):**
   ```html
   <a href="#/triggers" data-nav="triggers">
     <span class="lever green" data-n="10" aria-hidden="true"></span><span>Triggers</span>
   </a>
   ```
   - Added after Watchers link
   - Uses green lever icon (data-n="10")
   - Routes to `#/triggers` hash route

2. **Route Handler (Line 578):**
   ```javascript
   if (hash === '#/triggers') return showTriggers();
   ```
   - Added to main router switch statement
   - Routes hash navigation to triggers view

3. **Page Handler (Lines 2043-2045):**
   ```javascript
   async function showTriggers() {
     setNav('triggers');
     $main.innerHTML = '<h2>Triggers</h2><div class="card"><p>Trigger runners manage pipeline execution based on schedules, file changes, and database polling.</p><p><a href="https://github.com/kaladinstorm84/SignalBox/tree/main/internal/triggers" target="_blank" rel="noopener noreferrer">View documentation</a></p><div class="muted">Status: Configure triggers in <code>schedule.yaml</code> in your project directory.</div></div>';
   }
   ```
   - Displays informational page about triggers
   - Links to trigger documentation
   - Guides users to configure `schedule.yaml`

## Current Features

### Placeholder Page
The triggers page currently shows:
- Explanation of trigger runners (schedules, file changes, database polling)
- Link to full documentation
- Guidance to configure `schedule.yaml` file

### Ready for Future Enhancement
The route and handler are set up for future expansion:
1. API endpoint for listing configured triggers (`/api/triggers`)
2. Display trigger status and execution history
3. Manual trigger execution UI
4. Enable/disable individual triggers
5. Edit trigger configurations

## Configuration

Users configure triggers in `schedule.yaml`:

```yaml
triggers:
  - id: daily-task
    type: schedule
    pipeline: my-pipeline
    cron: "0 9 * * *"
    input_mapping:
      date: "{{ now }}"
      
  - id: file-processor
    type: watch_directory
    pipeline: process-files
    directory: "/app/uploads"
    pattern: "*.pdf"
    
  - id: db-poller
    type: database_poll
    pipeline: sync-data
    database: "/app/data.db"
    query: "SELECT * FROM pending LIMIT 10"
```

## Menu Navigation Order

Current navigation order (left to right on desktop, top to bottom on mobile):
1. Dashboard (yellow lever)
2. New Run (red lever)
3. Pipelines (black lever)
4. Executions (black lever)
5. Knowledge (black lever)
6. Schema (blue lever)
7. Registry (blue lever)
8. Watchers (yellow lever)
9. **Triggers (green lever)** ← NEW
10. Settings (white lever)

## Testing

To verify the menu link works:

1. Start SignalBox server
2. Open web UI in browser (typically `http://127.0.0.1:8080`)
3. Click "Triggers" in the navigation menu
4. Should display the triggers information page

## Build Status

✅ Code builds successfully after UI changes
✅ No breaking changes to existing functionality
✅ All 10 trigger tests still passing

## Next Steps for Full Implementation

To fully integrate triggers with the UI:

1. **API Endpoints** - Add to `internal/server/server.go`:
   ```go
   mux.HandleFunc("GET /api/triggers", s.handleGetTriggers)
   mux.HandleFunc("POST /api/triggers/{id}/execute", s.handleExecuteTrigger)
   mux.HandleFunc("GET /api/triggers/{id}/history", s.handleTriggerHistory)
   ```

2. **Status Display** - Enhance `showTriggers()` to:
   - Fetch trigger list from API
   - Show status (active/inactive)
   - Display last execution time
   - Show execution count

3. **Manual Execution** - Add button to:
   - Manually trigger a pipeline
   - Provide input parameters
   - View execution result

4. **Configuration Editor** - Add ability to:
   - Edit `schedule.yaml` through UI
   - Validate trigger configurations
   - Reload triggers without restart

5. **Execution History** - Display:
   - Recent trigger executions
   - Success/failure status
   - Execution duration
   - Error messages

## Files Modified

- `internal/server/ui/index.html` - Menu link, route, and page handler added

## Documentation

See these files for complete trigger system documentation:
- `internal/triggers/README.md` - Complete technical reference
- `TRIGGERS_QUICK_REFERENCE.md` - At-a-glance guide
- `TRIGGERS_FINAL_SUMMARY.md` - Implementation overview
