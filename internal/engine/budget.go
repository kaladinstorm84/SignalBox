package engine

import (
	"fmt"
	"math"
	"time"

	"github.com/kaladinstorm84/SignalBox/internal/config"
	"github.com/kaladinstorm84/SignalBox/internal/pipeline"
	"github.com/kaladinstorm84/SignalBox/internal/runtime"
)

// A budget decision is a recorded approval, not an executable pipeline node.
const BudgetApproval pipeline.NodeType = "budget_approval"

type BudgetChange struct {
	Resource string        `json:"resource"`
	Previous config.Budget `json:"previous"`
	Proposed config.Budget `json:"proposed"`
}

type BudgetState struct {
	Limits         config.Budget `json:"limits"`
	PendingRunID   string        `json:"pending_run_id,omitempty"`
	Exceeded       string        `json:"exceeded,omitempty"`
	ActiveMS       float64       `json:"active_ms"`
	RunningSince   *time.Time    `json:"running_since,omitempty"`
	ReservedTokens int64         `json:"reserved_tokens,omitempty"`
	ReservedUSD    float64       `json:"reserved_usd,omitempty"`
}

// One worker owns the complete execution tree. All checks and reservations
// for a call and its ancestors form a single critical section under Engine.mu.
type budgetMeter struct {
	initial  config.Budget
	gate     *NodeRun
	changed  chan struct{}
	spent    int64 // nanodollars
	held     int64
	inFlight int
	active   time.Duration
	since    time.Time
	timer    *time.Timer
}

type reservation struct {
	tokens, cost int64
}

type budgetHold struct{ changed <-chan struct{} }

func (*budgetHold) Error() string { return "waiting for budget" }

func (eng *Engine) executionLimits(p *pipeline.Pipeline, parent *ParentLink) (config.Budget, error) {
	var defaults config.Budget
	if eng.config != nil {
		if parent == nil {
			defaults = eng.config.Budget
		} else {
			// Project defaults are applied once at the root. Explicit child
			// limits can further restrict work, never replace the shared cap.
			defaults.OnExceeded = eng.config.Budget.OnExceeded
		}
	}
	b := p.Budget.WithDefaults(defaults)
	return b, runtime.ValidateBudget(eng.config, p, eng.pipelines, b)
}

func (eng *Engine) initOperations(le *liveExec, limits config.Budget) {
	le.exec.Usage = &ExecutionUsage{}
	if eng.store != nil {
		if eng.config != nil {
			for _, rule := range eng.config.Notifications {
				if rule.Pipeline == "" || rule.Pipeline == le.p.Name {
					le.exec.NotificationRules = append(le.exec.NotificationRules, rule)
				}
			}
		}
		le.exec.NotificationRules = append(le.exec.NotificationRules, le.p.Notifications...)
		le.exec.notify("execution_started", nil)
	}
	if limits.Limited() {
		le.exec.Budget = &BudgetState{Limits: limits}
		le.meter.initial = limits
		le.meter.changed = make(chan struct{})
	}
}

func (le *liveExec) wakeBudget() {
	close(le.meter.changed)
	le.meter.changed = make(chan struct{})
}

func (le *liveExec) budgetRequest(id string) bool {
	return le.meter.gate != nil && le.meter.gate.ID == id
}

func (le *liveExec) closeBudgetGate(status Status) {
	now := time.Now().UTC()
	run := le.meter.gate
	run.endWait()
	run.Status, run.FinishedAt = status, &now
	le.meter.gate = nil
	le.exec.Budget.PendingRunID = ""
	le.wakeBudget()
}

func (eng *Engine) resolveBudgetLocked(le *liveExec, approved bool, by, comment string) error {
	run := le.meter.gate
	if le.exec.Status.Terminal() || run == nil {
		return fmt.Errorf("budget request is no longer pending")
	}
	run.ApprovedBy, run.Comment, run.DecisionSource = by, comment, "human"
	if approved {
		run.Decision = "approve"
		le.exec.Budget.Limits = run.BudgetChange.Proposed
		le.exec.Budget.Exceeded = ""
		le.closeBudgetGate(StatusCompleted)
		eng.persistLocked(le)
		eng.syncDescendantClocksLocked(le)
	} else {
		run.Decision = "reject"
		le.closeBudgetGate(StatusRejected)
		eng.stopBudgetLocked(le, "budget extension rejected", StatusRejected)
	}
	return eng.persistError
}

func (eng *Engine) stopBudgetLocked(le *liveExec, reason string, status Status) {
	root := le
	for root.parent != nil {
		root = root.parent
	}
	if root.exec.Status.Terminal() {
		return
	}
	root.exec.Status, root.exec.Error = status, reason
	root.cancel()
	eng.cancelChildrenLocked(root, reason)
	eng.persistLocked(root)
}

