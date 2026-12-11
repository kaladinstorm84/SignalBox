package cli

// Templates written by `signalbox init`.

const configTemplate = `# SignalBox project configuration.
version: 1
project: %s

# Directory containing pipeline YAML files.
pipelines_dir: pipelines

# Directory where execution history is stored.
state_dir: .signalbox

# Maximum number of terminal executions to retain (0 keeps history forever).
execution_retention: 1000

# Maximum number of runtime calls running at once; additional calls queue.
max_concurrent_calls: 4

server:
  host: 127.0.0.1
  port: 8484

# Runtimes map agent "runtime" names to AI backends.
# Types: openai (OpenAI-compatible API), codex, claude, copilot (local agent
# CLIs), cli (any custom command), mock (deterministic echo for demos/tests).
runtimes:
  mock:
    type: mock

  # openai:
  #   type: openai
  #   model: gpt-4o
  #   api_key_env: OPENAI_API_KEY   # key is read from this env var
  #   # base_url: https://api.openai.com/v1   # any OpenAI-compatible endpoint

  # claude:
  #   type: claude                  # runs: claude -p "<prompt>"
  #   # command: claude
  #   # args: ["-p"]
  #   # timeout_seconds: 600

  # codex:
  #   type: codex                   # runs: codex app-server (one session per call)
  #   # args: ["exec"]             # opt out: one-shot codex exec "<prompt>"
  #   model: gpt-5.4               # default; pipeline model overrides win
  #   reasoning_effort: high       # model-dependent effort level
  #   speed: standard              # fast requests priority service (extra cost)

  # copilot:
  #   type: copilot                 # runs: copilot -p "<prompt>"

  # custom:
  #   type: cli
  #   command: my-agent
  #   args: ["--quiet"]
  #   prompt_mode: stdin            # "arg" (default) or "stdin"
  #   model_arg: --model
  #   reasoning_effort_arg: --effort # only if the custom CLI supports it
  #   speed_arg: --speed             # receives standard or fast

# Optional polling triggers. A changed, non-empty command output starts the
# named pipeline with that output as input. Watchers run under signalbox serve.
# watchers:
#   - name: issue-feed
#     command: jira
#     args: [issues, list, --project, OPS, --output, json]
#     interval: 5m
#     pipeline: default
`

const defaultPipelineTemplate = `# A demo using mock AI agents, a Python plugin and a knowledge base in sequence.
# Requires Python 3 available as python on PATH; no AI credentials are needed.
# Configure real runtimes in signalbox.yaml when ready.
name: default
description: >-
  Demo flow: triage passes the brief to research, analysis, then drafting in
  sequential orchestrator stages. A Python plugin counts the completed draft
  before a human approves it and the publisher agent finishes.
entry: triage

agents:
  # A standard agent accepts a handoff (when several agents hand off to it,
  # it waits for all of them and runs once) and hands off to one or more
  # agents, or to a single orchestrator.
  - id: triage
    type: standard
    runtime: mock
    description: Classifies the incoming request and frames the task.
    prompt: |
      You are the triage agent. Restate the request as a clear task brief.
    handoff: [coordinator]

  # An orchestrator accepts handoffs from many agents (fan-in) and runs its
  # stages in order. Stages run sequentially; agents within each stage run in
  # parallel and their chains finish before the next stage begins.
  - id: coordinator
    type: orchestrator
    runtime: mock
    description: Runs research, analysis and drafting in dependency order.
    stages:
      - id: research
        agents: [researcher]
        prompt: |
          Summarize the research findings for the analyst. Preserve relevant
          facts and clearly identify anything that still needs investigation.
      - id: analysis
        agents: [analyst]
        prompt: |
          Analyze the research findings above. Summarize the evidence, risks
          and open questions for the writer.
      - id: drafting
        agents: [writer]
    handoff: [review]

  - id: researcher
    type: standard
    runtime: mock
    description: Gathers background information.
    prompt: |
      You are the researcher. List the key facts relevant to the brief.
    # No handoff: inside an orchestrator stage this hands back to the
    # orchestrator.

  - id: analyst
    type: standard
    runtime: mock
    description: Analyses risks and constraints.
    prompt: |
      You are the analyst. Analyze the research findings in your input.
      Identify evidence, risks, constraints, and open questions.

  - id: writer
    type: standard
    runtime: mock
    knowledge_bases: [project-handbook]
    handoff: [word_counter]
    description: Produces the draft using the project's writing policy.
    prompt: |
      You are the writer. Produce a polished draft from the stage context.
      Follow the writing policy in the attached project handbook.

  # Counts the writer's output and passes the draft along with the count.
  - id: word_counter
    type: plugin:word-count
    description: Counts the completed draft before human review.

  # An approval node pauses the execution until a human approves or rejects
  # it in the web UI (signalbox serve) or the terminal (signalbox run).
  - id: review
    type: approval
    description: Human review of the draft before publishing.
    handoff: [publisher]

  - id: publisher
    type: standard
    runtime: mock
    description: Final formatting and delivery.
    prompt: |
      You are the publisher. Format the approved draft for delivery.
`

