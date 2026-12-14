package cli

import (
	"testing"

	"github.com/kaladinstorm84/SignalBox/internal/triggers"
)

func TestInitNoLiveTriggers(t *testing.T) {
	root := t.TempDir()
	if err := cmdInit([]string{root}); err != nil {
		t.Fatal(err)
	}
	manager := triggers.NewManager(root, "")
	if err := manager.Load(); err != nil {
		t.Fatal(err)
	}
	if got := manager.GetTriggers(); len(got) != 0 {
		t.Fatalf("new project starts live triggers: %v", got)
	}
}
