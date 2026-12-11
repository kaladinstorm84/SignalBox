# Features

Comprehensive documentation of SignalBox features.

## Core Features

### Execution & Workflows
- **[Pipelines](pipelines.md)** — Define multi-step workflows with approval gates and conditional routing
- **[Runtimes](runtimes.md)** — Execute agents with OpenAI, Claude, Copilot, custom CLI, or mock
- **[Execution Flow](execution.md)** — How pipelines execute, state management, and error handling
- **[Sessions](sessions.md)** — Track execution history, conversation state, and results

### Data & Integration
- **[Variables](../reference/VARIABLES.md)** — Reference and template data throughout pipelines (complete reference)
- **[Parameters & Templates](parameters-and-templates.md)** — Customize execution with dynamic values
- **[Structured Output](structured-output.md)** — Extract and validate results as JSON/YAML schemas
- **[Knowledge Bases](knowledge-bases.md)** — Add context, documents, and instructions to agents

### Advanced Pipeline Features
- **[Pipeline Chaining](pipeline-chaining.md)** — Link multiple pipelines together with data passing
- **[Pipeline Memory](pipeline-memory.md)** — Persist and share data across pipeline executions

### Interaction Methods
- **[Command Line](command-line.md)** — CLI tools for running pipelines and checking status
- **[HTTP API](http-api.md)** — Programmatic control of pipelines (REST endpoints)
- **[Web UI](web-ui.md)** — Visual dashboard for monitoring and managing executions

### Extension & Integration
- **[MCP Server](mcp-server.md)** — Run SignalBox as an MCP server for Claude integration
- **[Plugins](plugins.md)** — Build and use custom pipeline nodes and extensions
- **[Package Managers](package-managers.md)** — Distribute pipelines via Chocolatey, Scoop, WinGet
- **[Registry](registry.md)** — Public registry of community pipelines and templates

### Setup & Configuration
- **[Installation](installation.md)** — Platform-specific setup and configuration

## Feature Matrix

| Feature | Purpose | Learn More |
|---------|---------|-----------|
| Pipelines | Define workflows | [Pipelines](pipelines.md) |
| Approval Gates | Manual review steps | [Pipelines](pipelines.md#approval-gates) |
| Auto-Revision | LLM quality gates & rework | [Auto-Revision](../implementation/AUTO_REVISION.md) |
| Sessions | Track execution history | [Sessions](sessions.md) |
| Knowledge Bases | Add context to agents | [Knowledge Bases](knowledge-bases.md) |
| Variables | Template and reference data | [Variables](../reference/VARIABLES.md) |
| Structured Output | Validate results | [Structured Output](structured-output.md) |
| Chaining | Link pipelines | [Pipeline Chaining](pipeline-chaining.md) |
| Memory | Persist execution state | [Pipeline Memory](pipeline-memory.md) |
| HTTP API | Programmatic access | [HTTP API](http-api.md) |
| CLI | Command-line control | [Command Line](command-line.md) |
| Web UI | Visual dashboard | [Web UI](web-ui.md) |
| Plugins | Custom extensions | [Plugins](plugins.md) |
| Triggers | Event-driven execution | [Triggers Architecture](../architecture/TRIGGERS.md) |
| MCP Server | Claude integration | [MCP Server](mcp-server.md) |

## Quick Links by Use Case

**I want to...**
- Run a simple workflow → [Quick Start](../getting-started/QUICKSTART.md) + [Pipelines](pipelines.md)
- Use an LLM for a task → [Runtimes](runtimes.md) + [Execution Flow](execution.md)
- Add context to my pipeline → [Knowledge Bases](knowledge-bases.md)
- Monitor executions → [Web UI](web-ui.md) + [Sessions](sessions.md)
- Call pipelines from code → [HTTP API](http-api.md)
- Build custom nodes → [Plugins](plugins.md)
- Share my pipeline → [Package Managers](package-managers.md) + [Registry](registry.md)
- Automate on events → [Triggers Architecture](../architecture/TRIGGERS.md)
- Integrate with Claude → [MCP Server](mcp-server.md)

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
