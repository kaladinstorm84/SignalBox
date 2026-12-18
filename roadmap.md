# SignalBox — Product and Engineering Roadmap

**Status:** Proposed
**Created:** 18 December 2026
**Target releases:** v1.6.0 – v2.0.0

---

## 1. Vision

SignalBox should become a local-first AI workflow orchestration platform
where every agent action can be inspected, tested, reviewed, cost-controlled
and recovered.

The next development cycle should focus on making complex AI workflows
reliable enough for everyday professional use, rather than simply expanding
the number of supported agent types and runtime providers.

SignalBox should remain:

- YAML-first and version-control friendly.
- Local-first, without mandatory cloud infrastructure.
- Runtime and model independent.
- Human-controlled, with explicit approval boundaries.
- Observable, reproducible and recoverable.
- Easy to distribute as a standalone executable.
- Backwards compatible with existing pipelines wherever possible.

## 2. Strategic objectives

1. Reduce the operational cost of running complex AI pipelines.
2. Make human review faster and more informative.
3. Support dynamic workloads without manually defining every branch.
4. Introduce repeatable pipeline testing and quality measurement.
5. Improve traceability of generated content and decisions.
6. Prepare SignalBox for secure multi-user operation.

## 3. Release roadmap

| Release | Theme | Primary deliverables |
|---------|-------|----------------------|
| v1.6.0 | Operational control | Execution budgets, usage tracking, notifications |
| v1.7.0 | Human review | Approval inbox, revision diffs, output artifacts |
| v1.8.0 | Dynamic workflows | Foreach nodes, batch execution, item recovery |
| v1.8.x | Knowledge retrieval | Local search, document selection, citations |
| v1.9.0 | Quality engineering | Pipeline testing, evaluations, execution comparison |
| v2.0.0 | Team adoption | Authentication, permissions, audit history and secrets |

Development of the deterministic pipeline testing framework should begin
during v1.6.0, allowing subsequent features to use it before its full
public release.

All YAML examples in this document describe proposed functionality.

---

# Phase 1 — Operational Control

## Target: v1.6.0

### 1.1 Execution budgets

**Priority:** Critical
**Complexity:** Medium

### Problem

Complex pipelines can generate large numbers of runtime calls through
parallel agents, sessions, retries, schema repairs and automatic revisions.

The existing concurrency limit controls simultaneous calls but does not
limit the total consumption of an execution.

### Proposed configuration

```yaml
budget:
  max_calls: 60
  max_tokens: 500000
  max_cost_usd: 5.00
  max_runtime: 30m
  on_exceeded: approval
```

Supported budget outcomes:

- `fail`: terminate the execution with a budget error.
- `approval`: pause and request permission to increase the budget.

### Implementation requirements

- [ ] Add pipeline-level budget configuration.
- [ ] Support project-level default budgets.
- [ ] Count runtime calls across the complete execution tree.
- [ ] Include retries, repairs, revisions and session turns.
- [ ] Implement atomic budget reservations for parallel execution.
- [ ] Exclude human approval waiting time from active runtime limits.
- [ ] Persist budget consumption across worker and server restarts.
- [ ] Introduce a budget approval state.
- [ ] Record budget extensions in execution history.
- [ ] Display budget consumption in the execution UI.

### Acceptance criteria

- A pipeline limited to ten calls cannot start an eleventh call without
  explicit authorisation.
- Parallel branches cannot collectively exceed the call limit.
- Child pipelines share their parent's remaining execution budget.
- Restarted executions clearly identify reused and newly consumed work.
- Existing pipelines without budget configuration behave unchanged.

### 1.2 Runtime usage and cost tracking

**Priority:** Critical
**Complexity:** Medium

Extend runtime results and execution records to capture usage information.

Record:

- Input tokens.
- Output tokens.
- Cached tokens where available.
- Total tokens.
- Runtime and model.
- Estimated cost.
- Pricing source and calculation version.
- Runtime duration.
- Usage availability.

