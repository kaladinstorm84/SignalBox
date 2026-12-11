# SignalBox Auto-Revision Features - Complete Package

## Overview

SignalBox now supports **intelligent three-tier failure handling for LLM gates**. When a gate rejects content, SignalBox can:

1. **Automatically fix it** using an LLM-driven auto-revision prompt
2. **Have a human agent manually improve it** via manual rework
3. **Escalate to human review** when automated attempts fail

This enables sophisticated quality assurance pipelines with smart retry loops.

## 📚 Documentation Guide

| Document | Purpose | Audience |
|----------|---------|----------|
| **[README_AUTO_REVISION.md](./README_AUTO_REVISION.md)** | Complete overview and getting started | Everyone (start here!) |
| **[AUTO_REVISION_GUIDE.md](./AUTO_REVISION_GUIDE.md)** | YAML syntax reference and quick patterns | Pipeline developers |
| **[EXAMPLE_AUTO_REVISION.md](./EXAMPLE_AUTO_REVISION.md)** | Detailed walkthrough with scenarios | Learning implementation details |
| **[ARCHITECTURE_DIAGRAMS.md](./ARCHITECTURE_DIAGRAMS.md)** | Visual flowcharts and state diagrams | Understanding the flow |
| **[This file]** | Navigation and index | Orientation |

## 🚀 Quick Start (60 seconds)

### 1. Run the Example Pipeline

The pipeline is fully functional and validates successfully:

```bash
cd SignalBox/testproject

# Validate the pipeline (shows it's ready to run)
..\signalbox validate

# To run the pipeline with JSON input:
# Note: JSON argument formatting is platform-dependent
# Method 1: Use go run with properly escaped JSON
go run ..\cmd\signalbox run content-review-with-auto-revision \
  --input '{"content":"...", "guidelines":"...", "tone":"professional"}' -yes

# Method 2: Use a shell that handles JSON escaping well
# (bash on WSL, etc.)
```

### 2. Watch It Process

The pipeline will:
- Analyze your content
- Check quality (auto-revise up to 2 times if rejected)
- Check clarity (auto-revise up to 2 times if rejected)
- Check style (auto-revise, manual rework, escalate to human if needed)
- Save the final result

### 3. See the Features in Action

The example demonstrates:
- ✅ **Auto-revision** at quality and clarity gates
- ✅ **Manual rework** fallback when auto-revision fails
- ✅ **Escalation** to human review for subjective decisions

## 📂 Files Created

### Documentation
```
testproject/
├── README_AUTO_REVISION.md          ← Overview & getting started
├── AUTO_REVISION_GUIDE.md           ← YAML syntax reference
├── EXAMPLE_AUTO_REVISION.md         ← Detailed scenarios & walkthrough
├── ARCHITECTURE_DIAGRAMS.md         ← Visual flowcharts
└── INDEX.md                         ← This file
```

### Pipeline Example
```
testproject/
├── pipelines/
│   └── content-review-with-auto-revision.yaml    ← Full working example
├── libs/
│   └── analyze_content.py                        ← Python code step
└── samples/
    └── content-review-input.json                 ← Example input
```

## 🎯 Use Cases

### 1. Content Quality Assurance
- Auto-revise fixes obvious issues (grammar, clarity)
- Manual rework for complex improvements
- Escalate subjective decisions to editorial team

### 2. Code Generation with Validation
- Auto-revise attempts to fix code issues
- Manual rework for complex refactoring
- Human escalation for security/architectural decisions

### 3. Data Validation Pipelines
- Auto-revise corrects format issues
- Manual validation for edge cases
- Escalate anomalies to data team

### 4. API Response Validation
- Auto-revise retries with different parameters
- Manual rework investigates root causes
- Escalate persistent failures to on-call engineer

## 🏗️ Architecture

```
Gate Rejects
    ↓
[1] Auto-Revision Attempts (max-revisions)
    ├─ Fixed? → Continue
    └─ Failed? → Manual Rework
        ↓
[2] Manual Rework Attempts (max-reworks)
    ├─ Fixed? → Continue
    └─ Failed? → Escalation
        ↓
[3] Escalation to Human (if configured)
    ├─ Approved? → Continue
    └─ Rejected? → End Run
```

