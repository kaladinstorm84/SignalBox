# Auto-Revision Features - Complete Example

This directory now contains a complete example demonstrating SignalBox's new auto-revision features for LLM gates.

## What's New

The SignalBox engine now supports **three-tier failure handling for LLM gates**:

1. **Auto-Revision** - Automatic LLM-based fixes when rejection feedback is provided
2. **Manual Rework** - Fallback to LLM agents for manual improvement
3. **Escalation** - Route to human review when automated approaches exhaust

This enables intelligent retry loops that attempt to fix issues automatically before requiring human intervention.

## Files Created

### Documentation
- **[AUTO_REVISION_GUIDE.md](./AUTO_REVISION_GUIDE.md)** - Quick reference for YAML syntax and configuration options
- **[EXAMPLE_AUTO_REVISION.md](./EXAMPLE_AUTO_REVISION.md)** - Detailed walkthrough with scenarios and architecture

### Pipeline Example
- **[pipelines/content-review-with-auto-revision.yaml](./pipelines/content-review-with-auto-revision.yaml)** - Complete working example pipeline with 3 LLM gates demonstrating:
  - Quality gate (quality_check_gate) - auto-revision + manual rework + escalation
  - Clarity gate (clarity_check_gate) - auto-revision + manual rework, no escalation
  - Style gate (style_check_gate) - auto-revision + manual rework + escalation

### Support Files
- **[libs/analyze_content.py](./libs/analyze_content.py)** - Python code for initial content analysis
- **[samples/content-review-input.json](./samples/content-review-input.json)** - Example input file to test the pipeline

## Quick Start

### 1. Run the Example Pipeline

```bash
cd SignalBox

# Run with example input
./signalbox run content-review-with-auto-revision \
  --input-file testproject/samples/content-review-input.json
```

Or with inline JSON:
```bash
./signalbox run content-review-with-auto-revision \
  --input '{"content":"...", "guidelines":"...", "tone":"professional"}'
```

### 2. Understand the Flow

The pipeline processes content through three quality gates:

```
Input Content
    ↓
Analyze (code step)
    ↓
Quality Check Gate (auto-revise up to 2x, manual rework 1x, escalate if needed)
    ↓
Clarity Gate (auto-revise up to 2x, manual rework 1x)
    ↓
Style Gate (auto-revise 1x, manual rework 2x, escalate to human)
    ↓
Final Review
    ↓
Save Result
```

## Key Features Explained

### Auto-Revision (`auto-revise` field)

When a gate rejects content, instead of immediately failing, SignalBox can automatically attempt to fix it:

```yaml
auto-revise: |
  Fix the issues described:
  
  Feedback: {feedback}
  Original: {output}
  
  Apply corrections and return the fixed version.

max-revisions: 2  # Try up to 2 automatic fixes
```

**How it works:**
- Gate rejects with feedback
- LLM receives feedback + original output
- LLM applies auto-revise prompt and returns corrected version
- Corrected version is resubmitted to same gate
- If still rejected after `max-revisions` attempts, falls back to manual rework

### Manual Rework (`reject-to` and `max_reworks`)

When auto-revision fails, route to a manual rework agent:

```yaml
reject-to: improvement_agent  # Route here if auto-revise exhausted
max_reworks: 1               # Allow 1 manual rework attempt
```

The improvement agent receives the rejected content and feedback, manually improves it, and resubmits to the original gate.

### Escalation (`escalate-to`)

When all automated attempts fail, escalate to human review:

```yaml
escalate-to: human_review    # Route to human when manual rework fails
```

Typically routes to an `approval` node for human decision-making.

## Configuration Examples

### Minimal: Auto-Revision Only
```yaml
- id: my_gate
  type: llm_gate
  prompt: "Approve if conditions met"
  auto-revise: "Fix issues: {feedback}"
  max-revisions: 2
  handoff: [next_step]
```

Result: Auto-fixes twice, then rejects if still not approved

---

### Standard: Auto-Revision + Manual Rework
```yaml
- id: my_gate
  type: llm_gate
  prompt: "Approve if conditions met"
  auto-revise: "Fix issues: {feedback}"
  max-revisions: 2
  reject-to: improvement_agent
  max_reworks: 1
  handoff: [next_step]

- id: improvement_agent
  type: standard
  prompt: "Improve: {output}"
  handoff: [my_gate]  # Routes back to gate
```

Result: 2 auto-fixes, 1 manual rework, then rejects

---

### Advanced: Three-Tier System
```yaml
- id: my_gate
  type: llm_gate
  auto-revise: "Fix: {feedback}"
  max-revisions: 2
  reject-to: improvement_agent
  max_reworks: 1
  escalate-to: human_review
  handoff: [next_step]

- id: improvement_agent
  type: standard
  handoff: [my_gate]

- id: human_review
  type: approval
  handoff: [next_step]
```

Result: 2 auto-fixes, 1 manual rework, then escalate to human

## Real-World Scenarios

### Scenario 1: Successful Auto-Revision ✓
1. Quality gate rejects: "Missing conclusion"
2. Auto-revision attempt 1: LLM adds conclusion
3. Gate approves
4. Pipeline continues

**Outcome:** No human intervention needed

---

### Scenario 2: Manual Rework Success ✓
1. Quality gate rejects: "Inconsistent terminology"
2. Auto-revision attempt 1: LLM harmonizes terms (not enough)
3. Auto-revision attempt 2: LLM tries again (still not enough)
4. Routes to `quality_improvement` agent
5. Agent manually fixes terminology
6. Gate approves
7. Pipeline continues

