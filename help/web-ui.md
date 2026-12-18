# Web UI and execution lifecycle

[Back to SignalBox](../README.md)

## The web UI (`signalbox serve`)

Open `http://127.0.0.1:8484` in a desktop browser on the computer running
`signalbox serve` (or use your configured address). Browsing from
a phone or another computer is not supported.

The interface uses a digital rail control-centre theme: track-inspired navigation,
signal-coloured statuses, and pipeline diagrams. It respects the system's
reduced-motion preference.

See [Operational control](operational-control.md) to enable desktop alerts,
read usage and cost coverage, review a proposed budget extension or check
notification delivery history on an execution.

- **Dashboard** — the default landing page. The in-progress pipeline list
  refreshes every two seconds while the live tab is open; other dashboard data
  refreshes every minute. Reporting filters refresh the report immediately.
  The **Outcomes & performance** tab shows reporting; the separate
  **Live activity & retained history** tab shows running agent nodes (including sessions, orchestrators, and LLM gates,
  but not code, human gates, or pipeline junctions), top-level pipeline runs in
  progress, approvals/manual edits/retries needing attention, and the number of
  currently loaded pipeline definitions. Linked child runs contribute to agent
  and attention counts without counting the parent pipeline twice. Completed
  and failed totals cover retained execution history (including children), not
  just the latest page. Active runs and recent activity link to execution details.

  The reporting panels add **24-hour, 7-day (default), 30-day, and retained-history**
  windows and a pipeline filter. These select executions by creation time;
  pipeline filters match each execution's own pipeline, including children.
  Live activity and recent-history panels remain global on their own tab, regardless
  of the reporting filters. Switching tabs preserves the reporting filters.
  Reporting includes:

  - Successful completion and failure percentages, with completed, failed,
    canceled, rejected, and interrupted outcomes shown separately. Both rates
    use **all terminal runs** as their denominator; active runs are excluded.
    No samples are displayed as **No data**, not a misleading zero percent.
  - Median and nearest-rank p95 agent time and wait time are reported
    separately. Agent time sums finished calls, including retries. Wait time
    measures pauses for decisions. Parallel intervals may overlap. Elapsed
    time still includes waits. Missing or negative timings are
    excluded from duration samples without losing their outcome counts.
  - Throughput: completed runs in the selected creation-time cohort divided by
    elapsed window hours. For retained history, the window begins at the
    earliest matching retained execution. This is a cohort measure, not a count
    of all completions that happened during the window.
  - Retry frequency (runs with at least one recorded retry divided by all runs),
    successful runs after retry, and failed/recorded AI-call attempts. Attempts
    include unfinished calls, repairs and session turns; a recorded error
    marks a failed call. Reused nodes do not contribute retries, calls or node timings.
  - Per-pipeline outcomes, duration percentiles, retry counts and last failure;
    the eight slowest nodes by average elapsed time (including child nodes);
    and the eight longest-active top-level runs in the selected cohort.
  - Daily outcomes by UTC creation date and a Vigil duration sparkline over
    days with timed terminal runs, with an expandable exact-values table.
    Charts show at most the latest 30 calendar days, including empty days;
    overall metrics still cover the entire selected window.

  Main analytics count top-level executions only; linked children are reported
  separately to avoid inflating parent outcome counts. Metrics cover all matching
  retained history, not just the eight recent executions on screen. Deleted or
  retention-pruned executions are not included. Vigil is pinned and bundled
  locally under its MIT license; no CDN is required.

  ![SignalBox dashboard with pipeline activity and recent executions](../image/dashboard.png)
- **Executions** — live list of every run with status and pending-approval
  badges; click through to a per-agent timeline showing inputs, outputs,
  orchestrator stages, and errors. The execution page includes a live pipeline
  diagram, centred status lights, and automatic diagram scrolling to active
  work. Running nodes are green, failures/retry waits/rejections are red,
  waiting nodes are amber, completed nodes are green, and canceled/interrupted
  nodes are gray. Agent run cards can be collapsed to show only the node title,
  type, and status; their expanded state is preserved during live updates.

  ![Execution waiting for human approval](../image/workflow.png)
- **New run** — pick a pipeline, preview its agent flow, and send an input
  into it. Opening New run (or clicking it again) reloads pipeline YAML from
  disk, so added and edited pipelines are available without restarting the server.
