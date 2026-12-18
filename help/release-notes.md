# Operational control (unreleased)

- Share call and active-time limits across branches and child executions.
  Review budget increases using the existing approval controls.
- Inspect provider-reported tokens and estimated costs per call and on the
  dashboard. Token and estimated cost caps require a reliable per-call bound.
- Opt into desktop, webhook, Teams, Slack or email alerts with delivery history.
- Exercise routing offline with the `signalbox test` pilot.

See [Operational control](operational-control.md) for configuration and examples.

# SignalBox v1.5.0

SignalBox replaces the brass-and-green interface with a dark, teal rail
control centre. The dashboard, navigation and pipeline board share the new
look. The track diagram remains in pipeline previews and execution details,
with illuminated routes and signal colours showing where work is moving or
waiting for review.

This release changes presentation, not pipeline behaviour. Existing YAML,
handoffs and approval rules work as before.

[Compare v1.4.1 and v1.5.0](https://github.com/kaladinstorm84/SignalBox/compare/v1.4.1...v1.5.0)
