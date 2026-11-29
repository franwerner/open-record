package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// hookDecide exercises decideHook directly — the pure decision this command
// makes — without going through the CLI dispatcher or stdin.
func hookDecide(t *testing.T, toolName string, toolInput any) hookOutput {
	t.Helper()
	raw, err := json.Marshal(toolInput)
	if err != nil {
		t.Fatal(err)
	}
	return decideHook(hookInput{HookEventName: "PreToolUse", ToolName: toolName, ToolInput: raw})
}

func assertDeny(t *testing.T, out hookOutput, contains ...string) {
	t.Helper()
	if out.HookSpecificOutput.PermissionDecision != "deny" {
		t.Fatalf("decision = %q, want deny (reason: %q)", out.HookSpecificOutput.PermissionDecision, out.HookSpecificOutput.PermissionDecisionReason)
	}
	for _, text := range contains {
		if !strings.Contains(out.HookSpecificOutput.PermissionDecisionReason, text) {
			t.Errorf("reason does not mention %q: %q", text, out.HookSpecificOutput.PermissionDecisionReason)
		}
	}
	if out.HookSpecificOutput.HookEventName != "PreToolUse" {
		t.Errorf("hookEventName = %q, want PreToolUse", out.HookSpecificOutput.HookEventName)
	}
}

func assertAllow(t *testing.T, out hookOutput) {
	t.Helper()
	if out.HookSpecificOutput.PermissionDecision != "allow" {
		t.Fatalf("decision = %q, want allow (reason: %q)", out.HookSpecificOutput.PermissionDecision, out.HookSpecificOutput.PermissionDecisionReason)
	}
	if out.HookSpecificOutput.PermissionDecisionReason != "" {
		t.Errorf("an allow decision carries a reason: %q", out.HookSpecificOutput.PermissionDecisionReason)
	}
}

func TestHookChecksEditOnComponentsJSON(t *testing.T) {
	out := hookDecide(t, "Edit", map[string]string{"file_path": "/repo/.openrecord/components.json"})
	assertDeny(t, out, "component add", "component remove")
}

func TestHookChecksEditOnActorsJSON(t *testing.T) {
	out := hookDecide(t, "Edit", map[string]string{"file_path": "/repo/.openrecord/actors.json"})
	assertDeny(t, out, "actor add", "actor edit", "actor remove")
}

func TestHookChecksEditOnChecksJSON(t *testing.T) {
	out := hookDecide(t, "Edit", map[string]string{"file_path": "/repo/.openrecord/checks.json"})
	assertDeny(t, out, "check add", "check remove")
}

func TestHookChecksWriteOnARecordPath(t *testing.T) {
	for _, path := range []string{
		"/repo/.openrecord/decisions/api/security/rate-limiting.md",
		"/repo/.openrecord/specs/flow/signup.md",
	} {
		t.Run(path, func(t *testing.T) {
			out := hookDecide(t, "Write", map[string]string{"file_path": path})
			assertDeny(t, out, "record write", "record edit")
		})
	}
}

func TestHookChecksEditOnComplianceJSON(t *testing.T) {
	// Task 14's registry has no dedicated branch in decideWritePath — it
	// falls through to the generic "nothing under .openrecord/ is written
	// directly" deny the way every other path under the store does. This
	// just confirms that fallback actually reaches it.
	out := hookDecide(t, "Edit", map[string]string{"file_path": "/repo/.openrecord/compliance/specs/flow/upload-file.json"})
	assertDeny(t, out, "openrecord")
}

func TestHookChecksEditOnClaudeSettings(t *testing.T) {
	out := hookDecide(t, "Edit", map[string]string{"file_path": "/repo/.claude/settings.json"})
	assertDeny(t, out, "openrecord protect")
}

func TestHookChecksEditOnIndexMd(t *testing.T) {
	out := hookDecide(t, "Edit", map[string]string{"file_path": "/repo/.openrecord/decisions/api/INDEX.md"})
	assertDeny(t, out, "level add")
}

func TestHookChecksEditOutsideTheStoreIsAllowed(t *testing.T) {
	out := hookDecide(t, "Edit", map[string]string{"file_path": "/repo/src/x.go"})
	assertAllow(t, out)
}

func TestHookChecksReadIsAlwaysAllowed(t *testing.T) {
	for _, path := range []string{"/repo/.openrecord/components.json", "/repo/src/x.go", ""} {
		out := hookDecide(t, "Read", map[string]string{"file_path": path})
		assertAllow(t, out)
	}
}

func TestHookChecksUnknownToolIsAllowed(t *testing.T) {
	out := hookDecide(t, "SomeFutureTool", map[string]string{"whatever": "value"})
	assertAllow(t, out)
}

func TestHookChecksNotebookEditOnTheStoreIsDenied(t *testing.T) {
	out := hookDecide(t, "NotebookEdit", map[string]string{"notebook_path": "/repo/.openrecord/components.json"})
	assertDeny(t, out, "component add")
}

