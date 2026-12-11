# Triggers Page - Visual Guide & Usage

## Page Layout

### Main Triggers Page (`#/triggers`)

```
╔═══════════════════════════════════════════════════════════════════╗
║                         SignalBox                                 ║
╠═══════════════════════════════════════════════════════════════════╣
║                                                                   ║
║ ◄ Dashboard ■ New Run ■ Pipelines ■ Executions ■ Knowledge       ║
║   ■ Schema ■ Registry ■ Watchers ■ Triggers ◄ ■ Settings         ║
║                                                                   ║
║ ═══════════════════════════════════════════════════════════════  ║
║                                                                   ║
║   Triggers                                                        ║
║   Pipeline trigger runners: schedules, file watchers, ...       ║
║                                                                   ║
║ ───────────────────────────────────────────────────────────────  ║
║                                                                   ║
║   ┌───────────────────────────────────────────────────────────┐  ║
║   │ daily-report  [✓ Active]                                 │  ║
║   │ Pipeline: generate-report                                │  ║
║   │ Type: Schedule                                           │  ║
║   │ Cron: 0 9 * * *                                          │  ║
║   │ Timezone: America/New_York                               │  ║
║   │ Last: 2026-12-09 12:00:00 (success)                      │  ║
║   │ Next: 2026-12-10 09:00:00                                │  ║
║   │                           [Execute] [History]            │  ║
║   └───────────────────────────────────────────────────────────┘  ║
║                                                                   ║
║   ┌───────────────────────────────────────────────────────────┐  ║
║   │ pdf-processor  [✗ Error]                                 │  ║
║   │ Pipeline: process-pdfs                                   │  ║
║   │ Type: File Watcher                                       │  ║
║   │ Directory: /app/uploads                                  │  ║
║   │ Pattern: *.pdf                                           │  ║
║   │ Last: 2026-12-09 11:50:30 (error)                        │  ║
║   │ Error: Failed to connect to storage                      │  ║
║   │                           [Execute] [History]            │  ║
║   └───────────────────────────────────────────────────────────┘  ║
║                                                                   ║
║   ┌───────────────────────────────────────────────────────────┐  ║
║   │ data-sync  [✓ Active]                                    │  ║
║   │ Pipeline: sync-database                                  │  ║
║   │ Type: Database Poll                                      │  ║
║   │ Database: /app/data.db                                   │  ║
║   │ Poll interval: 60s                                       │  ║
║   │ Last: 2026-12-09 12:30:00 (success)                      │  ║
║   │ Next: 2026-12-09 12:31:00                                │  ║
║   │                           [Execute] [History]            │  ║
║   └───────────────────────────────────────────────────────────┘  ║
║                                                                   ║
╚═══════════════════════════════════════════════════════════════════╝
```

### Execution History Page

```
╔═══════════════════════════════════════════════════════════════════╗
║                         SignalBox                                 ║
╠═══════════════════════════════════════════════════════════════════╣
║                                                                   ║
║ ◄ Dashboard ■ New Run ■ Pipelines ■ Executions ■ Knowledge       ║
║   ■ Schema ■ Registry ■ Watchers ■ Triggers ◄ ■ Settings         ║
║                                                                   ║
║ ═══════════════════════════════════════════════════════════════  ║
║                                                                   ║
║   Trigger: daily-report                                           ║
║   Execution history (last 20)        [← Back to Triggers]        ║
║                                                                   ║
║ ───────────────────────────────────────────────────────────────  ║
║                                                                   ║
║   ┌──────────┬──────────────────────┬─────────┬──────────┬────┐  ║
║   │ ID       │ Started              │ Status  │ Duration │ Er │  ║
║   ├──────────┼──────────────────────┼─────────┼──────────┼────┤  ║
║   │ abc12345 │ 2026-12-09 12:00 AM  │ success │ 5123ms   │ —  │  ║
║   │ def23456 │ 2026-12-08 09:00 AM  │ success │ 4921ms   │ —  │  ║
║   │ ghi34567 │ 2026-12-07 09:00 AM  │ error   │ 1234ms   │Con │  ║
║   │ jkl45678 │ 2026-12-06 09:00 AM  │ success │ 5050ms   │ —  │  ║
║   │ mno56789 │ 2026-12-05 09:00 AM  │ success │ 4876ms   │ —  │  ║
║   └──────────┴──────────────────────┴─────────┴──────────┴────┘  ║
║                                                                   ║
║   "Con" = Error truncated to show first 50 characters           ║
║                                                                   ║
╚═══════════════════════════════════════════════════════════════════╝
```

## User Workflows

### Workflow 1: Monitor Trigger Status

```
1. Click "Triggers" in navigation
   ↓
2. See list of all configured triggers
   - Green [✓ Active] = Running normally
   - Red [✗ Error] = Last execution failed
   - Gray [○ Inactive] = Disabled
   ↓
3. Review configuration details
   - Cron expression for schedule triggers
   - Directory path for file watchers
   - Database info for polling
   ↓
4. Check last execution info
   - Timestamp and status
   - Error messages if failed
   ↓
5. See next execution time (schedule triggers only)
```