**Outcome:** Manual agent resolves the issue

---

### Scenario 3: Human Escalation ✓
1. Style gate rejects: "Tone inconsistent"
2. Auto-revision attempt: LLM harmonizes tone (not quite)
3. Routes to `style_improvement` agent
4. Manual rework attempt 1: Agent improves (still not quite)
5. Manual rework attempt 2: Agent tries different approach (still not perfect)
6. Routes to `style_escalation` (human approval)
7. Human editor reviews and manually edits
8. Routes to `human_decision` for final approval
9. Pipeline continues

**Outcome:** Human editor provides final sign-off

## Testing the Example

### Test Input 1: Content with Grammar Issues
```json
{
  "content": "The pipeline processes data. It analyzes input. It validates requirements. It applies transformations. It outputs results.",
  "guidelines": "Use active voice. Keep sentences under 20 words.",
  "tone": "professional"
}
```

Expected: Quality gate should auto-revise to combine sentences.

---

### Test Input 2: Content Missing Sections
```json
{
  "content": "Introduction: This is about the topic.",
  "guidelines": "Must include: introduction, background, methodology, results, conclusion.",
  "tone": "professional"
}
```

Expected: Quality gate should require manual rework to add missing sections.

---

### Test Input 3: Content with Style Issues
```json
{
  "content": "IMPORTANT: The system does things. It's really cool! The features are great? We recommend using it.",
  "guidelines": "Maintain consistent, professional tone.",
  "tone": "professional"
}
```

Expected: Style gate should auto-revise once, then require manual rework or escalation.

## Implementation Details

### How Auto-Revision Works (Under the Hood)

1. **Gate Rejection:** LLM gate rejects output with feedback
2. **Check Conditions:** 
   - Is `auto-revise` prompt configured? 
   - Have we tried less than `max-revisions` times?
3. **Execute Auto-Revise:**
   - Format auto-revise prompt with `{feedback}` and `{output}`
   - Send to LLM
   - Receive revised output
   - Increment auto-revision counter
4. **Resubmit:** Send revised output back to same gate
5. **Decision:**
   - If approved: Continue pipeline
   - If rejected and attempts left: Try auto-revise again
   - If rejected and exhausted: Fall back to manual rework or escalation

### Code Location

The implementation is in `internal/engine/engine.go`:

- `finishRunRejected()` - Main rejection handling logic
- Checks for auto-revise and manual rework configuration
- Tracks attempts in `reworkState` with separate counters for auto and manual
- Routes between gate, auto-revision, manual rework, and escalation

## Advanced Topics

### Customizing Prompts

Make auto-revise prompts specific to your domain:

```yaml
auto-revise: |
  Improve this medical content based on feedback:
  
  Feedback: {feedback}
  Content: {output}
  
  Requirements:
  - Use accurate medical terminology
  - Cite sources for claims
  - Explain concepts clearly
  - Avoid overstated benefits
  
  Return the corrected version.
```

### Chaining Multiple Gates

Each gate can have its own auto-revise strategy:

```yaml
# Gate 1: Accuracy
auto-revise: "Fix factual errors: {feedback}"
max-revisions: 2

↓

# Gate 2: Clarity
auto-revise: "Improve clarity: {feedback}"
max-revisions: 2

↓

# Gate 3: Style
auto-revise: "Fix style issues: {feedback}"
max-revisions: 1
escalate-to: human_review
```

### Monitoring Success Rates

Track these metrics to optimize:
- **Auto-revision success rate:** How often does auto-revise fix the issue?
- **Manual rework success rate:** How often does manual rework fix the issue?
- **Escalation rate:** How often do issues reach human review?
- **Average rework attempts:** How many tries does it typically take?

## Troubleshooting

| Issue | Solution |
|-------|----------|
| Auto-revision not triggering | Ensure `auto-revise` prompt is set and `max-revisions > 0` |
| Infinite retry loop | Adjust `max-revisions` and `max-reworks` limits |
| Manual rework not helping | Make sure `reject-to` agent routes back to same gate with `handoff` |
| Escalation not working | Check that `escalate-to` agent exists and is configured correctly |
| Poor auto-revise quality | Make auto-revise prompt more specific about what to fix |

## Next Steps

1. **Review the Guide:** Read [AUTO_REVISION_GUIDE.md](./AUTO_REVISION_GUIDE.md) for complete YAML syntax
2. **Study the Example:** Read [EXAMPLE_AUTO_REVISION.md](./EXAMPLE_AUTO_REVISION.md) for detailed scenarios
3. **Run the Pipeline:** Execute the content-review example with different inputs
4. **Build Your Own:** Create a pipeline for your use case
5. **Monitor Results:** Track auto-revision success rates in your pipelines

## Contributing

Found an issue or have suggestions? The auto-revision feature is production-ready and welcomes feedback on:
- Real-world use cases
- Prompt engineering strategies
- Success rate optimization
- Performance improvements

See the main SignalBox repository for contribution guidelines.

## Related Features

- **LLM Gates:** Quality checkpoints with approval/rejection
- **Rework Logic:** Automatically handle retries and feedback loops
- **Memory:** Store and reference pipeline learning
- **Context Windows:** Maintain conversation context across reworks
- **Approval Nodes:** Manual human decisions
- **Orchestrators:** Parallel processing of independent steps
