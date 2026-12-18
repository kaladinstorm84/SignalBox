package engine

import (
	"math"
	"sort"
	"time"

	"github.com/kaladinstorm84/SignalBox/internal/config"
)

// Coverage counts distinguish partial or missing measurements from zero.
type UsageTotals struct {
	Calls            int64    `json:"calls"`
	LocalCalls       int64    `json:"local_calls"`
	TokenCalls       int64    `json:"token_calls"`
	PricedCalls      int64    `json:"priced_calls"`
	InputTokens      int64    `json:"input_tokens,omitempty"`
	OutputTokens     int64    `json:"output_tokens,omitempty"`
	CachedTokens     *int64   `json:"cached_tokens,omitempty"`
	TotalTokens      int64    `json:"total_tokens,omitempty"`
	EstimatedCostUSD *float64 `json:"estimated_cost_usd"`
	DurationMS       float64  `json:"duration_ms"`
}

type AgentUsage struct {
	Pipeline string `json:"pipeline"`
	Agent    string `json:"agent"`
	Runtime  string `json:"runtime"`
	Model    string `json:"model"`
	UsageTotals
}

type ExecutionUsage struct {
	UsageTotals
	Retries   UsageTotals  `json:"retries"`
	Revisions UsageTotals  `json:"revisions"`
	Agents    []AgentUsage `json:"agents,omitempty"`
}

type UsageReport struct {
	Retries   UsageTotals  `json:"retries"`
	Revisions UsageTotals  `json:"revisions"`
	Agents    []AgentUsage `json:"agents"`
	Models    []AgentUsage `json:"models"`
}

type usageAccumulator struct {
	retries, revisions UsageTotals
	agents, models     map[[2]string]*AgentUsage
}

func newUsageAccumulator() *usageAccumulator {
	return &usageAccumulator{agents: map[[2]string]*AgentUsage{}, models: map[[2]string]*AgentUsage{}}
}

func (a *usageAccumulator) add(u *ExecutionUsage) {
	a.retries.add(u.Retries)
	a.revisions.add(u.Revisions)
	for _, g := range u.Agents {
		agent, model := [2]string{g.Pipeline, g.Agent}, [2]string{g.Runtime, g.Model}
		if a.agents[agent] == nil {
			a.agents[agent] = &AgentUsage{Pipeline: g.Pipeline, Agent: g.Agent}
		}
		if a.models[model] == nil {
			a.models[model] = &AgentUsage{Runtime: g.Runtime, Model: g.Model}
		}
		a.agents[agent].add(g.UsageTotals)
		a.models[model].add(g.UsageTotals)
	}
}

func (a *usageAccumulator) report() UsageReport {
	rank := func(groups map[[2]string]*AgentUsage) []AgentUsage {
		result := make([]AgentUsage, 0, len(groups))
		for _, group := range groups {
			result = append(result, *group)
		}
		sort.Slice(result, func(i, j int) bool {
			x, y := result[i], result[j]
			p, q := x.EstimatedCostUSD, y.EstimatedCostUSD
			if (p == nil) != (q == nil) {
				return p != nil
			}
			if p != nil && *p != *q {
				return *p > *q
			}
			return x.Pipeline+x.Runtime+"\x00"+x.Agent+x.Model < y.Pipeline+y.Runtime+"\x00"+y.Agent+y.Model
		})
		return result
	}
	return UsageReport{Retries: a.retries, Revisions: a.revisions, Agents: rank(a.agents), Models: rank(a.models)}
}

type PriceSnapshot struct {
	config.ModelPrice
	Source  string `json:"source"`
	Version int    `json:"version"`
}

func (u *UsageTotals) add(v UsageTotals) {
	u.Calls += v.Calls
	u.LocalCalls += v.LocalCalls
	u.TokenCalls += v.TokenCalls
	u.PricedCalls += v.PricedCalls
	u.InputTokens += v.InputTokens
	u.OutputTokens += v.OutputTokens
	u.TotalTokens += v.TotalTokens
	u.DurationMS += v.DurationMS
	if v.CachedTokens != nil {
		if u.CachedTokens == nil {
			u.CachedTokens = new(int64)
		}
		*u.CachedTokens += *v.CachedTokens
	}
	if v.EstimatedCostUSD != nil {
		if u.EstimatedCostUSD == nil {
			u.EstimatedCostUSD = new(float64)
		}
		*u.EstimatedCostUSD += *v.EstimatedCostUSD
	}
}

func (u *ExecutionUsage) addCall(pipeline string, call *CallAttempt, delta UsageTotals) {
	u.UsageTotals.add(delta)
	if call.IsRetry {
		u.Retries.add(delta)
	}
	if call.Revision {
		u.Revisions.add(delta)
	}
	for i := range u.Agents {
		a := &u.Agents[i]
		if a.Pipeline == pipeline && a.Agent == call.Agent && a.Runtime == call.Runtime && a.Model == call.Model {
			a.UsageTotals.add(delta)
			return
		}
	}
	a := AgentUsage{Pipeline: pipeline, Agent: call.Agent, Runtime: call.Runtime, Model: call.Model}
	a.UsageTotals.add(delta)
	u.Agents = append(u.Agents, a)
}

// Round a call up to a nanodollar. Reservations and debits use integer units.
func (call *CallAttempt) finish(at time.Time) (UsageTotals, int64) {
	call.FinishedAt = &at
	call.DurationMS = float64(at.Sub(call.StartedAt)) / float64(time.Millisecond)
	delta := UsageTotals{DurationMS: call.DurationMS}
	t := call.Usage
	if t == nil {
		return delta, 0
	}
	delta.TokenCalls = 1
	delta.InputTokens, delta.OutputTokens, delta.TotalTokens, delta.CachedTokens = t.Input, t.Output, t.Total, t.Cached
	p := call.Pricing
	if p == nil {
		return delta, 0
	}
	input := float64(t.Input) * p.Input
	if p.Cached != nil && t.Cached != nil {
		cached, rate := *t.Cached, *p.Cached
		input = float64(t.Input-cached)*p.Input + float64(cached)*rate
	}
	amount := math.Ceil((input + float64(t.Output)*p.Output) * 1000)
	usd := amount / 1e9
	call.EstimatedCostUSD = &usd
	delta.PricedCalls, delta.EstimatedCostUSD = 1, &usd
	return delta, int64(amount)
}
