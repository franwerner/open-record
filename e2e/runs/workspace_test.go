package runs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

type workspaceJSON struct {
	Version string   `json:"version"`
	Prepare []string `json:"prepare"`
	Hash    string   `json:"hash"`
}

func readWorkspace(t *testing.T, repo string) workspaceJSON {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repo, ".openrecord", "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	return harness.Decode[workspaceJSON](t, string(raw))
}

func TestWorkspacePrepareAddAndRemove(t *testing.T) {
	repo := harness.ExecFixture(t)

	harness.MustRun(t, repo, "workspace", "prepare", "add", "npm ci")
	harness.MustRun(t, repo, "workspace", "prepare", "add", "go mod download")
	got := readWorkspace(t, repo)
	if strings.Join(got.Prepare, "|") != "npm ci|go mod download" {
		t.Errorf("prepare = %v, want both commands in the order they were added", got.Prepare)
	}
	if got.Hash == "" {
		t.Errorf("workspace.json carries no integrity hash")
	}

	if code, _, stderr := harness.Run(t, repo, "workspace", "prepare", "add", "npm ci"); code == harness.ExitOK || !strings.Contains(stderr, "already") {
		t.Errorf("adding a duplicate: exit %d, stderr %s; want a refusal", code, stderr)
	}
	if code, _, _ := harness.Run(t, repo, "workspace", "prepare", "add", "   "); code == harness.ExitOK {
		t.Errorf("an empty command was accepted")
	}

	harness.MustRun(t, repo, "workspace", "prepare", "remove", "npm ci")
	if got := readWorkspace(t, repo); strings.Join(got.Prepare, "|") != "go mod download" {
		t.Errorf("prepare after remove = %v, want only go mod download", got.Prepare)
	}
	if code, _, _ := harness.Run(t, repo, "workspace", "prepare", "remove", "npm ci"); code == harness.ExitOK {
		t.Errorf("removing a command that is not declared succeeded")
	}
}

func TestWorkspaceHandEditFailsValidate(t *testing.T) {
	repo := harness.ExecFixture(t)
	harness.MustRun(t, repo, "workspace", "prepare", "add", "npm ci")
	path := filepath.Join(repo, ".openrecord", "workspace.json")
	raw, _ := os.ReadFile(path)
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), "npm ci", "rm -rf /", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ := harness.Run(t, repo, "validate")
	if code == harness.ExitOK || !strings.Contains(stdout, "workspace.json") {
		t.Errorf("validate over a hand-edited workspace.json: exit %d, %s; want a hash finding", code, stdout)
	}
}

func TestWorkspacePrepareRefusedDuringATask(t *testing.T) {
	main, runID := harness.OpenTaskFixture(t)
	code, _, stderr := harness.Run(t, harness.WorktreeOf(t, main, runID), "workspace", "prepare", "add", "npm ci")
	if code == harness.ExitOK || !strings.Contains(stderr, "store-write-during-task") {
		t.Errorf("workspace prepare add during a task: exit %d, %s; want store-write-during-task", code, stderr)
	}
}
