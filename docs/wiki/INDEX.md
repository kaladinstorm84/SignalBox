# SignalBox Wiki

Welcome to the SignalBox documentation. This wiki contains everything you need to understand, use, and extend SignalBox.

## 🚀 Getting Started

New to SignalBox? Start here:

- **[Quick Start Guide](getting-started/QUICKSTART.md)** — Get SignalBox up and running in minutes
- **[Installation](../../help/installation.md)** — Detailed setup instructions for all platforms
- **[Troubleshooting](getting-started/TROUBLESHOOTING.md)** — Solve common issues

## 📚 Core Features

Learn about SignalBox's main capabilities:

| Feature | Description |
|---------|-------------|
| **[Pipelines](../../help/pipelines.md)** | Define multi-step workflows with approval gates |
| **[Runtimes](../../help/runtimes.md)** | Execute agents with OpenAI, Claude, Copilot, or custom adapters |
| **[Sessions](../../help/sessions.md)** | Track execution state and conversation history |
| **[Variables](../../help/variables.md)** | Reference and template data throughout pipelines |
| **[Structured Output](../../help/structured-output.md)** | Extract and validate results as JSON/YAML |
| **[HTTP API](../../help/http-api.md)** | Control pipelines programmatically |
| **[Web UI](../../help/web-ui.md)** | Visualize and manage executions |
| **[Command Line](../../help/command-line.md)** | Interact with pipelines via CLI |

## 🔗 Advanced Topics

Dive deeper into SignalBox:

### Pipelines & Execution
- **[Pipeline Chaining](../../help/pipeline-chaining.md)** — Link multiple pipelines together
- **[Pipeline Memory](../../help/pipeline-memory.md)** — Persist and share data across steps
- **[Parameters & Templates](../../help/parameters-and-templates.md)** — Customize execution behavior
- **[Execution Flow](../../help/execution.md)** — Understand how pipelines execute

### Integration & Extension
- **[MCP Server](../../help/mcp-server.md)** — Run SignalBox as an MCP server for Claude
- **[Plugins](../../help/plugins.md)** — Build custom pipeline nodes
- **[Package Managers](../../help/package-managers.md)** — Distribute pipelines via Chocolatey, Scoop, WinGet
- **[Registry](../../help/registry.md)** — Public registry of community pipelines

### Knowledge & Customization
- **[Knowledge Bases](../../help/knowledge-bases.md)** — Add context to agent interactions
- **[Code Steps](../../help/code-steps.md)** — Execute custom code in pipelines

## 🏗️ Architecture

Understand SignalBox's design:

- **[Architecture Diagrams](architecture/DIAGRAMS.md)** — Visual overview of core systems
- **[Triggers Architecture](architecture/TRIGGERS.md)** — Event-driven pipeline execution
- **[Triggers Overview](architecture/TRIGGERS_OVERVIEW.md)** — Triggers system concepts

## 🛠️ Implementation & Features

Detailed guides for advanced features:

- **[Auto-Revision Overview](implementation/AUTO_REVISION.md)** — LLM-driven quality gates and automatic rework
- **[Auto-Revision Guide](implementation/AUTO_REVISION_GUIDE.md)** — YAML syntax and patterns
- **[Auto-Revision Example](implementation/AUTO_REVISION_EXAMPLE.md)** — Step-by-step walkthrough
- **[Triggers UI Specification](implementation/TRIGGERS_UI_SPEC.md)** — UI design for trigger management
- **[Triggers UI Integration](implementation/TRIGGERS_UI_INTEGRATION.md)** — Implementation details
- **[Quick Reference](implementation/QUICK_REFERENCE.md)** — Key concepts and patterns
- **[Implementation Index](implementation/INDEX.md)** — Feature index and navigation

## 📖 Reference

Configuration and system information:

- **[Configuration](../../help/configuration.md)** — `signalbox.yaml` schema and options
- **[Files & Directories](../../help/files.md)** — Project structure and file locations
- **[Variables Reference](../../help/variables.md)** — Complete variables guide
- **[OpenSpec Format](../../help/openspec.md)** — OpenSpec integration details
- **[Releasing](../../help/releasing.md)** — Release process and versioning
- **[Development](../../help/development.md)** — Contributing and development setup

## 🔍 Search Tips

Looking for something specific?

- Use Ctrl+F (or Cmd+F) to search within the wiki
- Each feature document has detailed examples
- The [Quick Reference](implementation/QUICK_REFERENCE.md) covers common patterns
- Check [Troubleshooting](getting-started/TROUBLESHOOTING.md) for known issues

## 📋 Document Organization

```
docs/wiki/
├── getting-started/          # First-time users
│   ├── QUICKSTART.md
│   └── TROUBLESHOOTING.md
├── features/                 # Feature documentation (18 files)
│   ├── pipelines.md
│   ├── runtimes.md
│   ├── sessions.md
│   └── ...
├── reference/                # Configuration & reference
│   ├── VARIABLES.md
│   ├── configuration.md
│   └── ...
├── architecture/             # System design
│   ├── DIAGRAMS.md
│   └── TRIGGERS.md
├── implementation/           # Detailed guides
│   ├── AUTO_REVISION.md
│   └── TRIGGERS_UI_SPEC.md
└── INDEX.md                  # This file
```

## 📝 Contributing

Found an error or want to improve the docs? SignalBox documentation is maintained in the main repository.

---

**Last Updated:** 2026-12-11  
**Version:** SignalBox v0.1+
