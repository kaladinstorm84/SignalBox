# Auto-Revision Architecture Diagrams

## Overview Flowchart

```
┌─────────────────────────────────────────────────────────────────────┐
│                         Pipeline Input                              │
│  - content, guidelines, tone                                       │
└──────────────────────────┬──────────────────────────────────────────┘
                           │
                           ▼
            ┌──────────────────────────┐
            │   analyze_content        │
            │   (Python code step)     │
            │  Metrics & structure     │
            └───────────┬──────────────┘
                        │
                        ▼
    ╔═══════════════════════════════════════════╗
    ║   quality_check_gate (LLM Gate)           ║
    ║   auto-revise: 2 max                      ║
    ║   manual rework: 1 max                    ║
    ║   escalate: NO                            ║
    ║                                           ║
    ║   "Review quality standards"              ║
    ╚═══════════════════════════════════════════╝
        │                        │
        │ ✓ APPROVED            │ ✗ REJECTED
        │                        │
        │                   Auto-Revise Attempt 1
        │                   "Fix: {feedback}"
        │                        │
        │                   Re-submit to gate
        │                        │
        │                    Still rejected?
        │                   /            \
        │              YES /              \ NO
        │                 /                \
        │            Auto-Revise           │ ✓ Approve
        │            Attempt 2             │
        │            (or continue if        │
        │             max reached)          │
        │                 │                 │
        │          Manual Rework (1x)       │
        │          → quality_improvement    │
        │          → Back to gate           │
        │                 │                 │
        │          Still rejected?          │
        │             /      \              │
        │           YES       NO            │
        │            │        └─────────────┤
        │      REJECT RUN                   │
        │            │                      ▼
        │            │          ╔═════════════════════════════╗
        │            │          ║  clarity_check_gate         ║
        │            │          ║  auto-revise: 2 max         ║
        │            │          ║  manual rework: 1 max       ║
        │            │          ║  escalate: NO               ║
        │            │          ║  "Review clarity"           ║
        │            │          ╚═════════════════════════════╝
        │            │                  (similar flow)
        │            │                      │
        │            │                      ▼
        │            │          ╔═════════════════════════════╗
        │            │          ║  style_check_gate           ║
        │            │          ║  auto-revise: 1 max         ║
        │            │          ║  manual rework: 2 max       ║
        │            │          ║  escalate: style_escalation ║
        │            │          ║  "Review style consistency" ║
        │            │          ╚═════════════════════════════╝
        │            │          (escalation available here)
        │            │                      │
        │            │          ✓ APPROVED  │  ✗ REJECTED
        │            │                      │  → Auto-revise (1x)
        │            │                      │  → Manual rework (up to 2x)
        │            │                      │  → Escalation!
        │            │                      │
        │            │                 ┌────▼─────────────┐
        │            │                 │ style_escalation │
        │            │                 │ (approval node)  │
        │            │                 │ Human review!    │
        │            │                 └────┬─────────────┘
        │            │                      │
        │            │          ✓ Approved  │  ✗ Rejected
        │            │                      │
        │            │          ┌───────────▼──────────┐
        │            │          │ human_decision       │
        │            │          │ (approval node)      │
        │            │          │ Final sign-off       │
        │            │          └───────────┬──────────┘
        │            │                      │
        │            │                 ✓ Approved
        │            │                      │
        └────────────┴──────────────────────┤
                                            ▼
                        ┌────────────────────────────┐
                        │    final_review            │
                        │    Format and prepare      │
                        │    for delivery            │
                        └────────────┬───────────────┘
                                     │
                                     ▼
                        ┌────────────────────────────┐
                        │    save_result             │
                        │    Save to memory          │
                        │    (completion)            │
                        └────────────────────────────┘
```

## Gate Rejection Decision Tree