### Workflow 2: Manually Execute a Trigger

```
1. Click "Triggers" in navigation
   ↓
2. Find desired trigger in list
   ↓
3. Click [Execute] button on trigger card
   ↓
4. Confirm in dialog: "Execute trigger 'name' now?"
   ↓
5. See confirmation: "Trigger execution queued: exec-id"
   ↓
6. Execution is queued and will run shortly
   ↓
7. Check history to see results
```

### Workflow 3: Review Execution History

```
1. Click "Triggers" in navigation
   ↓
2. Find desired trigger in list
   ↓
3. Click [History] button on trigger card
   ↓
4. See table of last 20 executions:
   - ID: Unique execution identifier
   - Started: When execution began
   - Status: success or error
   - Duration: How long it took (milliseconds)
   - Error: Error message if failed
   ↓
5. Review patterns:
   - Success rate
   - Execution duration
   - Error frequency
   - Error types
   ↓
6. Click [← Back to Triggers] to return to main page
```

## Trigger Status Reference

### Status Types

| Status | Icon | Color | Meaning |
|--------|------|-------|---------|
| Active | ✓ | Green | Trigger is running and healthy |
| Error | ✗ | Red | Last execution failed |
| Inactive | ○ | Gray | Trigger is disabled |

### Execution Status

| Status | Meaning |
|--------|---------|
| success | Pipeline executed successfully |
| error | Pipeline execution failed |
| queued | Waiting to be executed |

## Configuration Type Display

### Schedule Trigger
```
Type: Schedule
Cron: 0 9 * * *
Timezone: America/New_York
```
**Meaning:** Runs at 9 AM every day in New York timezone

### File Watcher Trigger
```
Type: File Watcher
Directory: /app/uploads
Pattern: *.pdf
```
**Meaning:** Watches /app/uploads for new PDF files

### Database Poll Trigger
```
Type: Database Poll
Database: /app/data.db
Poll interval: 60s
```
**Meaning:** Polls database every 60 seconds for new records

## Action Buttons

### Execute Button
- **What it does:** Manually triggers the pipeline immediately
- **When to use:** Test a trigger, run on-demand, skip waiting
- **Result:** Execution queued, runs shortly
- **Confirmation:** Asks before executing

### History Button
- **What it does:** Shows last 20 executions
- **When to use:** Diagnose problems, check execution times, see errors
- **Result:** Loads history page with execution table
- **Data:** ID, timestamp, status, duration, errors

## Common Tasks

### Task: Why did my trigger fail?

1. Click [History] button on trigger
2. Look for recent execution with "error" status
3. Check Error column for error message
4. Review error message
5. Fix underlying issue
6. Click [Execute] to retry manually

### Task: What was the execution time?

1. Click [History] button on trigger
2. Find execution in table
3. Look at Duration column
4. Duration shown in milliseconds

### Task: When is the next execution?

1. Look at trigger card
2. See "Next: [date/time]" line
3. That's when it will run next
4. Click [Execute] to run now instead

### Task: How many times has it succeeded?

1. Click [History] button on trigger
2. Count rows with "success" status
3. Compare to rows with "error" status
4. Calculate success percentage

## Error Handling

### "No triggers configured"
- **Meaning:** No triggers in schedule.yaml
- **Fix:** Create schedule.yaml with trigger definitions
- **Example:** See TRIGGERS_QUICK_REFERENCE.md

### "API error loading triggers"
- **Meaning:** Server error or connection issue
- **Fix:** Check server logs, restart SignalBox
- **Info:** Shows error details in banner

### "Failed to execute trigger"
- **Meaning:** Trigger execution failed
- **Fix:** Check error message, review trigger config
- **Info:** Error shown in dialog popup

### "Trigger not found"
- **Meaning:** Trigger ID doesn't exist
- **Fix:** Reload triggers by refreshing page
- **Info:** Might happen if config changed

## Tips & Tricks

💡 **Tip 1:** Schedule triggers show next execution time
- Useful for knowing when to expect runs

💡 **Tip 2:** Click Execute to test trigger immediately
- Good for validation before relying on schedule

💡 **Tip 3:** Check error message on failed triggers
- First step in debugging

💡 **Tip 4:** Compare last execution status with previous ones
- Spot patterns in failures

💡 **Tip 5:** Duration can help optimize pipelines
- Watch for increasing execution times

---

## Summary

The Triggers page provides complete visibility and control:

✓ **See** what triggers are configured
✓ **Monitor** execution status
✓ **Execute** manually on demand
✓ **Review** execution history
✓ **Diagnose** failures
✓ **Track** performance

Perfect for managing and monitoring automated workflows!
