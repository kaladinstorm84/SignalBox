package runtime

import (
	"fmt"
	"strings"

	"github.com/kaladinstorm84/SignalBox/internal/config"
	"github.com/kaladinstorm84/SignalBox/internal/pipeline"
)

// TokenUsage is a provider report, not a character-count approximation.
// Cached input is a subset of input, not additional tokens.
type TokenUsage struct {
	Input  int64  `json:"input_tokens"`
	Output int64  `json:"output_tokens"`
	Cached *int64 `json:"cached_tokens,omitempty"`
	Total  int64  `json:"total_tokens"`
}

func reportUsage(report func(TokenUsage), input, output, cached, total *int64) {
	if report == nil || input == nil || output == nil || *input < 0 || *output < 0 ||
		*input > 1e12 || *output > 1e12 || (cached != nil && (*cached < 0 || *cached > *input)) {
		return
	}
	sum := *input + *output
	if total != nil && *total != sum {
		return
	}
	report(TokenUsage{Input: *input, Output: *output, Cached: cached, Total: sum})
}

// ValidateBudget checks all possible calls, including fallback providers and
// descendants. Usage reported only after the fact is not a reservation bound.
func ValidateBudget(cfg *config.Config, p *pipeline.Pipeline, pipelines map[string]*pipeline.Pipeline, b config.Budget) error {
	if !b.Metered() {
		return nil
	}
	if cfg == nil {
		return fmt.Errorf("token and cost budgets require metered runtime configuration")
	}
	seen := map[string]bool{}
	var visit func(*pipeline.Pipeline) error
	visit = func(p *pipeline.Pipeline) error {
		if seen[p.Name] {
			return nil
		}
		seen[p.Name] = true
		for i := range p.Nodes {
			n := &p.Nodes[i]
			if child := pipelines[n.Pipeline]; child != nil && n.Type == pipeline.TypePipeline {
				if err := visit(child); err != nil {
					return err
				}
			}
			check := func(name, model string) error {
				rc := cfg.Runtimes[name]
				if rc.Type != "openai" || rc.MaxTokensPerCall <= 0 || (rc.StreamUsage != nil && !*rc.StreamUsage) {
					return fmt.Errorf("pipeline %q: token/cost budget requires OpenAI usage reporting and a provider-enforced max_tokens_per_call on runtime %q", p.Name, name)
				}
				if model == "" {
					model = rc.Model
				}
				if _, ok := cfg.Pricing[model]; b.MaxCostUSD > 0 && !ok && !strings.Contains(model, "${{") {
					return fmt.Errorf("pipeline %q: budget.max_cost_usd requires pricing for model %q", p.Name, model)
				}
				return nil
			}
			if n.Runtime != "" {
				if err := check(n.Runtime, n.Model); err != nil {
					return err
				}
			}
			if n.Retry != nil {
				for _, attempt := range n.Retry.Attempts {
					name, model := attempt.Runtime, attempt.Model
					if name == "" {
						name = n.Runtime
					}
					if model == "" {
						model = n.Model
					}
					if n.Type == pipeline.TypeSession {
						for _, id := range append(append([]string{}, n.Participants...), n.SummaryAgent) {
							if a := p.Node(id); a != nil {
								rt, m := name, model
								if rt == "" {
									rt = a.Runtime
								}
								if m == "" {
									m = a.Model
								}
								if err := check(rt, m); err != nil {
									return err
								}
							}
						}
					} else if name != "" {
						if err := check(name, model); err != nil {
							return err
						}
					}
				}
			}
		}
		return nil
	}
	return visit(p)
}