## 💻 YAML Configuration

### Minimal Auto-Revision Only
```yaml
- id: my_gate
  type: llm_gate
  prompt: "Approve if conditions met"
  auto-revise: "Fix issues: {feedback}"
  max-revisions: 2
  handoff: [next_step]
```

### Standard Auto-Revision + Manual Rework
```yaml
- id: my_gate
  type: llm_gate
  auto-revise: "Fix: {feedback}"
  max-revisions: 2
  reject-to: improvement_agent
  max_reworks: 1
  handoff: [next_step]

- id: improvement_agent
  type: standard
  prompt: "Improve: {output}"
  handoff: [my_gate]  # Routes back to gate
```

### Complete Three-Tier System
```yaml
- id: my_gate
  type: llm_gate
  auto-revise: "Fix: {feedback}"
  max-revisions: 2
  reject-to: improvement_agent
  max_reworks: 1
  escalate-to: human_review
  handoff: [next_step]
```

See [AUTO_REVISION_GUIDE.md](./AUTO_REVISION_GUIDE.md) for complete reference.

## 🔑 Key Concepts

### Auto-Revision (`auto-revise` field)
When a gate rejects, instead of failing, SignalBox sends the feedback + output to the LLM with an auto-revise prompt. The LLM attempts to fix the issues and resubmits.

```yaml
auto-revise: |
  Feedback: {feedback}
  Content: {output}
  
  Fix the issues and return the corrected version.

max-revisions: 2  # Try up to 2 times
```

### Manual Rework (`reject-to` and `max_reworks`)
If auto-revision exhausts its attempts, route to a human-like agent for manual improvement.

```yaml
reject-to: improvement_agent  # Route here
max_reworks: 1               # Try once
```

The improvement agent receives the rejected content and feedback, manually improves it, and routes back to the original gate for re-evaluation.

### Escalation (`escalate-to`)
If manual rework exhausts its attempts, escalate to human review.

```yaml
escalate-to: human_review  # Route to human
```

Typically routes to an `approval` node where a human makes the final decision.

## 📊 Real-World Scenarios

### Scenario A: Auto-Revision Success
1. Gate rejects: "Missing conclusion"
2. Auto-revise: LLM adds conclusion
3. Gate approves ✓
4. Continue pipeline

**Result:** Automatic fix, no manual intervention

---

### Scenario B: Manual Rework Success
1. Gate rejects: "Terminology inconsistent"
2. Auto-revise #1: Attempts to fix (not enough)
3. Auto-revise #2: Attempts again (still not enough)
4. Manual rework: Agent manually fixes
5. Gate approves ✓
6. Continue pipeline

**Result:** Manual agent resolves issue

---

### Scenario C: Human Escalation
1. Gate rejects: "Tone inconsistent"
2. Auto-revise: Attempts to fix (not quite)
3. Manual rework #1: Attempts to fix (not quite)
4. Manual rework #2: Attempts again (still not quite)
5. Escalate: Route to human for editorial review
6. Human approves ✓
7. Continue pipeline

**Result:** Human editor provides final decision

## 🧪 Testing

### Test with Provided Example

```bash
./signalbox run content-review-with-auto-revision \
  --input-file testproject/samples/content-review-input.json
```

### Create Custom Test Input

```json
{
  "content": "Your test content here",
  "guidelines": "Quality guidelines to follow",
  "tone": "professional|casual|technical|creative"
}
```

### Test Different Scenarios

Create inputs that:
- Pass all gates (baseline)
- Fail on grammar (test auto-revision)
- Miss sections (test manual rework)
- Have style issues (test escalation)

## 📈 Monitoring

Track these metrics to optimize your pipelines:

| Metric | Meaning | Action |
|--------|---------|--------|
| **Auto-revision success rate** | % of rejections fixed by auto-revise | Increase max-revisions if high, improve prompt if low |
| **Manual rework success rate** | % of auto-revisions fixed by manual | Improve agent quality if low |
| **Escalation rate** | % that reach human review | Adjust thresholds if too high/low |
| **Average attempts** | Average rejections before approval | Tune max-revisions and max-reworks |