const wordCountPluginTemplate = `description: Count words in the handoff text.
language: python
entry: main.py
timeout_seconds: 30
`

const wordCountScriptTemplate = `import sys

text = sys.stdin.read()
sys.stdout.write(f"Draft word count: {len(text.split())}\n\n--- Draft ---\n{text}")
`

const projectHandbookTemplate = `# Writing policy

- Keep drafts concise and relevant to the original request.
- Distinguish facts from assumptions and flag missing information.
- Use Markdown headings and short bullet lists when helpful.
`

const gitignoreTemplate = `# SignalBox execution state
.signalbox/
`

const agentsTemplate = `# SignalBox Project Guide

This directory is a SignalBox project. Pipelines are YAML files that define
AI agents, staged orchestration, multi-agent discussions, code steps, script
plugins, OpenSpec commands, child pipelines, quality gates and human
approvals. Knowledge bases provide reusable reference documents for AI agents.
The Pipeline reference section below lists every pipeline feature.

## Project layout

- signalbox.yaml configures runtimes, paths and the server.
- pipelines/ contains executable pipeline definitions.
- shared/ contains reusable pipeline and agent templates.
- schemas/ contains JSON Schemas used by pipelines.
- libs/ contains scripts used by code steps.
- plugins/<name>/ contains a plugin.yaml descriptor, entry script and helpers.
- knowledge-bases/<name>/ contains the text documents in a knowledge base.
- .signalbox/ stores local execution state; do not edit or commit it.

The starter default pipeline passes work through sequential research,
analysis and drafting stages, then uses the word-count plugin on the draft.
The project-handbook knowledge base is attached to the writer.
Install Python 3 as python on PATH before running it; its AI agents use
mock, so no AI credentials are needed.

## Working in this project

- Check the existing config and pipeline conventions before making changes.
- Keep changes within the requested project files; do not add runtimes or
  change project configuration unless asked.
- Never put API keys, passwords or other secrets in project files. Use
  environment variables for credentials.
- Prefer deterministic code steps for parsing, calculations and validation.
  Prompts should specify the task, evidence requirements and expected output.
- Run signalbox validate after changing signalbox.yaml, pipelines/, shared/,
  schemas/, plugins/ or knowledge-bases/, and address all reported errors.
- Test code-step and plugin scripts with representative input, including error
  cases. Validation does not execute scripts or read attached knowledge text;
  also run a small pipeline that uses the changed plugin or knowledge base.

## Pipeline conventions

- Keep each pipeline in its own .yaml file under pipelines/, with a name that
  is unique across the project.
- Use descriptive agent IDs and prompts that state the role, task and output
  format. Ask agents to cite evidence and identify uncertainty rather than
  inventing facts.
- Give approval and quality-gate nodes concrete review criteria.
- Reuse shared templates where appropriate, and keep reusable files outside
  pipelines/ so they are not loaded as standalone pipelines.
- Reference only runtimes, schemas, plugins, knowledge bases and MCP servers
  that already exist in the project unless asked to add them.
- Include a sample command when documenting a pipeline:
  signalbox run <pipeline> --input "..."

## Pipeline reference

signalbox validate checks values, references and node-specific constraints.
Many unknown YAML keys are silently ignored, so validation alone does not
catch every typo; check field names against this reference.

### Top-level keys

| Key | Purpose |
|-----|---------|
| name | Required. Unique pipeline name used by run, chaining and the registry. |
| description | UI text; may use ${{ params.name }}. |
| entry | Node that receives the run input; defaults to the first agent. |
| agents | Required list of nodes. Each needs a unique id; type defaults to standard. |
| params | Typed values chosen when a run starts (see Parameters). |
| input | input: {schema: name} validates the run input before anything runs. |
| files | Uploads the pipeline accepts (see File uploads). |
| variables | Environment variables for this pipeline's steps. |
| imports, templates | Reuse agent definitions from other files (see Imports). |
| version | Semantic version such as 1.2.0, used by registry publish. |
| schema | Pipeline format version (1). Newer values are rejected. |

### Node types

| type | Use it for | Requires |
|------|------------|----------|
| standard | One AI call with a prompt. | runtime |
| orchestrator | Sequential stages of parallel agents, with optional synthesis. | stages |
| approval | Human approve/reject; approval passes the payload unchanged. | - |
| llm_gate | Automated approve/reject/escalate verdict by an AI runtime. | runtime, prompt |
| manual_edit | A person edits the payload before it continues. | - |
| code | A local python, javascript or powershell script. | language, code-source |
| plugin:<name> | A reusable script plugin from plugins/<name>/. | - |
| openspec | An OpenSpec CLI command; no AI runtime. | openspec.args |
| session | A multi-round discussion between participant agents. | participants (2+) |
| pipeline | Another pipeline run as a linked child execution. | pipeline |

### Node fields

| Field | Accepted on | Purpose |
|-------|-------------|---------|
| id, type, description | all | Identity, node type and UI text. |
| extends | all, plus templates | Inherit one or more templates before validation. |
| handoff | all except session participants | Next nodes and conditional routes. |
| additional-input | all except session participants | Wait for and append other nodes' outputs. |
| format | all | true renders Markdown output in the web UI. |
| variables | all | Environment variables for processes the step starts. |
| runtime, prompt | standard, llm_gate, orchestrator | Named runtime and instructions. |
| model, reasoning_effort, speed | standard, llm_gate, orchestrator | Overrides with a scalar runtime; grouped runtime uses model, effort, speed instead. |
| timeout_seconds | standard, llm_gate, orchestrator, code, openspec | Per-call timeout. |
| retry | all except approval and manual_edit | Automatic retries after errors. |
| reject-to | approval, llm_gate | Node that reworks rejected output. |
| max_reworks | llm_gate | Automatic rework limit, 0-10. |
| context | standard, code, plugin, llm_gate, session | Append earlier execution outputs. |
| output | standard, code, plugin, llm_gate | JSON Schema contract for the output. |
| files | standard, code, plugin, llm_gate, pipeline | Uploaded-file delivery. |
| files_budget | standard, code, plugin, llm_gate | Character budget; requires files: inline. |
| knowledge_bases | standard, llm_gate, orchestrator, session | Attach knowledge documents. |
| mcp | standard, llm_gate | Grant registered MCP servers and tools. |
| stages | orchestrator | Ordered stages. |
| language, code-source, codes | code | Script settings. |
| openspec | openspec | command and args. |
| participants, turn_order, moderator, max_rounds, consensus, summary_agent, chunks | session | Discussion settings. |
| pipeline, from, until, params | pipeline | Child pipeline selection. |

Plugin nodes take their language, entry script, timeout and exit codes from
plugin.yaml and must not repeat them.

### Handoffs, joins and routing

- handoff: [a, b] hands the output to every listed node; several targets run
  as parallel branches. A handoff to an orchestrator must be the only target.
- A node with no handoff ends its chain. Outside an orchestrator its output
  becomes an execution result; inside a stage it returns to the orchestrator.
- Joins: a node with several inbound handoffs waits for all of them and runs
  once on the combined input, each part headed "--- handoff from <id> ---".
  Routes whose condition is not met are removed from join expectations, so
  conditional branches can reconverge.
- additional-input: [id] waits for those nodes' completed outputs and appends
  each under "--- additional input from <id> ---".
- Normal handoff cycles are invalid; loop back only through reject-to.

A handoff entry can also be a route with to, condition and input:

| condition | Nodes | Runs when |
|-----------|-------|-----------|
| (none) | all | Normal completion, gate approval or escalation, session consensus. |
| always | all | Any routed outcome, including rejection and no consensus; not runtime failure or cancellation. |
| on_approve, on_reject | approval, llm_gate | The decision matches. |
| on_escalate | llm_gate | The gate escalates or exhausts max_reworks. |
| on_consensus, on_no_consensus | session | The discussion outcome matches. |
| output.path == value, output.path != value | nodes with output.schema | The structured field comparison holds. |

Field comparisons use JSON literals ("high", 3, true, null) and index arrays
as output.items.0.owner; a missing field compares as null. On gates they are
evaluated only on approval and read the verdict document, not the reviewed
payload. On successful completion with no matching route, the output becomes
a result.

input replaces the payload sent to the target. It substitutes only
{{ input }} (what the node received), {{ output }}, {{ comment }} (reviewer or
gate feedback) and, with output.schema, {{ output.path }}. It is plain text
substitution, not an expression language. For llm_gate, {{ output }} is the
reviewed payload, while {{ output.path }} reads the structured verdict.
Use explicit on_approve routes on LLM gates when their normal destinations
must not also run during escalation. Rework takes precedence over rejection
handoffs; always is not a finally/error handler.

### Approvals, LLM gates and manual edits

- approval pauses for a person in the web UI or terminal. Approval passes the
  payload through unchanged. On rejection it follows reject-to if set, then
  an on_reject or always route if present; otherwise it reruns the work after
  the last approved gate in the same scope, or the immediate upstream nodes.
  Reviewer notes are appended to the rework input.
- llm_gate states its criteria in prompt. SignalBox instructs the runtime to
  return a verdict such as {"decision": "approve", "feedback": "..."} with
  decision set to approve or reject; invalid verdicts fail clearly.
  Approval passes the reviewed input onward, not the verdict JSON.
  reject-to and a positive max_reworks must be set together.
  After the limit, another rejection ends the execution unless an
  on_escalate route exists. on_escalate must reach an approval node; with it
  the gate may also return "escalate" to request human review.
- reject-to targets a non-orchestrator node in the same stage or scope whose
  handoffs lead back to the gate. Nodes reachable only through reject-to run
  only after a rejection, receiving the reviewed payload plus feedback.
- manual_edit pauses for a person to rewrite the complete payload; the edited
  text becomes the next node's input. It has no runtime or prompt.

### Orchestrators

An orchestrator fans in all inbound handoffs, then runs stages in order. Each
stage needs a unique id and a nonempty agents list. These agents run in
parallel; their chains finish before the next stage begins. Stages may use
any non-orchestrator nodes, but cannot lead into another orchestrator.
A stage prompt synthesizes that stage's outputs with the orchestrator's
runtime; otherwise the outputs are concatenated. The
orchestrator's own prompt synthesizes the final output. A runtime is needed
only when the orchestrator or a stage has a prompt. pipelines/default.yaml
shows a complete orchestrator. Joins and rework are scoped to each stage;
additional-input cannot depend on work in a later stage.

### Sessions and chunks

A session runs a discussion between participants: standard agents that only
the session invokes. They cannot be the entry, a handoff, reject-to or
additional-input target, or a stage agent, and cannot set handoff, reject-to,
additional-input, retry or context; set retry and context on the session
instead. Each participant belongs to only one session.

- turn_order: round_robin (default) or moderator, which requires moderator
  (a participant who speaks first each round).
- max_rounds: 1-20, default 5. summary_agent (a participant) writes the final
  output; otherwise the output is Markdown minutes of the transcript.
- consensus.method: vote (default) ends when all, or with require: majority
  more than half, of the participants write consensus.keyword (default
  "VOTE: AGREE") on its own line in one round. moderator_decides ends when the
  required summary_agent writes "CONSENSUS: REACHED"; keyword and require
  apply only to vote.
- chunks: {enabled: true, initial: [titles]} tracks work items with IDs such
  as C-001. Participants write CHUNK_ADD: title, CHUNK_DONE: C-001 or
  CHUNK_REMOVE: C-002 on their own lines. consensus.require_chunks_done
  withholds consensus while any execution chunk is pending. At most 100
  initial chunks are allowed; each title is a nonblank line of up to 200
  characters.
- Running out of rounds follows on_no_consensus or always routes; without one
  the execution is rejected.

Session turns use the participants' prompts, runtime settings, MCP grants,
knowledge bases and variables. Standalone-node output contracts and file
delivery are not applied to participant turns.

### Pipeline chaining

A pipeline node runs another loaded pipeline by name as a linked child
execution and hands off the child's final output; several final outputs are
joined and labelled by agent. The child receives the node's input as its run
input. from and until select a section (top-level agents of the child; until
stops only that agent's handoffs, not parallel branches that bypass it).
Section nodes cannot require additional-input from outside the section.
params passes values for the child's declared params and may use the
parent's ${{ params.name }}. files: inherit
shares the parent's uploads. Child approvals, edits and failed calls surface
on the parent execution. A failed or canceled child follows the node's retry
policy; a rejected child rejects the node and follows the parent's rework
rules. Canceling the parent cancels its children. Nesting is limited to 5
levels and reference cycles are invalid. Restart or rerun the parent, not an
individual child.

### Code steps

code-source is a script file path, resolved relative to the project root
(absolute paths also work; inline code does not). Scripts run from the
project root with the user's permissions, not in a sandbox.
language is python, javascript or powershell,
run with python, node or powershell from PATH. The full input arrives on
stdin; stdout is the output and stderr holds diagnostics. timeout_seconds
defaults to 600. Optional codes: {success: 0, fail: 1, retry: 2} must define
all three distinct, non-negative exit codes: fail ends the execution and retry
rejects the result back to upstream work with stdout and stderr as feedback.
Unmapped nonzero exits, including those without codes, are runtime errors:
retry applies before waiting for a manual retry. Prefer a plugin for scripts
reused across pipelines.

### OpenSpec commands

An openspec node runs openspec with openspec.args (a required list; each item
may use ${{ params.name }} and stays one argument, without shell parsing).
openspec.command optionally overrides the executable. The command runs in the
project root; incoming handoff text is not passed to it, and stdout becomes
the output. Install and initialize OpenSpec separately. runtime, prompt,
model, mcp, knowledge_bases, context, files and output are not supported. Use
a handoff input template combining {{ input }} and {{ output }} to keep the
incoming requirements. Retrying a mutating command can repeat side effects.

~~~yaml
- id: change_status
  type: openspec
  timeout_seconds: 60
  openspec:
    args: [status, --change, "${{ params.change }}", --json]
  handoff: [planner]
~~~

### Structured output and schemas

Put JSON Schema files (.json, .yaml or .yml) in schemas/ and reference them by
file name without the extension. output: {schema: name} makes a node's answer
a validated JSON document; bare JSON, a fenced json block or prose around one
JSON value is accepted, and the output becomes the indented document.
on_invalid: repair (default for AI nodes) re-invokes the node with the
validation errors up to max_repairs times (0-10, default 2); fail (default for
code) fails at once. max_repairs requires on_invalid: repair. Schemas default
to JSON Schema 2020-12; $refs must stay within the schema document.
Pipeline input: {schema: name} requires a matching JSON run input before any
node starts. Unlike output extraction, run input must be a JSON document.
An llm_gate schema validates the verdict, not the reviewed payload, and must
include string fields decision and feedback; add escalate to the decision
enum when the gate has an on_escalate
route. The mock runtime answers schema nodes with a sample document using the
first enum values, so routes can be tested without AI credentials.

### Parameters

params declare values referenced as ${{ params.name }}. A scalar is shorthand
for an optional string with that default (writer_model: "").

- type: string (default), integer, number, boolean or file (the name of an
  uploaded file). values restricts the value to a list. required: true
  cannot be combined with a default; optional params without a default are
  empty. A file param cannot have default or values. At most 50 params;
  names use letters, digits and underscores and cannot start with a digit.
- description explains a param in the run form. File params select an
  uploaded filename, not a local path; deliver its contents with the node's
  files setting.
- References are substituted into the pipeline and agent descriptions,
  prompts, model, effort and speed, handoff input templates, stage prompts,
  retry model/effort/speed, chunk initial titles, openspec args and child
  pipeline params. IDs, runtime names and routes cannot be parameterised.
- Supply values with signalbox run --param name=value, the web UI's New run
  form or the HTTP API. Values are validated before the run starts and saved
  in plain text with the execution, so never pass secrets as params.

### File uploads

Runs can carry files (signalbox run --file path, repeatable, or the web UI).
The pipeline-level files key accepts required, max_count, extensions and
schema (validates .json, .yaml and .yml uploads). Nodes see files only when
they set files:

- inline (standard, code, plugin, llm_gate): text files are appended to the
  input between "--- file: name ---" markers, up to files_budget characters
  (default 20000, maximum 1000000). Binary files are listed but not inlined;
  over-budget content is marked as truncated or omitted. Works with every
  runtime.
- path (standard, code, plugin, llm_gate): per-run copies are placed in the
  folder named by the SIGNALBOX_FILES_DIR environment variable, keeping the
  stored uploads separate from script edits. Not available on openai runtimes.
- inherit (pipeline nodes): the child execution receives the files.
- none: the default.

Project limits live under uploads in signalbox.yaml. An omitted max_count
or value of 0 uses the project limit; omitted extensions use the project's
allowed extensions. Pipeline settings can narrow, not bypass, project limits.

### Context from earlier outputs

By default a node receives only its handoffs and additional-input. context
appends earlier completed outputs from the same execution:

- strategy: none (default), all, recent (latest window outputs, default 1) or
  own (this node's earlier outputs, such as rejected drafts; default window
  0 includes all of its earlier outputs).
- window: 0-100, not accepted with all or none. max_chars: 0 (no limit) to
  1000000; newer outputs are kept whole and at most one older one is
  truncated.
- Outputs already present verbatim in the input are skipped. Approval and
  llm_gate runs are never included because they pass their input through;
  child-pipeline nodes are not context sources either. none cannot set
  window or max_chars.

### Runtime settings, timeouts and retries

runtime names an entry in signalbox.yaml, not a provider type. Available
types are mock, openai (OpenAI-compatible HTTP), codex, claude, copilot and
cli (a custom executable). Install/authenticate real CLIs separately; the
starter enables only mock. A grouped form selects call settings for the
initial call (this fragment requires configured codex and claude runtimes):

~~~yaml
- id: researcher
  runtime:
    provider: codex       # a runtime name from signalbox.yaml
    model: gpt-5.4
    effort: high
    speed: standard       # standard or fast (priority service, may cost more)
  timeout_seconds: 900
  retry:
    backoff: 2s
    attempts:
      - runtime: {effort: xhigh}
      - runtime: {provider: claude, model: opus, effort: high}
  prompt: Research the supplied task.
~~~

- The legacy scalar form (runtime: codex with top-level model,
  reasoning_effort and speed) still works; do not mix it with the grouped
  form. Supported effort and speed values depend on the runtime type, and
  validation rejects unsupported combinations.
- timeout_seconds overrides the runtime's timeout for each call and retry.
- retry: {count: 0-10, backoff: Go duration up to 5m} retries runtime errors.
  attempts (at most 10, AI nodes only, not combined with count) changes
  settings per retry; each entry overrides the node's initial settings
  independently, and {} repeats them. Code, plugin, OpenSpec and pipeline
  nodes support count only.
- The session retry policy applies independently to each participant/summary
  turn. Each new call, stage synthesis or schema repair starts with initial
  settings and a fresh automatic retry budget. A manual retry after that
  budget is exhausted repeats the last settings; it does not replay the list.
- After automatic retries the run waits for a manual retry or cancellation.
  Gate rejections, code retry outcomes and schema failures are not runtime
  errors and are not retried automatically.

### Environment variables

variables in signalbox.yaml, then the pipeline, then the node are merged, with
the node winning. They are set on processes SignalBox starts for the step:
code steps, plugins, OpenSpec commands and the codex, claude, copilot and cli
runtimes. They are not sent to openai or mock runtimes. Values are plain text
in project files, so never store secrets in them; child processes already
inherit SignalBox's own environment. For sessions, put per-agent variables on
the participants. Child pipelines use their own pipeline/node variables.

### MCP tool access

Agents on codex, claude or copilot runtimes can use Model Context Protocol
servers registered in signalbox.yaml (mcp.enabled plus servers with their
allowed tools). Standard and llm_gate nodes opt in by server name, optionally
narrowing tools; an omitted tools list inherits the server's configured
allowlist, not unrestricted access. At most 10 servers per node; wildcards
are not allowed:

~~~yaml
- id: triager
  runtime: claude
  mcp:
    - github
    - server: docs
      tools: [search]
~~~

Register servers only when asked. Credentials stay in environment variables
named by env_from or headers_from in signalbox.yaml, never in YAML values.

### Imports and templates

templates are partial agent definitions; an agent or template inherits them
with extends (a name or an ordered list). imports pulls templates and agents
from another YAML file, relative to the importing file:
imports: [{from: ../shared/kit.yaml, templates: [a], agents: [b]}]; omit a list
to import everything of that kind, or use agents: [] to import none. Maps such
as retry and context deep-merge; scalars and lists in the child replace the
parent's. Imports must stay inside the project unless allow_external_imports
is true in signalbox.yaml. Cycles, more than 10 levels and duplicate IDs are
errors. When overriding a merged context to strategy: none, clear inherited
window and max_chars to 0 as well.

### Example: structured triage with gates

This example uses most node features and runs on the mock runtime. It needs
python on PATH and pauses for a manual edit at the end.

~~~yaml
# schemas/ticket-triage.yaml
type: object
required: [severity, summary]
properties:
  severity:
    type: string
    enum: [low, high]
  summary:
    type: string
~~~

~~~yaml
# schemas/reply-verdict.yaml
type: object
required: [decision, feedback]
properties:
  decision:
    type: string
    enum: [approve, reject, escalate]
  feedback:
    type: string
~~~

~~~python
# libs/check_ticket.py
import json
import sys

ticket = json.load(sys.stdin)
if not ticket.get("summary", "").strip():
    print("The summary is empty; classify the ticket again.", file=sys.stderr)
    sys.exit(2)
print(json.dumps(ticket, indent=2))
~~~

~~~yaml
# shared/support-kit.yaml
templates:
  - id: support_agent
    runtime: mock
    timeout_seconds: 300
    retry:
      count: 2
      backoff: 2s
~~~

~~~yaml
# pipelines/ticket-triage.yaml
name: ticket-triage
description: Triage a ${{ params.product }} support ticket and draft a reply.
version: 1.0.0
entry: intake

params:
  product:
    values: [web, mobile]
    default: web
  tone:
    description: Tone of the customer reply.
    default: friendly

files:
  max_count: 3
  extensions: [.txt, .md, .log]

variables:
  SUPPORT_REGION: emea

imports:
  - from: ../shared/support-kit.yaml
    templates: [support_agent]

agents:
  - id: intake
    extends: support_agent
    description: Summarizes the ticket and any attached logs.
    files: inline
    files_budget: 8000
    prompt: |
      Summarize this ${{ params.product }} support ticket and any attached
      logs. Quote the evidence you rely on.
    handoff: [classify]

  - id: classify
    extends: support_agent
    prompt: Classify the ticket severity and summarize it in one sentence.
    output:
      schema: ticket-triage
      on_invalid: repair
      max_repairs: 2
    handoff: [check]

  - id: check
    type: code
    language: python
    code-source: libs/check_ticket.py
    timeout_seconds: 30
    codes: {success: 0, fail: 1, retry: 2}
    variables:
      CHECK_MODE: strict
    output:
      schema: ticket-triage
    handoff:
      - to: incident_review
        condition: output.severity == "high"
        input: "Possible incident: {{ output.summary }}"
      - to: reply_writer
        condition: output.severity != "high"

  - id: incident_review
    type: approval
    description: Approve if this is an incident; reject if it is not.
    handoff:
      - to: reply_writer
        condition: on_approve
        input: |
          Confirmed incident. Engineer notes: {{ comment }}

          {{ input }}
      - to: reply_writer
        condition: on_reject
        input: |
          Not an incident. Engineer notes: {{ comment }}

          {{ input }}

  - id: reply_writer
    extends: support_agent
    knowledge_bases: [project-handbook]
    additional-input: [intake]
    context:
      strategy: own
      window: 1
    format: true
    prompt: |
      Draft a ${{ params.tone }} reply to the customer that follows the
      writing policy. Address any reviewer feedback in your input.
    handoff: [reply_gate]

  - id: reply_gate
    type: llm_gate
    extends: support_agent
    prompt: |
      Approve the reply only if it answers the ticket and makes no
      unsupported promises. Escalate if a product decision is needed.
    output:
      schema: reply-verdict
    max_reworks: 2
    reject-to: reply_writer
    handoff:
      - to: final_edit
        condition: on_approve
      - to: escalation_review
        condition: on_escalate
        input: |
          {{ input }}

          Gate feedback: {{ comment }}

  - id: escalation_review
    type: approval
    description: A support lead decides on the escalated reply.
    reject-to: reply_writer
    handoff: [final_edit]

  - id: final_edit
    type: manual_edit
    description: Final wording check before sending.
~~~

signalbox run ticket-triage --input "Checkout fails with error 500" --param product=mobile --file samples/app.log

(--file is optional; app.log stands for any matching file.)

### Example: chaining and a discussion

This pipeline runs the starter default pipeline up to its coordinator as a
child execution, then debates the draft before sign-off.

~~~yaml
# pipelines/launch-review.yaml
name: launch-review
description: Draft launch notes, then review them in a moderated discussion.
entry: draft

params:
  audience:
    values: [customers, staff]
    default: customers

agents:
  - id: draft
    type: pipeline
    pipeline: default
    until: coordinator
    retry: {count: 1, backoff: 5s}
    handoff: [panel]

  - id: panel
    type: session
    participants: [product_lead, support_lead]
    turn_order: moderator
    moderator: product_lead
    max_rounds: 3
    summary_agent: product_lead
    consensus:
      method: vote
      require: all
      require_chunks_done: true
    chunks:
      enabled: true
      initial: ["Confirm the notes suit ${{ params.audience }}"]
    retry: {count: 1}
    handoff:
      - to: signoff
        condition: on_consensus
      - to: signoff
        condition: on_no_consensus
        input: |
          The panel did not reach consensus; resolve the open points.

          {{ output }}

  - id: product_lead
    runtime: mock
    prompt: You are the product lead. Check accuracy and scope.

  - id: support_lead
    runtime: mock
    prompt: You are the support lead. Check clarity for the audience.

  - id: signoff
    type: approval
    description: Release manager approves the final notes.
~~~

signalbox run launch-review --input "Launch notes for the new export feature"

The mock runtime echoes rather than debating or voting; this example reaches
the no-consensus sign-off route. Configure real participant runtimes when an
actual discussion is needed.

## Running and testing pipelines

- signalbox validate checks signalbox.yaml, every pipeline, schema and
  reference. It does not run scripts or AI calls.
- signalbox run <pipeline> [--input text] [--param name=value]... [--file
  path]... runs in the terminal, reading stdin when --input is omitted.
  Approvals and manual edits prompt in the terminal. --yes approves every
  approval gate automatically; use it only for disposable tests, never to
  skip a review the pipeline requires.
- Test new routes with the mock runtime first, then with a configured real
  runtime when actual answers matter.
- signalbox serve starts the web UI for runs, approvals, edits, chunks,
  restarts, schemas and knowledge bases.
- Visible generated output streams into execution/stage logs when supported
  by the runtime; other runtimes log output when the call finishes. Runtime
  calls show attempts and settings; structured outputs show validation and
  repair attempts. Private model reasoning is not logged.
- With a server running, signalbox start, list, show, approve, reject, edit,
  retry, restart, rerun, cancel and delete manage executions (signalbox help
  executions). restart [--node id] [--stage id] creates a new execution that
  reuses completed upstream work; it is refused if the pipeline changed unless
  --force is given. signalbox chunks list|add|done|remove manages session
  chunks.
- watchers in signalbox.yaml start a pipeline under signalbox serve when a
  polled command returns changed, nonempty output (used as the run input).
  They use param defaults and cannot attach files, so watched pipelines
  cannot have required params or files.required.
- signalbox export <pipeline> --output script.py writes a standalone Python
  runner for sequential standard, llm_gate and approval pipelines on CLI
  runtimes; unsupported features fail explicitly.
- signalbox mcp serves SignalBox to MCP clients over stdio.

## Creating script plugins

Use a plugin for reusable deterministic code; use a code step in libs/ for
pipeline-specific scripts. Create plugins/<name>/ with a lowercase name using
letters, digits, _ or -, starting with a letter or digit (up to 64 characters).
Avoid Windows device names such as con, nul and com1. The folder supplies the
plugin name; do not add a name field to the descriptor.

Define the execution contract in plugin.yaml:

~~~yaml
# plugins/word-count/plugin.yaml
` + wordCountPluginTemplate + `~~~

Supported languages are python, javascript and powershell. Install the matching
interpreter (python, node or powershell) and dependencies separately; SignalBox
does not install them. The entry must be a regular file inside the plugin
folder. The timeout defaults to 600 seconds. Optional codes must define all
three distinct, non-negative exit codes:

    codes: {success: 0, fail: 1, retry: 2}

Read handoff input from stdin, write the result to stdout, and send diagnostics
to stderr. Keep stdout suitable for downstream agents or an output schema.

~~~python
# plugins/word-count/main.py
` + wordCountScriptTemplate + `~~~

Scripts run from the project root, not the plugin folder. Resolve helper files
relative to the entry script (__file__ in Python, __dirname or import.meta.url
in JavaScript, $PSScriptRoot in PowerShell). Keep generated output, caches,
virtual environments and secrets outside the plugin folder.

Reference the plugin as a node type:

~~~yaml
# pipelines/count-words.yaml
name: count-words
entry: count
agents:
  - id: count
    type: plugin:word-count
~~~

The descriptor owns language, entry, timeout and exit mappings. Do not repeat
code fields, prompts, runtime/model settings or stages on the node. Pass
invocation-specific data through the handoff; there are no plugin parameters.
Handoffs, fixed retries, additional-input, files: path and output schemas work
as for code steps. Scripts execute with the user's permissions, not in a
sandbox; review code before running it.

Run signalbox validate, then:
signalbox run count-words --input "Hello reusable plugins"
The result begins with "Draft word count: 3" and includes the original text;
also check empty input and error paths.

## Creating knowledge bases

Create knowledge-bases/<name>/ and put UTF-8 text documents directly inside
it; no manifest or config entry is needed. Prefer the same lowercase,
registry-safe naming rules as plugins. Alternatively, create a base and edit
or upload documents on the web UI's Knowledge bases page.

~~~markdown
# knowledge-bases/project-handbook/policy.md
` + projectHandbookTemplate + `~~~

Supported document extensions are .txt, .md, .csv, .tsv, .json, .yaml, .yml,
.xml and .log. Use regular files, not symlinks or nested document folders.
Keep each document within 1 MiB for editor saves, uploads and registry
publishing. Do not store credentials or unrelated private data.

Attach bases by folder name with knowledge_bases:

~~~yaml
# pipelines/handbook-answer.yaml
name: handbook-answer
entry: assistant
agents:
  - id: assistant
    runtime: mock
    knowledge_bases: [project-handbook]
    prompt: Answer using the references and cite their document names.
~~~

Use knowledge_bases on standard agents, llm_gate nodes, orchestrators or
sessions; session participants can also select their own bases. Orchestrators
use the references for synthesis calls. Code and plugin nodes do not use them.

SignalBox appends the complete attached text on every runtime call; this is
not semantic search or retrieval. Keep references focused: the combined
knowledge, including document headers, must fit within 5 MiB per invocation
and the chosen model's context budget. Documents are reread when agents run,
so edits apply to subsequent calls.

Run signalbox validate, then:
signalbox run handbook-answer --input "What writing policy should I follow?"
The scaffold's mock runtime echoes the input and references without an AI
call. Check that policy.md and its text appear; use an already configured
real runtime when an actual answer is needed.

## Sharing pipelines, plugins and knowledge bases

Publish only when asked, using the configured registry or --registry PATH:

~~~text
signalbox registry search
signalbox registry publish ticket-triage
signalbox registry publish-plugin word-count --version 1.0.0
signalbox registry publish-knowledge project-handbook --version 1.0.0
signalbox registry versions <name>
signalbox registry show <name>@1.0.0
signalbox registry install <name>@1.0.0
signalbox registry installed
~~~

Pipeline, plugin and knowledge packages share one name namespace. Published
versions are immutable. Publishing a pipeline also bundles its referenced
plugin folders and knowledge documents. Every regular file in a plugin folder
is packaged, so remove private files, caches and generated output first.
Referenced child pipelines are not bundled; install them separately.
Inspect packages before installing or executing them; hashes establish
integrity, not trust. Registry operations do not execute plugin code.
`

