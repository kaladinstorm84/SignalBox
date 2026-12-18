package engine

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kaladinstorm84/SignalBox/internal/config"
	"github.com/kaladinstorm84/SignalBox/internal/pipeline"
	"github.com/kaladinstorm84/SignalBox/internal/runtime"
)

func TestBudgetParallelChildApprovalAndRecovery(t *testing.T) {
	var calls atomic.Int32
	reg, _ := runtime.NewRegistry(map[string]config.RuntimeConfig{})
	reg.Register(&runtime.Mock{RuntimeName: "mock", Handler: func(context.Context, runtime.Request) (string, error) {
		calls.Add(1)
		return "ok", nil
	}})
	pipelines := map[string]*pipeline.Pipeline{}
	for _, source := range []string{`
name: parent
entry: start
budget: {on_exceeded: approval}
agents:
  - {id: start, runtime: mock, handoff: [a,b]}
  - {id: a, type: pipeline, pipeline: child, handoff: [finish]}
  - {id: b, type: pipeline, pipeline: child, handoff: [finish]}
  - {id: finish, runtime: mock, retry: {count: 3}}
`, `
name: child
entry: work
agents: [{id: work, runtime: mock}]
`} {
		p, err := pipeline.Parse([]byte(source))
		if err != nil {
			t.Fatal(err)
		}
		pipelines[p.Name] = p
	}
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	cfg := &config.Config{Budget: config.Budget{MaxCalls: 3}}
	eng, err := NewWithConfig(pipelines, reg, store, cfg, 2)
	if err != nil {
		t.Fatal(err)
	}
	id, err := eng.Start("parent", "hello")
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, "shared budget request", func() bool { return len(eng.WaitingApprovals(id)) == 1 })
	gate := eng.WaitingApprovals(id)[0]
	saved, err := store.Get(id)
	if err != nil || saved.Status != StatusWaitingApproval || saved.Budget.PendingRunID != gate.ID ||
		saved.Usage.Calls != 3 || gate.Type != BudgetApproval || calls.Load() != 3 {
		t.Fatalf("state before extension: %+v calls=%d err=%v", saved, calls.Load(), err)
	}
	if err := eng.Approve(id, gate.ID, true, "operator", "finish"); err != nil {
		t.Fatal(err)
	}
	if err := eng.Approve(id, gate.ID, true, "operator", "duplicate"); err == nil {
		t.Fatal("accepted duplicate decision")
	}
	e := waitDone(t, eng, id)
	if e.Status != StatusCompleted || e.Usage.Calls != 4 || calls.Load() != 4 || e.Budget.Limits.MaxCalls != 6 ||
		e.Usage.EstimatedCostUSD != nil || e.Usage.TokenCalls != 0 || e.Runs[len(e.Runs)-1].ApprovedBy != "operator" {
		t.Fatalf("after extension: %+v calls=%d", e, calls.Load())
	}
	restarted, err := eng.Restart(id, RestartOptions{NodeID: "finish"})
	if err != nil {
		t.Fatal(err)
	}
	r := waitDone(t, eng, restarted)
	if r.Status != StatusCompleted || r.Usage.Calls != 1 || r.Recovery.ReusedRuns != 3 || calls.Load() != 5 {
		t.Fatalf("restart charged reused calls: %+v", r)
	}
	d, err := eng.Dashboard()
	if err != nil || d.Analytics.Roots.Usage.Calls != 5 || d.Analytics.Roots.Usage.EstimatedCostUSD != nil {
		t.Fatalf("rolled-up usage = %+v, err=%v", d.Analytics.Roots.Usage, err)
	}
}

