# Architecture

Understand SignalBox's design and internal systems.

## System Architecture

- **[Architecture Diagrams](DIAGRAMS.md)** — Visual flowcharts of core systems
  - Execution engine pipeline
  - Approval workflows
  - Session and state management
  - System components and their relationships

## Triggers System

SignalBox supports event-driven execution through the triggers system:

- **[Triggers Architecture](TRIGGERS.md)** — Deep dive into how triggers work
  - Trigger types and conditions
  - Execution model
  - State transitions
  - Integration with pipelines

- **[Triggers System Overview](TRIGGERS_OVERVIEW.md)** — High-level concepts
  - Use cases for triggered pipelines
  - When to use triggers vs. manual execution
  - Trigger management UI

## Key Architectural Concepts

### Execution Model
- **Nodes**: Individual agent executions, approval gates, or orchestrators
- **Handoffs**: Transitions between nodes with optional conditions
- **Orchestrators**: Fan-in/fan-out orchestration of parallel and sequential work
- **Sessions**: Execution state and conversation history storage

### Error Handling
- Approval gates for quality assurance
- Retry policies for transient errors
- Auto-revision for LLM quality gates
- Clear failure reporting

### Extensibility
- **Runtimes**: Pluggable execution backends (OpenAI, Claude, Copilot, CLI, Mock)
- **Plugins**: Custom node types and transformations
- **Knowledge Bases**: External context injection

## Related Documentation

- **[Features](../features/)** — How to use architectural components
- **[Implementation Guides](../implementation/)** — Detailed guides for specific systems
- **[Auto-Revision](../implementation/AUTO_REVISION.md)** — Quality gates and automatic rework
- **[Development](../../../help/development.md)** — Contributing to core systems

---

For visual diagrams and detailed component relationships, see [Architecture Diagrams](DIAGRAMS.md).
