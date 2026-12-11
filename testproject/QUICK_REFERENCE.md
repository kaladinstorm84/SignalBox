# Auto-Revision Quick Reference Card

## One-Page Cheat Sheet

### What It Does

Auto-revision enables 3-tier failure handling for LLM gates:
1. **Automatic fixes** (auto-revise prompt)
2. **Manual improvement** (rework agent)
3. **Human escalation** (approval nodes)

### Basic Syntax

```yaml
# Step 1: Add to your LLM gate
- id: quality_gate
  type: llm_gate
  prompt: "Validate quality"
  
  # Auto-revision (optional)
  auto-revise: "Fix issues: {feedback}"
  max-revisions: 2
  
  # Manual rework (optional)
  reject-to: improvement_agent
  max_reworks: 1
  
  # Escalation (optional)
  escalate-to: human_review
  
  handoff: [next_step]

# Step 2: Add improvement agent
- id: improvement_agent
  type: standard
  prompt: "Improve: {output}"
  handoff: [quality_gate]  # Back to gate!

# Step 3: Add escalation (if needed)
- id: human_review
  type: approval
  handoff: [quality_gate]
```

### How It Works

```
Gate Rejects
  ↓
Auto-revise {feedback} + {output}
  ├─ Fixed? → Continue ✓
  └─ No → Manual rework
  ↓
Manual agent improves
  ├─ Fixed? → Continue ✓
  └─ No → Escalate
  ↓
Human reviews
  ├─ Approved? → Continue ✓
  └─ Rejected? → End run ✗
```

### Template: Copy & Paste

```yaml
- id: my_gate
  type: llm_gate
  runtime: codex
  prompt: |
    Review and approve if conditions met.
    Reject with specific feedback if not.
  
  auto-revise: |
    Fix the issues described:
    
    Feedback: {feedback}
    Content: {output}
    
    Apply corrections and return the fixed version.
  
  max-revisions: 2
  reject-to: my_improvement
  max_reworks: 1
  escalate-to: my_escalation
  handoff: [next_step]

- id: my_improvement
  type: standard
  prompt: "Improve based on feedback: {output}\n\nFeedback: {feedback}"
  handoff: [my_gate]

- id: my_escalation
  type: approval
  handoff: [my_decision]

- id: my_decision
  type: approval
  handoff: [next_step]
```

### Key Fields

| Field | Type | Required | Purpose |
|-------|------|----------|---------|
| `auto-revise` | string | No | LLM prompt for fixing issues |
| `max-revisions` | int | No | Attempts (0 = disabled) |
| `reject-to` | string | No | Agent ID for manual rework |
| `max_reworks` | int | No | Manual attempts (0 = disabled) |
| `escalate-to` | string | No | Agent for escalation |

### Placeholder Variables

| Placeholder | Contains |
|-------------|----------|
| `{feedback}` | Gate's rejection reason |
| `{output}` | The rejected content |
| `{input}` | Original pipeline input |

### Common Patterns

**Pattern 1: Auto-Fix Only**
```yaml
auto-revise: "Fix: {feedback}"
max-revisions: 2
# No reject-to or escalate-to
```
Result: 2 auto-attempts, then fail

---

**Pattern 2: Auto + Manual**
```yaml
auto-revise: "Fix: {feedback}"
max-revisions: 2
reject-to: improve_agent
max_reworks: 1
# No escalate-to
```
Result: 2 auto, 1 manual, then fail

---

**Pattern 3: Full 3-Tier**
```yaml
auto-revise: "Fix: {feedback}"
max-revisions: 2
reject-to: improve_agent
max_reworks: 1
escalate-to: human_review
```
Result: 2 auto, 1 manual, then human

### Configuration Recommendations

| Gate Type | Auto | Manual | Escalate |
|-----------|------|--------|----------|
| **Objective** (grammar, format) | 2-3 | 1-2 | No |
| **Clarity** | 2 | 1 | No |
| **Style/Tone** | 1 | 1 | Yes |
| **Subjective** (editorial) | 0 | 1 | Yes |
| **Critical** (security) | 0 | 0 | Yes |

### Troubleshooting

| Problem | Solution |
|---------|----------|
| Auto-revision not running | Check: `auto-revise` set, `max-revisions > 0` |
| Infinite loop | Reduce `max-revisions` or `max_reworks` |
| Poor results | Improve auto-revise prompt, be specific |
| Manual rework not helping | Verify agent routes back to gate |
| Escalation not working | Check agent exists, routes configured |

