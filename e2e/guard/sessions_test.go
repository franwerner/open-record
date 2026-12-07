package guard

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/franwerner/open-record/e2e/harness"
)

// guardCall runs a run guard subcommand as Claude Code would: stdin JSON,
// CLAUDE_PROJECT_DIR and CLAUDE_CODE_SESSION_ID set, no --repo.
func guardCall(t *testing.T, project, session, stdin string, args ...string) (int, string) {
	t.Helper()
	command := exec.Command(harness.Binary, args...)
	command.Dir = project
	command.Env = append(os.Environ(), "CLAUDE_PROJECT_DIR="+project, "CLAUDE_CODE_SESSION_ID="+session)
	command.Stdin = strings.NewReader(stdin)
	out, err := command.Output()
	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("%v: %v", args, err)
	}
	return code, string(out)
}

func startSession(t *testing.T, project, session string) {
	t.Helper()
	if code, out := guardCall(t, project, session, `{"hook_event_name":"SessionStart","session_id":"`+session+`","source":"startup"}`,
		"run", "guard", "start"); code != harness.ExitOK {
		t.Fatalf("run guard start exited %d: %s", code, out)
	}
}

func finish(t *testing.T, project, session string) stopDecision {
	t.Helper()
	_, out := guardCall(t, project, session, `{"hook_event_name":"Stop","session_id":"`+session+`","stop_hook_active":false}`,
		"run", "guard", "finish")
	return harness.Decode[stopDecision](t, out)
}

func pendingPath(repo, session string) string {
	return filepath.Join(repo, ".openrecord", "runs", ".pending", session+".json")
}

func TestSessionPhotoIsTakenOnceAndAdoptedByARun(t *testing.T) {
	repo := harness.ExecFixture(t)
	startSession(t, repo, "s1")
	first, err := os.ReadFile(pendingPath(repo, "s1"))
	if err != nil {
		t.Fatalf("no pending photo after run guard start: %v", err)
	}
	startSession(t, repo, "s1") // resumed: the photo stays as it was
	if again, _ := os.ReadFile(pendingPath(repo, "s1")); string(again) != string(first) {
		t.Errorf("a resumed session retook its photo")
	}
	if code, _, _ := harness.Run(t, repo, "run", "list"); code != harness.ExitOK {
		t.Errorf("run list fails with a pending session around")
	}

	command := exec.Command(harness.Binary, "run", "start", "--reason", "adopt")
	command.Dir = repo
	command.Env = append(os.Environ(), "CLAUDE_CODE_SESSION_ID=s1")
	out, err := command.Output()
	if err != nil {
		t.Fatalf("run start: %v %s", err, out)
	}
	id := harness.Decode[harness.RunStartOutput](t, string(out)).Run.ID
	if _, err := os.Stat(pendingPath(repo, "s1")); err == nil {
		t.Errorf("the pending photo is still there after the session used a run")
	}
	if _, err := os.Stat(filepath.Join(repo, ".openrecord", "runs", id, "sessions", "s1.json")); err != nil {
		t.Errorf("the run did not adopt the session's photo: %v", err)
	}
}

