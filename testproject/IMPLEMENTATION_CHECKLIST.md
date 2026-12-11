# Auto-Revision Implementation Checklist

Use this checklist when implementing auto-revision features in your own pipelines.

## Phase 1: Planning

### Decision: Do You Need Auto-Revision?

- [ ] Is your pipeline using LLM gates?
- [ ] Do gates sometimes reject output for fixable reasons?
- [ ] Would automatic retries reduce human workload?
- [ ] Do you have specific feedback for how to fix rejections?

**If YES to all:** Auto-revision is a good fit!

### Decision: Which Tier?

- [ ] **Just auto-revision?** (1-tier) - Use only if LLM fixes are usually successful
- [ ] **Auto + manual rework?** (2-tier) - Recommended for most use cases
- [ ] **Full 3-tier?** (auto + manual + escalation) - Use when human judgment needed

### Decision: What Gets Reworked?

For each LLM gate, decide:

- [ ] Gate 1: Auto-revision only? Or add manual rework?
- [ ] Gate 2: Auto-revision only? Or add manual rework?
- [ ] Gate 3: Escalate to human? Or manual rework?

Document your strategy:
```
Gate Name          | Auto-Revise | Manual Rework | Escalation
─────────────────┼──────────────┼───────────────┼────────────
quality_check    | YES (2)      | YES (1)       | NO
style_check      | YES (1)      | YES (1)       | YES
...
```

## Phase 2: Prompt Engineering

### For Each Gate with Auto-Revision

- [ ] Write your gate `prompt` (what it validates)
- [ ] Write your `auto-revise` prompt (how to fix)
- [ ] Test the auto-revise prompt manually
- [ ] Verify LLM understands what to fix
- [ ] Add specific guidance: "Fix: {feedback}"
- [ ] Include context: "{output}"

### Template: Good Auto-Revise Prompt

```yaml
auto-revise: |
  The previous output was rejected with this feedback:
  
  Feedback: {feedback}
  
  Original output:
  {output}
  
  Apply the specific corrections requested:
  1. [What to fix]
  2. [What to verify]
  3. [What to preserve]
  
  Return only the corrected version.
```

**Checklist:**
- [ ] Feedback context provided ({feedback})
- [ ] Original content provided ({output})
- [ ] Clear, numbered instructions
- [ ] Specifies what to preserve
- [ ] Expects specific output format

## Phase 3: Configuration

### Add Auto-Revision to Gate

```yaml
- id: my_quality_gate
  type: llm_gate
  runtime: codex
  
  # Existing gate configuration
  prompt: |
    Validate the content meets these criteria:
    1. Clarity
    2. Completeness
    3. Accuracy
  
  # NEW: Auto-revision configuration
  auto-revise: |
    Fix the issues identified in this feedback:
    {feedback}
    
    Original: {output}
    
    Apply corrections and return the improved version.
  
  max-revisions: 2  # Try up to 2 automatic fixes
  handoff: [next_gate]
```

**Checklist:**
- [ ] Added `auto-revise` prompt
- [ ] Set `max-revisions` (typically 1-2)
- [ ] Kept existing gate configuration
- [ ] Handoff still configured correctly

### Add Manual Rework Agent

```yaml
- id: my_quality_gate
  type: llm_gate
  # ... existing configuration ...
  
  # NEW: Route to manual rework if auto-revise fails
  reject-to: quality_improvement
  max_reworks: 1
  handoff: [next_gate]

# NEW: Manual rework agent
- id: quality_improvement
  extends: reviewer_template  # or inline config
  description: >-
    Manually improves content that failed auto-revision
    on the quality gate.
  prompt: |
    The content was rejected with this feedback:
    
    {feedback}
    
    Current content:
    {output}
    
    Manually apply all corrections to fix the issues.
    Preserve the original message and intent.
    
    Return the improved content.
  
  # IMPORTANT: Route back to the gate for re-evaluation
  handoff: [my_quality_gate]
```

**Checklist:**
- [ ] Manual rework agent defined
- [ ] `reject-to` points to rework agent ID
- [ ] `max_reworks` set (typically 1-2)
- [ ] Rework agent `handoff` routes back to gate
- [ ] Rework agent prompt references {feedback} and {output}
- [ ] Rework agent has appropriate LLM runtime configuration

### (Optional) Add Escalation

```yaml
- id: my_quality_gate
  type: llm_gate
  # ... existing configuration ...
  
  # NEW: Escalate if manual rework fails
  escalate-to: quality_escalation
  handoff: [next_gate]

# NEW: Escalation node (usually approval)
- id: quality_escalation
  type: approval
  description: >-
    Human review required: automated and manual
    attempts to improve quality were exhausted.
  format: true
  handoff: [quality_decision]

# Decision node
- id: quality_decision
  type: approval
  description: Final approval or rejection decision
  handoff: [next_gate]
```

