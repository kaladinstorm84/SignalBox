package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/kaladinstorm84/SignalBox/internal/pipeline"
	"github.com/kaladinstorm84/SignalBox/internal/runtime"
)

func TestPipelineMemoryReplacesMarkdownWithVersionCheck(t *testing.T) {
	dir := t.TempDir()
	pm, err := NewPipelineMemory("p", dir)
	if err != nil {
		t.Fatal(err)
	}
	initial := "# Flaky tests\n\n- A timeout in the fixture cleanup was confirmed."
	if err := pm.Replace(memoryVersion(""), initial); err != nil {
		t.Fatal(err)
	}
	if got, err := pm.Content(); err != nil || got != initial {
		t.Fatalf("memory = %q, %v; want %q", got, err, initial)
	}
	if err := pm.Replace(memoryVersion(""), "# stale proposal"); err == nil {
		t.Fatal("stale proposal replaced newer memory")
	}
	updated := initial + "\n- The cleanup fix resolved the timeout."
	if err := pm.Replace(memoryVersion(initial), updated); err != nil {
		t.Fatal(err)
	}
	if got, err := pm.Content(); err != nil || got != updated {
		t.Fatalf("updated memory = %q, %v; want %q", got, err, updated)
	}
}

func TestPipelineMemoryEnforcesDocumentLimit(t *testing.T) {
	pm, err := NewPipelineMemory("p", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	max := strings.Repeat("x", MaxMemoryBytes)
	if err := pm.Replace(memoryVersion(""), max); err != nil {
		t.Fatalf("document at byte limit rejected: %v", err)
	}
	if err := pm.Replace(memoryVersion(max), max+"x"); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("oversized document error = %v", err)
	}
}

func TestPipelineMemoryImportsLegacyJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "memory", "p.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	legacy, err := json.Marshal([]MemoryEntry{
		{Content: "Confirmed fixture cleanup issue"},
		{Content: "Confirmed fixture cleanup issue"},
		{Content: "Retry did not resolve the issue"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, legacy, 0o600); err != nil {
		t.Fatal(err)
	}
	pm, err := NewPipelineMemory("p", dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := pm.Content()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(got, "Confirmed fixture cleanup issue") != 1 || !strings.Contains(got, "Retry did not resolve") {
		t.Fatalf("legacy import = %q", got)
	}
	if err := pm.Replace(memoryVersion(got), "# Curated memory\n\nOnly the confirmed fix remains."); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "memory", "p.md")); err != nil {
		t.Fatalf("Markdown document not created: %v", err)
	}
}

func TestPipelineMemoryConcurrentUpdatesRejectStaleProposals(t *testing.T) {
	dir := t.TempDir()
	const writers = 20
	var wg sync.WaitGroup
	errs := make(chan error, writers)
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			pm, err := NewPipelineMemory("p", dir)
			if err == nil {
				err = pm.Replace(memoryVersion(""), fmt.Sprintf("# proposal %d", i))
			}
			errs <- err
		}(i)
	}
	wg.Wait()
	close(errs)
	succeeded := 0
	for err := range errs {
		if err == nil {
			succeeded++
		} else if !strings.Contains(err.Error(), "changed while") {
			t.Errorf("unexpected error: %v", err)
		}
	}
	if succeeded != 1 {
		t.Fatalf("successful updates = %d, want one", succeeded)
	}
	content, err := NewMemoryStore(dir).GetMemoryContent("p")
	if err != nil || !strings.HasPrefix(content, "# proposal ") {
		t.Fatalf("final memory = %q, %v", content, err)
	}
}

func TestPipelineMemoryRejectsPathLikeNames(t *testing.T) {
	for _, name := range []string{"", "../escape", "a/b", `a\b`} {
		if _, err := NewPipelineMemory(name, t.TempDir()); err == nil {
			t.Errorf("NewPipelineMemory(%q) succeeded", name)
		}
	}
}

const memoryPipeline = `
name: memory-test
entry: analyzer
agents:
  - id: analyzer
    runtime: analyze
    prompt: Analyze input
    include_memory: true
    handoff: [saver]
  - id: saver
    type: save_to_memory
    handoff: [finalizer]
  - id: finalizer
    runtime: finalize
    prompt: Finalize
`