func TestHookChecksMalformedToolInputFailsOpen(t *testing.T) {
	// tool_input that does not even decode into the expected shape (a bare
	// string instead of an object) must never crash or deny — it just has no
	// path to judge, so it allows.
	out := decideHook(hookInput{ToolName: "Edit", ToolInput: json.RawMessage(`"not an object"`)})
	assertAllow(t, out)
}

func TestHookChecksBashCases(t *testing.T) {
	cases := []struct {
		name    string
		command string
		deny    bool
	}{
		{"sed -i against components.json", `sed -i 's/a/b/' .openrecord/components.json`, true},
		{"openrecord record write is allowed", `openrecord record write decisions/api/x.md --title t --description d --status accepted --body-file b.md`, false},
		{"cat is allowed", `cat .openrecord/components.json`, false},
		{"redirect into the store", `echo hi > .openrecord/components.json`, true},
		{"tee into the store", `echo hi | tee .openrecord/components.json`, true},
		{"rm targeting the store", `rm -rf .openrecord/decisions/api`, true},
		{"cp targeting the store", `cp components.json.bak .openrecord/components.json`, true},
		{"mv targeting the store", `mv tmp.json .openrecord/components.json`, true},
		{"git checkout of a store path", `git checkout -- .openrecord/components.json`, true},
		{"git restore of a store path", `git restore .openrecord/components.json`, true},
		{"a read-only command containing rm as a substring is allowed", `grep warm .openrecord/notes.md`, false},
		{"a command never mentioning the store is allowed", `ls -la`, false},
		{"an empty command is allowed", ``, false},
		{"git checkout of something unrelated to the store is allowed", `git checkout main`, false},
		{"sed -i against .claude/settings.json", `sed -i 's/x/y/' .claude/settings.json`, true},
		{"a chained command hiding a store write behind an allowed openrecord call", `openrecord status && sed -i 's/a/b/' .openrecord/components.json`, true},
		{"a chained command with no write pattern anywhere is still allowed", `openrecord status && cat foo`, false},
		// Task 22: a run's compliance has to be committed, and a commit
		// message is quoted text, never a write.
		{"committing the store with a > inside the quoted message is allowed", `git add .openrecord/compliance && git commit -m "x" -m "Co-Authored-By: A <a@b.c>"`, false},
		{"committing the store with rm inside the single-quoted message is allowed", `git add .openrecord/compliance && git commit -m 'rm the stale check'`, false},
		{"a redirect into a quoted store path is still denied", `echo hi > ".openrecord/components.json"`, true},
		{"a write after a quoted message is still denied", `git commit -m "a > b" && echo hi > .openrecord/components.json`, true},
		{"sed -i on a quoted store path is still denied", `sed -i 's/a/b/' '.openrecord/components.json'`, true},
		// Only a commit message is quoted text the shell never runs; a quoted
		// payload handed to a shell, eval or a substitution is still a write.
		{"bash -c with a redirect into the store is denied", `bash -c "echo x > .openrecord/components.json"`, true},
		{"sh -c with rm on the store is denied", `sh -c 'rm .openrecord/x'`, true},
		{"eval of a store write is denied", `eval "sed -i s/a/b/ .openrecord/components.json"`, true},
		{"a substitution inside double quotes writing the store is denied", `echo "$(rm .openrecord/x)"`, true},
		{"an escaped apostrophe does not hide a later write", `echo don\'t; rm .openrecord/x`, true},
		{"a --message commit with a > in it is allowed", `git add .openrecord/compliance && git commit --message="a > b"`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out := hookDecide(t, "Bash", map[string]string{"command": c.command})
			if c.deny {
				assertDeny(t, out)
			} else {
				assertAllow(t, out)
			}
		})
	}
}

// withHookStdin replaces os.Stdin for the duration of the test, so
// runHookCheck's own plumbing (reading stdin, parsing, writing the decision
// through env.WriteJSON) is exercised end to end, not just decideHook.
func withHookStdin(t *testing.T, content string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteString(content); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	original := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = original })
}

func TestRunHookCheckEndToEnd(t *testing.T) {
	repo := project(t)
	withHookStdin(t, `{"hook_event_name":"PreToolUse","tool_name":"Edit","tool_input":{"file_path":".openrecord/components.json"}}`)

	stdout := mustRun(t, repo, "hook", "check")
	out := decode[hookOutput](t, stdout)
	assertDeny(t, out, "component add")
}

func TestRunHookCheckFailsLoudOnMalformedStdin(t *testing.T) {
	repo := project(t)
	withHookStdin(t, `this is not json`)

	code, _, stderr := runIn(t, repo, "hook", "check")
	if code == exitOK {
		t.Fatalf("malformed stdin was accepted: %s", stderr)
	}
	result := decode[hookErrorEnvelope](t, stderr)
	if result.Code == "" {
		t.Errorf("failure carries no code: %q", stderr)
	}
}

