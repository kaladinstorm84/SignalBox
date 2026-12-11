# Content Review with Auto-Revision Example

This example pipeline demonstrates the new auto-revision and escalation features added to SignalBox LLM gates.

## Overview

The `content-review-with-auto-revision` pipeline processes content through three quality gates, each demonstrating different aspects of the auto-revision system:

```
content
  ↓
[analyze_content] (code step)
  ↓
[quality_check_gate] (LLM gate with auto-revision + manual rework + escalation)
  ├─ ✓ Approved → clarity_check_gate
  ├─ ✗ Rejected → auto-revise (up to 2 attempts)
  │   ├─ ✓ Fixed → quality_check_gate (retry)
  │   └─ ✗ Still failed → quality_improvement (manual rework, 1 attempt)
  │       └─ Reworked → quality_check_gate (retry)
  │
[clarity_check_gate] (LLM gate with auto-revision + manual rework, no escalation)
  ├─ ✓ Approved → style_check_gate
  ├─ ✗ Rejected → auto-revise (up to 2 attempts)
  │   ├─ ✓ Fixed → clarity_check_gate (retry)
  │   └─ ✗ Still failed → clarity_improvement (manual rework, 1 attempt)
  │       └─ Reworked → clarity_check_gate (retry)
  │
[style_check_gate] (LLM gate with auto-revision + manual rework + escalation)
  ├─ ✓ Approved → final_review
  ├─ ✗ Rejected → auto-revise (up to 1 attempt)
  │   ├─ ✓ Fixed → style_check_gate (retry)
  │   └─ ✗ Still failed → style_improvement (manual rework, up to 2 attempts)
  │       └─ Reworked → style_check_gate (retry)
  │           └─ ✗ Still failed → style_escalation (human review)
  │
[final_review] (standard LLM)
  ↓
[save_result]
```

## Key Features Demonstrated

### 1. **Auto-Revision** (`auto-revise` field)

Each LLM gate includes an `auto-revise` prompt that tells the LLM how to automatically fix issues:

```yaml
auto-revise: |
  You are a content improvement assistant. The previous attempt was rejected
  with the following feedback:
  
  {feedback}
  
  Original content:
  {output}
  
  Apply the specific corrections requested in the feedback. Preserve the
  original message and intent. Return only the corrected content.

max-revisions: 2  # Allow up to 2 automatic revision attempts
```

**How it works:**
- When content is rejected at an LLM gate, instead of immediately routing to manual rework, SignalBox attempts automatic revision
- The `auto-revise` prompt is sent to the LLM with:
  - `{feedback}`: The rejection reason from the gate
  - `{output}`: The original rejected content
- The LLM tries to fix the issues automatically
- The revised content is resubmitted to the same gate
- If still rejected after `max-revisions` attempts, it falls back to manual rework

### 2. **Manual Rework** (`reject-to` and `max_reworks` fields)

When auto-revision exhausts its attempts, manual rework takes over:

```yaml
reject-to: quality_improvement   # Route to this agent if auto-revision fails
max_reworks: 1                   # Allow up to 1 manual rework attempt
```

**How it works:**
- If content fails auto-revision, it routes to the specified agent (e.g., `quality_improvement`)
- That agent manually improves the content
- The improved content is resubmitted to the original gate
- If still rejected after `max_reworks` attempts, it escalates

### 3. **Escalation Paths** (`escalate-to` field)

When automated attempts are exhausted, content can escalate to human review:

```yaml
escalate-to: style_escalation    # Route to human review if manual rework fails
```

**How it works:**
- After auto-revision and manual rework attempts are exhausted
- Content routes to the specified escalation agent (usually an `approval` node)
- Human reviews and makes the final decision
- The decision flows to the next configured handoff

## Example Scenarios

### Scenario 1: Successful Auto-Revision

**Input:** Content with grammar issues

**Flow:**
1. `quality_check_gate` rejects: "Grammar: Multiple run-on sentences"
2. Auto-revision attempt 1: LLM fixes sentences → Resubmitted
3. Gate approves ✓
4. Continues to `clarity_check_gate`

**Result:** No human intervention needed, pipeline continues

---

### Scenario 2: Auto-Revision Failure → Manual Rework Success

**Input:** Content missing required sections

**Flow:**
1. `quality_check_gate` rejects: "Missing conclusion section"
2. Auto-revision attempt 1: LLM adds conclusion → Still incomplete
3. Auto-revision attempt 2: LLM adds more detail → Still rejected
4. Routes to `quality_improvement` (manual rework)
5. Agent manually adds complete, well-structured conclusion
6. Resubmitted to `quality_check_gate` → Approves ✓
7. Continues to `clarity_check_gate`

**Result:** Manual intervention resolves the issue

---

### Scenario 3: Complete Failure → Escalation

**Input:** Content with subjective style issues

