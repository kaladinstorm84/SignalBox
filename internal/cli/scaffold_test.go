package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kaladinstorm84/SignalBox/internal/engine"
	"github.com/kaladinstorm84/SignalBox/internal/knowledgebase"
)

func TestInitPreservesExistingFilesUnlessForced(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "project")
	if err := cmdInit([]string{dir}); err != nil {
		t.Fatal(err)
	}

	originals := map[string]string{}
	const userContent = "# My project-specific content\n"
	for _, name := range []string{
		"signalbox.yaml", "pipelines/default.yaml", ".gitignore", "AGENTS.md",
		"plugins/word-count/plugin.yaml", "plugins/word-count/main.py",
		"knowledge-bases/project-handbook/policy.md",
	} {
		path := filepath.Join(dir, filepath.FromSlash(name))
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read generated %s: %v", name, err)
		}
		originals[name] = string(content)
		if err := os.WriteFile(path, []byte(userContent), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if guide := originals["AGENTS.md"]; !strings.Contains(guide, "# SignalBox Project Guide") || !strings.Contains(guide, "signalbox validate") {
		t.Fatalf("generated AGENTS.md is missing project guidance:\n%s", guide)
	}
	for _, force := range []bool{false, true} {
		args := []string{dir}
		if force {
			args = append([]string{"--force"}, args...)
		}
		if err := cmdInit(args); err != nil {
			t.Fatal(err)
		}
		for name, original := range originals {
			content, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
			if err != nil {
				t.Fatal(err)
			}
			want := userContent
			if force {
				want = original
			}
			if string(content) != want {
				t.Fatalf("init (force=%v) wrote %s = %q, want %q", force, name, content, want)
			}
		}
	}
}

