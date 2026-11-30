package guard

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

func TestRunStartWithReason(t *testing.T) {
	repo := harness.ExecFixture(t)

	out := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--reason", "bump the HTTP client dependency"))

	if out.Run.Reason != "bump the HTTP client dependency" {
		t.Errorf("run.reason = %q, want the reason exactly as given", out.Run.Reason)
	}
	if out.Run.Scope == nil || len(out.Run.Scope) != 0 {
		t.Errorf("run.scope = %#v, want an empty list (not null)", out.Run.Scope)
	}
	if out.Run.State != "open" || out.Run.ID == "" {
		t.Errorf("run = %+v, want an open run with an id", out.Run)
	}
	if out.Plan.Records == nil || len(out.Plan.Records) != 0 {
		t.Errorf("plan.records = %#v, want an empty list (not null)", out.Plan.Records)
	}

	// Persisted, not only echoed: run status reads it back from run.json.
	raw, err := os.ReadFile(filepath.Join(repo, ".openrecord", "runs", out.Run.ID, "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"reason": "bump the HTTP client dependency"`) {
		t.Errorf("run.json does not carry the reason:\n%s", raw)
	}
}

func TestRunStartWithReasonCarriesATaskThroughDone(t *testing.T) {
	repo := harness.ExecFixture(t)
	id := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--reason", "fix a typo")).Run.ID

	input := harness.TaskListJSON(t, []map[string]any{
		{"id": "typo", "title": "Fix the typo", "records": []string{}, "depends_on": []string{}},
	})
	harness.MustRun(t, repo, "run", "tasks", "set", id, "--file", harness.WriteFile(t, input))
	harness.MustRun(t, repo, "run", "task", "start", id, "typo")
	if err := os.WriteFile(filepath.Join(repo, "src", "api", "handlers", "upload.go"), []byte("package handlers\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := harness.Decode[harness.TaskActionOutput](t, harness.MustRun(t, repo, "run", "task", "done", id, "typo"))
	if out.Task.State != "done" {
		t.Errorf("task.state = %q, want done", out.Task.State)
	}
}

func TestRunStartReasonAndScopeAreExclusive(t *testing.T) {
	cases := map[string][]string{
		"both":         {"run", "start", "--scope", "decisions/api/structure", "--reason", "something"},
		"empty reason": {"run", "start", "--reason", "   "},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			repo := harness.ExecFixture(t)
			code, stdout, stderr := harness.Run(t, repo, args...)
			// A command's own usage error exits 1, like every other one
			// returned after dispatch (internal/cli/cli.go's Run).
			if code != harness.ExitFailure {
				t.Fatalf("exit = %d, want %d: %s %s", code, harness.ExitFailure, stdout, stderr)
			}
			if !strings.Contains(stderr, "--scope") || !strings.Contains(stderr, "--reason") {
				t.Errorf("the error does not name both flags: %s", stderr)
			}
			if !harness.RunsDirIsEmpty(t, repo) {
				t.Errorf("a refused run start wrote under .openrecord/runs/")
			}
		})
	}
}

func TestStoreWritesRefusedDuringATask(t *testing.T) {
	cases := map[string][]string{
		"record write":   {"record", "write", "decisions/api/structure/decision-c.md", "--title", "C", "--description", "C.", "--status", "accepted", "--body-file", "x.md"},
		"record edit":    {"record", "edit", "decisions/api/structure/decision-a.md", "--title", "Changed"},
		"check add":      {"check", "add", "lint", "--command", "true", "--justified-by", "decisions/api/structure/decision-a.md", "--enforces", "decisions/api/structure/decision-a.md"},
		"check remove":   {"check", "remove", "lint"},
		"sandbox add":    {"sandbox", "add", "local", "--up", "true", "--down", "true"},
		"sandbox edit":   {"sandbox", "edit", "local", "--up", "false"},
		"sandbox remove": {"sandbox", "remove", "local"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			// The refusal holds where the task works: its run's worktree
			// (issue 20). The main checkout is covered by the next test.
			main, runID := harness.OpenTaskFixture(t)
			repo := harness.WorktreeOf(t, main, runID)
			before := harness.GitStatusPorcelain(t, repo)
			decisionA, err := os.ReadFile(filepath.Join(repo, ".openrecord", "decisions", "api", "structure", "decision-a.md"))
			if err != nil {
				t.Fatal(err)
			}

			code, stdout, stderr := harness.Run(t, repo, args...)
			if code != harness.ExitFailure {
				t.Fatalf("exit = %d, want %d: %s %s", code, harness.ExitFailure, stdout, stderr)
			}
			failure := harness.Decode[harness.Finding](t, stderr)
			if failure.Code != "store-write-during-task" {
				t.Errorf("code = %q, want store-write-during-task: %s", failure.Code, stderr)
			}
			for _, want := range []string{runID, "work", "run task done"} {
				if !strings.Contains(failure.Message, want) {
					t.Errorf("message does not mention %q: %s", want, failure.Message)
				}
			}

			if after := harness.GitStatusPorcelain(t, repo); after != before {
				t.Errorf("a refused write changed the working tree:\nbefore:\n%s\nafter:\n%s", before, after)
			}
			current, err := os.ReadFile(filepath.Join(repo, ".openrecord", "decisions", "api", "structure", "decision-a.md"))
			if err != nil || string(current) != string(decisionA) {
				t.Errorf("decision-a.md changed under a refused write")
			}
		})
	}
}