- **Pipelines** — a searchable board of pipeline tiles for the loaded definitions.
  Choose a tile to see just that pipeline's agents, types, runtimes, handoffs,
  and stages. Each agent with a prompt has a collapsed **prompt** panel beneath
  its row showing the prompt as written in the YAML (parameter placeholders such
  as `${{ params.topic }}` are left unresolved); orchestrators list each stage's
  synthesis prompt followed by the final synthesis prompt. A searchable,
  scrollable submenu under **Pipelines** lets you
  switch between definitions; **All pipelines** returns to the board and schemas.
  Pipeline detail links can be bookmarked, and **Run** preselects that pipeline.
  The dropdown arrow beside **Run** offers **Export Python** (download a Python
  version of the pipeline) and **Edit**. Use **New pipeline** to create a YAML
  file or **Edit** from this menu to modify its source. The editor writes to
  the configured `pipelines_dir`, preserves comments/whitespace, and validates the graph,
  runtime/code references, and duplicate pipeline names before saving.
  Filenames must be `.yaml` or `.yml` files, not paths. Existing filenames are
  read-only in the editor, and a new file never overwrites an existing one.
  Stale saves are rejected if the file changed on disk. **Reload** discards a
  draft and reads the current file; drafts survive navigation between pages.
  **Edit pipeline files** remains available when malformed YAML prevents
  pipeline loading, so invalid files can be repaired. The starter template
  uses `mock`; select a runtime defined in your project when adapting it.
  Successful saves are available to new runs without restarting the server.
  ![Searchable pipeline board](../image/pipelines.png)
- **Settings** — edit the project configuration as YAML. Saving validates the
  configuration, runtime definitions, and pipeline references while preserving
  comments and whitespace. Reload reads the current file from disk; a stale
  save is rejected rather than overwriting external edits. Restart the server
  after saving to apply runtime, concurrency, watcher, and server settings.
- **Triggers** — inspect schedules, API polls, file watches and database polls
  configured in `triggers.yaml`. New projects have no enabled triggers.
- **Watchers** — view, add, edit, or delete command pollers in `signalbox.yaml`.
  Arguments are entered as a JSON array of strings. Changes are validated
  against the project and pipeline definitions and reject stale saves. Reload
  reads the current configuration from disk. Restart the server to apply changes;
  this page shows configuration, not live poll status or activity.
- New run, Pipelines, and execution details draw pipelines as track diagrams:
  agents that run one after
  another sit on a single line, while agents that run in parallel (orchestrator
  stages and handoffs to several agents) split onto parallel tracks that rejoin
  where their outputs are collected, including at an agent that joins several
  branches.
  Rejection-only branches sit above the main flow, with dashed red rejection
  arrows and return links to existing review nodes. In narrow desktop windows,
  diagrams scroll within their containers and navigation moves above the
  content. Diagrams use a dark control-centre palette, with coloured tracks
  and signal aspects for execution states.
- Pending decisions appear below the execution diagram, before the other
  agent runs. Approval gates show the input for review, approve/reject
  buttons and an optional comment.
  Rejection follows `reject-to` if configured. Otherwise, it sends work back
  after the last upstream approved gate in the same stage/scope, or retries
  the immediate upstream agents if there is no earlier approved gate. Notes
  are appended under `--- rejection notes from <gate> ---`. Without either an
  explicit route or upstream work to retry (for example, an approval is the
  entry), rejection ends the execution.
- When a runtime call fails, that run pauses as `waiting_retry` with a
  **Retry** button; parallel branches keep running, but nothing downstream of
  the failure proceeds. Retry re-invokes the agent with the same input; use
  **Cancel** to give up. `signalbox run` prompts `retry? [y/N]` instead (with
  `--yes`, failures are not retried and the execution fails). Code nodes with
  explicit `codes` mappings instead follow their configured success, terminal
  fail, or rejection-style retry outcome as described above.
- **Rerun** starts a new execution with the same pipeline and input, using the
  pipeline definition currently on disk. **Delete** removes a finished
  execution and its stored history; cancel a running execution first.
- Session runs show their transcript grouped by round, with ✓ marks on
  agreeing turns, any chunk directives each turn applied or rejected, and a
  consensus / no-consensus banner. Diagrams draw a session as an interchange
  with one ring per participant and list the participants below it.
  Executions with chunks show a **Chunks** table; while the execution is
  running you can add chunks, mark them done, or remove them.
- Runs with a `context` strategy show a **context** section listing the
  included earlier outputs, any truncation, and the exact appended text. The
  Pipelines table and diagram tooltips show each node's strategy.