func TestSaveToMemoryKeepsInputSeparateAndFeedsLaterRuns(t *testing.T) {
	for _, tc := range []struct {
		op         string
		approved   bool
		content    string
		contentSet bool
	}{
		{op: "approve", approved: true},
		{op: "save_memory", approved: true, content: "# Human-edited memory\n\n- Reviewed finding.", contentSet: true},
		{op: "approve", approved: false},
	} {
		t.Run(fmt.Sprintf("%s/approved=%v", tc.op, tc.approved), func(t *testing.T) {
			var mu sync.Mutex
			var analyzed []runtime.Request
			eng := newTestEngine(t, memoryPipeline, map[string]func(context.Context, runtime.Request) (string, error){
				"analyze": func(_ context.Context, req runtime.Request) (string, error) {
					mu.Lock()
					analyzed = append(analyzed, req)
					mu.Unlock()
					return "# Pipeline Memory\n\n- Prior finding: " + req.Input, nil
				},
				"finalize": func(_ context.Context, req runtime.Request) (string, error) { return req.Input, nil },
			})
			eng.memory = NewMemoryStore(t.TempDir())

			first, err := eng.Start("memory-test", `{"source":"test","value":1}`)
			if err != nil {
				t.Fatal(err)
			}
			var gate *NodeRun
			waitFor(t, "memory gate", func() bool {
				if waiting := eng.WaitingApprovals(first); len(waiting) == 1 {
					gate = waiting[0]
					return true
				}
				return false
			})
			if gate.Type != pipeline.TypeSaveToMemory {
				t.Fatalf("waiting run type = %q", gate.Type)
			}
			resp := eng.ExecuteWorkerRequest(WorkerRequest{
				Op: tc.op, ExecID: first, RunID: gate.ID, Decision: tc.approved,
				Actor: "reviewer", Text: "keep this", Content: tc.content, ContentSet: tc.contentSet,
			})
			if resp.Error != "" {
				t.Fatalf("%s: %s", tc.op, resp.Error)
			}
			if got := waitDone(t, eng, first); got.Status != StatusCompleted {
				t.Fatalf("first execution status = %s", got.Status)
			}

			content, err := eng.memory.GetMemoryContent("memory-test")
			if err != nil {
				t.Fatal(err)
			}
			expectedContent := ""
			if tc.approved {
				expectedContent = gate.Input
				if tc.contentSet {
					expectedContent = tc.content
				}
			}
			if content != expectedContent {
				t.Fatalf("memory content = %q, want %q", content, expectedContent)
			}

			second, err := eng.Start("memory-test", `{"source":"test","value":2}`)
			if err != nil {
				t.Fatal(err)
			}
			waitFor(t, "second analysis", func() bool {
				mu.Lock()
				defer mu.Unlock()
				return len(analyzed) == 2
			})
			mu.Lock()
			req := analyzed[1]
			mu.Unlock()
			if req.Input != `{"source":"test","value":2}` {
				t.Fatalf("memory changed structured input: %q", req.Input)
			}
			remembered := strings.Contains(req.SystemPrompt, "--- Pipeline Memory") && strings.Contains(req.SystemPrompt, expectedContent)
			if remembered != tc.approved {
				t.Fatalf("memory context present=%v, want %v:\n%s", remembered, tc.approved, req.SystemPrompt)
			}
			if err := eng.Cancel(second); err != nil {
				t.Fatal(err)
			}
			waitDone(t, eng, second)
		})
	}
}

func TestSaveToMemoryRejectsStaleProposal(t *testing.T) {
	eng := newTestEngine(t, memoryPipeline, map[string]func(context.Context, runtime.Request) (string, error){
		"analyze":  func(_ context.Context, req runtime.Request) (string, error) { return "# Proposed memory", nil },
		"finalize": func(_ context.Context, req runtime.Request) (string, error) { return req.Input, nil },
	})
	eng.memory = NewMemoryStore(t.TempDir())
	execID, err := eng.Start("memory-test", "input")
	if err != nil {
		t.Fatal(err)
	}
	var gate *NodeRun
	waitFor(t, "memory gate", func() bool {
		if waiting := eng.WaitingApprovals(execID); len(waiting) == 1 {
			gate = waiting[0]
			return true
		}
		return false
	})
	if err := eng.memory.ReplaceMemory("memory-test", memoryVersion(""), "# Newer memory"); err != nil {
		t.Fatal(err)
	}
	err = eng.SaveToMemory(execID, gate.ID, true, "reviewer", "")
	if err == nil || !strings.Contains(err.Error(), "changed while") {
		t.Fatalf("SaveToMemory error = %v, want stale proposal conflict", err)
	}
	waitFor(t, "failed execution", func() bool {
		execution, err := eng.Get(execID)
		return err == nil && execution.Status == StatusFailed
	})
}

func TestIncludedMemoryBudgetFailsExplicitly(t *testing.T) {
	const definition = `
name: memory-test
entry: analyzer
agents:
  - id: analyzer
    runtime: analyze
    prompt: Analyze input
    include_memory: true
    memory_budget: 4
`
	called := false
	eng := newTestEngine(t, definition, map[string]func(context.Context, runtime.Request) (string, error){
		"analyze": func(context.Context, runtime.Request) (string, error) {
			called = true
			return "unexpected", nil
		},
	})
	eng.memory = NewMemoryStore(t.TempDir())
	if err := eng.memory.ReplaceMemory("memory-test", memoryVersion(""), "more than four bytes"); err != nil {
		t.Fatal(err)
	}
	execID, err := eng.Start("memory-test", `{"value":1}`)
	if err != nil {
		t.Fatal(err)
	}
	var retry *NodeRun
	waitFor(t, "memory budget failure", func() bool {
		if runs := eng.WaitingRetries(execID); len(runs) == 1 {
			retry = runs[0]
			return true
		}
		return false
	})
	if err := eng.ResolveFailure(execID, retry.ID, false); err != nil {
		t.Fatal(err)
	}
	waitDone(t, eng, execID)
	execution, err := eng.Get(execID)
	if err != nil {
		t.Fatal(err)
	}
	if execution.Status != StatusFailed || called {
		t.Fatalf("status=%s runtime_called=%v; want explicit budget failure before invocation", execution.Status, called)
	}
	if !strings.Contains(execution.Error, "memory_budget") {
		t.Fatalf("execution error = %q, want memory budget", execution.Error)
	}
}
