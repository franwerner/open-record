package e2e

// Issue 20, step 2: `run start` creates the run's own git worktree, as a
// sibling of the repository, on a branch of its own, and prepares it with
// the commands workspace.json declares. See docs/cli.md#run-start.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v %s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestRunStartCreatesTheRunsWorktree(t *testing.T) {
	repo := execFixture(t)
	before := gitStatusPorcelain(t, repo)

	run := decode[runStartOutput](t, mustRun(t, repo, "run", "start", "--reason", "isolated")).Run

	want := filepath.Join(filepath.Dir(repo), filepath.Base(repo)+"-worktrees", run.ID)
	if run.Worktree != want {
		t.Errorf("run.worktree = %q, want %q", run.Worktree, want)
	}
	if run.Branch != "run/"+run.ID {
		t.Errorf("run.branch = %q, want run/%s", run.Branch, run.ID)
	}
	if got := gitIn(t, run.Worktree, "rev-parse", "--abbrev-ref", "HEAD"); got != run.Branch {
		t.Errorf("the worktree is on %q, want %q", got, run.Branch)
	}
	if _, err := os.Stat(filepath.Join(run.Worktree, "src", "api")); err != nil {
		t.Errorf("the worktree does not hold the repository's code: %v", err)
	}
	if after := gitStatusPorcelain(t, repo); after != before {
		t.Errorf("run start changed the main checkout:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	raw, err := os.ReadFile(filepath.Join(repo, ".openrecord", "runs", run.ID, "run.json"))
	if err != nil || !strings.Contains(string(raw), run.Worktree) {
		t.Errorf("run.json in the main checkout does not record the worktree: %v\n%s", err, raw)
	}
}

func TestRunStartCarriesTheUncommittedStore(t *testing.T) {
	repo := execFixture(t)
	mustRun(t, repo, "check", "add", "lint", "--command", "true",
		"--justified-by", "decisions/api/structure/decision-a.md",
		"--enforces", "decisions/api/structure/decision-a.md") // not committed

	run := decode[runStartOutput](t, mustRun(t, repo, "run", "start", "--reason", "carry")).Run

	main, _ := os.ReadFile(filepath.Join(repo, ".openrecord", "checks.json"))
	carried, err := os.ReadFile(filepath.Join(run.Worktree, ".openrecord", "checks.json"))
	if err != nil || string(carried) != string(main) {
		t.Errorf("the worktree's checks.json differs from the main checkout's uncommitted one: %v", err)
	}
	if _, err := os.Stat(filepath.Join(run.Worktree, ".openrecord", "runs")); err == nil {
		t.Errorf("runs/ was copied into the worktree; it lives in the main checkout only")
	}
}

func TestRunStartRunsThePrepareCommandsInOrder(t *testing.T) {
	repo := execFixture(t)
	mustRun(t, repo, "workspace", "prepare", "add", "echo one >> prepared.txt")
	mustRun(t, repo, "workspace", "prepare", "add", "echo two >> prepared.txt")

	run := decode[runStartOutput](t, mustRun(t, repo, "run", "start", "--reason", "prepared")).Run

	raw, err := os.ReadFile(filepath.Join(run.Worktree, "prepared.txt"))
	if err != nil || string(raw) != "one\ntwo\n" {
		t.Errorf("worktree prepared.txt = %q (%v), want the two commands' output in order", raw, err)
	}
	if _, err := os.Stat(filepath.Join(repo, "prepared.txt")); err == nil {
		t.Errorf("a prepare command ran in the main checkout")
	}
}

func TestRunStartRollsBackWhenPreparingFails(t *testing.T) {
	repo := execFixture(t)
	mustRun(t, repo, "workspace", "prepare", "add", "false")

	code, stdout, stderr := run(t, repo, "run", "start", "--reason", "doomed")
	if code == exitOK {
		t.Fatalf("run start with a failing prepare command succeeded: %s", stdout)
	}
	if !strings.Contains(stdout+stderr, "false") {
		t.Errorf("the failure does not name the prepare command: %s %s", stdout, stderr)
	}
	if !runsDirIsEmpty(t, repo) {
		t.Errorf("a run was left behind")
	}
	if entries, err := os.ReadDir(filepath.Join(filepath.Dir(repo), filepath.Base(repo)+"-worktrees")); err == nil && len(entries) > 0 {
		t.Errorf("a worktree was left behind: %v", entries)
	}
	if branches := gitIn(t, repo, "branch", "--list", "run/*"); branches != "" {
		t.Errorf("a run branch was left behind: %s", branches)
	}
}

func TestRunStartNeedsAGitRepository(t *testing.T) {
	repo := bare(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "The HTTP surface.")
	code, stdout, stderr := run(t, repo, "run", "start", "--reason", "no git")
	if code == exitOK || !strings.Contains(stdout+stderr, "git") {
		t.Errorf("run start outside git: exit %d, %s %s; want a refusal naming git", code, stdout, stderr)
	}
	if !runsDirIsEmpty(t, repo) {
		t.Errorf("a run was left behind")
	}
}

// startedRun is a --reason run with one task, started.
func startedRun(t *testing.T, repo string) runJSON {
	t.Helper()
	r := decode[runStartOutput](t, mustRun(t, repo, "run", "start", "--reason", "close me")).Run
	mustRun(t, repo, "run", "tasks", "set", r.ID, "--tasks", `[{"id":"work","title":"Work","records":[],"depends_on":[]}]`)
	mustRun(t, repo, "run", "task", "start", r.ID, "work")
	return r
}

func runState(t *testing.T, repo, id string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repo, ".openrecord", "runs", id, "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	return decode[runJSON](t, string(raw)).State
}

func TestRunClose(t *testing.T) {
	t.Run("refused while a task is in progress", func(t *testing.T) {
		repo := execFixture(t)
		r := startedRun(t, repo)
		if code, _, stderr := run(t, repo, "run", "close", r.ID); code == exitOK || !strings.Contains(stderr, "work") {
			t.Errorf("run close with task work in progress: exit %d, %s; want a refusal naming it", code, stderr)
		}
		if _, err := os.Stat(r.Worktree); err != nil {
			t.Errorf("the worktree was removed by a refused close: %v", err)
		}
	})

	t.Run("refused while the worktree has uncommitted changes", func(t *testing.T) {
		repo := execFixture(t)
		r := startedRun(t, repo)
		mustRun(t, repo, "run", "task", "done", r.ID, "work")
		if err := os.WriteFile(filepath.Join(r.Worktree, "src", "api", "wip.go"), []byte("package api\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if code, _, stderr := run(t, repo, "run", "close", r.ID); code == exitOK || !strings.Contains(stderr, "uncommitted") {
			t.Errorf("run close over uncommitted work: exit %d, %s; want a refusal", code, stderr)
		}
	})

	t.Run("removes the worktree and keeps an unmerged branch for the PR", func(t *testing.T) {
		repo := execFixture(t)
		r := startedRun(t, repo)
		if err := os.WriteFile(filepath.Join(r.Worktree, "src", "api", "done.go"), []byte("package api\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		mustRun(t, repo, "run", "task", "done", r.ID, "work")
		gitIn(t, r.Worktree, "add", "-A")
		gitIn(t, r.Worktree, "-c", "user.name=t", "-c", "user.email=t@x", "commit", "-qm", "work")

		mustRun(t, repo, "run", "close", r.ID)
		if _, err := os.Stat(r.Worktree); err == nil {
			t.Errorf("the worktree still exists after run close")
		}
		if got := gitIn(t, repo, "branch", "--list", r.Branch); got == "" {
			t.Errorf("the unmerged branch %s was deleted; it is the PR's", r.Branch)
		}
		if state := runState(t, repo, r.ID); state != "closed" {
			t.Errorf("run state = %q, want closed", state)
		}
		if code, _, _ := run(t, repo, "run", "tasks", "set", r.ID, "--tasks", "[]"); code == exitOK {
			t.Errorf("a closed run still accepted run tasks set")
		}
	})

	t.Run("deletes a branch that is already merged", func(t *testing.T) {
		repo := execFixture(t)
		r := startedRun(t, repo)
		mustRun(t, repo, "run", "task", "done", r.ID, "work")
		mustRun(t, repo, "run", "close", r.ID) // no commits on the branch: merged by construction
		if got := gitIn(t, repo, "branch", "--list", r.Branch); got != "" {
			t.Errorf("the merged branch %s was kept", r.Branch)
		}
	})
}

func TestRunAbandon(t *testing.T) {
	repo := execFixture(t)
	r := startedRun(t, repo)
	if err := os.WriteFile(filepath.Join(r.Worktree, "src", "api", "half.go"), []byte("package api\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	mustRun(t, repo, "run", "abandon", r.ID)
	if _, err := os.Stat(r.Worktree); err == nil {
		t.Errorf("the worktree still exists after run abandon")
	}
	if got := gitIn(t, repo, "branch", "--list", r.Branch); got != "" {
		t.Errorf("the branch %s still exists after run abandon", r.Branch)
	}
	if state := runState(t, repo, r.ID); state != "abandoned" {
		t.Errorf("run state = %q, want abandoned", state)
	}
	// Its task was in progress; an abandoned run no longer holds the store.
	mustRun(t, repo, "check", "add", "lint", "--command", "true",
		"--justified-by", "decisions/api/structure/decision-a.md",
		"--enforces", "decisions/api/structure/decision-a.md")
	if code, _, _ := run(t, repo, "run", "abandon", r.ID); code == exitOK {
		t.Errorf("abandoning an already abandoned run succeeded")
	}
}

// The worktrees live next to the repository, outside the session's
// directory, where Claude Code's sandbox would refuse every write; --guard
// adds their parent as a working directory, relative so it holds on any
// clone.
func TestSkillsGuardAddsTheWorktreesDirectory(t *testing.T) {
	repo := execFixture(t)
	mustRun(t, repo, "skills", "--emit", filepath.Join(t.TempDir(), "skills"), "--guard")
	raw, err := os.ReadFile(filepath.Join(repo, ".claude", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	want := `"../` + filepath.Base(repo) + `-worktrees"`
	if !strings.Contains(string(raw), `"additionalDirectories"`) || !strings.Contains(string(raw), want) {
		t.Errorf("settings.json does not list %s under additionalDirectories:\n%s", want, raw)
	}
	if info, err := os.Stat(filepath.Join(filepath.Dir(repo), filepath.Base(repo)+"-worktrees")); err != nil || !info.IsDir() {
		t.Errorf("the worktrees directory was not created: %v", err)
	}
}
