package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/store"
)

// guardRepo is a repository with a store and one open run working in the
// main checkout, whose task t1 is in progress when inProgress is true.
func guardRepo(t *testing.T, inProgress bool) string {
	t.Helper()
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, store.Root), 0o755); err != nil {
		t.Fatal(err)
	}
	run := store.Run{ID: "run-1", Scope: []string{}, Commit: "abc", State: store.RunStateOpen, Created: "2026-01-02"}
	if err := run.Save(repo); err != nil {
		t.Fatal(err)
	}
	tasks := store.Tasks{Tasks: []store.Task{{ID: "t1", Title: "x", Records: []string{}, DependsOn: []string{}}}}
	if err := tasks.Save(repo, "run-1"); err != nil {
		t.Fatal(err)
	}
	if inProgress {
		execution := store.TaskExecution{TaskID: "t1", State: store.TaskInProgress, Started: &store.TaskStarted{Date: "2026-01-02"}}
		if err := execution.Save(repo, "run-1"); err != nil {
			t.Fatal(err)
		}
	}
	return repo
}

func edit(path string) []byte {
	return []byte(`{"hook_event_name":"PreToolUse","tool_name":"Edit","tool_input":{"file_path":"` + path + `"}}`)
}

func TestActionGatesCodeEditsOnATaskInProgress(t *testing.T) {
	d := fakeDeps(newFakeConfig())

	closed := guardRepo(t, false)
	out, err := Action(d, Hook{Repo: closed, RepoExplicit: true}, edit(filepath.Join(closed, "src", "x.go")))
	if err != nil {
		t.Fatal(err)
	}
	assertDeny(t, out, "src/x.go", "run task start")

	open := guardRepo(t, true)
	out, err = Action(d, Hook{Repo: open, RepoExplicit: true}, edit(filepath.Join(open, "src", "x.go")))
	if err != nil {
		t.Fatal(err)
	}
	assertAllow(t, out)

	// The store itself is denied whatever the run state, naming the command.
	out, err = Action(d, Hook{Repo: open, RepoExplicit: true}, edit(filepath.Join(open, ".openrecord", "checks.json")))
	if err != nil {
		t.Fatal(err)
	}
	assertDeny(t, out, "check add")

	// A file outside the repository is never gated.
	out, err = Action(d, Hook{Repo: closed, RepoExplicit: true}, edit(filepath.Join(t.TempDir(), "notes.md")))
	if err != nil {
		t.Fatal(err)
	}
	assertAllow(t, out)
}

func TestActionFindsTheRepositoryFromClaudeProjectDir(t *testing.T) {
	repo := guardRepo(t, false)
	sub := filepath.Join(repo, "src")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	// Not explicit: CLAUDE_PROJECT_DIR (a subdirectory) wins over Repo, and
	// the store above it is found.
	h := Hook{Repo: t.TempDir(), ProjectDir: sub}
	out, err := Action(fakeDeps(newFakeConfig()), h, []byte(`{"tool_name":"Write","tool_input":{"file_path":"x.go"},"cwd":"`+sub+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	if out.HookSpecificOutput.PermissionDecision != "deny" || !strings.Contains(out.HookSpecificOutput.PermissionDecisionReason, "src/x.go") {
		t.Errorf("out = %+v, want src/x.go denied against the store above CLAUDE_PROJECT_DIR", out)
	}
}

func TestHooksFailLoudOnStdinThatIsNotTheirEvent(t *testing.T) {
	d := fakeDeps(newFakeConfig())
	h := Hook{Repo: t.TempDir(), RepoExplicit: true}
	if _, err := Action(d, h, []byte("nope")); err == nil || !strings.Contains(err.Error(), "hook check: stdin is not the PreToolUse JSON") {
		t.Errorf("Action: err = %v", err)
	}
	if _, err := Finish(d, h, []byte("nope")); err == nil || !strings.Contains(err.Error(), "hook stop: stdin is not the Stop JSON") {
		t.Errorf("Finish: err = %v", err)
	}
	if err := Start(d, h, []byte("nope")); err == nil || !strings.Contains(err.Error(), "run guard start: stdin is not the SessionStart JSON") {
		t.Errorf("Start: err = %v", err)
	}
}

func TestFinishBlocksOnceWhileATaskIsInProgress(t *testing.T) {
	d := fakeDeps(newFakeConfig())
	repo := guardRepo(t, true)
	h := Hook{Repo: repo, RepoExplicit: true}

	out, err := Finish(d, h, []byte(`{"stop_hook_active":false}`))
	if err != nil || out.Decision != "block" || !strings.Contains(out.Reason, "openrecord run task done run-1 t1") {
		t.Fatalf("first stop = %+v, %v; want a block naming the task", out, err)
	}
	out, err = Finish(d, h, []byte(`{"stop_hook_active":true}`))
	if err != nil || out.Decision != "" || !strings.Contains(out.SystemMessage, "run-1") {
		t.Fatalf("second stop = %+v, %v; want a note for the person", out, err)
	}
	out, err = Finish(d, Hook{Repo: guardRepo(t, false), RepoExplicit: true}, []byte(`{}`))
	if err != nil || out != (StopOutput{}) {
		t.Errorf("no task open: %+v, %v; want nothing", out, err)
	}
}

func TestStartTakesTheSessionPhotoOnce(t *testing.T) {
	d := fakeDeps(newFakeConfig())
	repo := guardRepo(t, false)
	h := Hook{Repo: repo, RepoExplicit: true, SessionEnv: "sess-1"}

	if err := Start(d, h, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	session, found, err := store.LoadSessionAt(repo, store.PendingSessionFilePath("sess-1"))
	if err != nil || !found || session.Repo != repo || session.Started != "2026-01-02" {
		t.Fatalf("session = %+v, found %v, %v", session, found, err)
	}
	// Outside a store, nothing is recorded.
	bare := t.TempDir()
	if err := Start(d, Hook{Repo: bare, RepoExplicit: true, SessionEnv: "sess-2"}, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(bare, store.Root)); err == nil {
		t.Error("a session photo created a store")
	}
}