func (eng *Engine) exceedLocked(le *liveExec, resource string) {
	b, m := le.exec.Budget, &le.meter
	if m.gate != nil || le.exec.Status.Terminal() {
		return
	}
	b.Exceeded = resource
	message := fmt.Sprintf("Execution budget exceeded: %s", resource)
	if b.Limits.OnExceeded != "approval" {
		le.exec.notify("budget_exceeded", nil)
		eng.stopBudgetLocked(le, message, StatusFailed)
		return
	}
	next := b.Limits
	var increase string
	switch resource {
	case "max_calls":
		next.MaxCalls += m.initial.MaxCalls
		increase = fmt.Sprintf("%d to %d calls", b.Limits.MaxCalls, next.MaxCalls)
	case "max_tokens":
		next.MaxTokens += m.initial.MaxTokens
		increase = fmt.Sprintf("%d to %d tokens", b.Limits.MaxTokens, next.MaxTokens)
	case "max_cost_usd":
		next.MaxCostUSD += m.initial.MaxCostUSD
		increase = fmt.Sprintf("$%g to $%g estimated", b.Limits.MaxCostUSD, next.MaxCostUSD)
	case "max_runtime":
		current, _ := time.ParseDuration(b.Limits.MaxRuntime)
		block, _ := time.ParseDuration(m.initial.MaxRuntime)
		next.MaxRuntime = (current + block).String()
		increase = fmt.Sprintf("%s to %s active time", b.Limits.MaxRuntime, next.MaxRuntime)
	}
	if next.MaxCalls < 0 || next.MaxTokens < 0 || next.MaxCostUSD > 1e9 || (len(next.MaxRuntime) > 0 && next.MaxRuntime[0] == '-') {
		eng.stopBudgetLocked(le, "budget extension would exceed supported range", StatusFailed)
		return
	}
	now := time.Now().UTC()
	m.gate = &NodeRun{
		ID: newRunID(), NodeID: "Budget: " + resource, Type: BudgetApproval, Status: StatusWaitingApproval,
		Input:     message + ". Increase from " + increase + "? Reject to stop this execution.",
		StartedAt: &now, waitStarted: now,
		BudgetChange: &BudgetChange{Resource: resource, Previous: b.Limits, Proposed: next},
	}
	b.PendingRunID = m.gate.ID
	le.exec.Runs = append(le.exec.Runs, m.gate)
	le.exec.notify("budget_exceeded", m.gate)
	eng.persistLocked(le)
	eng.syncDescendantClocksLocked(le)
}

// A parent decision blocks admission for the entire subtree, even though a
// child's own status can still be running.
func (eng *Engine) syncDescendantClocksLocked(le *liveExec) {
	for _, child := range le.children {
		if b := child.exec.Budget; b != nil && b.Limits.MaxRuntime != "" {
			eng.persistLocked(child)
		}
		eng.syncDescendantClocksLocked(child)
	}
}

// Active wall time is shared by parallel branches. An outstanding decision
// pauses the clock when no calls are running. A time extension gate lets
// in-flight work drain but blocks continuations, without replaying a call.
func (eng *Engine) syncClockLocked(le *liveExec) {
	b, m := le.exec.Budget, &le.meter
	if b == nil || b.Limits.MaxRuntime == "" {
		return
	}
	active := !le.exec.Status.Terminal() && (le.exec.Status == StatusRunning || m.inFlight > 0)
	for x := le; active && x != nil; x = x.parent {
		active = x.meter.gate == nil
	}
	running := !m.since.IsZero()
	if active == running {
		if running {
			now := time.Now()
			b.ActiveMS = float64(m.active+now.Sub(m.since)) / float64(time.Millisecond)
			at := now.UTC()
			b.RunningSince = &at
		}
		return
	}
	if !active {
		m.timer.Stop()
		limit, _ := time.ParseDuration(b.Limits.MaxRuntime)
		m.active = min(limit, m.active+time.Since(m.since))
		m.since = time.Time{}
		b.ActiveMS, b.RunningSince = float64(m.active)/float64(time.Millisecond), nil
		return
	}
	limit, _ := time.ParseDuration(b.Limits.MaxRuntime)
	m.since = time.Now()
	at := m.since.UTC()
	b.RunningSince = &at
	m.timer = time.AfterFunc(limit-m.active, func() {
		eng.mu.Lock()
		defer eng.mu.Unlock()
		if le.ctx.Err() == nil && le.timeExpired() {
			eng.exceedLocked(le, "max_runtime")
		}
	})
}

func (le *liveExec) timeExpired() bool {
	if le.meter.since.IsZero() {
		return false
	}
	limit, _ := time.ParseDuration(le.exec.Budget.Limits.MaxRuntime)
	return le.meter.active+time.Since(le.meter.since) >= limit
}

