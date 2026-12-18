# Execution budgets, usage and notifications

[Back to SignalBox](../README.md)

## Try the controls without a provider

From [testproject](../testproject/), run:

```powershell
signalbox test structured-triage
signalbox run budget-control --input "Draft a short outline"
```

The [budget-control](../testproject/pipelines/budget-control.yaml) example has two
mock steps but only one authorised call. Approve the increase to finish, or
reject it to stop. To try the same flow with a detached worker, run
`signalbox serve`, open **New run** and choose **budget-control**.

For [notification-demo](../testproject/pipelines/notification-demo.yaml),
choose **Enable desktop alerts** on the dashboard, grant browser permission
and start the pipeline. Keep a SignalBox tab open; it can be minimised.
Click the alert to review the execution. No webhook or mail account is needed.

## Limit a run

Add `budget` at the top level of a pipeline, or in `signalbox.yaml` for
project defaults. Each pipeline setting overrides just that default. Omit a
limit to leave it unset; configured limits must be positive.

```yaml
budget:
  max_calls: 60
  max_runtime: 30m
  on_exceeded: approval
```

`max_concurrent_calls` controls simultaneous work across the project.
`max_calls` instead limits how many runtime invocations **one execution
tree** can start. Standard agents, LLM gates, session turns and summaries,
orchestrator synthesis, local scripts, plugins and OpenSpec calls all count.
So do failures, manual and automatic retries, schema repairs and revisions.
Routing, human decisions and launching a child are not runtime calls.
Parallel branches reserve capacity before calling a runtime. Children spend
from the same pool, and any explicit child limit also applies to its subtree.

`max_runtime` measures active wall time, not the sum of parallel durations.
Waiting for a decision with no calls in flight pauses the clock; another
branch still working counts. Runtime-specific timeouts still apply.

- `on_exceeded: fail` (default) fails the execution and cancels outstanding
  work. It does not enter the normal retry loop.
- `on_exceeded: approval` requests **one more block of the original limit**
  for the exhausted resource. For example, 60 calls becomes 120, then 180.
  A time limit lets already-started calls finish, without replaying them,
  but holds further work for approval. A budget wait does not hold a runtime
  slot. Rejecting the request stops the execution tree.

Inspect the proposed totals before approving. Use **Increase budget** or
**Reject and stop**, the terminal prompt, or `signalbox show <execution>`
and `signalbox approve|reject <execution> --run <request-id>`. `--yes`
never grants more budget. Requests, limits, decisions, comments and the
supplied reviewer name are in history. A request is not a restart point.

