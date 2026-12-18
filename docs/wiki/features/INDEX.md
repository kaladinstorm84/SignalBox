# Features

Comprehensive documentation of SignalBox features.

## Core Features

### Execution & Workflows
- **[Pipelines](../../../help/pipelines.md)** — Define multi-step workflows with approval gates and conditional routing
- **[Runtimes](../../../help/runtimes.md)** — Execute agents with OpenAI, Claude, Copilot, custom CLI, or mock
- **[Execution Flow](../../../help/execution.md)** — How pipelines execute, state management, and error handling
- **[Operational Control](../../../help/operational-control.md)** — Budgets, usage, notifications and offline tests
- **[Sessions](../../../help/sessions.md)** — Track execution history, conversation state, and results

### Data & Integration
- **[Variables](../../../help/variables.md)** — Reference and template data throughout pipelines (complete reference)
- **[Parameters & Templates](../../../help/parameters-and-templates.md)** — Customize execution with dynamic values
- **[Structured Output](../../../help/structured-output.md)** — Extract and validate results as JSON/YAML schemas
- **[Knowledge Bases](../../../help/knowledge-bases.md)** — Add context, documents, and instructions to agents

### Advanced Pipeline Features
- **[Pipeline Chaining](../../../help/pipeline-chaining.md)** — Link multiple pipelines together with data passing
- **[Pipeline Memory](../../../help/pipeline-memory.md)** — Persist and share data across pipeline executions

### Interaction Methods
- **[Command Line](../../../help/command-line.md)** — CLI tools for running pipelines and checking status
- **[HTTP API](../../../help/http-api.md)** — Programmatic control of pipelines (REST endpoints)
- **[Web UI](../../../help/web-ui.md)** — Visual dashboard for monitoring and managing executions

### Extension & Integration
- **[MCP Server](../../../help/mcp-server.md)** — Run SignalBox as an MCP server for Claude integration
- **[Plugins](../../../help/plugins.md)** — Build and use custom pipeline nodes and extensions
- **[Package Managers](../../../help/package-managers.md)** — Distribute pipelines via Chocolatey, Scoop, WinGet
- **[Registry](../../../help/registry.md)** — Public registry of community pipelines and templates

### Setup & Configuration
- **[Installation](../../../help/installation.md)** — Platform-specific setup and configuration

## Feature Matrix

| Feature | Purpose | Learn More |
|---------|---------|-----------|
| Pipelines | Define workflows | [Pipelines](../../../help/pipelines.md) |
| Approval Gates | Manual review steps | [Pipelines](../../../help/pipelines.md#approval-gates) |
| Auto-Revision | LLM quality gates & rework | [Auto-Revision](../implementation/AUTO_REVISION.md) |
| Sessions | Track execution history | [Sessions](../../../help/sessions.md) |
| Knowledge Bases | Add context to agents | [Knowledge Bases](../../../help/knowledge-bases.md) |
| Variables | Template and reference data | [Variables](../../../help/variables.md) |
| Structured Output | Validate results | [Structured Output](../../../help/structured-output.md) |
| Chaining | Link pipelines | [Pipeline Chaining](../../../help/pipeline-chaining.md) |
| Memory | Persist execution state | [Pipeline Memory](../../../help/pipeline-memory.md) |
| HTTP API | Programmatic access | [HTTP API](../../../help/http-api.md) |
| CLI | Command-line control | [Command Line](../../../help/command-line.md) |
| Web UI | Visual dashboard | [Web UI](../../../help/web-ui.md) |
| Plugins | Custom extensions | [Plugins](../../../help/plugins.md) |
| Triggers | Event-driven execution | [Triggers Architecture](../architecture/TRIGGERS.md) |
| MCP Server | Claude integration | [MCP Server](../../../help/mcp-server.md) |

## Quick Links by Use Case

**I want to...**
- Run a simple workflow → [Quick Start](../getting-started/QUICKSTART.md) + [Pipelines](../../../help/pipelines.md)
- Use an LLM for a task → [Runtimes](../../../help/runtimes.md) + [Execution Flow](../../../help/execution.md)
- Add context to my pipeline → [Knowledge Bases](../../../help/knowledge-bases.md)
- Monitor executions → [Web UI](../../../help/web-ui.md) + [Sessions](../../../help/sessions.md)
- Call pipelines from code → [HTTP API](../../../help/http-api.md)
- Build custom nodes → [Plugins](../../../help/plugins.md)
- Share my pipeline → [Package Managers](../../../help/package-managers.md) + [Registry](../../../help/registry.md)
- Automate on events → [Triggers Architecture](../architecture/TRIGGERS.md)
- Integrate with Claude → [MCP Server](../../../help/mcp-server.md)

## Browse by Category

### Workflow Definition & Execution (5 docs)
- Pipelines, Runtimes, Execution Flow, Sessions, Parameters & Templates

### Data & Context (3 docs)
- Variables, Structured Output, Knowledge Bases

### Integration & Extension (5 docs)
- MCP Server, Plugins, Package Managers, Registry, Triggers

### Interaction (3 docs)
- Command Line, HTTP API, Web UI

### Advanced (2 docs)
- Pipeline Chaining, Pipeline Memory

---

**Total: 18 feature documentation files**  
For configuration details, see [Reference](../reference/).
