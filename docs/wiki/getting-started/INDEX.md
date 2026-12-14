# Getting Started

Start here if you're new to SignalBox.

## First Steps

1. **[Quick Start Guide](QUICKSTART.md)** (10 min read)
   - Installation overview
   - Your first pipeline
   - Running executions

2. **[Installation](../../../help/installation.md)** (5-10 min read)
   - Detailed setup for all platforms (Windows, macOS, Linux)
   - Package manager options
   - Configuration

3. **[Command Line Basics](../../../help/command-line.md)**
   - Essential CLI commands
   - Running pipelines
   - Checking status

## Common Questions

**Q: What is a pipeline?**  
A: A pipeline is a workflow with multiple steps (nodes) that execute agents, approval gates, and transformations. See [Pipelines](../../../help/pipelines.md).

**Q: What can I use as a runtime?**  
A: OpenAI, Claude, Copilot, or custom CLI tools. See [Runtimes](../../../help/runtimes.md).

**Q: How do I add context to agents?**  
A: Use knowledge bases to provide files, documents, and instructions. See [Knowledge Bases](../../../help/knowledge-bases.md).

## Troubleshooting

If you run into issues, check:

- **[Troubleshooting Guide](TROUBLESHOOTING.md)** — Common problems and solutions
- **[Configuration Reference](../../../help/configuration.md)** — Verify your `signalbox.yaml`
- **[Development Setup](../../../help/development.md)** — If you're building from source

## Next Steps

Once you're familiar with the basics:

- Explore **[Features](../features/)** for detailed documentation
- Review **[Architecture](../architecture/)** to understand the design
- Check **[Implementation Guides](../implementation/)** for advanced topics
- Refer to **[Reference](../reference/)** for configuration details

## Key Concepts at a Glance

- **Pipeline**: A YAML-defined workflow with nodes and handoffs
- **Node**: An agent execution, approval, or orchestrator
- **Runtime**: The LLM or tool that executes a node
- **Handoff**: A transition from one node to another
- **Session**: Execution history and state storage
- **Approval Gate**: Manual or automated quality check
- **Knowledge Base**: Context files and instructions for agents

Need more? Jump to [Features](../features/) or browse the [full index](../INDEX.md).
