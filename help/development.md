# Development

[Back to SignalBox](../README.md)

## Development

```bash
go build ./...
go test ./...
```

### Browser UI tests

The Playwright suite requires Go, Node.js 20 or later, and npm. From the
repository root:

```bash
npm ci
npx playwright install chromium
npm run test:ui
```

The tests build SignalBox and run it against a temporary project with a mock
runtime; they do not use or modify your existing SignalBox project. They cover
dashboard navigation and filters, pipeline diagrams and approval signals, and
scrolling in a narrow desktop window. Tests run in desktop Chromium against
loopback. Traces for failures are saved in `test-results/`.

Layout:

- `cmd/signalbox` — CLI entry point
- `internal/cli` — commands (`init`, `validate`, `serve`, `run`, `chunks`, execution commands, `registry`) and scaffolding templates
- `internal/config` — `signalbox.yaml` loading
- `internal/pipeline` — pipeline YAML schema and validation
- `internal/engine` — execution engine (handoffs, orchestrator stages, approvals, recovery/restart) and persistence
- `internal/registry` — pipeline packages: publish, verify, install, lock file
- `internal/runtime` — runtime adapters (OpenAI API, agent CLIs, mock) and local script execution
- `internal/server` — HTTP API and embedded web UI
- `internal/watcher` — command polling and persisted output-change detection