```
        ┌─────────────────────────────┐
        │  Gate Rejects Output        │
        │  Reason: {feedback}         │
        └────────────┬────────────────┘
                     │
                     ▼
        ┌────────────────────────────────┐
        │ auto-revise configured?        │
        │ max-revisions > 0?             │
        └───┬───────────────────────┬────┘
            │ YES                   │ NO
            │                       │
            ▼                       │
    ┌──────────────────────┐       │
    │ Auto-revision        │       │
    │ Attempt N            │       │
    │                      │       │
    │ Format prompt with:  │       │
    │ {feedback}           │       │
    │ {output}             │       │
    │                      │       │
    │ Send to LLM          │       │
    │ Get revised content  │       │
    │ Increment counter    │       │
    │                      │       │
    │ Resubmit to gate ◄──────────┐
    └──────────┬───────────────────┘
               │
               ▼
        ┌────────────────────┐
        │ Gate approves?     │
        └┬──────────────────┬┘
         │ YES              │ NO
         │                  │
         ▼                  ▼
    ✓ CONTINUE         Counter exhausted?
                       /            \
                      YES            NO
                      │              │
                      │              ▼
                      │       Try auto-revise again
                      │
                      ▼
        ┌────────────────────────────────┐
        │ Manual rework configured?      │
        │ reject-to set?                 │
        │ max_reworks > 0?               │
        └───┬───────────────────────┬────┘
            │ YES                   │ NO
            │                       │
            ▼                       │
    ┌──────────────────────┐       │
    │ Manual Rework        │       │
    │ Attempt M            │       │
    │                      │       │
    │ Route to reject-to   │       │
    │ Agent receives:      │       │
    │ {input}              │       │
    │ {output}             │       │
    │ {feedback}           │       │
    │                      │       │
    │ Agent improves       │       │
    │ Resubmit to gate ◄──────────┐
    └──────────┬───────────────────┘
               │
               ▼
        ┌────────────────────┐
        │ Gate approves?     │
        └┬──────────────────┬┘
         │ YES              │ NO
         │                  │
         ▼                  ▼
    ✓ CONTINUE         Counter exhausted?
                       /            \
                      YES            NO
                      │              │
                      │              ▼
                      │       Try manual rework again
                      │
                      ▼
        ┌────────────────────────────────┐
        │ Escalation configured?         │
        │ escalate-to set?               │
        └───┬───────────────────────┬────┘
            │ YES                   │ NO
            │                       │
            ▼                       │
        Route to             ✗ END RUN
        escalate-to         (Rejection)
        (usually
        approval node)
            │
            ▼
        ✓ CONTINUE
        (after human
        decision)
```

## Complete Three-Tier Example

```
INPUT
  │
  ▼
╔════════════════════════════════════╗
║ Gate 1: Quality Check              ║
║ auto-revise: max 2                 ║
║ manual rework: max 1               ║
║ escalation: NO                     ║
╚════════════════════════════════════╝
  │
  ├─ Reject ─┐
  │          ├─ Auto-revise #1 (success) ──┐
  │          │                             │
  │          └─ Auto-revise #2 (fail) ───┐│
  │                                      ││
  │          ├─ Manual Rework #1 (success)◄┤
  │          │                             │
  │          └─ Manual Rework #1 (fail) ──┘
  │
  ├─ Approve ───────────────────────────┐
  │                                     │
  │                                     ▼
  │        ╔════════════════════════════════════╗
  │        ║ Gate 2: Clarity Check              ║
  │        ║ auto-revise: max 2                 ║
  │        ║ manual rework: max 1               ║
  │        ║ escalation: NO                     ║
  │        ╚════════════════════════════════════╝
  │          │
  │          ├─ Reject ─┐
  │          │          ├─ Auto-revise #1 ──┐
  │          │          ├─ Auto-revise #2 ──┤─┐
  │          │          └─ Manual Rework #1 ─┘ │
  │          │                                 │
  │          ├─ Approve ────────────────────────┤────┐
  │          │                                 │    │
  │          └─ REJECT (no escalation) ◄───────┘    │
  │                                                  ▼
  │        ╔════════════════════════════════════╗
  │        ║ Gate 3: Style Check                ║
  │        ║ auto-revise: max 1                 ║
  │        ║ manual rework: max 2               ║
  │        ║ escalation: YES (style_escalation) ║
  │        ╚════════════════════════════════════╝
  │          │
  │          ├─ Reject ─┐
  │          │          ├─ Auto-revise #1 ──────┐
  │          │          ├─ Manual Rework #1 ────┤──┐
  │          │          ├─ Manual Rework #2 ────┤──┤─┐
  │          │          └─ ESCALATE TO HUMAN ◄──┘  │ │
  │          │                                     │ │
  │          │        ╔════════════════════════════╗│
  │          │        ║ Human Decision Approval    ║│
  │          │        ╚════════════════════════════╝│
  │          │                                      │
  │          └─ Approve ────────────────────────────┘
  │
  │ ✓ ALL GATES PASSED
  │
  └─────────────────────┐
                        │
                        ▼
            ┌───────────────────────┐
            │   final_review        │
            │   save_result         │
            └───────────────────────┘
                        │
                        ▼
                   ✓ SUCCESS
```

