# Auto-Revision Features Quick Reference

## What's New

The SignalBox engine now supports three-tier failure handling for LLM gates:

1. **Auto-Revision** - Automatic LLM-based fixes
2. **Manual Rework** - LLM agent improves manually
3. **Escalation** - Route to human for final decision

## YAML Syntax

### Complete LLM Gate with All Features

```yaml
- id: my_gate
  type: llm_gate
  runtime: codex
  description: Quality checkpoint
  
  # Gate prompt (required)
  prompt: |
    Review and approve if conditions are met.
    Reject with specific feedback if not.
  
  # Auto-revision configuration (optional)
  auto-revise: |
    Fix the issues described in this feedback:
    
    Feedback: {feedback}
    Current output: {output}
    
    Apply corrections and return the fixed version.
  
  max-revisions: 2  # Number of auto-revision attempts (default: 0)
  
  # Manual rework configuration (optional)
  reject-to: improvement_agent  # Route to this agent if auto-revise fails
  max_reworks: 1               # Number of manual rework attempts
  
  # Escalation configuration (optional)
  escalate-to: human_review    # Route to this agent if all else fails
  
  handoff: [next_agent]
```

## Key Fields Explained

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `auto-revise` | string | No | Prompt template for automatic fixes. Use `{feedback}` and `{output}` placeholders |
| `max-revisions` | int | No | Max auto-revision attempts (default: 0 = disabled) |
| `reject-to` | string | No | Route here if auto-revise fails. Used for manual rework. Must be an agent ID |
| `max-reworks` | int | No | Max manual rework attempts (default: 0 = disabled) |
| `escalate-to` | string | No | Route here if manual rework fails. Usually an `approval` node |

## Decision Tree

```
Gate Rejects Output
  │
  ├─ Has auto-revise prompt?
  │  ├─ YES → Auto-revision attempt 1
  │  │  ├─ Gate approves? → Continue
  │  │  └─ Gate rejects? → Check max-revisions
  │  │     ├─ Attempts left? → Auto-revision attempt 2+
  │  │     └─ Exhausted? → Manual rework (if reject-to set)
  │  │
  │  └─ NO → Manual rework (if reject-to set)
  │
  ├─ Has reject-to agent?
  │  ├─ YES → Manual rework attempt 1
  │  │  ├─ Gate approves? → Continue
  │  │  └─ Gate rejects? → Check max-reworks
  │  │     ├─ Attempts left? → Manual rework attempt 2+
  │  │     └─ Exhausted? → Escalation (if escalate-to set)
  │  │
  │  └─ NO → Escalation (if escalate-to set)
  │
  └─ Has escalate-to?
     ├─ YES → Route to escalation agent (usually human approval)
     └─ NO → End run with rejection
```

## Example Configurations

### Simple Auto-Revision Only
```yaml
- id: quality_gate
  type: llm_gate
  prompt: "Approve if content meets standards. Reject otherwise."
  auto-revise: "Fix the issues. Feedback: {feedback}"
  max-revisions: 2
  handoff: [next_step]
```

Result: Auto-fixes twice, then rejects if still not approved

---

### Auto-Revision + Manual Rework
```yaml
- id: quality_gate
  type: llm_gate
  prompt: "Approve if content meets standards."
  auto-revise: "Fix the issues. Feedback: {feedback}"
  max-revisions: 2
  reject-to: manual_improve
  max_reworks: 1
  handoff: [next_step]

- id: manual_improve
  type: standard
  prompt: "Improve this content to meet standards: {output}"
  handoff: [quality_gate]  # Rework routes back to gate
```

Result: Auto-fixes twice, then one manual rework, then rejects if still not approved

---

### Full Three-Tier System
```yaml
- id: quality_gate
  type: llm_gate
  prompt: "Approve if quality standards are met."
  auto-revise: "Fix quality issues. {feedback}"
  max-revisions: 2
  reject-to: manual_improve
  max_reworks: 1
  escalate-to: human_review
  handoff: [next_step]

- id: manual_improve
  type: standard
  prompt: "Manually improve: {output}"
  handoff: [quality_gate]

- id: human_review
  type: approval
  description: "Human review required for escalation"
  handoff: [final_decision]

- id: final_decision
  type: approval
  handoff: [next_step]
```

Result: Auto-fixes, manual rework, escalation to human, final human decision

---

## Placeholder Variables

Use these in `auto-revise` and rework agent prompts:

| Placeholder | Contains |
|------------|----------|
| `{feedback}` | The gate's rejection reason/feedback |
| `{output}` | The original output that was rejected |
| `{input}` | The original pipeline input |

Example:
```yaml
auto-revise: |
  The previous output was rejected with this feedback:
  
  Feedback: {feedback}
  
  Original output:
  {output}
  
  Fix the issues and return the corrected version.
```

## Rework Flow

The rework process works like this:

1. **Gate rejects** content with feedback
2. **Auto-revision** (if enabled):
   - Sends rejected output + feedback + auto-revise prompt to LLM
   - LLM returns corrected content
   - Resubmits to same gate
   - If approved: ✓ Continue
   - If rejected + attempts left: Try again
   - If rejected + attempts exhausted: → Manual rework
3. **Manual rework** (if enabled):
   - Routes to `reject-to` agent
   - Agent receives input + original rejected output + feedback
   - Agent produces new version
   - Resubmits to same gate
   - If approved: ✓ Continue
   - If rejected + attempts left: Try again
   - If rejected + attempts exhausted: → Escalation
4. **Escalation** (if enabled):
   - Routes to `escalate-to` agent (usually approval/human review)
   - Human makes final decision
5. **End**: Continue to next node or reject if no escalation

## Common Patterns

### Pattern 1: "Best Effort" Auto-Revision
Gate attempts to auto-fix, but doesn't require human approval if it fails:
```yaml
auto-revise: "Fix issues: {feedback}"
max-revisions: 2
# No reject-to or escalate-to
```

### Pattern 2: "Automated Pipeline" with Escalation
Tries all automated approaches before requiring human intervention:
```yaml
auto-revise: "Fix: {feedback}"
max-revisions: 2
reject-to: manual_fix
max_reworks: 1
escalate-to: human_decision
```

### Pattern 3: "Human-in-the-Loop" after One Auto-Attempt
Quickly escalates to human if auto-revision doesn't work:
```yaml
auto-revise: "Fix: {feedback}"
max-revisions: 1
escalate-to: human_review
# No manual rework step
```

## Debugging Tips

1. **Check auto-revision output**: Look at logs to see what the LLM sent
2. **Verify gate feedback**: Make sure rejection feedback is specific and actionable
3. **Test auto-revise prompt**: Try the prompt manually to ensure it works
4. **Tune max-revisions**: Start with 2, adjust based on success rates
5. **Monitor escalations**: Track how often escalation is needed
6. **Review manual rework success**: Are manual agents improving content?

## See Also

- Full example: [EXAMPLE_AUTO_REVISION.md](./EXAMPLE_AUTO_REVISION.md)
- Pipeline schema: [schemas/](./schemas/)
- Example input: [samples/content-review-input.json](./samples/content-review-input.json)