**Checklist:**
- [ ] Added `escalate-to` field to gate
- [ ] Escalation node defined (usually `approval` type)
- [ ] Clear description of why escalation is needed
- [ ] Final decision node configured
- [ ] Both nodes route to `next_gate` on approval

## Phase 4: Testing

### Test 1: Successful Auto-Revision

**Setup:**
- Create input that will be rejected by gate
- Rejection should be fixable by LLM
- Example: Missing punctuation, simple grammar

**Expected:**
- Gate rejects
- Auto-revision attempts fix
- Gate approves on second try
- Pipeline continues

**Verify:**
- [ ] Auto-revision prompt executed
- [ ] Output improved after auto-revision
- [ ] Gate approved the improved output
- [ ] No manual rework triggered

---

### Test 2: Auto-Revision Failure → Manual Rework Success

**Setup:**
- Create input that requires complex fixes
- LLM can't fix it in one or two tries
- Manual agent should handle it well

**Expected:**
- Gate rejects
- Auto-revision attempt 1 (partial improvement)
- Auto-revision attempt 2 (still not enough)
- Manual rework agent improves
- Gate approves
- Pipeline continues

**Verify:**
- [ ] Auto-revision attempts executed (both)
- [ ] Manual rework agent invoked
- [ ] Output improved after manual rework
- [ ] Gate approved final output

---

### Test 3: Escalation (if configured)

**Setup:**
- Create input with subjective issues
- LLM unlikely to fix perfectly
- Human should need to review

**Expected:**
- Gate rejects
- Auto-revision attempts (both)
- Manual rework attempts (both)
- Escalates to human
- Human approves or rejects
- Pipeline routes accordingly

**Verify:**
- [ ] All auto and manual attempts executed
- [ ] Escalation triggered
- [ ] Human received proper context
- [ ] Final decision respected

---

### Test 4: Edge Cases

**Edge Case A: First Try Success**
- [ ] Input passes gate on first attempt (no rework needed)
- [ ] Gate approves, pipeline continues

**Edge Case B: Immediate Escalation**
- [ ] Input with no escalation configured fails all attempts
- [ ] Run ends with rejection (expected)

**Edge Case C: Multiple Gates**
- [ ] Input fails first gate but succeeds at others
- [ ] Input passes first gate but fails second
- [ ] Verify each gate's rework logic is independent

**Edge Case D: Empty/Invalid Input**
- [ ] Gate rejects invalid input
- [ ] Auto-revision can't fix invalid format
- [ ] Manual rework can't fix invalid format
- [ ] Escalation receives error context

## Phase 5: Optimization

### Measure Success Rates

```
Metric: Auto-revision Success Rate

Track:
- Total rejections at gate X: ____
- Rejections fixed by auto-revise: ____
- Success rate: __% (fixed / total)

Target:
- Aim for 60-80% for auto-revision
- If <60%: Improve prompt, add examples
- If >80%: Consider reducing max-revisions
```

**Checklist:**
- [ ] Logged rejection frequency
- [ ] Logged auto-revision success rate
- [ ] Logged manual rework success rate
- [ ] Logged escalation rate

### Tune Parameters

| Parameter | Current | Recommended | Why |
|-----------|---------|-------------|-----|
| max-revisions | ___ | 1-2 | More = higher cost |
| max_reworks | ___ | 1-2 | More = more time |
| escalate-to | ___ | ✓ if subjective | Only when needed |

**Checklist:**
- [ ] Reviewed auto-revision success rate
- [ ] Adjusted max-revisions if needed
- [ ] Reviewed manual rework success rate
- [ ] Adjusted max_reworks if needed
- [ ] Decided if escalation is necessary
- [ ] Re-tested after tuning

### Optimize Prompts

**For Auto-Revision Prompt:**
- [ ] Is feedback being used? ({feedback} in prompt)
- [ ] Is output being referenced? ({output} in prompt)
- [ ] Are instructions clear and specific?
- [ ] Does LLM have enough context?
- [ ] Does prompt match your domain?

**For Manual Rework Agent:**
- [ ] Is agent prompt clear?
- [ ] Does it reference both {feedback} and {output}?
- [ ] Is agent qualified for the domain?
- [ ] Should it use different LLM runtime?
- [ ] Should it get additional context?

## Phase 6: Production Deployment

### Pre-Deployment Checklist

- [ ] All tests passed (Phase 4)
- [ ] Success rates acceptable (Phase 5)
- [ ] Team trained on configuration
- [ ] Documentation updated
- [ ] Monitoring/alerting configured
- [ ] Rollback plan identified