Allow configurable model pricing:

```yaml
pricing:
  example-model:
    input_per_million: 2.00
    output_per_million: 8.00
```

### Dashboard additions

- Total estimated expenditure.
- Estimated cost per pipeline.
- Estimated cost per successful execution.
- Token consumption over time.
- Most expensive agents.
- Usage associated with retries and revisions.
- Runtime and model cost breakdown.

### Acceptance criteria

- Usage is recorded against individual runtime calls.
- Execution totals include child executions without double counting.
- Reused runs do not incur new usage.
- Unsupported providers display unknown usage rather than zero.
- Hard token or cost limits cannot be enabled without sufficient
  accounting support.
- Estimated costs are clearly distinguished from provider billing.

### 1.3 Notifications and outbound webhooks

**Priority:** High
**Complexity:** Low–Medium

Allow users to receive notifications without monitoring the dashboard.

```yaml
notifications:
  - event: waiting_approval
    channel: desktop

  - event: execution_failed
    channel: webhook
    destination: operations

  - event: execution_completed
    channel: desktop
```

### Supported events

- Execution started.
- Execution completed.
- Execution failed.
- Execution interrupted.
- Approval requested.
- Manual edit requested.
- Retry required.
- Budget exceeded.
- LLM gate escalated.

### Delivery order

1. Desktop notifications.
2. Generic outbound webhooks.
3. Microsoft Teams and Slack integrations.
4. Email notifications.

### Implementation requirements

- [ ] Persist notification events.
- [ ] Deduplicate notifications using stable event IDs.
- [ ] Support bounded delivery retries and backoff.
- [ ] Record delivery failures.
- [ ] Support configuration by pipeline and event.
- [ ] Include execution links where appropriate.
- [ ] Exclude prompts, agent outputs and sensitive data by default.

### Acceptance criteria

- Notifications survive server restarts without unnecessary duplication.
- Notification failures do not fail pipeline executions.
- Notification delivery status is visible to the user.
- Desktop notifications open the relevant execution.
- External notifications are disabled by default.

---

# Phase 2 — Human Review and Deliverables

## Target: v1.7.0

### 2.1 Approval inbox

**Priority:** Critical
**Complexity:** Medium

Introduce a dedicated Review page containing all outstanding human
decisions across active executions.

### Inbox categories

- Awaiting approval.
- Awaiting manual edit.
- Awaiting retry.
- AI escalation.
- Budget approval.
- Pipeline memory approval.

### Proposed interface

```text
REVIEW INBOX                                      7 pending

Pipeline            Decision         Waiting     Priority
----------------------------------------------------------
Jira Test Plan      Approval         18m         High
Release Notes       Manual Edit      12m         Normal
Full Pipeline QA    AI Escalation     8m         High
Content Review      Approval          4m         Normal
```

### Implementation requirements

- [ ] Provide a unified pending-decision API.
- [ ] Surface decisions from linked child pipelines.
- [ ] Support filtering by pipeline and decision type.
- [ ] Support sorting by priority and waiting time.
- [ ] Display the reason for AI escalation.
- [ ] Resolve decisions directly from the inbox.
- [ ] Add pending decision counts to navigation.
- [ ] Update the inbox when decisions are resolved through other clients.

### Acceptance criteria

- Every unresolved human decision appears exactly once.
- Users can review work without opening individual execution pages.
- Decisions made through CLI, HTTP or MCP are reflected in the inbox.
- Stale approval requests cannot overwrite newer decisions.

### 2.2 Revision comparison

**Priority:** Critical
**Complexity:** Medium

Allow reviewers to understand what changed following a rejection or
automatic revision.

### Features

- Side-by-side comparison.
- Unified text diff.
- Markdown-aware presentation.
- Structured JSON comparison.
- Previous reviewer comments.
- AI gate feedback.
- Revision history.
- Added, removed and modified content highlighting.

### Example review experience