func TestBudgetAtomicCallLimitIsNotARetry(t *testing.T) {
	var calls atomic.Int32
	eng := newTestEngine(t, `
name: parallel
budget: {max_calls: 2}
entry: start
agents:
  - {id: start, runtime: mock, handoff: [a,b,c]}
  - {id: a, runtime: mock, retry: {count: 2}}
  - {id: b, runtime: mock}
  - {id: c, runtime: mock}
`, map[string]func(context.Context, runtime.Request) (string, error){
		"mock": func(context.Context, runtime.Request) (string, error) {
			calls.Add(1)
			return "ok", nil
		},
	})
	id, err := eng.Start("parallel", "start")
	if err != nil {
		t.Fatal(err)
	}
	e := waitDone(t, eng, id)
	if e.Status != StatusFailed || !strings.Contains(e.Error, "max_calls") || calls.Load() > 2 || e.Usage.Calls != 2 {
		t.Fatalf("status=%s error=%q calls=%d usage=%+v", e.Status, e.Error, calls.Load(), e.Usage)
	}
}

func TestBudgetNotificationsPersistWithoutPayload(t *testing.T) {
	p, err := pipeline.Parse([]byte(`
name: test
notifications:
  - {event: execution_started, channel: desktop}
  - {event: budget_exceeded, channel: desktop}
  - {event: execution_completed, channel: desktop}
budget: {max_calls: 1, on_exceeded: approval}
entry: first
agents:
  - {id: first, runtime: mock, handoff: [second]}
  - {id: second, runtime: mock}
`))
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	reg, _ := runtime.NewRegistry(map[string]config.RuntimeConfig{"mock": {Type: "mock"}})
	eng, _ := New(map[string]*pipeline.Pipeline{"test": p}, reg, store)
	id, err := eng.Start("test", "private-payload")
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, "budget pause", func() bool { return len(eng.WaitingApprovals(id)) == 1 })
	if err := eng.Approve(id, eng.WaitingApprovals(id)[0].ID, true, "operator", "private-comment"); err != nil {
		t.Fatal(err)
	}
	if e := waitDone(t, eng, id); e.Status != StatusCompleted {
		t.Fatalf("status = %s", e.Status)
	}
	history, err := store.Notifications.History(id)
	if err != nil || len(history) != 3 || history[1].Event.Event != "budget_exceeded" || strings.Contains(fmt.Sprint(history), "private-") {
		t.Fatalf("deliveries = %+v, err = %v", history, err)
	}
	if err := eng.Delete(id); err != nil {
		t.Fatal(err)
	}
	if remaining, err := store.Notifications.History(id); err != nil || len(remaining) != 0 {
		t.Fatalf("orphan notification history: %+v, %v", remaining, err)
	}
}

func TestBudgetDecisionSurvivesServerReloadAndInterruption(t *testing.T) {
	dir := t.TempDir()
	owner, token := ownedStore(t, dir)
	eng := newTestEngine(t, `
name: policy
budget: {max_calls: 1, on_exceeded: approval}
notifications:
  - {event: execution_interrupted, channel: desktop}
entry: a
agents:
  - {id: a, runtime: mock, handoff: [b]}
  - {id: b, runtime: mock}
`, nil)
	eng.store = owner
	id, err := eng.Start("policy", "private input")
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, "budget approval", func() bool { return len(eng.WaitingApprovals(id)) == 1 })
	done, err := eng.Wait(id)
	if err != nil {
		t.Fatal(err)
	}
	observer, err := NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer observer.Close()
	if saved, err := observer.Get(id); err != nil || saved.Status != StatusWaitingApproval ||
		saved.Usage.Calls != 1 || saved.Budget.PendingRunID != eng.WaitingApprovals(id)[0].ID {
		t.Fatalf("live budget request lost on open: %+v / %v", saved, err)
	}
	if _, err := owner.db.Exec(`UPDATE workers SET lease=0 WHERE token=?`, token); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := observer.RecoverWorkers(); err != nil {
			t.Fatal(err)
		}
	}
	eng.AbortOwned()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("expired worker did not stop")
	}
	e, err := observer.Get(id)
	if err != nil || e.Status != StatusInterrupted || e.Usage.Calls != 1 || e.Budget.PendingRunID != "" {
		t.Fatalf("lost consumed budget after interruption: %+v / %v", e, err)
	}
	if history, err := observer.Notifications.History(id); err != nil || len(history) != 1 || history[0].Event.Event != "execution_interrupted" {
		t.Fatalf("interruption history: %+v %v", history, err)
	}
}