The worker persists usage, reservations and decisions in the execution
database. Restarting `serve` does not reset a worker. A worker crash still
requires [explicit recovery](execution.md#recovery-and-restart); a restart
or rerun creates a new execution with a new budget. Carried-over runs are
labelled **reused**, not charged again. External side effects are not undone.

## Measure usage and configure prices

Open **Runtime calls** on a run for the model, duration and reported
input/output tokens. Cached input is part of input, not extra tokens.
Open **Dashboard → Outcomes & performance** for consumption over time,
cost by pipeline, agent, model and runtime, and retry and revision totals.
The selected top-level runs include their descendants once. A retry of a
repair can be in both breakdowns; do not add them to the total.

OpenAI-compatible APIs can report usage in JSON or the final stream event.
For endpoints that do not accept `stream_options.include_usage`, set
`stream_usage: false` on the runtime. Codex app-server and `codex exec`
can report usage when they provide token events. Other CLIs, missing
reports and unpriced models show **Unknown**, not free usage. Partial totals
show how many AI calls were measured. Local calls are reported separately.

To estimate spend, configure rates per million tokens by exact model name
in `signalbox.yaml`. These are illustrative rates, **not provider prices**:

```yaml
pricing:
  example-model:
    input_per_million: 2.00
    output_per_million: 8.00
    cached_input_per_million: 0.50
```

Without a cached rate or a reported cached count, all input is priced at
the normal input rate. Each call records the rates, source and calculation
version used. Estimates are rounded up to a nanodollar per call. They do not
include separate fees, discounts or billing adjustments. Cost per success
divides the fully priced cohort's spend by the number of completed runs;
it is unavailable for partial coverage or no completions.

### Token and estimated cost limits

Only use these limits with an OpenAI-compatible endpoint that **enforces a
known maximum on combined input and output tokens** and returns complete
usage. `max_tokens_per_call` declares that provider guarantee to SignalBox.
It is not a prompt estimate, a completion-only setting or an instruction to
the provider. Use a bound covering every model selectable on that runtime.
If you do not have such a guarantee, use call and time limits instead.

```yaml
# signalbox.yaml, alongside pricing above
runtimes:
  metered:
    type: openai
    model: example-model
    max_tokens_per_call: 32000
```

```yaml
# A pipeline using the metered runtime
budget:
  max_tokens: 500000
  max_cost_usd: 5.00
  on_exceeded: approval
```

All possible AI calls, including fallbacks and child pipelines, need
accounting support. A cost limit additionally requires pricing. Before
dispatch, SignalBox reserves the full declared token ceiling at the highest
applicable rate. It waits for outstanding reservations to settle before
asking for more. A call may not fit even if some budget remains. After the
call, measured usage replaces the reservation. Missing usage or a report
above the declared bound stops the run: SignalBox cannot reverse a charge
already made by a provider. This is not a provider-side spending cap.

## Configure alerts

Notifications are off by default. Put a `notifications` list in a pipeline
or `signalbox.yaml`. Project rules optionally filter by `pipeline`; otherwise
they apply to every matching execution, including children. Matching project
and pipeline rules for the same destination are deduplicated.

```yaml
# signalbox.yaml
notifications:
  - {event: waiting_approval, channel: desktop}
  - {event: budget_exceeded, channel: desktop}
  - {event: execution_failed, channel: webhook, destination: operations}
  - {event: waiting_retry, channel: teams, destination: support}
  - {event: llm_gate_escalated, channel: slack, destination: reviews}
  - {event: execution_completed, channel: email, destination: reports, pipeline: budget-control}

notification_destinations:
  operations: {channel: webhook, url_env: OPS_WEBHOOK_URL}
  support: {channel: teams, url_env: TEAMS_WEBHOOK_URL}
  reviews: {channel: slack, url_env: SLACK_WEBHOOK_URL}
  reports:
    channel: email
    smtp_addr: smtp.example.org:587
    from: signalbox@example.org
    to: [reviewer@example.org]
    username: signalbox
    password_env: SIGNALBOX_SMTP_PASSWORD
```

Keep only the rules, pipeline names and destinations you use. Restart `serve`
after changing project settings. Use `execution_started`, `execution_completed`,
`execution_failed`, `execution_interrupted`, `waiting_approval`,
`waiting_manual_edit`, `waiting_retry`, `budget_exceeded` or `llm_gate_escalated`.
Memory review uses `waiting_approval`; budget requests use `budget_exceeded`.

External delivery requires a named project destination. Supply actual URLs
and passwords through the process environment, not pipeline parameters or
checked-in YAML. Webhooks require HTTPS except on loopback; redirects are not
followed. Teams receives an Adaptive Card, Slack a text message, and generic
webhooks a JSON event. SMTP requires STARTTLS except for unauthenticated
loopback testing. Omit both `username` and `password_env` for an unauthenticated
relay.

Events include identifiers, event type and time, **not** prompts, input,
output, comments, attachments or provider errors. Keep identifiers non-sensitive.
Set `notification_base_url` to a trusted SignalBox UI base URL to include a
link in external deliveries. Do not expose the unauthenticated server publicly.

The SQLite queue survives server restarts. `serve` and foreground `run`
process external deliveries; queued work remains available when the server
is offline. A logged-in browser is not required for external channels.
Desktop delivery requires an enabled SignalBox tab. Delivery tries at most
three times, with backoff; delivery failure does not fail a pipeline.
Delivery can repeat if confirmation is lost: deduplicate by the stable
`Idempotency-Key` header for HTTP or `Message-ID` for mail.
**Notification history** shows attempts, status and sanitised failures.
Deleting or pruning an execution removes its deliveries.

## Offline pipeline test pilot

Use `signalbox test` for all `tests/*.yaml` and `tests/*.yml` suites or
`signalbox test <pipeline>` for one pipeline. The
[structured triage suite](../testproject/tests/structured-triage.yaml)
demonstrates both sides of a confidence gate. Each file holds one suite:

```yaml
pipeline: notification-demo
tests:
  - name: Stop before publishing
    input: Example
    mocks: {prepare: A proposed message}
    expect:
      visited: [prepare, review]
      waiting_at: review
```

Each test runs the real routing and schema checks in memory without writing
project history or delivering notifications. Use `params` for parameters,
`mocks` for one response per agent, and `sequences` for an ordered list of
responses to repeated calls. Text is passed through; objects become JSON.
`visited` and `not_visited` assert membership, not dispatch order. `status`
defaults to `completed`, or `waiting_approval` with `waiting_at`. A missing
mock, unsupported node, timeout or failed assertion returns a nonzero exit.

The pilot supports standard agents, LLM gates, orchestrators, sessions,
approvals and manual-edit waits. It rejects executable scripts, plugins,
OpenSpec, child pipelines, pipeline memory and hard token/cost budgets.
It does not fall back to live runtimes. This is a routing check, not an
evaluation of real-model quality.