```text
Test Plan — Revision 3

Previous feedback:
"Include negative tests for expired subscriptions."

Changes:
+ Added 4 negative test scenarios.
+ Added subscription expiry boundary cases.
~ Updated 2 expected outcomes.
- Removed 1 duplicate scenario.

[Previous revision] [Current revision] [Compare]

[Approve] [Request changes]
```

Changes should be calculated deterministically. AI-generated change
summaries may supplement the diff but must not replace it.

### Acceptance criteria

- Reviewers can compare the current submission against the previously
  rejected submission.
- Comparisons identify the exact source revisions.
- Reviewer comments remain associated with the correct revision.
- Original content remains accessible.
- Comparing revisions does not require an additional AI call.

### 2.3 First-class output artifacts

**Priority:** High
**Complexity:** Medium

Introduce generated deliverables as native execution objects, separate
from agent logs and uploaded input files.

### Proposed configuration

```yaml
- id: generate_report
  runtime: codex
  prompt: Generate the final test report.

  artifacts:
    - name: test-report
      format: markdown
      source: output

  handoff: [human_review]
```

### Supported artifact types

- Plain text.
- Markdown.
- JSON.
- CSV.
- HTML.
- Explicitly declared files generated by code or plugin nodes.

### Artifact metadata

- Unique artifact ID.
- Name and content type.
- Producing execution and node.
- Creation timestamp.
- Revision number.
- File size.
- SHA-256 checksum.
- Approval status.
- Source artifact references.

### Implementation requirements

- [ ] Add artifact declarations to the pipeline schema.
- [ ] Store artifacts in execution-scoped storage.
- [ ] Provide artifact preview and download APIs.
- [ ] Add an Artifacts tab to execution details.
- [ ] Support artifact references between nodes.
- [ ] Link artifacts to approval decisions.
- [ ] Support artifact version comparison.
- [ ] Integrate artifact cleanup with execution retention.

### Acceptance criteria

- Generated artifacts survive server restarts.
- Historical artifact versions cannot be silently overwritten.
- Approvals reference the exact artifact version reviewed.
- Artifact downloads cannot access undeclared filesystem locations.
- Failed executions retain available artifacts for diagnosis.
- HTML and other active content are not executed during preview.

---

# Phase 3 — Dynamic Workflow Execution

## Target: v1.8.0

### 3.1 Foreach nodes

**Priority:** High
**Complexity:** High

Introduce dynamic fan-out based on structured data.

Existing parallel handoffs require the pipeline author to know the
number of branches in advance. A foreach node allows the execution
engine to determine the workload at runtime.

### Example: Generate a test plan for every Jira issue

```yaml
- id: generate_plans
  type: foreach
  items: "{{ output.issues }}"
  pipeline: jira-test-plan

  input: "{{ item.key }}"

  concurrency: 3
  max_items: 50
  on_failure: continue

  handoff: [summary]
```

### Example use cases

- Process every Jira issue returned by a search.
- Analyse multiple uploaded documents.
- Review every file in a change set.
- Generate test cases for each requirement.
- Process invoices independently.
- Compare multiple AI models against the same input.

### Execution model

Each item should have:

- A stable item ID.
- Its original input.
- An independent status.
- A linked child execution.
- Retry history.
- Final output or failure details.
- Associated usage and artifact references.

### Failure policies

| Policy | Behaviour |
|--------|-----------|
| fail_fast | Stop scheduling new items and terminate remaining work |
| continue | Complete remaining items and report failures |
| approval | Pause for a human decision concerning failed items |

### Implementation requirements

- [ ] Introduce the foreach node type.
- [ ] Validate structured array inputs.
- [ ] Support item and index template variables.
- [ ] Enforce iteration and concurrency limits.
- [ ] Preserve original item ordering in collected results.
- [ ] Persist individual item progress.
- [ ] Support cancellation propagation.
- [ ] Allow retrying failed items independently.
- [ ] Share execution budgets across all items.
- [ ] Display item progress in the execution diagram.

### Acceptance criteria

