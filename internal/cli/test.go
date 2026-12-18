package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/kaladinstorm84/SignalBox/internal/config"
	"github.com/kaladinstorm84/SignalBox/internal/engine"
	"github.com/kaladinstorm84/SignalBox/internal/pipeline"
	"github.com/kaladinstorm84/SignalBox/internal/runtime"
	"gopkg.in/yaml.v3"
)

type pipelineSuite struct {
	Pipeline string         `yaml:"pipeline"`
	Tests    []pipelineCase `yaml:"tests"`
}

type pipelineCase struct {
	Name      string            `yaml:"name"`
	Input     any               `yaml:"input"`
	Params    map[string]string `yaml:"params"`
	Mocks     map[string]any    `yaml:"mocks"`
	Sequences map[string][]any  `yaml:"sequences"`
	Expect    struct {
		Visited    []string      `yaml:"visited"`
		NotVisited []string      `yaml:"not_visited"`
		WaitingAt  string        `yaml:"waiting_at"`
		Status     engine.Status `yaml:"status"`
	} `yaml:"expect"`
}

func cmdTest(args []string, out io.Writer) error {
	if len(args) > 1 {
		return fmt.Errorf("usage: signalbox test [pipeline]")
	}
	cfg, pipelines, err := loadProject()
	if err != nil {
		return err
	}
	if len(args) == 1 && pipelines[args[0]] == nil {
		return fmt.Errorf("unknown pipeline %q", args[0])
	}
	dir := filepath.Join(cfg.Root, "tests")
	files, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("reading pipeline tests: %w", err)
	}
	count, failed := 0, 0
	for _, f := range files {
		if ext := filepath.Ext(f.Name()); f.IsDir() || (ext != ".yaml" && ext != ".yml") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, f.Name()))
		if err != nil {
			return err
		}
		var suite pipelineSuite
		decoder := yaml.NewDecoder(bytes.NewReader(data))
		decoder.KnownFields(true)
		if err := decoder.Decode(&suite); err != nil {
			return fmt.Errorf("%s: %w", f.Name(), err)
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			return fmt.Errorf("%s: expected one YAML document", f.Name())
		}
		p := pipelines[suite.Pipeline]
		if p == nil || len(suite.Tests) == 0 {
			return fmt.Errorf("%s: expected a known pipeline and at least one test", f.Name())
		}
		if len(args) == 1 && suite.Pipeline != args[0] {
			continue
		}
		for _, tc := range suite.Tests {
			count++
			if err := runPipelineCase(cfg, p, tc); err != nil {
				failed++
				fmt.Fprintf(out, "FAIL %s / %s: %v\n", p.Name, tc.Name, err)
			} else {
				fmt.Fprintf(out, "PASS %s / %s\n", p.Name, tc.Name)
			}
		}
	}
	if count == 0 {
		return fmt.Errorf("no matching pipeline tests in %s", dir)
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d pipeline tests failed", failed, count)
	}
	return nil
}

func testPayload(value any) (string, error) {
	if text, ok := value.(string); ok {
		return text, nil
	}
	if value == nil {
		return "", nil
	}
	b, err := json.Marshal(value)
	return string(b), err
}

