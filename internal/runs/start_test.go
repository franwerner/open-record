package runs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

func TestStartOpensARunInItsOwnWorktree(t *testing.T) {
	repo := runsStore(t)
	d, f := newDeps()
	f.git.repo = true

	out, err := Start(d, StartInput{Repo: repo, Main: repo, Scope: []string{"decisions/api"}, Limit: DefaultRunLimit})
	if err != nil {
		t.Fatal(err)
	}
	wantTop := filepath.Join(filepath.Dir(repo), "app-worktrees", out.Run.ID)
	if out.Run.Worktree != wantTop || out.Run.Branch != "run/"+out.Run.ID || out.Run.Commit != "abc123" {
		t.Errorf("run = %+v, want worktree %s on run/<id> from abc123", out.Run, wantTop)
	}
	if !strings.HasPrefix(out.Run.ID, "20260304T050607Z-") || out.Run.Created != "2026-03-04" {
		t.Errorf("id %s, created %s; want both from the clock", out.Run.ID, out.Run.Created)
	}
	if len(out.Plan.Records) != 2 || out.Plan.Records[0].Path != childDecision {
		t.Errorf("plan = %+v, want both decisions sorted", out.Plan.Records)
	}
	// The store is mirrored into the worktree.
	if _, err := os.Stat(filepath.Join(wantTop, store.Root, filepath.FromSlash(baseDecision))); err != nil {
		t.Errorf("the store was not mirrored into the worktree: %v", err)
	}
	if _, err := store.LoadRun(repo, out.Run.ID); err != nil {
		t.Errorf("run.json was not saved: %v", err)
	}
}

func TestStartRollsBackEverythingWhenAPrepareCommandFails(t *testing.T) {
	repo := runsStore(t)
	workspace := store.Workspace{Prepare: []string{"npm ci"}}
	if err := workspace.Save(repo); err != nil {
		t.Fatal(err)
	}
	d, f := newDeps()
	f.git.repo = true
	f.shell.failing["npm ci"] = true

	_, err := Start(d, StartInput{Repo: repo, Main: repo, Reason: "bump", ReasonGiven: true, Limit: DefaultRunLimit})
	if err == nil || !strings.Contains(err.Error(), `run start: preparing the worktree failed at "npm ci" (exit status 127); nothing was kept`) ||
		!strings.Contains(err.Error(), "npm ci: not found") {
		t.Fatalf("err = %v, want the failing prepare command and its output", err)
	}
	calls := strings.Join(f.git.calls, "\n")
	if !strings.Contains(calls, "worktree remove --force") || !strings.Contains(calls, "branch -D run/") {
		t.Errorf("git calls:\n%s\nwant the worktree and its branch removed", calls)
	}
	entries, _ := os.ReadDir(filepath.Join(filepath.Dir(repo), "app-worktrees"))
	if len(entries) != 0 {
		t.Errorf("worktrees left behind: %v", entries)
	}
	if ids, _ := store.RunIDs(repo); len(ids) != 0 {
		t.Errorf("runs left behind: %v", ids)
	}
}

func TestStartRefusesOutsideGitWithNothingWritten(t *testing.T) {
	repo := runsStore(t)
	d, f := newDeps()

	_, err := Start(d, StartInput{Repo: repo, Main: repo, Scope: []string{"decisions/api"}, Limit: DefaultRunLimit})
	if err == nil || !strings.Contains(err.Error(), "needs a git repository with at least one commit") {
		t.Fatalf("err = %v", err)
	}
	if len(f.git.calls) != 0 {
		t.Errorf("git was asked to %v", f.git.calls)
	}
	if ids, _ := store.RunIDs(repo); len(ids) != 0 {
		t.Errorf("runs written: %v", ids)
	}
}

func TestStartRefusesAScopeThatDoesNotExist(t *testing.T) {
	repo := runsStore(t)
	d, f := newDeps()
	f.git.repo = true

	_, err := Start(d, StartInput{Repo: repo, Main: repo, Scope: []string{"decisions/api/nope.md"}, Limit: DefaultRunLimit})
	if codeOf(err) != finding.CodeScopeNotFound {
		t.Fatalf("err = %v, want scope-not-found", err)
	}
	if len(f.git.calls) != 0 {
		t.Errorf("git was asked to %v before the scope resolved", f.git.calls)
	}
}

type failingDirs struct{}

func (failingDirs) MkdirAll(dir string) error { return errors.New("read-only file system") }

func TestStartReportsAWorktreeParentItCannotCreateAndKeepsNothing(t *testing.T) {
	repo := runsStore(t)
	d, f := newDeps()
	f.git.repo = true
	d.Dirs = failingDirs{}

	_, err := Start(d, StartInput{Repo: repo, Main: repo, Reason: "bump", ReasonGiven: true, Limit: DefaultRunLimit})
	want := "run start: create " + filepath.Join(filepath.Dir(repo), "app-worktrees") + ": read-only file system"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("err = %v, want %q", err, want)
	}
	if calls := strings.Join(f.git.calls, "\n"); strings.Contains(calls, "worktree add") {
		t.Errorf("git calls:\n%s\nwant no worktree added", calls)
	}
	if ids, _ := store.RunIDs(repo); len(ids) != 0 {
		t.Errorf("runs left behind: %v", ids)
	}
}