- An array of ten items produces ten independently tracked results.
- A concurrency setting of three never runs more than three items
  simultaneously, subject to the existing project-wide limit.
- Empty arrays complete with an empty result.
- Failed items can be retried without repeating successful items.
- Cancellation stops outstanding work.
- Server restarts preserve item history.
- Nested foreach operations cannot bypass execution limits.

### 3.2 Batch execution interface

Add a batch view for monitoring dynamic workloads.

```text
Jira Test Planning

Progress: 18 / 25

Completed:  16
Running:     3
Failed:      2
Pending:     4

[Retry failed] [Cancel remaining] [Download results]
```

Support item-level inspection, filtering and navigation to child
executions.

### Demonstration pipeline

Extend the existing Jira examples into a combined demonstration:

1. Accept a natural-language Jira search.
2. Generate and execute the search.
3. Produce a schema-validated array of issue identifiers.
4. Create a test plan for each issue.
5. Collect successful plans and failed-item information.
6. Generate a consolidated summary.
7. Request human approval.
8. Publish the approved report as an artifact.

---

# Phase 4 — Intelligent Knowledge Retrieval

## Target: v1.8.x

### 4.1 Selective knowledge retrieval

**Priority:** High
**Complexity:** High

The current knowledge-base implementation appends complete documents to
runtime input.

Introduce optional retrieval strategies to reduce unnecessary context
and improve relevance.

### Proposed configuration

```yaml
knowledge_bases:
  - name: product-documentation
    strategy: search
    top_k: 8
    max_chars: 20000
    citations: required
```

### Retrieval strategies

| Strategy | Behaviour |
|----------|-----------|
| full | Existing complete-document behaviour |
| search | Local full-text search |
| semantic | Optional embedding-based retrieval |
| hybrid | Combined keyword and semantic retrieval |

### Delivery order

1. Document chunking and metadata.
2. Local full-text search.
3. Retrieval preview and citation support.
4. Optional embedding providers.
5. Hybrid retrieval and ranking.

### Implementation requirements

- [ ] Create a local document index.
- [ ] Split documents into stable, identifiable passages.
- [ ] Detect changed and removed documents.
- [ ] Retrieve passages using execution input.
- [ ] Enforce configurable retrieval budgets.
- [ ] Store selected passage references against node runs.
- [ ] Display retrieved passages in execution details.
- [ ] Support citation validation.
- [ ] Provide a knowledge-base search preview.

### Acceptance criteria

- Existing knowledge-base configuration continues using full documents.
- Search works locally without an external service.
- Deleted documents do not appear in subsequent retrievals.
- Retrieval respects configured character limits.
- Users can inspect the exact passages supplied to an agent.
- Historical runs preserve evidence of the context originally used.
- Semantic retrieval is optional and explicitly configured.

---

# Phase 5 — Pipeline Testing and Quality Engineering

## Target: v1.9.0

### 5.1 Pipeline testing framework

**Priority:** Critical
**Complexity:** High

Introduce a native framework for testing pipeline behaviour without
requiring live AI services.

### Proposed commands

```text
signalbox test
signalbox test structured-triage
signalbox test --filter low-confidence
signalbox test --format junit
signalbox test --format json
```

### Proposed test definition

```yaml
pipeline: structured-triage

tests:
  - name: Low confidence requires human review

    input:
      customer: Acme
      summary: Invoice total does not match the order
      amount: 1200

    mocks:
      triage:
        category: billing
        severity: high
        summary: Invoice discrepancy
        actions:
          - owner: finance
            step: Verify the invoice amount

      on_call: Please confirm the disputed invoice amount.

      review:
        decision: approve
        feedback: Human verification required.
        confidence: low

    expect:
      visited:
        - triage
        - on_call
        - review
        - double_check

      waiting_at: double_check

      not_visited:
        - support_queue
        - send
```

### Supported assertions

