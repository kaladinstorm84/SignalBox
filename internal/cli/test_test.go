package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBudgetIsNotAutoApproved(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("pipelines", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("signalbox.yaml", []byte("runtimes: {mock: {type: mock}}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("pipelines", "limited.yaml"), []byte(`name: limited
budget: {max_calls: 1, on_exceeded: approval}
agents:
  - {id: one, runtime: mock, handoff: [two]}
  - {id: two, runtime: mock}
`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := cmdRun([]string{"limited", "--input", "test", "--yes"}); err == nil || !strings.Contains(err.Error(), "did not complete") {
		t.Fatalf("wanted rejected increase, got %v", err)
	}
}

func TestOfflinePipelineCases(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	for _, dir := range []string{"pipelines", "tests"} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.FromSlash(path), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("signalbox.yaml", "runtimes: {outside: {type: cli, command: intentionally-absent}}\n")
	write("pipelines/check.yaml", `name: check
entry: first
agents:
  - {id: first, runtime: outside, handoff: [review]}
  - {id: review, type: approval, handoff: [publish]}
  - {id: publish, runtime: outside}
`)
	suite := `pipeline: check
tests:
  - name: require approval
    input: sample
    mocks: {first: ready}
    expect:
      visited: [first, review]
      waiting_at: review
      not_visited: [publish]
`
	for _, tc := range []struct{ suite, want string }{
		{suite, "PASS check"},
		{strings.Replace(suite, "not_visited: [publish]", "not_visited: [first]", 1), "unexpected visit"},
		{strings.Replace(suite, "first: ready", "", 1), "missing mock"},
	} {
		write("tests/check.yaml", tc.suite)
		var out bytes.Buffer
		err := cmdTest([]string{"check"}, &out)
		if (err == nil) != (tc.want == "PASS check") || !strings.Contains(out.String(), tc.want) {
			t.Fatalf("want %q, got %q (%v)", tc.want, out.String(), err)
		}
	}
	if _, err := os.Stat(".signalbox"); !os.IsNotExist(err) {
		t.Fatalf("offline test created project state: %v", err)
	}
}