func TestFinishCatchesCodeChangedOutsideATask(t *testing.T) {
	repo := harness.ExecFixture(t)
	pre := filepath.Join(repo, "src", "api", "pre.go")
	if err := os.WriteFile(pre, []byte("package api\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	startSession(t, repo, "s2") // pre.go was already dirty: not this session's

	if got := finish(t, repo, "s2"); got.Decision != "" {
		t.Errorf("finish with nothing changed during the session = %+v, want nothing", got)
	}
	if err := os.WriteFile(filepath.Join(repo, "src", "api", "sneaky.go"), []byte("package api\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := finish(t, repo, "s2")
	if got.Decision != "block" || !strings.Contains(got.Reason, "src/api/sneaky.go") {
		t.Errorf("finish after a code change outside any task = %+v, want a block naming src/api/sneaky.go", got)
	}
	if strings.Contains(got.Reason, "pre.go") {
		t.Errorf("finish blamed the session for pre.go, dirty before it started: %s", got.Reason)
	}
}

func TestWorkInsideATaskIsNotFlagged(t *testing.T) {
	repo := harness.ExecFixture(t)
	r := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--reason", "covered")).Run
	startSession(t, r.Worktree, "s3")
	harness.MustRun(t, repo, "run", "tasks", "set", r.ID, "--tasks", `[{"id":"one","title":"One","records":[],"depends_on":[]}]`)
	harness.MustRun(t, repo, "run", "task", "start", r.ID, "one")
	if err := os.WriteFile(filepath.Join(r.Worktree, "src", "api", "in-task.go"), []byte("package api\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	harness.MustRun(t, repo, "run", "task", "done", r.ID, "one")
	if got := finish(t, r.Worktree, "s3"); got.Decision != "" {
		t.Errorf("finish after work done inside a task = %+v, want nothing", got)
	}

	// After the task closed, a further change is outside every task.
	if err := os.WriteFile(filepath.Join(r.Worktree, "src", "api", "after.go"), []byte("package api\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := finish(t, r.Worktree, "s3"); got.Decision != "block" || !strings.Contains(got.Reason, "src/api/after.go") {
		t.Errorf("finish after a change past the last task = %+v, want a block naming src/api/after.go", got)
	}
	command := exec.Command(harness.Binary, "run", "tasks", "set", r.ID, "--tasks",
		`[{"id":"one","title":"One","records":[],"depends_on":[]},{"id":"two","title":"Two","records":[],"depends_on":[]}]`)
	command.Dir = repo
	if out, err := command.CombinedOutput(); err != nil {
		t.Fatalf("run tasks set: %v %s", err, out)
	}
	start := exec.Command(harness.Binary, "run", "task", "start", r.ID, "two")
	start.Dir = repo
	start.Env = append(os.Environ(), "CLAUDE_CODE_SESSION_ID=s3")
	out, err := start.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "src/api/after.go") {
		t.Errorf("run task start with an uncovered change in the worktree: err %v, %s; want a refusal naming it", err, out)
	}
}

func TestOldPendingPhotosArePruned(t *testing.T) {
	repo := harness.ExecFixture(t)
	startSession(t, repo, "old")
	stale := time.Now().Add(-8 * 24 * time.Hour)
	if err := os.Chtimes(pendingPath(repo, "old"), stale, stale); err != nil {
		t.Fatal(err)
	}
	startSession(t, repo, "new")
	if _, err := os.Stat(pendingPath(repo, "old")); err == nil {
		t.Errorf("a pending photo older than 7 days survived a new session start")
	}
}

func TestProtectInstallsSessionStart(t *testing.T) {
	repo := harness.Project(t)
	harness.MustRun(t, repo, "protect")
	raw, _ := os.ReadFile(harness.SettingsPath(repo))
	if !strings.Contains(string(raw), `"SessionStart"`) || !strings.Contains(string(raw), `"openrecord run guard start"`) {
		t.Errorf("settings.json has no SessionStart hook calling run guard start:\n%s", raw)
	}
}

// Task 27: protect installs the prompt hook, and the hook grants the record
// the person named, printing nothing (a UserPromptSubmit hook's stdout would
// become context).
func TestPromptHookGrantsTheNamedRecord(t *testing.T) {
	repo := harness.Project(t)
	harness.MustRun(t, repo, "protect")
	raw, _ := os.ReadFile(harness.SettingsPath(repo))
	if !strings.Contains(string(raw), `"UserPromptSubmit"`) || !strings.Contains(string(raw), `"openrecord run guard prompt"`) {
		t.Errorf("settings.json has no UserPromptSubmit hook calling run guard prompt:\n%s", raw)
	}
	record := filepath.Join(repo, ".openrecord", "decisions", "api", "named.md")
	if err := os.MkdirAll(filepath.Dir(record), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(record, []byte("---\ntitle: x\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := harness.RunStdin(t, repo,
		`{"hook_event_name":"UserPromptSubmit","session_id":"s-prompt","prompt_id":"p1","prompt":"audit decisions/api/named"}`,
		"run", "guard", "prompt")
	if code != harness.ExitOK || strings.TrimSpace(stdout) != "" {
		t.Fatalf("exit %d, stdout %q, stderr %s", code, stdout, stderr)
	}
	if _, err := os.Stat(filepath.Join(repo, ".openrecord", ".grants", "s-prompt", "prompt-p1.json")); err != nil {
		t.Errorf("no grant written: %v", err)
	}
}
