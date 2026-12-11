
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

The starter pipeline uses a mock runtime, so no AI credentials are needed.
Its bundled word-count plugin requires Python 3 available as `python` on `PATH`;
the pipeline runs research, analysis and drafting in sequence, then counts the
draft. The drafting agent also uses a sample knowledge base.

```powershell
choco install signalbox -y // or go install github.com/kaladinstorm84/SignalBox/cmd/signalbox@latest
signalbox init my-project
Set-Location my-project
signalbox serve
```

Open `http://127.0.0.1:8484`. See the installation guide if `signalbox` is not
on your PATH, or to install without Go.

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
| [Pipelines and agent types](docs/wiki/features/pipelines.md) | YAML examples, handoffs, human approvals and LLM quality gates |
| [Parameters, imports and templates](docs/wiki/features/parameters-and-templates.md) | Reusable and configurable workflows |
| [Pipeline chaining](docs/wiki/features/pipeline-chaining.md) | Child pipelines and reusable sections |
| [Pipeline memory](docs/wiki/features/pipeline-memory.md) | Curated Markdown context and human-reviewed updates across runs |
| [Runtimes, models and MCP access](docs/wiki/features/runtimes.md) | AI backends, model overrides and agent tool access |
| [Knowledge bases](docs/wiki/features/knowledge-bases.md) | Documents attached to agent context |
| [Structured responses and schemas](docs/wiki/features/structured-output.md) | JSON validation, repair and field routing |
| [File uploads](docs/wiki/reference/files.md) | Attachments, delivery modes and limits |
| [Sessions and chunks](docs/wiki/features/sessions.md) | Multi-agent discussion and consensus |
| [Code steps](docs/wiki/reference/code-steps.md) | Deterministic local scripts |
| [Script plugins](docs/wiki/features/plugins.md) | Reusable script node types, packaged and shared through the registry |
| [OpenSpec integration](docs/wiki/reference/openspec.md) | Specification-driven command nodes and approval-gated example |

### Run and manage

| Guide | Covers |
|-------|--------|
| [Installation and updates](docs/wiki/features/installation.md) | Go install, Chocolatey, Windows PATH, platform release archives and troubleshooting |
| [Web UI and execution lifecycle](docs/wiki/features/web-ui.md) | Pages, diagrams and detached workers |
| [Command line](docs/wiki/features/command-line.md) | Launch, approve, reject and manage executions |
| [Retries, context and recovery](docs/wiki/features/execution.md) | Failure handling, context strategies and restart |
| [Project configuration and watchers](docs/wiki/reference/configuration.md) | Project settings and automatic triggers |
| [Pipeline, plugin and knowledge registry](docs/wiki/features/registry.md) | Publish, install and track versioned packages |

### Integrate and develop

- [SignalBox MCP server](docs/wiki/features/mcp-server.md)
- [HTTP API](docs/wiki/features/http-api.md)
- [Development](docs/wiki/reference/development.md)
- [Auto-Revision features](docs/wiki/implementation/AUTO_REVISION.md)

## Examples

Explore the [sample project](testproject/) for runnable pipelines, schemas,
scripts, knowledge bases and registry packages.

## License

See [LICENSE](LICENSE).

## Examples

Explore the [sample project](testproject/) for runnable pipelines, schemas,
scripts, knowledge bases and registry packages.

## License

See [LICENSE](LICENSE).