func TestValidateStarterPython(t *testing.T) {
	dir := t.TempDir()
	if err := cmdInit([]string{dir}); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	for _, name := range []string{"python", "python3", "neither"} {
		t.Run(name, func(t *testing.T) {
			bin := t.TempDir()
			t.Setenv("PATH", bin)
			if name == "neither" {
				err := cmdValidate(nil)
				if err == nil || !strings.Contains(err.Error(), "word_counter") || !strings.Contains(err.Error(), "python or python3") {
					t.Fatalf("unexpected validation error: %v", err)
				}
				return
			}
			if runtime.GOOS == "windows" {
				name += ".exe"
			}
			if err := os.WriteFile(filepath.Join(bin, name), nil, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := cmdValidate(nil); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestInitDefaultPipelineUsesPluginAndKnowledge(t *testing.T) {
	if _, err := exec.LookPath("python"); err != nil {
		if _, err := exec.LookPath("python3"); err != nil {
			t.Skip("Python is required to run the starter plugin")
		}
	}
	dir := filepath.Join(t.TempDir(), "project")
	if err := cmdInit([]string{dir}); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	cfg, pipelines, err := loadProject()
	if err != nil {
		t.Fatalf("load starter project: %v", err)
	}
	policy, err := os.ReadFile(filepath.Join(dir, "knowledge-bases", "project-handbook", "policy.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(policy) == 0 {
		t.Fatal("starter knowledge base is empty")
	}
	eng, err := buildEngine(cfg, pipelines, false)
	if err != nil {
		t.Fatal(err)
	}
	id, err := eng.Start("default", "Explain reusable workflows")
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Cancel(id)
	done, err := eng.Wait(id)
	if err != nil {
		t.Fatal(err)
	}
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	timeout := time.NewTimer(15 * time.Second)
	defer timeout.Stop()
	approvals := 0
wait:
	for {
		select {
		case <-done:
			break wait
		case <-timeout.C:
			t.Fatal("starter pipeline did not finish within 15 seconds")
		case <-ticker.C:
			for _, run := range eng.WaitingApprovals(id) {
				if err := eng.Approve(id, run.ID, true, "test", ""); err != nil {
					t.Fatal(err)
				}
				approvals++
			}
		}
	}
	execution, err := eng.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if execution.Status != engine.StatusCompleted || approvals != 1 {
		t.Fatalf("starter status = %s, approvals = %d", execution.Status, approvals)
	}
	var pluginOutput, pluginInput, writerOutput, researcherOutput, analystOutput string
	var coordinator *engine.NodeRun
	for _, run := range execution.Runs {
		switch run.NodeID {
		case "researcher":
			researcherOutput = run.Output
		case "analyst":
			analystOutput = run.Output
		case "coordinator":
			coordinator = run
		case "word_counter":
			if run.Type != "plugin:word-count" || run.Status != engine.StatusCompleted {
				t.Fatalf("starter plugin run: %+v", run)
			}
			if run.Input == "" {
				t.Fatal("word-count plugin received an empty input")
			}
			pluginInput = run.Input
			pluginOutput = run.Output
		case "writer":
			writerOutput = run.Output
		}
	}
	if researcherOutput == "" || analystOutput == "" || writerOutput == "" || coordinator == nil {
		t.Fatal("starter run is missing a sequential stage output")
	}
	if !strings.Contains(executionRun(t, execution, "analyst").Input, researcherOutput) {
		t.Fatal("analyst did not receive the completed research output")
	}
	if !strings.Contains(executionRun(t, execution, "writer").Input, analystOutput) {
		t.Fatal("writer did not receive the completed analysis output")
	}
	normalizedPluginOutput := strings.ReplaceAll(pluginOutput, "\r\n", "\n")
	normalizedPluginInput := strings.ReplaceAll(pluginInput, "\r\n", "\n")
	normalizedWriterOutput := strings.ReplaceAll(writerOutput, "\r\n", "\n")
	wantPluginHeader := fmt.Sprintf("Draft word count: %d\n\n--- Draft ---\n", len(strings.Fields(pluginInput)))
	inputMatches := normalizedPluginInput == normalizedWriterOutput
	expectedPluginOutput := wantPluginHeader + strings.TrimRight(normalizedPluginInput, "\n")
	if !inputMatches || normalizedPluginOutput != expectedPluginOutput {
		t.Fatalf("word-count plugin did not count and preserve the writer's draft (input matches=%v): got %q, want %q", inputMatches, pluginOutput, expectedPluginOutput)
	}
	if len(coordinator.Stages) != 3 ||
		coordinator.Stages[0].StageID != "research" ||
		coordinator.Stages[1].StageID != "analysis" ||
		coordinator.Stages[2].StageID != "drafting" {
		t.Fatalf("orchestrator stages are not sequential research, analysis, drafting: %+v", coordinator.Stages)
	}
	review := executionRun(t, execution, "review")
	if !strings.Contains(review.Input, pluginOutput) {
		t.Fatal("approval did not receive the counted draft")
	}
	writer := pipelines["default"].Node("writer")
	if len(writer.KnowledgeBases) != 1 || writer.KnowledgeBases[0] != "project-handbook" {
		t.Fatal("writer is missing the handbook attachment")
	}
	if !strings.Contains(analystOutput, "Processed input:") || !strings.Contains(analystOutput, "Explain reusable workflows") {
		t.Fatalf("analyst should still echo the request: %q", analystOutput)
	}
	if len(strings.Fields(writerOutput)) > 60 || strings.Contains(writerOutput, "Processed input:") || strings.Contains(writerOutput, string(policy)) {
		t.Fatalf("expected a short draft without echoed context: %q", writerOutput)
	}
}

func executionRun(t *testing.T, execution *engine.Execution, nodeID string) *engine.NodeRun {
	t.Helper()
	for _, run := range execution.Runs {
		if run.NodeID == nodeID {
			return run
		}
	}
	t.Fatalf("execution is missing %q run", nodeID)
	return nil
}

func TestInitProjectGuideExamples(t *testing.T) {
	dir := t.TempDir()
	if err := cmdInit([]string{dir}); err != nil {
		t.Fatal(err)
	}
	guide, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	examples := regexp.MustCompile(`(?s)~~~(?:yaml|python|markdown)\n# ([^\n]+)\n(.*?)\n~~~`).FindAllSubmatch(guide, -1)
	if len(examples) == 0 {
		t.Fatal("generated guide has no creation examples")
	}
	for _, example := range examples {
		path := filepath.Join(dir, filepath.FromSlash(string(example[1])))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, example[2], 0o644); err != nil {
			t.Fatal(err)
		}
	}

	t.Chdir(dir)
	cfg, pipelines, err := loadProject()
	if err != nil {
		t.Fatalf("load generated guide examples: %v", err)
	}
	for _, name := range []string{"count-words", "handbook-answer", "ticket-triage", "launch-review"} {
		if pipelines[name] == nil {
			t.Fatalf("guide is missing the %q example pipeline", name)
		}
	}
	handbook := pipelines["handbook-answer"]
	content, err := knowledgebase.New(dir).Content(handbook.Nodes[0].KnowledgeBases)
	if err != nil {
		t.Fatalf("load example knowledge: %v", err)
	}
	policy, err := os.ReadFile(filepath.Join(dir, "knowledge-bases", "project-handbook", "policy.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(policy) == 0 || !strings.Contains(content, string(policy)) {
		t.Fatalf("example agent does not receive its knowledge document: %q", content)
	}

	t.Run("structured triage", func(t *testing.T) {
		if _, err := exec.LookPath("python"); err != nil {
			t.Skip("Python is required to run the documented code step")
		}
		eng, err := buildEngine(cfg, pipelines, false)
		if err != nil {
			t.Fatal(err)
		}
		execution := runGuideExample(t, eng, engine.StartOptions{
			Pipeline: "ticket-triage",
			Input:    "Checkout fails with error 500",
			Params:   map[string]string{"product": "mobile"},
			Files:    []engine.FileInput{{Name: "app.log", Data: []byte("Checkout request failed")}},
		})
		intake := executionRun(t, execution, "intake")
		if !strings.Contains(intake.Output, "mobile support ticket") ||
			!strings.Contains(intake.Output, "Checkout request failed") {
			t.Fatalf("triage did not receive substituted params and inline files: %q", intake.Output)
		}
		check := executionRun(t, execution, "check")
		if check.Status != engine.StatusCompleted || len(check.SchemaAttempts) != 1 || !check.SchemaAttempts[0].Valid {
			t.Fatalf("documented script did not produce conforming JSON: %+v", check)
		}
		writer := executionRun(t, execution, "reply_writer")
		if !strings.Contains(writer.Input, check.Output) ||
			!strings.Contains(writer.Input, intake.Output) ||
			!strings.Contains(writer.Output, string(policy)) {
			t.Fatalf("reply is missing structured handoff, additional input or knowledge: %+v", writer)
		}
		gate := executionRun(t, execution, "reply_gate")
		if gate.Decision != "approve" || gate.Output != writer.Output {
			t.Fatalf("documented gate did not approve and preserve the reply: %+v", gate)
		}
		edit := executionRun(t, execution, "final_edit")
		if edit.Input != gate.Output || edit.EditedBy != "guide-test" ||
			len(execution.FinalOutputs) != 1 || execution.FinalOutputs[0].Output != edit.Input+"\n\nReviewed by guide test." {
			t.Fatalf("manual edit did not become the final output: %+v", execution.FinalOutputs)
		}
		for _, run := range execution.Runs {
			if run.NodeID == "incident_review" || run.NodeID == "escalation_review" {
				t.Fatalf("mock low-severity approval incorrectly took a conditional branch: %s", run.NodeID)
			}
		}
	})

	t.Run("chained discussion", func(t *testing.T) {
		if _, err := exec.LookPath("python"); err != nil {
			t.Skip("Python is required to run the documented child pipeline's plugin")
		}
		eng, err := buildEngine(cfg, pipelines, false)
		if err != nil {
			t.Fatal(err)
		}
		execution := runGuideExample(t, eng, engine.StartOptions{
			Pipeline: "launch-review",
			Input:    "Launch notes for the new export feature",
			Params:   map[string]string{"audience": "staff"},
		})
		draft := executionRun(t, execution, "draft")
		if len(draft.ChildExecutions) != 1 {
			t.Fatalf("guide example did not run one child execution: %+v", draft.ChildExecutions)
		}
		child, err := eng.Get(draft.ChildExecutions[0])
		if err != nil {
			t.Fatal(err)
		}
		if child.Status != engine.StatusCompleted || draft.Output != executionRun(t, child, "coordinator").Output {
			t.Fatalf("child section output was not handed to the parent: %+v", draft)
		}
		for _, run := range child.Runs {
			if run.NodeID == "review" || run.NodeID == "publisher" {
				t.Fatalf("child section ran beyond its documented until boundary: %s", run.NodeID)
			}
		}
		panel := executionRun(t, execution, "panel")
		if panel.Input != draft.Output || panel.Session == nil ||
			panel.Session.Outcome != engine.OutcomeNoConsensus || panel.Session.Round != 3 {
			t.Fatalf("mock discussion did not finish via the no-consensus path: %+v", panel)
		}
		if len(execution.Chunks) != 1 || execution.Chunks[0].Title != "Confirm the notes suit staff" {
			t.Fatalf("parameterized initial chunk was not created: %+v", execution.Chunks)
		}
		signoff := executionRun(t, execution, "signoff")
		if signoff.ApprovedBy != "guide-test" ||
			!strings.Contains(signoff.Input, "The panel did not reach consensus") ||
			!strings.Contains(signoff.Input, panel.Output) {
			t.Fatalf("no-consensus route did not reach human sign-off with discussion output: %+v", signoff)
		}
	})
}

func runGuideExample(t *testing.T, eng *engine.Engine, opts engine.StartOptions) *engine.Execution {
	t.Helper()
	id, err := eng.StartWith(opts)
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Cancel(id)
	done, err := eng.Wait(id)
	if err != nil {
		t.Fatal(err)
	}
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	timeout := time.NewTimer(15 * time.Second)
	defer timeout.Stop()
	for {
		select {
		case <-done:
			execution, err := eng.Get(id)
			if err != nil {
				t.Fatal(err)
			}
			if execution.Status != engine.StatusCompleted {
				t.Fatalf("guide example %s ended %s: %s", opts.Pipeline, execution.Status, execution.Error)
			}
			return execution
		case <-timeout.C:
			t.Fatalf("guide example %s did not finish within 15 seconds", opts.Pipeline)
		case <-ticker.C:
			for _, run := range eng.WaitingRetries(id) {
				t.Fatalf("guide example %s requires retry at %s: %s", opts.Pipeline, run.NodeID, run.Error)
			}
			for _, run := range eng.WaitingApprovals(id) {
				if err := eng.Approve(id, run.ID, true, "guide-test", ""); err != nil {
					t.Fatal(err)
				}
			}
			for _, run := range eng.WaitingManualEdits(id) {
				if err := eng.SubmitManualEdit(id, run.ID, run.Input+"\n\nReviewed by guide test.", "guide-test"); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}