- **Registry** — browse, inspect, install, and publish versioned pipeline
  packages when a registry is configured (see [Pipeline registry](registry.md#pipeline-registry)).

Execution history is persisted in `.signalbox/executions.db`, so it survives
restarts. Existing JSON records in
`.signalbox/executions/` are imported automatically the first time the database
opens. The default retention limit is 1,000 terminal executions; set
`execution_retention` in `signalbox.yaml` to change it, or to `0` to keep
history indefinitely. In-progress executions are not pruned.
Interrupted standard-agent, code, `llm_gate`, and session cards offer **Retry from here**,
which starts a new execution at that call with its saved input, using the
current pipeline definition. Completed work that the call does not lead to is
carried into the new execution rather than repeated, and an interrupted session
resumes its transcript. Finished executions also offer **Restart from here** on
top-level runs and **Restart from this stage** on orchestrator stages; see
[Recovery and restart](execution.md#recovery-and-restart). **Rerun** starts the whole
pipeline from its original input instead.

The server has no authentication. Anyone who can reach it can launch configured
commands, approve work and edit project settings. Keep the default loopback
address or [restrict network access](configuration.md) to trusted clients.
Run only trusted pipeline definitions and scripts.

### Export Python

To download a standalone Python version of a saved workflow, open its pipeline
page and select **Export Python**. The script runs the supported YAML behavior
without SignalBox; it is not a wrapper around the SignalBox CLI or server.
Unsupported features produce an explicit error. See
[Python export](command-line.md#export-a-standalone-python-runner) for supported
workflows, prerequisites, file export and resume options.

### Execution process lifecycle

Every top-level execution launched through `serve` runs in its own detached
SignalBox worker process. This includes dashboard, HTTP, MCP and CLI starts,
watcher starts, reruns, and recovery/restart actions. Child pipelines stay in
their parent's worker; workers do not start another dashboard or HTTP server.
Closing or killing `serve` does **not** cancel these executions. Runtime calls
continue, and pending approvals, manual edits and retries remain available
when you restart `serve` in the same project with the same state directory.
Use **Cancel** (or `signalbox cancel`) to stop an execution explicitly.
Watchers themselves stop with `serve`; already launched work continues.
Workers use serve's launch-time project settings and reload pipeline YAML for
new executions. Live executions keep their own definitions; restart serve to
apply changed runtime settings to future workers.

The internal `_worker` command is not a user interface: it requires a
single-use, random launch capability supplied by `serve`. Controls travel
through a private SQLite queue, not an unauthenticated worker network port.
The existing HTTP API, CLI and MCP interfaces still target `serve`, which
routes mutations to the owning worker. Launches and controls require an
acknowledgement; errors and timeouts are not reported as successful execution.
A timed-out control may already have taken effect: inspect state before
retrying it. Queue commands are never replayed after worker failure.

Workers renew a durable 30-second ownership lease and hold an OS-level lock.
Opening state from another server or a foreground `signalbox run` leaves live
owners alone. A crashed worker (released OS lock) or expired lease marks its
unfinished executions/runs **interrupted**, never completed; there is no
automatic execution replay. Classification occurs when state opens or during
the running server/workers' periodic checks. Expired owners are fenced from
further writes. Restart interrupted work explicitly using the existing
recovery actions. Runtime slots held by a paused, fenced process are retained
until its call returns or its process exits, to avoid exceeding concurrency.

Worker stdout/stderr go to `.signalbox/workers/<owner-token>.log`, independently
of the UI connection. Failed worker commands, failed runtime calls (including
automatic retries and calls awaiting manual retry), and terminal node failures
are logged with operation or execution/node/run identifiers and the error.
The `serve` console also logs HTTP error responses and abnormal worker exits
with their log paths. Logs may contain error details from external runtimes;
treat them as private project data.

Serve logs the worker PID and log path at launch; the
worker log records its execution ID. Logs and small ownership lock files are
retained for diagnosis and may be archived/removed after their workers exit;
execution-history retention does not rotate them. Protect the project state
directory as local execution data; it contains uploads and queued controls.

On Windows workers detach from the console and break away from the server's
process job. Workers and runtime subprocesses start without console windows;
their output is captured rather than shown in new terminal windows.
If a service/CI host forbids job breakaway, launch fails explicitly;
configure that host to permit it. On Unix workers start a new session.
Use an installed/built binary for long-lived service work: `go run` uses a
build-cache executable whose later removal is outside SignalBox's control.
Do not delete/move state or replace an executable still in use by workers.
Workers survive **serve** restarts, not machine shutdown, user-session teardown,
or an external supervisor explicitly killing the workers. Foreground
`signalbox run` remains attached and interactive; it does not survive its own
process terminating.