func TestStoreWritesAllowedOnceTheTaskIsDone(t *testing.T) {
	repo, runID := harness.OpenTaskFixture(t)
	harness.MustRun(t, repo, "run", "task", "done", runID, "work")
	harness.MustRun(t, repo, "check", "add", "lint", "--command", "true",
		"--justified-by", "decisions/api/structure/decision-a.md",
		"--enforces", "decisions/api/structure/decision-a.md")
}

// hookCheckFromProject runs `hook check` the way Claude Code does from a
// session started at repo: no --repo flag, CLAUDE_PROJECT_DIR set, and the
// process's working directory wherever the agent last `cd`-ed to.
func hookCheckFromProject(t *testing.T, repo, workdir, toolName string, toolInput any) harness.HookDecision {
	t.Helper()
	raw, err := json.Marshal(harness.HookCall{HookEventName: "PreToolUse", ToolName: toolName, ToolInput: toolInput})
	if err != nil {
		t.Fatal(err)
	}
	command := exec.Command(harness.Binary, "hook", "check")
	command.Dir = workdir
	command.Env = append(os.Environ(), "CLAUDE_PROJECT_DIR="+repo)
	command.Stdin = strings.NewReader(string(raw))
	out, err := command.Output()
	if err != nil {
		t.Fatalf("hook check: %v", err)
	}
	return harness.Decode[harness.HookDecision](t, string(out))
}