func TestRunHookCheckRejectsArguments(t *testing.T) {
	repo := project(t)
	withHookStdin(t, `{}`)
	code, _, _ := runIn(t, repo, "hook", "check", "extra")
	if code == exitOK {
		t.Error("`hook check` with a stray argument was accepted")
	}
}

// hookErrorEnvelope is the finding shape WriteFailure emits, declared
// locally rather than imported — the same convention the e2e harness uses
// for every other command's output.
type hookErrorEnvelope struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// --- issue 19: code edits go through a task ---

func TestDecideCodeEdit(t *testing.T) {
	open := guardState{storeExists: true, task: openTask{RunID: "run-1", TaskID: "work"}, taskOpen: true,
		configOwners: map[string]string{".golangci.yml": "lint"}}
	closed := guardState{storeExists: true}

	cases := []struct {
		name     string
		rel      string
		inside   bool
		state    guardState
		deny     bool
		contains []string
	}{
		{"a file outside the repo is always allowed", "/home/me/.claude/notes.md", false, closed, false, nil},
		{"a repo with no store is not gated", "src/x.go", true, guardState{}, false, nil},
		{"code with no task in progress is denied", "src/x.go", true, closed, true,
			[]string{"src/x.go", "run start --scope", "--reason", "run task start", "run task done"}},
		{"code with a task in progress is allowed", "src/x.go", true, open, false, nil},
		{"a check's config file during a task is denied", ".golangci.yml", true, open, true,
			[]string{".golangci.yml", "lint", "gap"}},
		{"unreadable run state is denied", "src/x.go", true,
			guardState{storeExists: true, err: errors.New("parse tasks.json: boom")}, true,
			[]string{"boom", "run list"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			deny, reason := decideCodeEdit(c.rel, c.inside, c.state)
			if deny != c.deny {
				t.Fatalf("deny = %v, want %v (reason: %q)", deny, c.deny, reason)
			}
			for _, text := range c.contains {
				if !strings.Contains(reason, text) {
					t.Errorf("reason does not mention %q: %q", text, reason)
				}
			}
		})
	}
}

func TestRepoRelative(t *testing.T) {
	cases := []struct {
		repo, path, cwd, want string
		inside                bool
	}{
		{"/work/app", "/work/app/src/x.go", "/work/app", "src/x.go", true},
		{"/work/app", "src/x.go", "/work/app", "src/x.go", true},
		{"/work/app", "x.go", "/work/app/src", "src/x.go", true},
		{"/work/app", "/work/app-other/x.go", "/work/app", "", false},
		{"/work/app", "/tmp/x.go", "/work/app", "", false},
		{"/work/app", "/work/app", "/work/app", "", false},
	}
	for _, c := range cases {
		got, inside := repoRelative(c.repo, c.path, c.cwd)
		if inside != c.inside || got != c.want {
			t.Errorf("repoRelative(%q, %q, %q) = %q, %v; want %q, %v", c.repo, c.path, c.cwd, got, inside, c.want, c.inside)
		}
	}
}

func TestRepoRelativeResolvesSymlinks(t *testing.T) {
	real := t.TempDir()
	if err := os.MkdirAll(filepath.Join(real, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, repo, path, want string }{
		{"file through the link, repo real", real, filepath.Join(link, "src", "x.go"), "src/x.go"},
		{"repo through the link, file real", link, filepath.Join(real, "src", "x.go"), "src/x.go"},
		{"a file and directory not created yet", real, filepath.Join(link, "src", "new", "y.go"), "src/new/y.go"},
		{"both through the link", link, filepath.Join(link, "lint.yml"), "lint.yml"},
	}
	for _, c := range cases {
		rel, inside := repoRelative(c.repo, c.path, "")
		if !inside || rel != c.want {
			t.Errorf("%s: repoRelative(%q, %q) = %q, %v; want %q, true", c.name, c.repo, c.path, rel, inside, c.want)
		}
	}
	outside := filepath.Join(t.TempDir(), "x.go")
	if rel, inside := repoRelative(link, outside, ""); inside {
		t.Errorf("repoRelative(%q, %q) = %q, inside; want outside", link, outside, rel)
	}
}

func TestDecideCodeEditPointsAtOpenWorktrees(t *testing.T) {
	state := guardState{storeExists: true, openWorktrees: []string{"/w/app-worktrees/r1"}}
	deny, reason := decideCodeEdit("src/x.go", true, state)
	if !deny || !strings.Contains(reason, "/w/app-worktrees/r1/src/x.go") {
		t.Errorf("deny=%v reason=%q; want a denial naming the same file in the open run's worktree", deny, reason)
	}
}