- Execution status.
- Visited and skipped nodes.
- Required approval gates.
- Node invocation counts.
- Output schema validity.
- Structured output field values.
- Retry counts.
- Rework counts.
- Final output.
- Budget consumption.
- Artifact generation.
- Session consensus outcomes.

### Mocking requirements

- Mock individual node outputs.
- Supply ordered responses for retries and revisions.
- Simulate runtime failures.
- Simulate approval and rejection decisions.
- Simulate session turns.
- Mock child pipelines.
- Prevent unintended external calls and script execution.
- Fail explicitly when a required mock is missing.

### Acceptance criteria

- Tests run without AI credentials.
- Mocked tests do not invoke real external systems.
- Tests use the production execution engine and routing logic.
- Test state is isolated from normal execution history.
- Failed assertions identify the affected node and expected behaviour.
- Failed tests return a non-zero process exit code.
- Results are suitable for CI systems.

### 5.2 Save execution as test

Introduce a web UI action allowing users to convert existing executions
into reusable regression tests.

### Workflow

1. Open a completed or paused execution.
2. Select Save as test.
3. Choose which runtime responses to mock.
4. Select expected routing and output assertions.
5. Review and redact sensitive content.
6. Preview generated YAML.
7. Save and execute the test.

### Acceptance criteria

- Generated tests are editable YAML files.
- Captured executions can reproduce routing decisions offline.
- Sensitive data is excluded or explicitly reviewed before saving.
- Generated tests do not automatically repeat external side effects.

### 5.3 Live-model evaluations

Introduce a separate evaluation mode for measuring output quality when
prompts, models or runtime settings change.

```text
signalbox eval jira-test-plan
signalbox eval jira-test-plan --baseline previous
```

### Evaluation methods

- Exact field comparisons.
- Required content checks.
- JSON Schema validation.
- Deterministic scoring scripts.
- Optional LLM-based assessment.
- Human-reviewed reference outputs.

### Evaluation metrics

- Pass rate.
- Schema validity rate.
- First-pass approval rate.
- Average number of revisions.
- Average execution duration.
- Token consumption.
- Estimated cost.
- Quality score by model.

Live evaluations must be explicitly enabled and subject to runtime and
cost budgets.

Deterministic regression tests and live-model evaluations must remain
separate concepts.

### 5.4 Execution comparison

**Priority:** High
**Complexity:** Medium

Allow users to select two executions and compare their behaviour.

| Metric | Execution A | Execution B |
|--------|-------------|-------------|
| Duration | 12m 14s | 8m 32s |
| Runtime calls | 42 | 31 |
| Estimated cost | $2.41 | $1.62 |
| Reworks | 4 | 1 |
| Outcome | Rejected | Approved |

### Comparison dimensions

- Pipeline definition.
- Runtime and model settings.
- Prompt changes.
- Execution route.
- Agent inputs and outputs.
- Selected context.
- Knowledge-base passages.
- Revision history.
- Approval decisions.
- Generated artifacts.
- Duration and resource usage.

### Acceptance criteria

- Comparisons do not execute pipeline nodes.
- Missing historical information is identified explicitly.
- Changed, added and removed nodes are visible.
- Repeated node invocations are distinguishable.
- Reused work is identified separately from new work.

### 5.5 Improved execution recovery

Extend the existing restart mechanism with:

- Restart previews.
- Script-content fingerprints.
- Child-pipeline definition fingerprints.
- Knowledge-base version references.
- Warnings for previously executed mutating operations.
- Explicit confirmation before repeating declared side effects.
- Optional idempotency keys for external execution requests.

### Acceptance criteria

- Users can inspect which nodes will be reused or repeated.
- Changed scripts and child definitions produce visible warnings.
- Duplicate requests using the same idempotency key do not silently
  create additional executions.
- Recovery never claims an external operation is safe to repeat when
  its outcome is unknown.

---

# Phase 6 — Secure Team Adoption

## Target: v2.0.0

**Priority:** Critical before supported shared deployment
**Complexity:** High