func TestHookCheckGatesCodeEditsOnAnOpenTask(t *testing.T) {
	t.Run("no task in progress: editing code is denied, naming how to open one", func(t *testing.T) {
		repo := harness.ExecFixture(t)
		_, decision, stderr := harness.HookCheck(t, repo, "Write", map[string]string{"file_path": filepath.Join(repo, "src", "api", "handlers", "upload.go")})
		if decision.HookSpecificOutput.PermissionDecision != "deny" {
			t.Fatalf("decision = %q, want deny: %s", decision.HookSpecificOutput.PermissionDecision, stderr)
		}
		for _, want := range []string{"src/api/handlers/upload.go", "run start --scope", "--reason", "run task start"} {
			if !strings.Contains(decision.HookSpecificOutput.PermissionDecisionReason, want) {
				t.Errorf("reason does not mention %q: %q", want, decision.HookSpecificOutput.PermissionDecisionReason)
			}
		}
	})

	t.Run("a task in progress: editing code in its run's worktree is allowed", func(t *testing.T) {
		main, runID := harness.OpenTaskFixture(t)
		repo := harness.WorktreeOf(t, main, runID)
		for _, tool := range []string{"Edit", "Write"} {
			_, decision, _ := harness.HookCheck(t, repo, tool, map[string]string{"file_path": filepath.Join(repo, "src", "api", "handlers", "upload.go")})
			if decision.HookSpecificOutput.PermissionDecision != "allow" {
				t.Errorf("%s: decision = %q, want allow: %q", tool, decision.HookSpecificOutput.PermissionDecision, decision.HookSpecificOutput.PermissionDecisionReason)
			}
		}
		_, decision, _ := harness.HookCheck(t, repo, "NotebookEdit", map[string]string{"notebook_path": filepath.Join(repo, "analysis.ipynb")})
		if decision.HookSpecificOutput.PermissionDecision != "allow" {
			t.Errorf("NotebookEdit: decision = %q, want allow", decision.HookSpecificOutput.PermissionDecision)
		}
	})

	t.Run("a file outside the repository is always allowed", func(t *testing.T) {
		repo := harness.ExecFixture(t)
		outside := filepath.Join(t.TempDir(), "notes.md")
		_, decision, _ := harness.HookCheck(t, repo, "Write", map[string]string{"file_path": outside})
		if decision.HookSpecificOutput.PermissionDecision != "allow" {
			t.Errorf("decision = %q, want allow for %s", decision.HookSpecificOutput.PermissionDecision, outside)
		}
	})

	t.Run("the repository root comes from CLAUDE_PROJECT_DIR, not the working directory", func(t *testing.T) {
		repo := harness.ExecFixture(t)
		sub := filepath.Join(repo, "src", "api")
		target := map[string]string{"file_path": filepath.Join(repo, "src", "api", "handlers", "upload.go")}
		if got := hookCheckFromProject(t, repo, sub, "Edit", target); got.HookSpecificOutput.PermissionDecision != "deny" {
			t.Fatalf("no task, run from %s: decision = %q, want deny", sub, got.HookSpecificOutput.PermissionDecision)
		}
		id := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--reason", "edit upload")).Run.ID
		harness.MustRun(t, repo, "run", "tasks", "set", id, "--file", harness.WriteFile(t, harness.TaskListJSON(t, []map[string]any{
			{"id": "edit", "title": "Edit", "records": []string{}, "depends_on": []string{}},
		})))
		harness.MustRun(t, repo, "run", "task", "start", id, "edit")
		// With the task open, the edit belongs in the run's worktree.
		target = map[string]string{"file_path": filepath.Join(harness.WorktreeOf(t, repo, id), "src", "api", "handlers", "upload.go")}
		if got := hookCheckFromProject(t, repo, sub, "Edit", target); got.HookSpecificOutput.PermissionDecision != "allow" {
			t.Errorf("task in progress, run from %s: decision = %q, want allow: %q", sub, got.HookSpecificOutput.PermissionDecision, got.HookSpecificOutput.PermissionDecisionReason)
		}
	})

	t.Run("unreadable run state fails closed", func(t *testing.T) {
		repo, runID := harness.OpenTaskFixture(t)
		tasks := filepath.Join(repo, ".openrecord", "runs", runID, "tasks.json")
		if err := os.WriteFile(tasks, []byte("{not json"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, decision, _ := harness.HookCheck(t, repo, "Edit", map[string]string{"file_path": filepath.Join(repo, "src", "x.go")})
		if decision.HookSpecificOutput.PermissionDecision != "deny" {
			t.Errorf("decision = %q, want deny when tasks.json is unreadable", decision.HookSpecificOutput.PermissionDecision)
		}
	})
}

func TestHookCheckDeniesACheckConfigFileDuringATask(t *testing.T) {
	repo := harness.ExecFixture(t)
	if err := os.WriteFile(filepath.Join(repo, ".golangci.yml"), []byte("linters: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	harness.MustRun(t, repo, "check", "add", "lint", "--command", "true", "--config", ".golangci.yml",
		"--justified-by", "decisions/api/structure/decision-a.md",
		"--enforces", "decisions/api/structure/decision-a.md")
	id := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--reason", "tidy")).Run.ID
	harness.MustRun(t, repo, "run", "tasks", "set", id, "--file", harness.WriteFile(t, harness.TaskListJSON(t, []map[string]any{
		{"id": "tidy", "title": "Tidy", "records": []string{}, "depends_on": []string{}},
	})))
	harness.MustRun(t, repo, "run", "task", "start", id, "tidy")

	wt := harness.WorktreeOf(t, repo, id)
	_, decision, _ := harness.HookCheck(t, wt, "Edit", map[string]string{"file_path": filepath.Join(wt, ".golangci.yml")})
	if decision.HookSpecificOutput.PermissionDecision != "deny" {
		t.Fatalf("decision = %q, want deny for a check's config file", decision.HookSpecificOutput.PermissionDecision)
	}
	for _, want := range []string{".golangci.yml", "lint"} {
		if !strings.Contains(decision.HookSpecificOutput.PermissionDecisionReason, want) {
			t.Errorf("reason does not mention %q: %q", want, decision.HookSpecificOutput.PermissionDecisionReason)
		}
	}
}

type stopDecision struct {
	Decision      string `json:"decision"`
	Reason        string `json:"reason"`
	SystemMessage string `json:"systemMessage"`
}

func hookStop(t *testing.T, repo string, active bool) stopDecision {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"hook_event_name": "Stop", "stop_hook_active": active})
	if err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := harness.RunStdin(t, repo, string(raw), "hook", "stop")
	if code != harness.ExitOK {
		t.Fatalf("hook stop exited %d: %s", code, stderr)
	}
	return harness.Decode[stopDecision](t, stdout)
}

func TestHookStop(t *testing.T) {
	t.Run("a task in progress blocks the first stop", func(t *testing.T) {
		repo, runID := harness.OpenTaskFixture(t)
		out := hookStop(t, repo, false)
		if out.Decision != "block" {
			t.Fatalf("decision = %q, want block", out.Decision)
		}
		if want := "openrecord run task done " + runID + " work"; !strings.Contains(out.Reason, want) {
			t.Errorf("reason does not name %q: %q", want, out.Reason)
		}
	})

	t.Run("after one forced continuation it lets the agent stop and tells the person", func(t *testing.T) {
		repo, runID := harness.OpenTaskFixture(t)
		out := hookStop(t, repo, true)
		if out.Decision != "" {
			t.Fatalf("decision = %q, want none", out.Decision)
		}
		if !strings.Contains(out.SystemMessage, runID) || !strings.Contains(out.SystemMessage, "work") {
			t.Errorf("systemMessage does not name the open task: %q", out.SystemMessage)
		}
	})

	t.Run("no task in progress lets the agent stop", func(t *testing.T) {
		repo, runID := harness.OpenTaskFixture(t)
		harness.MustRun(t, repo, "run", "task", "done", runID, "work")
		if out := hookStop(t, repo, false); out != (stopDecision{}) {
			t.Errorf("hook stop = %+v, want nothing once the task is done", out)
		}
	})
}

func TestProtectInstallsTheStopHook(t *testing.T) {
	repo := harness.Project(t)
	harness.MustRun(t, repo, "protect")
	raw, err := os.ReadFile(harness.SettingsPath(repo))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"command": "openrecord run guard finish"`) {
		t.Errorf("settings.json has no Stop hook calling `openrecord run guard finish`:\n%s", raw)
	}
}

func TestHookCheckSeesThroughSymlinks(t *testing.T) {
	repo := harness.ExecFixture(t)
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(repo, link); err != nil {
		t.Fatal(err)
	}

	// No task open: a code file named through the link is still inside the
	// repository, whichever side carries the symlink.
	for _, pair := range [][2]string{{repo, link}, {link, repo}} {
		project, spelled := pair[0], pair[1]
		got := hookCheckFromProject(t, project, project, "Edit", map[string]string{"file_path": filepath.Join(spelled, "src", "api", "handlers", "upload.go")})
		if got.HookSpecificOutput.PermissionDecision != "deny" {
			t.Errorf("CLAUDE_PROJECT_DIR=%s, file via %s: decision = %q, want deny", project, spelled, got.HookSpecificOutput.PermissionDecision)
		}
	}
}

func TestACorruptRunJSONFailsClosed(t *testing.T) {
	repo, runID := harness.OpenTaskFixture(t)
	if err := os.WriteFile(filepath.Join(repo, ".openrecord", "runs", runID, "run.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := harness.Run(t, repo, "check", "add", "lint", "--command", "true",
		"--justified-by", "decisions/api/structure/decision-a.md",
		"--enforces", "decisions/api/structure/decision-a.md")
	if code == harness.ExitOK {
		t.Errorf("check add succeeded over a corrupt run.json; a guard that cannot tell must refuse")
	}
	if !strings.Contains(stderr, "run.json") {
		t.Errorf("the error does not name run.json: %s", stderr)
	}
}

// Under `protect`, only a call made of `openrecord` commands alone leaves the
// sandbox: `echo '[...]' | openrecord run tasks set` stays sandboxed and
// cannot write tasks.json. --tasks carries the list inline, in one command.
func TestRunTasksSetInline(t *testing.T) {
	repo := harness.ExecFixture(t)
	id := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--reason", "inline tasks")).Run.ID

	harness.MustRun(t, repo, "run", "tasks", "set", id, "--tasks", `[{"id":"one","title":"One","records":[],"depends_on":[]}]`)
	harness.MustRun(t, repo, "run", "task", "start", id, "one")

	code, _, stderr := harness.Run(t, repo, "run", "tasks", "set", id, "--tasks", "[]", "--file", harness.WriteFile(t, "[]"))
	if code != harness.ExitFailure || !strings.Contains(stderr, "--tasks") || !strings.Contains(stderr, "--file") {
		t.Errorf("--tasks with --file: exit %d, stderr %s; want a usage error naming both", code, stderr)
	}
}

// A session started in a subdirectory: Claude Code sets CLAUDE_PROJECT_DIR
// to that subdirectory, which has no .openrecord/ of its own. The hooks
// walk up to the repository that does.
func TestHooksFindTheStoreAboveASubdirectorySession(t *testing.T) {
	repo := harness.ExecFixture(t)
	sub := filepath.Join(repo, "src", "api")
	target := map[string]string{"file_path": filepath.Join(repo, "src", "api", "handlers", "upload.go")}

	if got := hookCheckFromProject(t, sub, sub, "Edit", target); got.HookSpecificOutput.PermissionDecision != "deny" {
		t.Errorf("CLAUDE_PROJECT_DIR=%s, no task: decision = %q, want deny", sub, got.HookSpecificOutput.PermissionDecision)
	}

	id := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--reason", "sub")).Run.ID
	harness.MustRun(t, repo, "run", "tasks", "set", id, "--tasks", `[{"id":"sub","title":"Sub","records":[],"depends_on":[]}]`)
	harness.MustRun(t, repo, "run", "task", "start", id, "sub")

	command := exec.Command(harness.Binary, "hook", "stop")
	command.Dir = sub
	command.Env = append(os.Environ(), "CLAUDE_PROJECT_DIR="+sub)
	command.Stdin = strings.NewReader(`{"hook_event_name":"Stop","stop_hook_active":false}`)
	out, err := command.Output()
	if err != nil {
		t.Fatalf("hook stop: %v", err)
	}
	if got := harness.Decode[stopDecision](t, string(out)); got.Decision != "block" {
		t.Errorf("CLAUDE_PROJECT_DIR=%s, task open: hook stop = %+v, want a block", sub, got)
	}
}
