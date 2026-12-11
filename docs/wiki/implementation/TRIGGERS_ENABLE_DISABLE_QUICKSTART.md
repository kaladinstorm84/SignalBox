# Trigger Enable/Disable Quick Start

## In the Web UI

1. Navigate to **Triggers** in the sidebar
2. Find the trigger you want to control
3. Look for the status indicator showing **● Enabled** or **○ Disabled**
4. Click the button that says **"Enable"** or **"Disable"**
5. The page will refresh showing the new state

## Via Command Line

### Enable a trigger
```bash
curl -X POST http://localhost:8484/api/triggers/my-trigger-id/enable
```

### Disable a trigger
```bash
curl -X POST http://localhost:8484/api/triggers/my-trigger-id/disable
```

### Check if enabled
```bash
curl http://localhost:8484/api/triggers/my-trigger-id | jq '.enabled'
```

## What Happens

- **Disabled triggers** will NOT execute automatically based on their conditions (schedule, file watch, etc.)
- **Execute button** still works for disabled triggers (manual execution)
- **State is in-memory**: Changes are lost when the server restarts
- **Reload buttons resets**: Clicking "Reload" in the UI reverts all changes to `triggers.yaml`

## Example Scenarios

**Maintenance mode:**
```bash
# Disable all file watchers during maintenance
curl -X POST http://localhost:8484/api/triggers/file-watcher-1/disable
curl -X POST http://localhost:8484/api/triggers/file-watcher-2/disable

# Re-enable after maintenance
curl -X POST http://localhost:8484/api/triggers/file-watcher-1/enable
curl -X POST http://localhost:8484/api/triggers/file-watcher-2/enable
```

**Troubleshooting:**
```bash
# A trigger is causing issues? Disable it
curl -X POST http://localhost:8484/api/triggers/problematic-trigger/disable

# Test it manually while disabled
# (Use Execute button in UI or hit it manually via trigger endpoint)

# Re-enable when fixed
curl -X POST http://localhost:8484/api/triggers/problematic-trigger/enable
```

## See Also

- Full documentation: [Triggers Enable/Disable Feature](TRIGGERS_ENABLE_DISABLE.md)
- Triggers overview: [Triggers Architecture](../architecture/TRIGGERS.md)