**Flow:**
1. `style_check_gate` rejects: "Tone inconsistent between sections"
2. Auto-revision attempt 1: LLM harmonizes tone → Still inconsistent
3. Routes to `style_improvement` (manual rework)
4. Rework attempt 1: Agent improves tone → Still rejected
5. Rework attempt 2: Agent tries different approach → Still rejected
6. Routes to `style_escalation` → Human review required
7. Human editor reviews and manually edits content
8. Routes to `human_decision` → Approval
9. Continues to `final_review`

**Result:** Human editor provides final sign-off

---

## Configuration Deep Dive

### Three Gates, Three Strategies

#### Gate 1: `quality_check_gate`
- **Purpose:** Verify quality standards are met
- **Auto-revisions:** 2 (fix quality issues automatically)
- **Max reworks:** 1 (one manual attempt)
- **Escalation:** None (if manual rework fails, pipeline ends)
- **Strategy:** Catch basic quality issues early with auto-fixes

#### Gate 2: `clarity_check_gate`
- **Purpose:** Verify clarity and readability
- **Auto-revisions:** 2 (improve clarity automatically)
- **Max reworks:** 1 (one manual attempt)
- **Escalation:** None (no human escalation)
- **Strategy:** Automated fixes often work well for clarity

#### Gate 3: `style_check_gate`
- **Purpose:** Verify style consistency and tone
- **Auto-revisions:** 1 (style is harder to fix automatically)
- **Max reworks:** 2 (more manual attempts, as style is subjective)
- **Escalation:** `style_escalation` (human for subjective decisions)
- **Strategy:** Exhausts automated attempts before human review for subjective issues

## Running the Example

### Prerequisites

1. Ensure SignalBox is built:
```bash
cd SignalBox
go build ./cmd/signalbox
```

2. Create the pipeline input:
```json
{
  "content": "Your content here. This is a test.",
  "guidelines": "Use active voice. Keep sentences under 20 words. Use professional tone.",
  "tone": "professional"
}
```

### Run the Pipeline

**Method 1: Direct Execution**
```bash
./signalbox run content-review-with-auto-revision \
  --input '{"content":"...", "guidelines":"...", "tone":"professional"}'
```

**Method 2: Save Input to File**
```bash
# save input.json with your content
./signalbox run content-review-with-auto-revision --input-file input.json
```

## Extension Ideas

### Add More Gates
- Technical accuracy gate
- SEO/marketing gate
- Accessibility compliance gate

### Customize Auto-Revision Prompts
- Domain-specific improvements (medical, legal, etc.)
- Multi-language support with auto-translation
- Format-specific validation (Markdown, HTML, etc.)

### Integrate with External Systems
- Spellcheck APIs
- Plagiarism detection
- Real-time style checking tools

### Add Analytics
- Track which gates reject most often
- Measure auto-revision success rates
- Identify common content issues

## Technical Details

### Gate Status Transitions

```
RUNNING (processing)
  ↓
APPROVED → continue to next node
  ↓
REJECTED (gate not satisfied)
  ↓
  AUTO-REVISE? (if max-revisions not exhausted)
    ├─ YES → Retry at same gate
    └─ NO → Check max-revisions status
       ├─ EXHAUSTED → MANUAL-REWORK
       └─ REMAINING → auto-revise attempt
         ↓
  MANUAL-REWORK? (if max-reworks not exhausted)
    ├─ YES → Retry at same gate
    └─ NO → Check max-reworks status
       ├─ EXHAUSTED → ESCALATE?
       └─ REMAINING → manual rework attempt
         ↓
  ESCALATE? (if escalate-to configured)
    ├─ YES → Route to escalation node
    └─ NO → End run (rejection)
```

### Implementation in Code

The auto-revision logic is implemented in `internal/engine/engine.go`:

1. **Detection:** When a gate rejects, check if `node.AutoRevise` is set and `autoRevisions < node.MaxRevisions`
2. **Execution:** Call `reworkAfterRejectionLocked()` with the auto-revise prompt
3. **Resubmission:** The revised output is automatically resubmitted to the same gate
4. **Fallback:** If auto-revision exhausts attempts, manual rework takes over

## Related Features

This example uses several SignalBox features:

- **LLM Gates:** Quality checkpoints with approval/rejection
- **Orchestrators:** Parallel processing (future enhancement)
- **Approval Nodes:** Manual human decisions
- **Rework Logic:** Automatically handle retries and feedback loops
- **Memory:** Store and reference pipeline learning
- **Context Windows:** Maintain conversation context across reworks

## Notes

- The pipeline is designed to be flexible: modify `max-revisions`, `max-reworks`, and `escalate-to` for different requirements
- Each agent has access to the full rejection feedback, enabling targeted improvements
- The `auto-revise` prompt should be specific about what corrections to make
- Manual rework agents (`quality_improvement`, `clarity_improvement`, `style_improvement`) provide domain expertise
- Escalation to humans is a critical fallback for subjective decisions