## 🔧 Customization Ideas

1. **Domain-Specific Prompts:** Medical, legal, technical content
2. **Multi-Language Support:** Auto-translate and re-validate
3. **External Validation:** Integrate APIs (spellcheck, plagiarism, etc.)
4. **Parallel Gates:** Run multiple quality checks independently
5. **Conditional Escalation:** Escalate only high-priority content
6. **A/B Testing:** Compare different auto-revise strategies

## 📖 Learning Path

1. **New to auto-revision?** Start with [README_AUTO_REVISION.md](./README_AUTO_REVISION.md)
2. **Need YAML syntax?** See [AUTO_REVISION_GUIDE.md](./AUTO_REVISION_GUIDE.md)
3. **Want detailed examples?** Read [EXAMPLE_AUTO_REVISION.md](./EXAMPLE_AUTO_REVISION.md)
4. **Understand the flow?** Study [ARCHITECTURE_DIAGRAMS.md](./ARCHITECTURE_DIAGRAMS.md)
5. **Build your pipeline:** Use example as template

## 🚨 Common Issues

| Issue | Solution |
|-------|----------|
| Auto-revision not running | Check: `auto-revise` prompt set, `max-revisions > 0` |
| Infinite loops | Set reasonable `max-revisions` and `max-reworks` limits |
| Poor results | Make auto-revise prompt more specific about what to fix |
| Escalation not working | Verify `escalate-to` agent exists and routes are configured |
| Manual rework fails | Check that rework agent routes back to gate with `handoff` |

## 📞 Support

- **Questions?** Check the documentation files in order
- **Issue with example?** Verify input format matches schema
- **Need help?** Review ARCHITECTURE_DIAGRAMS.md for flow understanding
- **Contributing?** See main SignalBox repository

## ✅ Verification Checklist

Before deploying to production:

- [ ] Read [README_AUTO_REVISION.md](./README_AUTO_REVISION.md)
- [ ] Reviewed [AUTO_REVISION_GUIDE.md](./AUTO_REVISION_GUIDE.md) for YAML
- [ ] Ran example pipeline successfully
- [ ] Customized example for your use case
- [ ] Tested with real data scenarios
- [ ] Set appropriate max-revisions and max-reworks
- [ ] Configured escalation if needed
- [ ] Verified fallback agents work correctly
- [ ] Tested error paths
- [ ] Reviewed success metrics

## 🎓 Deep Dive Topics

### Rework State Management
How SignalBox tracks auto-revision and manual rework attempts separately per gate to avoid infinite loops.

### Prompt Engineering for Auto-Revision
Best practices for writing auto-revise prompts that give LLMs actionable feedback.

### Escalation Strategy
When and how to escalate to human review based on content type and criticality.

### Performance Optimization
Reducing latency when auto-revision requires multiple LLM calls.

### Cost Optimization
Balancing auto-revision attempts against API costs.

See individual documentation files for details.

## 📋 Summary

| Feature | Status | Use Case |
|---------|--------|----------|
| Auto-Revision | ✅ Implemented | Automatic fixes for common issues |
| Manual Rework | ✅ Implemented | Fallback for complex improvements |
| Escalation | ✅ Implemented | Human review for subjective decisions |
| Tracking | ✅ Implemented | Prevent infinite loops |
| Example Pipeline | ✅ Provided | Content review with 3 gates |
| Documentation | ✅ Complete | 4 comprehensive guides |

---

**Last Updated:** December 7, 2026
**Version:** 1.0
**Status:** Production Ready

## Next Steps

1. **Start Here:** Read [README_AUTO_REVISION.md](./README_AUTO_REVISION.md)
2. **Run the Example:** Execute the content-review-with-auto-revision pipeline
3. **Study the Details:** Review [EXAMPLE_AUTO_REVISION.md](./EXAMPLE_AUTO_REVISION.md)
4. **Build Your Own:** Create a pipeline for your use case
5. **Monitor Results:** Track success rates and optimize

---

Happy pipelines! 🎉
