package e2e

// Issue 20, step 1: two roots. The versioned part of .openrecord/ is read
// from the working repository (a worktree, when run from one); runs/,
// .searches/ and .env always live in the main checkout, which a worktree
// does not carry (git ignores them). See docs/reference/README.md#principles.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// addWorktree creates a git worktree of repo as a sibling directory and
// returns its path — by hand here; `run start` will create its own.
func addWorktree(t *testing.T, repo string) string {
	t.Helper()
	worktree := filepath.Join(filepath.Dir(repo), filepath.Base(repo)+"-wt")
	out, err := exec.Command("git", "-C", repo, "worktree", "add", "-q", "-b", "wt-test", worktree).CombinedOutput()
	if err != nil {
		t.Fatalf("git worktree add: %v %s", err, out)
	}
	t.Cleanup(func() { _ = exec.Command("git", "-C", repo, "worktree", "remove", "--force", worktree).Run() })
	return worktree
}

func TestRunStateLivesInTheMainCheckout(t *testing.T) {
	repo := execFixture(t)
	id := decode[runStartOutput](t, mustRun(t, repo, "run", "start", "--reason", "seen from a worktree")).Run.ID
	worktree := addWorktree(t, repo)

	code, stdout, stderr := runFrom(t, worktree, "run", "list")
	if code != exitOK || !strings.Contains(stdout, id) {
		t.Fatalf("run list from the worktree: exit %d, stdout %s %s; want it to list %s", code, stdout, stderr, id)
	}
	if code, stdout, stderr := runFrom(t, worktree, "run", "status", id); code != exitOK {
		t.Fatalf("run status from the worktree exited %d: %s %s", code, stdout, stderr)
	}

	code, stdout, stderr = runFrom(t, worktree, "run", "tasks", "set", id, "--tasks", `[{"id":"one","title":"One","records":[],"depends_on":[]}]`)
	if code != exitOK {
		t.Fatalf("run tasks set from the worktree exited %d: %s %s", code, stdout, stderr)
	}
	if _, err := os.Stat(filepath.Join(repo, ".openrecord", "runs", id, "tasks.json")); err != nil {
		t.Errorf("tasks.json was not written in the main checkout's run: %v", err)
	}
	if _, err := os.Stat(filepath.Join(worktree, ".openrecord", "runs")); err == nil {
		t.Errorf("a runs/ directory appeared inside the worktree")
	}
}

func TestDotenvIsReadFromTheMainCheckout(t *testing.T) {
	repo := execFixture(t)
	if err := os.WriteFile(filepath.Join(repo, ".openrecord", ".env"), []byte("OPENROUTER_API_KEY=from-main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	worktree := addWorktree(t, repo)

	command := exec.Command(binary, "jev", "status")
	command.Dir = worktree
	command.Env = withoutEnv(os.Environ(), "OPENROUTER_API_KEY")
	out, _ := command.Output()
	report := decode[struct {
		Sources struct {
			Key string `json:"key"`
		} `json:"sources"`
	}](t, string(out))
	if report.Sources.Key != "dotenv" {
		t.Errorf("jev status from the worktree: key source = %q, want dotenv (the main checkout's .openrecord/.env)", report.Sources.Key)
	}
}

func withoutEnv(environ []string, name string) []string {
	var kept []string
	for _, entry := range environ {
		if !strings.HasPrefix(entry, name+"=") {
			kept = append(kept, entry)
		}
	}
	return kept
}