func (eng *Engine) budgetReadyLocked(le *liveExec) error {
	for x := le; x != nil; x = x.parent {
		if err := x.ctx.Err(); err != nil {
			return err
		}
		if x.timeExpired() {
			eng.exceedLocked(x, "max_runtime")
			if x.exec.Status.Terminal() {
				return fmt.Errorf("%s", x.exec.Error)
			}
		}
		if x.meter.gate != nil {
			return &budgetHold{x.meter.changed}
		}
	}
	return nil
}

func (eng *Engine) awaitBudget(le *liveExec) error {
	for {
		eng.mu.Lock()
		err := eng.budgetReadyLocked(le)
		eng.mu.Unlock()
		hold, ok := err.(*budgetHold)
		if !ok {
			return err
		}
		select {
		case <-hold.changed:
		case <-le.ctx.Done():
			return le.ctx.Err()
		}
	}
}

func (eng *Engine) reserveLocked(le *liveExec, call *CallAttempt) (reservation, error) {
	var r reservation
	if err := eng.budgetReadyLocked(le); err != nil {
		return r, err
	}
	if !call.Local && eng.config != nil {
		if price, ok := eng.config.Pricing[call.Model]; ok {
			call.Pricing = &PriceSnapshot{ModelPrice: price, Source: "signalbox.yaml:pricing." + call.Model, Version: 1}
		}
	}
	for x := le; x != nil; x = x.parent {
		b, m, u := x.exec.Budget, &x.meter, x.exec.Usage
		if b == nil {
			continue
		}
		limit := b.Limits
		if limit.Metered() && !call.Local {
			rc := eng.config.Runtimes[call.Runtime]
			if rc.Type != "openai" || rc.MaxTokensPerCall <= 0 || (limit.MaxCostUSD > 0 && call.Pricing == nil) {
				eng.stopBudgetLocked(x, "cannot enforce budget without metered runtime and applicable pricing", StatusFailed)
				return r, fmt.Errorf("insufficient budget accounting support")
			}
			r.tokens = rc.MaxTokensPerCall
			if limit.MaxCostUSD > 0 {
				p := call.Pricing
				rate := max(p.Input, p.Output)
				if p.Cached != nil {
					rate = max(rate, *p.Cached)
				}
				r.cost = int64(math.Ceil(float64(r.tokens) * rate * 1000))
			}
		}
		var resource string
		switch {
		case limit.MaxCalls > 0 && u.Calls >= limit.MaxCalls:
			resource = "max_calls"
		case limit.MaxTokens > 0 && r.tokens > limit.MaxTokens-u.TotalTokens-b.ReservedTokens:
			if b.ReservedTokens > 0 {
				return r, &budgetHold{m.changed}
			}
			resource = "max_tokens"
		case limit.MaxCostUSD > 0 && r.cost > int64(math.Round(limit.MaxCostUSD*1e9))-m.spent-m.held:
			if m.held > 0 {
				return r, &budgetHold{m.changed}
			}
			resource = "max_cost_usd"
		}
		if resource != "" {
			eng.exceedLocked(x, resource)
			if m.gate != nil {
				return r, &budgetHold{m.changed}
			}
			return r, fmt.Errorf("execution budget exceeded: %s", resource)
		}
	}
	delta := UsageTotals{Calls: 1}
	if call.Local {
		delta.LocalCalls = 1
	}
	for x := le; x != nil; x = x.parent {
		x.exec.Usage.addCall(le.exec.Pipeline, call, delta)
		x.meter.inFlight++
		if b := x.exec.Budget; b != nil {
			b.ReservedTokens += r.tokens
			x.meter.held += r.cost
			b.ReservedUSD = float64(x.meter.held) / 1e9
		}
	}
	return r, nil
}

func (eng *Engine) settleLocked(le *liveExec, call *CallAttempt, r reservation) {
	now := time.Now().UTC()
	delta, cost := call.finish(now)
	for x := le; x != nil; x = x.parent {
		x.exec.Usage.addCall(le.exec.Pipeline, call, delta)
		x.meter.inFlight--
		if b := x.exec.Budget; b != nil {
			b.ReservedTokens -= r.tokens
			x.meter.held -= r.cost
			b.ReservedUSD = float64(x.meter.held) / 1e9
			if b.Limits.MaxCostUSD > 0 {
				x.meter.spent += cost
			}
			x.wakeBudget()
		}
	}
	if r.tokens > 0 && (call.Usage == nil || call.Usage.Total > r.tokens || (r.cost > 0 && cost > r.cost)) {
		call.Error = "budget accounting failed: provider usage missing or exceeded the declared per-call maximum"
		eng.stopBudgetLocked(le, call.Error, StatusFailed)
	}
}

func (eng *Engine) persistUsageLocked(le *liveExec) {
	for x := le; x != nil; x = x.parent {
		eng.persistLocked(x)
	}
}