### Deployment Strategy

- [ ] Canary deployment: Test with subset of data
- [ ] Monitor rejection/escalation rates
- [ ] Gather team feedback
- [ ] Adjust if needed
- [ ] Full rollout

### Post-Deployment Monitoring

- [ ] Daily: Check rejection rates (high = problem)
- [ ] Daily: Check escalation rates (unexpected = investigate)
- [ ] Weekly: Review success metrics
- [ ] Weekly: Check LLM API costs
- [ ] Monthly: Optimize based on trends

**Checklist:**
- [ ] Dashboard configured for monitoring
- [ ] Alerts set for anomalies
- [ ] Team trained on monitoring
- [ ] Runbooks prepared for issues
- [ ] Regular review meetings scheduled

## Phase 7: Maintenance

### Regular Tasks

- [ ] Monthly: Review auto-revision success rate
- [ ] Monthly: Review rejection patterns
- [ ] Quarterly: Fine-tune prompts based on data
- [ ] Quarterly: Assess if escalation strategy still appropriate
- [ ] Semi-annually: Full audit and optimization

### Common Issues & Fixes

**Issue: Auto-revision not helping**
- [ ] Review auto-revise prompt specificity
- [ ] Add concrete examples to prompt
- [ ] Check if LLM runtime is appropriate
- [ ] Consider increasing max-revisions if rate improving
- [ ] Consider decreasing if rate plateauing

**Issue: Manual rework failing**
- [ ] Review rework agent prompt
- [ ] Check if agent has enough context
- [ ] Verify agent is routing back to gate
- [ ] Consider different LLM runtime for agent
- [ ] Increase max_reworks if pattern emerging

**Issue: Escalation overload**
- [ ] Review what's being escalated
- [ ] Check if manual rework tuning needed
- [ ] Verify escalation criteria appropriate
- [ ] Consider adding another manual rework tier
- [ ] Re-tune auto-revision thresholds

**Checklist:**
- [ ] Issue identification process
- [ ] Runbooks for common problems
- [ ] Team communication plan
- [ ] Optimization process documented
- [ ] Changes logged for reference

## Appendix: Configuration Template

Use this template for your pipeline:

```yaml
# Template: LLM Gate with Full Auto-Revision Support

agents:
  - id: my_gate
    type: llm_gate
    runtime: codex  # Choose your runtime
    retry: {count: 1, backoff: 2s}
    context: {strategy: own, window: 1}
    include_memory: true
    memory_budget: 8192
    
    description: >-
      Validates content meets [specific criteria].
    
    # Gate validation prompt
    prompt: |
      Review and approve if content meets these criteria:
      1. [Criterion 1]
      2. [Criterion 2]
      3. [Criterion 3]
      
      Reject with specific feedback if criteria not met.
    
    # Auto-revision configuration
    auto-revise: |
      Fix the issues identified in this feedback:
      {feedback}
      
      Original content:
      {output}
      
      Apply the corrections and return the improved version.
    
    max-revisions: 2  # Adjust based on testing
    
    # Manual rework configuration
    reject-to: my_improvement
    max_reworks: 1  # Adjust based on testing
    
    # Escalation configuration (optional)
    escalate-to: my_escalation
    
    # Next step in pipeline
    handoff: [next_step]
  
  # Manual improvement agent
  - id: my_improvement
    extends: standard_template  # Define or inherit
    description: >-
      Manually improves content that failed auto-revision.
    prompt: |
      The content was rejected with this feedback:
      {feedback}
      
      Current content:
      {output}
      
      Manually improve to fix all identified issues.
      Preserve original message and intent.
      
      Return the improved version.
    
    # IMPORTANT: Route back to gate
    handoff: [my_gate]
  
  # Escalation node (optional)
  - id: my_escalation
    type: approval
    description: >-
      Human review required: automated attempts exhausted.
      Content needs manual editorial decision.
    handoff: [my_decision]
  
  # Final decision (optional)
  - id: my_decision
    type: approval
    description: Final sign-off or rejection
    handoff: [next_step]
```

## Final Checklist

Before declaring complete:

- [ ] Phase 1: Planning complete
- [ ] Phase 2: Prompts engineered and tested
- [ ] Phase 3: Configuration implemented
- [ ] Phase 4: All test cases passed
- [ ] Phase 5: Performance optimized
- [ ] Phase 6: Production deployed
- [ ] Phase 7: Maintenance plan in place
- [ ] Team trained on new features
- [ ] Documentation updated
- [ ] Monitoring/alerts configured

---

**Remember:** Start simple, test thoroughly, monitor continuously, and optimize incrementally!

Good luck! 🚀