## Rework State Tracking

```
Session State During Rework:

reworkState {
  gates: {
    "quality_check_gate": 1,  // Manual rework attempts for this gate
    "clarity_check_gate": 0,
    "style_check_gate": 2
  },
  gateAutoRevisions: {
    "quality_check_gate": 2,  // Auto-revision attempts for this gate
    "clarity_check_gate": 1,
    "style_check_gate": 1
  }
}

Tracking allows:
- Multiple gates in sequence
- Independent tracking for each gate
- Clear separation of auto vs manual attempts
- Prevents infinite loops
```

## Executor Status Over Time

```
Timeline for a typical rework scenario:

Time │ Executor Status  │ Description
─────┼─────────────────┼─────────────────────────────────────
  1  │ RUNNING         │ Processing quality_check_gate
  2  │ REJECTED        │ Gate rejects, attempts auto-revise
  3  │ RUNNING         │ Auto-revision attempt 1
  4  │ RUNNING         │ Resubmit to quality_check_gate
  5  │ REJECTED        │ Still rejected, attempt 2
  6  │ RUNNING         │ Auto-revision attempt 2
  7  │ RUNNING         │ Resubmit to quality_check_gate
  8  │ REJECTED        │ Still rejected, manual rework
  9  │ RUNNING         │ quality_improvement agent working
 10  │ RUNNING         │ Resubmit to quality_check_gate
 11  │ APPROVED        │ ✓ Gate approves, move to next
 12  │ RUNNING         │ Processing clarity_check_gate
 13  │ ...             │ (similar cycle if rejected)
```

## Success Rate Optimization

```
                        Pipeline Entry
                             │
                             ▼
                    Gate 1: Quality Check
                        (auto-revise)
                      Success Rate: ?
                        /        \
                       /          \
                    ~70%           ~30%
                   (Pass)         (Fail)
                   │              │
              Continue        Auto-revise
                   │          Success Rate
                   │          ~80% if attempts
                   │               │
                   │          ~16% (passes after)
                   │          ~14% (exhausts)
                   │               │
                   │          Manual Rework
                   │          Success Rate
                   │          ~90%
                   │               │
                   │          ~86% (passes after)
                   │          ~14% (exhausts)

Overall quality_check_gate: ~98.4% success rate
(70% direct + 30% × 80% auto-revise + 30% × 20% manual)

Tune parameters to optimize for your use case:
- More auto-revisions? Better if model responds well
- More manual reworks? Better if agents are skilled
- Earlier escalation? Better for critical decisions
```

---

**See Also:**
- [AUTO_REVISION_GUIDE.md](./AUTO_REVISION_GUIDE.md) - YAML syntax reference
- [EXAMPLE_AUTO_REVISION.md](./EXAMPLE_AUTO_REVISION.md) - Detailed scenarios
- [README_AUTO_REVISION.md](./README_AUTO_REVISION.md) - Getting started guide