SignalBox should continue supporting standalone local operation while
introducing an explicitly configured team mode.

Remote and shared deployment must not be promoted as supported until
the required access controls are implemented and verified.

### 6.1 Authentication

- [ ] Local authenticated accounts.
- [ ] OpenID Connect integration.
- [ ] Single sign-on support.
- [ ] Authenticated API access.
- [ ] Session expiration and revocation.
- [ ] Service identities for automation.

### 6.2 Role-based permissions

| Capability | Viewer | Reviewer | Operator | Author | Admin |
|------------|:------:|:--------:|:--------:|:------:|:-----:|
| View permitted executions | Yes | Yes | Yes | Yes | Yes |
| Review assigned work | No | Yes | No | No | Yes |
| Start executions | No | No | Yes | Yes | Yes |
| Cancel executions | No | No | Yes | No | Yes |
| Edit pipelines | No | No | No | Yes | Yes |
| Manage project settings | No | No | No | No | Yes |
| Manage users | No | No | No | No | Yes |

Roles should be composable and permissions enforced server-side.

### 6.3 Assigned and multi-person approvals

```yaml
- id: release_approval
  type: approval

  reviewers:
    - group: qa-leads
    - group: release-managers

  approval_policy:
    minimum_approvals: 2
    allow_self_approval: false
    require_comment: true
```

Support:

- Named reviewers.
- Reviewer groups.
- Minimum approval counts.
- Separation of duties.
- Approval expiry and reminders.
- Delegation.
- Verified reviewer identities.
- Invalidation of approvals when reviewed content changes.

### 6.4 Audit history

Record:

- Execution creation and cancellation.
- Approval and rejection decisions.
- Manual edits.
- Budget extensions.
- Pipeline changes.
- Configuration changes.
- Registry installations.
- Runtime permission changes.
- User and role administration.

Audit events should include actor identity, timestamp, action,
affected resource and outcome.

### 6.5 Secret management

Introduce managed references for credentials and sensitive configuration.

```yaml
runtimes:
  production:
    type: openai
    api_key_secret: production-openai-key
```

Requirements:

- Refer to secrets by name.
- Resolve credentials only when required.
- Avoid exposing secret values in the UI.
- Redact sensitive values from logs and exported tests.
- Support environment variables and operating-system credential stores.
- Prevent secret values from being included in registry packages.
- Maintain compatibility with existing environment-based configuration.

### Acceptance criteria

- Unauthenticated users cannot access protected resources in team mode.
- Permissions are enforced consistently across HTTP, CLI and MCP.
- Users cannot approve work outside their assigned permissions.
- Reviewer identities are derived from authenticated sessions.
- Audit records cannot be modified through ordinary execution APIs.
- Existing local-first projects remain usable without a mandatory
  external identity provider.

---

# 4. Technical Implementation Strategy

## 4.1 Architecture

Extend existing packages rather than replacing the execution engine.

| Component | Responsibility |
|-----------|----------------|
| [pipeline](./internal/pipeline/) | YAML declarations, validation and compatibility |
| [engine](./internal/engine/) | Budgets, foreach, approvals, artifacts and recovery |
| [runtime](./internal/runtime/) | Usage reporting and runtime metadata |
| [server](./internal/server/) | HTTP APIs and embedded web interface |
| [cli](./internal/cli/) | Test, evaluation and execution management commands |
| [knowledgebase](./internal/knowledgebase/) | Indexing, retrieval and citations |
| [mcpserver](./internal/mcpserver/) | Consistent programmatic access |
| [config](./internal/config/) | Project defaults and integration settings |

Introduce new packages only where a separate responsibility justifies
them.

Potential additions:

- `internal/testing` — pipeline test definitions and execution harness.
- `internal/artifact` — artifact metadata and storage.
- `internal/notification` — event delivery.
- `internal/auth` — authentication and authorisation.
- `internal/audit` — audit event persistence.

## 4.2 Implementation principles

Every new feature should follow this development order:

