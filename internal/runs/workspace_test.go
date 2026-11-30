package runs

import (
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// An empty prepare command — nothing but spaces — is refused by both
// workspace prepare commands before workspace.json is touched.
func TestPrepareRefusesAnEmptyCommand(t *testing.T) {
	for name, call := range map[string]func(string, string) ([]string, error){
		"workspace prepare add":    AddPrepare,
		"workspace prepare remove": RemovePrepare,
	} {
		repo := runsStore(t)
		_, err := call(repo, "   ")
		if codeOf(err) != finding.CodeUsage || !strings.Contains(err.Error(), name+": the command is empty") {
			t.Errorf("%s: err = %v", name, err)
		}
		if _, err := store.LoadWorkspace(repo); !store.IsWorkspaceUndeclared(err) {
			t.Errorf("%s: workspace.json was written (err = %v)", name, err)
		}
	}
}

// A command given with surrounding spaces is declared trimmed.
func TestAddPrepareTrimsTheCommand(t *testing.T) {
	repo := runsStore(t)
	prepare, err := AddPrepare(repo, "  npm ci  ")
	if err != nil || len(prepare) != 1 || prepare[0] != "npm ci" {
		t.Errorf("prepare = %q, err = %v", prepare, err)
	}
}