func TestBudgetActiveTimeDrainsAndExcludesHumanWait(t *testing.T) {
	var calls atomic.Int32
	started, release := make(chan struct{}), make(chan struct{})
	eng := newTestEngine(t, `
name: timed
budget: {max_runtime: 200ms, on_exceeded: approval}
entry: review
agents:
  - {id: review, type: approval, handoff: [work]}
  - {id: work, runtime: mock, handoff: [finish]}
  - {id: finish, runtime: mock}
`, map[string]func(context.Context, runtime.Request) (string, error){
		"mock": func(ctx context.Context, _ runtime.Request) (string, error) {
			if calls.Add(1) == 1 {
				close(started)
				select {
				case <-ctx.Done():
					return "", ctx.Err()
				case <-release:
				}
			}
			return "done", nil
		},
	})
	id, err := eng.Start("timed", "go")
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, "review", func() bool { return len(eng.WaitingApprovals(id)) == 1 })
	time.Sleep(250 * time.Millisecond)
	if gates := eng.WaitingApprovals(id); len(gates) != 1 || gates[0].NodeID != "review" {
		t.Fatalf("charged for human wait: %+v", gates)
	} else if err := eng.Approve(id, gates[0].ID, true, "operator", ""); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("work never started")
	}
	waitFor(t, "time extension", func() bool { return len(eng.WaitingApprovals(id)) == 1 })
	close(release)
	waitFor(t, "drain", func() bool {
		e, _ := eng.Get(id)
		return len(e.Runs[1].CallAttempts) == 1 && e.Runs[1].CallAttempts[0].FinishedAt != nil
	})
	gate := eng.WaitingApprovals(id)[0]
	if gate.BudgetChange.Resource != "max_runtime" || calls.Load() != 1 {
		t.Fatal("continued without authorisation")
	}
	if err := eng.Approve(id, gate.ID, true, "operator", ""); err != nil {
		t.Fatal(err)
	}
	e := waitDone(t, eng, id)
	if e.Status != StatusCompleted || calls.Load() != 2 || e.Runs[1].Output != "done" {
		t.Fatalf("drained work was lost or repeated: %+v", e)
	}
}

func TestBudgetMeteredCalls(t *testing.T) {
	t.Setenv("SIGNALBOX_TEST_KEY", "offline")
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\n")
		if n == 1 {
			fmt.Fprint(w, "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":8,\"completion_tokens\":2,\"total_tokens\":10,\"prompt_tokens_details\":{\"cached_tokens\":4}}}\n\n")
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()
	cfg, err := config.Parse([]byte(fmt.Sprintf(`
runtimes:
  api: {type: openai, base_url: %q, model: example, api_key_env: SIGNALBOX_TEST_KEY, max_tokens_per_call: 12}
pricing:
  example: {input_per_million: 2, output_per_million: 8, cached_input_per_million: 1}
`, srv.URL)), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ budget, reason string }{
		{"max_tokens: 21", "max_tokens"},
		{"max_cost_usd: 0.000120", "max_cost_usd"},
		{"max_tokens: 100", "usage missing"},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			calls.Store(0)
			p, err := pipeline.Parse([]byte(`
name: test
budget: {` + tc.budget + `}
entry: first
agents:
  - {id: first, runtime: api, handoff: [second]}
  - {id: second, runtime: api}
`))
			if err != nil {
				t.Fatal(err)
			}
			reg, _ := runtime.NewRegistryForConfig(cfg)
			eng, _ := NewWithConfig(map[string]*pipeline.Pipeline{"test": p}, reg, nil, cfg, 2)
			id, err := eng.Start("test", "input")
			if err != nil {
				t.Fatal(err)
			}
			e := waitDone(t, eng, id)
			want := int32(1)
			if tc.reason == "usage missing" {
				want = 2
			}
			if e.Status != StatusFailed || !strings.Contains(e.Error, tc.reason) || calls.Load() != want ||
				e.Usage.TotalTokens != 10 || e.Usage.PricedCalls != 1 || *e.Usage.EstimatedCostUSD != 0.000028 {
				t.Fatalf("status=%s error=%q calls=%d usage=%+v", e.Status, e.Error, calls.Load(), e.Usage)
			}
		})
	}
}