1. Define user-facing behaviour and failure semantics.
2. Define YAML configuration and validation.
3. Implement engine-level behaviour.
4. Add persistence and recovery support.
5. Add focused automated tests.
6. Expose HTTP APIs.
7. Add CLI and MCP support where appropriate.
8. Implement web UI functionality.
9. Add an executable demonstration pipeline.
10. Update documentation and release notes.

## 4.3 Backwards compatibility

- New YAML fields must be optional unless explicitly introducing a
  new node type.
- Existing execution records must remain readable.
- Existing pipelines must retain their current behaviour by default.
- Database migrations must preserve existing execution data.
- Unsupported exporter features must produce explicit errors.
- API additions should avoid breaking existing consumers.
- New external integrations must require explicit configuration.

---

# 5. Feature Dependencies

| Feature | Required foundation |
|---------|---------------------|
| Cost tracking | Runtime usage reporting and pricing configuration |
| Cost limits | Reliable usage accounting and budget enforcement |
| Budget approvals | Execution budget state and decision handling |
| Notifications | Persistent lifecycle events |
| Revision comparison | Stable revision lineage |
| Artifact comparison | Versioned artifact storage |
| Artifact approvals | Immutable artifact versions and checksums |
| Foreach | Structured collection input and child execution management |
| Batch recovery | Stable item identities and persisted progress |
| Semantic retrieval | Document chunking and indexing |
| Save execution as test | Deterministic test harness and redaction |
| Live evaluations | Test cases, scoring and resource budgets |
| Execution comparison | Historical definition and runtime metadata |
| Assigned approvals | Authentication and authorisation |
| Verified audit history | Authenticated actor identities |

Independent features may be developed in parallel.

---

# 6. Demonstration Pipelines

Each major feature should include a runnable example under
[testproject](./testproject/).

| Proposed pipeline | Demonstrates |
|-------------------|--------------|
| budget-control | Call limits and budget approval |
| notification-demo | Approval and completion notifications |
| revision-review | Human revision comparison |
| artifact-report | Generated reports and versioned artifacts |
| jira-batch-planning | Dynamic foreach and item-level recovery |
| invoice-batch | Processing multiple structured documents |
| knowledge-search | Selective retrieval and citations |
| model-evaluation | Comparing models against reference cases |
| team-release-approval | Multi-person approval policies |

Where practical, examples should support mock runtimes without requiring
external credentials.

---

# 7. Testing and Release Requirements

## 7.1 Automated testing

Every feature must include relevant coverage for:

- Successful execution.
- Invalid configuration.
- Runtime failure.
- Cancellation.
- Persistence and reload.
- Recovery where applicable.
- Parallel execution where applicable.
- Backwards compatibility.
- Explicit error reporting.

Use the existing development checks described in
[development.md](./help/development.md):

```bash
go build ./...
go test ./...
npm run test:ui
```

Run race detection on supported platforms for changes affecting
concurrency, worker ownership, shared budgets or persistence.

## 7.2 Reference workflows

Use existing pipelines as regression benchmarks:

- [Full Pipeline QA](./testproject/pipelines/QA.yaml)
- [Jira Test Plan](./testproject/pipelines/jira-test-plan.yaml)
- [Structured Triage](./testproject/pipelines/structured-triage.yaml)
- [Recovery Drill](./testproject/pipelines/recovery-drill.yaml)
- [Manuscript Review](./testproject/pipelines/manuscript-review.yaml)
- [OpenSpec Change](./testproject/pipelines/openspec-change.yaml)

## 7.3 Definition of done

A feature is complete when:

- [ ] Configuration is documented and validated.
- [ ] Engine behaviour is implemented and tested.
- [ ] Failure and cancellation behaviour is defined.
- [ ] Relevant execution state is persisted.
- [ ] Recovery behaviour is verified.
- [ ] Existing pipelines continue to function.
- [ ] API, CLI and web UI support are consistent where applicable.
- [ ] Sensitive data handling has been reviewed.
- [ ] A demonstration pipeline is available.
- [ ] Automated tests pass.
- [ ] User documentation is updated.
- [ ] Release notes are prepared.