const triggersTemplate = `# SignalBox Triggers Configuration
#
# Triggers allow you to automatically execute pipelines based on:
# - Schedules (cron expressions)
# - File system changes (watch directories)
# - Database polling (new records)
# - API polling (HTTP endpoint responses)
#
# See: https://github.com/kaladinstorm84/SignalBox/tree/main/internal/triggers

triggers:
  # Example 1: Daily Report Generation (Schedule)
  - id: daily-report
    type: schedule
    pipeline: default
    cron: "0 9 * * *"  # Every day at 9:00 AM
    timezone: "UTC"
    input_mapping:
      date: "{{ now }}"
      report_type: "daily"

  # Example 2: Process New Files (File Watcher)
  - id: file-processor
    type: watch_directory
    pipeline: default
    directory: "./data/uploads"
    pattern: "*.pdf"
    poll_interval: 30  # Check every 30 seconds
    input_mapping:
      filename: "{{ trigger.path }}"
      timestamp: "{{ now }}"

  # Example 3: Database Polling
  - id: data-poller
    type: database_poll
    pipeline: default
    database: "./data/app.db"
    query: "SELECT id, value FROM items LIMIT 10"
    poll_interval: 60  # Check every 60 seconds
    condition: "value > 100"  # Only trigger if value exceeds 100
    input_mapping:
      item_id: "{{ trigger.id }}"
      item_value: "{{ trigger.value }}"
      timestamp: "{{ now }}"

  # Example 4: API Polling
  - id: api-execution-monitor
    type: api_poll
    pipeline: default
    url: "http://localhost:8080/api/executions"
    method: "GET"
    poll_interval: 30  # Check every 30 seconds
    json_path: "executions"  # Path to array in response
    success_code: 200
    timeout: 10
    condition: "status != 'completed'"  # Only trigger if status is not completed
    input_mapping:
      execution_id: "{{ trigger.id }}"
      pipeline_name: "{{ trigger.pipeline }}"
      status: "{{ trigger.status }}"
      timestamp: "{{ now }}"
`