### Success Indicators

✅ **Working Well If:**
- Auto-revision success rate 60-80%
- Manual rework success rate 80%+
- Escalation rate <10%
- Average attempts per rejection <3

🔴 **Needs Tuning If:**
- Auto-revision success <60%
- Manual rework success <70%
- Escalation rate >20%
- Average attempts >4

### Real-World Examples

**Example 1: Content Review**
```
Quality gate:   auto-revise(2) + manual(1)
Clarity gate:   auto-revise(2) + manual(1)
Style gate:     auto-revise(1) + manual(1) + escalate
```

**Example 2: Code Generation**
```
Syntax gate:    auto-revise(2) + manual(1)
Correctness:    manual(1) + escalate
Security gate:  manual(1) + escalate
```

**Example 3: Data Validation**
```
Format gate:    auto-revise(2) + manual(1)
Value gate:     auto-revise(1) + manual(1) + escalate
```

### Prompt Engineering Tips

✅ **Good Auto-Revise Prompt:**
```yaml
auto-revise: |
  Fix these specific issues:
  {feedback}
  
  Original: {output}
  
  Apply corrections. Preserve intent.
  Return only fixed content.
```

❌ **Poor Auto-Revise Prompt:**
```yaml
auto-revise: "Make better: {output}"
```

**Key Tips:**
- Include `{feedback}` and `{output}` both
- Be specific about what to fix
- Specify what to preserve
- State expected output format
- Add examples if complex

### Monitoring Checklist

- [ ] Track rejection rate per gate
- [ ] Monitor auto-revision success %
- [ ] Monitor manual rework success %
- [ ] Track escalation frequency
- [ ] Log average attempts per rejection
- [ ] Review LLM API costs
- [ ] Collect user feedback
- [ ] Monthly optimization review

### File Locations

```
Documentation:
- INDEX.md ........................ Start here
- README_AUTO_REVISION.md ......... Overview
- AUTO_REVISION_GUIDE.md ......... YAML syntax
- EXAMPLE_AUTO_REVISION.md ....... Scenarios
- ARCHITECTURE_DIAGRAMS.md ....... Flowcharts
- IMPLEMENTATION_CHECKLIST.md .... Step-by-step

Example:
- pipelines/content-review-with-auto-revision.yaml
- libs/analyze_content.py
- samples/content-review-input.json
```

### Quick Links

| Need | File |
|------|------|
| Overview | INDEX.md |
| Start here | README_AUTO_REVISION.md |
| YAML syntax | AUTO_REVISION_GUIDE.md |
| Understand flow | ARCHITECTURE_DIAGRAMS.md |
| Build pipeline | IMPLEMENTATION_CHECKLIST.md |
| See example | content-review-with-auto-revision.yaml |

### Common Commands

```bash
# Run example
./signalbox run content-review-with-auto-revision \
  --input-file testproject/samples/content-review-input.json

# Run with custom input
./signalbox run content-review-with-auto-revision \
  --input '{"content":"...", "guidelines":"...", "tone":"professional"}'

# Build project
go build ./...

# Run tests
go test ./internal/engine -v
```

### Decision Tree

```
Need auto-fixes?
├─ YES → Set auto-revise prompt, max-revisions=2
└─ NO → Continue

Need fallback for complex issues?
├─ YES → Set reject-to agent, max-reworks=1
└─ NO → Continue

Need human decision?
├─ YES → Set escalate-to, use approval node
└─ NO → Done!
```

### Performance Tips

1. **Keep max-revisions low (1-2):** Each attempt = API call
2. **Make prompts specific:** Better results = fewer attempts
3. **Use appropriate LLM runtime:** Faster = lower cost
4. **Monitor success rates:** Tune based on data
5. **Set context window wisely:** Balance vs. cost

### Cost Optimization

```
Cost drivers (highest to lowest):
1. Number of LLM calls (auto + manual)
2. Context window size per call
3. LLM runtime (codex vs claude vs gpt)
4. Parallelism level

Optimization strategy:
1. Start with max-revisions=1, max_reworks=1
2. Monitor success rate
3. Increase limits only if needed
4. Reduce context window if safe
5. Consider cheaper LLM runtime if available
```

### Version Info

- **Status:** Production Ready
- **Date:** December 7, 2026
- **Version:** 1.0
- **Last Updated:** 2026-12-07

---

**TL;DR:** Add `auto-revise`, `reject-to`, and `escalate-to` to your LLM gates for smart retry logic! 🚀
