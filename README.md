
![Chocolatey Version](https://img.shields.io/chocolatey/v/Signalbox)

# SignalBox

SignalBox is a YAML based AI agent workflow system with human approval stages.
You describe a pipeline of agents in YAML, point each agent at a runtime
(Codex, Claude, Copilot, or any OpenAI-compatible API), and SignalBox executes
the chain, pausing at approval gates for review in the web UI or terminal.
Pipelines can also execute local code, send rejected work back for revision,
and start automatically from command-based watchers.

Built in Go with the web UI embedded in the executable. External agent CLIs
and script interpreters are installed separately when needed.

## Get started

- [Install SignalBox, configure PATH, and update](help/installation.md)
- [Download Windows, Linux and macOS releases](https://github.com/kaladinstorm84/SignalBox/releases)
- [Use the web UI](help/web-ui.md) or [command line](help/command-line.md)
- [Release notes](help/release-notes.md)

The starter pipeline uses a mock runtime, so no AI credentials are needed.
Its bundled word-count plugin requires Python 3 available as `python` or `python3` on `PATH`;
the pipeline runs research, analysis and drafting in sequence, then counts the
draft. The drafting agent also uses a sample knowledge base.

```powershell
choco install signalbox -y // or go install github.com/kaladinstorm84/SignalBox/cmd/signalbox@latest
signalbox init my-project
Set-Location my-project
signalbox serve
```

Open `http://127.0.0.1:8484` in a desktop browser on the same computer.
See the installation guide if `signalbox` is not on your PATH, or to install
without Go.

## 📚 Documentation

**→ [Complete Wiki](docs/wiki/INDEX.md)** — All documentation is organized in the wiki

Quick links:
- **[Getting Started](docs/wiki/getting-started/QUICKSTART.md)** — Installation and first pipeline
- **[All Features](docs/wiki/features/INDEX.md)** — Pipelines, runtimes, sessions, APIs
- **[Architecture](docs/wiki/architecture/INDEX.md)** — System design and triggers
- **[Reference](docs/wiki/reference/INDEX.md)** — Configuration and variables
- **[Implementation](docs/wiki/implementation/INDEX.md)** — Advanced features (auto-revision, triggers UI)

### Build workflows

| Guide | Covers |
|-------|--------|
| [Pipelines and agent types](help/pipelines.md) | YAML examples, handoffs, human approvals and LLM quality gates |
| [Parameters, imports and templates](help/parameters-and-templates.md) | Reusable and configurable workflows |
| [Pipeline chaining](help/pipeline-chaining.md) | Child pipelines and reusable sections |
| [Pipeline memory](help/pipeline-memory.md) | Curated Markdown context and human-reviewed updates across runs |
| [Runtimes, models and MCP access](help/runtimes.md) | AI backends, model overrides and agent tool access |
| [Knowledge bases](help/knowledge-bases.md) | Documents attached to agent context |
| [Structured responses and schemas](help/structured-output.md) | JSON validation, repair and field routing |
| [File uploads](help/files.md) | Attachments, delivery modes and limits |
| [Sessions and chunks](help/sessions.md) | Multi-agent discussion and consensus |
| [Code steps](help/code-steps.md) | Deterministic local scripts |
| [Script plugins](help/plugins.md) | Reusable script node types, packaged and shared through the registry |
| [OpenSpec integration](help/openspec.md) | Specification-driven command nodes and approval-gated example |

### Run and manage

| Guide | Covers |
|-------|--------|
| [Installation and updates](help/installation.md) | Go install, Chocolatey, Windows PATH, platform release archives and troubleshooting |
| [Web UI and execution lifecycle](help/web-ui.md) | Pages, diagrams and detached workers |
| [Command line](help/command-line.md) | Launch, approve, reject and manage executions |
| [Retries, context and recovery](help/execution.md) | Failure handling, context strategies and restart |
| [Operational control](help/operational-control.md) | Execution budgets, token and cost reporting, notifications and offline pipeline tests |
| [Project configuration and watchers](help/configuration.md) | Project settings and automatic triggers |
| [Pipeline, plugin and knowledge registry](help/registry.md) | Publish, install and track versioned packages |

### Integrate and develop

- [SignalBox MCP server](help/mcp-server.md)
- [HTTP API](help/http-api.md)
- [Development](help/development.md)
- [Auto-Revision features](docs/wiki/implementation/AUTO_REVISION.md)

## Examples

Explore the [sample project](testproject/) for runnable pipelines, schemas,
scripts, knowledge bases and registry packages.

## License

See [LICENSE](LICENSE).