func runPipelineCase(cfg *config.Config, p *pipeline.Pipeline, tc pipelineCase) error {
	if tc.Name == "" {
		return fmt.Errorf("test name is required")
	}
	// Fail closed before dispatch: local and child nodes bypass the provider
	// registry. Never resolve a new node type to real work in an offline test.
	for _, n := range p.Nodes {
		switch n.Type {
		case pipeline.TypeStandard, pipeline.TypeLLMGate, pipeline.TypeSession, pipeline.TypeOrchestrator, pipeline.TypeApproval, pipeline.TypeManualEdit:
		default:
			return fmt.Errorf("offline tests do not support %s node %q", n.Type, n.ID)
		}
		if n.IncludeMemory {
			return fmt.Errorf("offline tests do not read pipeline memory (node %q)", n.ID)
		}
	}
	if p.Budget.WithDefaults(cfg.Budget).Metered() {
		return fmt.Errorf("offline tests cannot supply provider token or cost measurements")
	}
	responses := make(map[string][]any)
	for name, v := range tc.Mocks {
		responses[name] = []any{v}
	}
	for name, seq := range tc.Sequences {
		if _, found := responses[name]; found || len(seq) == 0 {
			return fmt.Errorf("expected one non-empty response sequence for %q", name)
		}
		responses[name] = seq
	}
	for name := range responses {
		if p.Node(name) == nil {
			return fmt.Errorf("unknown mocked agent %q", name)
		}
	}
	expect := tc.Expect
	for _, list := range [][]string{expect.Visited, expect.NotVisited, {expect.WaitingAt}} {
		for _, name := range list {
			if name != "" && p.Node(name) == nil {
				return fmt.Errorf("unknown expected node %q", name)
			}
		}
	}
	var mu sync.Mutex
	mockErr := make(chan error, 1)
	reg := runtime.ScriptedRegistry(cfg, func(_ context.Context, req runtime.Request) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		var text string
		var err error
		seq := responses[req.AgentID]
		if len(seq) == 0 {
			err = fmt.Errorf("missing mock response for %q", req.AgentID)
		} else {
			text, err = testPayload(seq[0])
			responses[req.AgentID] = seq[1:]
		}
		if err != nil {
			select {
			case mockErr <- err:
			default:
			}
		}
		return text, err
	})
	eng, err := engine.NewWithConfig(map[string]*pipeline.Pipeline{p.Name: p}, reg, nil, cfg, cfg.MaxConcurrentCalls)
	if err != nil {
		return err
	}
	input, err := testPayload(tc.Input)
	if err != nil {
		return err
	}
	id, err := eng.StartWithParams(p.Name, input, tc.Params)
	if err != nil {
		return err
	}
	done, err := eng.Wait(id)
	if err != nil {
		return err
	}
	defer func() {
		select {
		case <-done:
		default:
			_ = eng.Cancel(id)
			<-done
		}
	}()
	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()
	poll := time.NewTicker(5 * time.Millisecond)
	defer poll.Stop()
	for {
		select {
		case <-timeout.C:
			return fmt.Errorf("offline test timed out waiting for completion or a decision")
		case err := <-mockErr:
			return err
		case <-done:
		case <-poll.C:
		}
		e, err := eng.Get(id)
		if err != nil {
			return err
		}
		select {
		case err := <-mockErr:
			return err
		default:
		}
		visited := map[string]bool{}
		waiting := map[string]bool{}
		busy := false
		for _, run := range e.Runs {
			visited[run.NodeID] = true
			switch run.Status {
			case engine.StatusWaitingApproval, engine.StatusWaitingManualEdit, engine.StatusWaitingRetry:
				waiting[run.NodeID] = true
			case engine.StatusPending, engine.StatusRunning:
				if run.Type != pipeline.TypeOrchestrator {
					busy = true
				}
			}
		}
		budgetPaused := e.Budget != nil && e.Budget.PendingRunID != ""
		if !e.Status.Terminal() && (len(waiting) == 0 || (busy && !budgetPaused)) {
			continue
		}
		want := expect.Status
		if want == "" {
			want = engine.StatusCompleted
			if expect.WaitingAt != "" {
				want = engine.StatusWaitingApproval
			}
		}
		if e.Status != want {
			return fmt.Errorf("got %s, expected %s (%s)", e.Status, want, e.Error)
		}
		if expect.WaitingAt != "" && !waiting[expect.WaitingAt] {
			return fmt.Errorf("expected to wait at %q; waiting nodes: %v", expect.WaitingAt, waiting)
		}
		for _, name := range expect.Visited {
			if !visited[name] {
				return fmt.Errorf("expected node %q was not visited", name)
			}
		}
		for _, name := range expect.NotVisited {
			if visited[name] {
				return fmt.Errorf("unexpected visit to node %q", name)
			}
		}
		return nil
	}
}