---

# 8. Success Measures

Establish baselines using representative workflows before setting
numerical improvement targets.

| Objective | Measurement |
|-----------|-------------|
| Reduce execution cost | Estimated cost per successful execution |
| Improve reliability | Successful execution rate |
| Improve review efficiency | Median human decision waiting time |
| Reduce unnecessary rework | Average revisions per approved output |
| Improve first-pass quality | First-pass approval percentage |
| Improve recovery | Percentage of completed work reused |
| Improve testing | Percentage of reference pipelines with regression tests |
| Improve retrieval | Relevant passages selected versus total context supplied |
| Prevent uncontrolled execution | Calls started beyond authorised limits |
| Improve batch reliability | Items repeated unnecessarily during recovery |

Hard correctness targets:

- Zero unauthorised budget overruns for enforceable call limits.
- Zero repeated successful batch items during failed-item recovery.
- Zero external runtime calls during fully mocked tests.
- Zero approvals applied to stale artifact revisions.

---

# 9. Out of Scope

The following features should be deferred until the core roadmap is
complete or a demonstrated user requirement changes priorities:

- Full drag-and-drop pipeline designer.
- Distributed execution clusters.
- Mandatory cloud-hosted services.
- Public plugin marketplace.
- Autonomous pipeline modification.
- Additional runtime providers without a specific use case.
- Built-in model hosting.
- Mandatory external vector databases.
- Mobile application.

---

# 10. Recommended Initial Development Sprint

## Sprint 1 — Execution Accounting and Test Foundations

### Objective

Establish the shared foundations required for reliable execution control
and repeatable pipeline testing.

### Workstream A — Execution accounting

- [ ] Extend runtime call records with optional usage metadata.
- [ ] Introduce execution-level usage aggregation.
- [ ] Aggregate child execution usage without double counting.
- [ ] Add pipeline-level maximum call configuration.
- [ ] Implement atomic call-budget enforcement.
- [ ] Persist consumed budget state.
- [ ] Expose usage through execution details.
- [ ] Display call consumption in the web UI.

### Workstream B — Pipeline testing pilot

- [ ] Define the initial YAML test case schema.
- [ ] Implement scripted runtime responses.
- [ ] Support expected node visits and skipped nodes.
- [ ] Support expected approval states.
- [ ] Introduce the `signalbox test` command.
- [ ] Create regression tests for structured triage.
- [ ] Ensure test executions use isolated storage.

### Sprint acceptance criteria

1. A pipeline with a three-call budget cannot start a fourth AI call.
2. Parallel agents cannot bypass the shared budget.
3. A child pipeline consumes its parent's remaining budget.
4. A mocked structured-triage test completes without credentials.
5. A low-confidence verdict pauses at the human approval gate.
6. A routing change that bypasses that gate causes the test to fail.
7. Existing pipelines without new configuration continue to operate.

## Sprint 2 — Cost Visibility and Notifications

- [ ] Add configurable pricing.
- [ ] Calculate estimated execution costs.
- [ ] Add usage reporting to the dashboard.
- [ ] Introduce budget approval handling.
- [ ] Implement desktop notifications.
- [ ] Implement generic outbound webhooks.
- [ ] Add notification delivery history.
- [ ] Complete v1.6.0 documentation and demonstrations.

---

# 11. Long-Term Product Positioning

SignalBox should differentiate itself through controlled, transparent
and testable AI orchestration.

The objective is not simply to allow multiple AI agents to communicate.

The objective is to give users confidence that they understand:

- What each agent was asked to do.
- What information it received.
- What it produced.
- What changed between revisions.
- Why a decision was made.
- Who approved the result.
- How much the workflow consumed.
- Whether a change improved the outcome.
- How to recover when something goes wrong.

Every major feature should contribute directly to one or more of these
objectives.