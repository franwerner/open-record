package e2e

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Task 22: a run is the only way `compliance` is written. `run task done`,
// closing the last task covering a record, derives the event from what the
// run actually did, in the run's own worktree. See docs/reference/cli-verify.md#compliance.

const (
	complianceA = "decisions/api/structure/decision-a.md"
	complianceB = "decisions/api/structure/decision-b.md"
)

// worktreeCompliance reads a record's compliance file in a run's worktree,
// reporting whether it exists at all.
func worktreeCompliance(t *testing.T, worktree, record string) (complianceFileJSON, bool) {
	t.Helper()
	path := filepath.Join(worktree, ".openrecord", "compliance", strings.TrimSuffix(record, ".md")+".json")
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return complianceFileJSON{}, false
	}
	if err != nil {
		t.Fatal(err)
	}
	var file complianceFileJSON
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("%s is not valid JSON: %v", path, err)
	}
	return file, true
}

// lastEvent is the one event a test expects a run to have written.
func lastEvent(t *testing.T, worktree, record string) complianceFileEventJSON {
	t.Helper()
	file, ok := worktreeCompliance(t, worktree, record)
	if !ok || len(file.Events) == 0 {
		t.Fatalf("no compliance event for %s in the run's worktree", record)
	}
	return file.Events[len(file.Events)-1]
}

func assertEvent(t *testing.T, got complianceFileEventJSON, event string, verifiedWith ...string) {
	t.Helper()
	if got.Event != event {
		t.Errorf("event = %q, want %q", got.Event, event)
	}
	if strings.Join(got.VerifiedWith, ",") != strings.Join(verifiedWith, ",") {
		t.Errorf("verified-with = %v, want %v", got.VerifiedWith, verifiedWith)
	}
	if got.BodyHash == "" || got.Date == "" {
		t.Errorf("event = %+v, want a body-hash and a date filled by the binary", got)
	}
}

// startRunTasks opens a run over scope and sets its tasks, returning the
// run's id and worktree.
func startRunTasks(t *testing.T, repo string, scope []string, tasks []map[string]any) (string, string) {
	t.Helper()
	args := append([]string{"run", "start", "--scope"}, scope...)
	start := decode[runStartOutput](t, mustRun(t, repo, args...))
	mustRun(t, repo, "run", "tasks", "set", start.Run.ID, "--tasks", taskListJSON(t, tasks))
	return start.Run.ID, start.Run.Worktree
}

func task(id string, records ...string) map[string]any {
	return map[string]any{"id": id, "title": id, "records": records, "depends_on": []string{}}
}

// finishTask starts and closes one task, writing the given files into the
// worktree in between, so the task changed exactly those.
func finishTask(t *testing.T, repo, worktree, id, taskID string, files map[string]string, extra ...string) {
	t.Helper()
	mustRun(t, repo, "run", "task", "start", id, taskID)
	for name, content := range files {
		full := filepath.Join(worktree, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustRun(t, repo, append([]string{"run", "task", "done", id, taskID}, extra...)...)
}

// mergeRun commits a run's worktree, closes the run, and merges its branch
// into the main checkout — how a run's compliance reaches the main branch.
func mergeRun(t *testing.T, repo, worktree, id string) {
	t.Helper()
	gitCommitAll(t, worktree, "run "+id)
	mustRun(t, repo, "run", "close", id)
	gitIn(t, repo, "-c", "user.name=test", "-c", "user.email=test@example.com", "merge", "-q", "--no-edit", "run/"+id)
}

func TestRunTaskDoneWritesImplementedWhenCodeChanged(t *testing.T) {
	repo := execFixture(t)
	id, wt := startRunTasks(t, repo, []string{complianceA}, []map[string]any{task("a", complianceA)})
	finishTask(t, repo, wt, id, "a", map[string]string{"src/api/handlers/a.go": "package handlers\n"})

	assertEvent(t, lastEvent(t, wt, complianceA), "implemented", "none")
	// Written in the run's worktree only: the main checkout learns it
	// through the run's branch.
	if _, ok := worktreeCompliance(t, repo, complianceA); ok {
		t.Errorf("compliance was written in the main checkout, not only in the run's worktree")
	}
}

func TestRunTaskDoneWritesAdoptedWhenNothingChanged(t *testing.T) {
	repo := execFixture(t)
	id, wt := startRunTasks(t, repo, []string{complianceA}, []map[string]any{task("a", complianceA)})
	finishTask(t, repo, wt, id, "a", nil)

	assertEvent(t, lastEvent(t, wt, complianceA), "adopted", "none")
}

func TestRunTaskDoneWritesVerifiedForARecordAlreadyRegistered(t *testing.T) {
	repo := execFixture(t)
	id, wt := startRunTasks(t, repo, []string{complianceA}, []map[string]any{task("a", complianceA)})
	finishTask(t, repo, wt, id, "a", nil)
	mergeRun(t, repo, wt, id)

	id, wt = startRunTasks(t, repo, []string{complianceA}, []map[string]any{task("again", complianceA)})
	finishTask(t, repo, wt, id, "again", nil)

	file, _ := worktreeCompliance(t, wt, complianceA)
	if len(file.Events) != 2 {
		t.Fatalf("events = %+v, want the merged adopted plus one new event", file.Events)
	}
	assertEvent(t, file.Events[1], "verified", "none")
}

func TestRunTaskDoneWaitsForTheLastTaskCoveringARecord(t *testing.T) {
	repo := execFixture(t)
	id, wt := startRunTasks(t, repo, []string{complianceA, complianceB}, []map[string]any{
		task("first", complianceA, complianceB),
		task("second", complianceA),
	})
	finishTask(t, repo, wt, id, "first", nil)

	if _, ok := worktreeCompliance(t, wt, complianceA); ok {
		t.Errorf("%s got an event while a task covering it is still open", complianceA)
	}
	assertEvent(t, lastEvent(t, wt, complianceB), "adopted", "none")

	// The second task changed code: the record counts as implemented,
	// whichever covering task did it.
	finishTask(t, repo, wt, id, "second", map[string]string{"src/api/handlers/a.go": "package handlers\n"})
	assertEvent(t, lastEvent(t, wt, complianceA), "implemented", "none")
}

func TestRunTaskDoneVerifiedWithChecks(t *testing.T) {
	repo := execFixture(t)
	mustRun(t, repo, "check", "add", "a-holds",
		"--command", "true", "--justified-by", complianceA, "--enforces", complianceA)
	gitCommitAll(t, repo, "check")

	id, wt := startRunTasks(t, repo, []string{complianceA}, []map[string]any{task("a", complianceA)})
	finishTask(t, repo, wt, id, "a", nil)
	assertEvent(t, lastEvent(t, wt, complianceA), "adopted", "checks")
}

func TestRunTaskDoneVerifiedWithSandbox(t *testing.T) {
	repo := execFixture(t)
	mustRun(t, repo, "sandbox", "add", "api-sb",
		"--description", "A sandbox the check needs.",
		"--setup", "true", "--ready-http", readyServer(t), "--ready-timeout", "5",
		"--logs-source", "echo none", "--stop", "true")
	mustRun(t, repo, "check", "add", "a-live",
		"--command", "true", "--justified-by", complianceA, "--enforces", complianceA, "--needs", "api-sb")
	gitCommitAll(t, repo, "sandbox")

	id, wt := startRunTasks(t, repo, []string{complianceA}, []map[string]any{task("a", complianceA)})
	finishTask(t, repo, wt, id, "a", nil)
	assertEvent(t, lastEvent(t, wt, complianceA), "adopted", "checks", "sandbox")
}

func TestRunTaskDoneVerifiedWithAudit(t *testing.T) {
	repo := execFixture(t)
	mustRun(t, repo, "check", "add", "a-holds",
		"--command", "true", "--justified-by", complianceA, "--enforces", complianceA)
	gitCommitAll(t, repo, "check")

	id, wt := startRunTasks(t, repo, []string{complianceA, complianceB}, []map[string]any{
		task("a", complianceA), task("b", complianceB),
	})
	finishTask(t, repo, wt, id, "a", nil, "--audited")
	finishTask(t, repo, wt, id, "b", nil, "--audited")

	assertEvent(t, lastEvent(t, wt, complianceA), "adopted", "checks", "audit")
	assertEvent(t, lastEvent(t, wt, complianceB), "adopted", "audit")
}

func TestRunTaskDoneVerifiedWithScenarios(t *testing.T) {
	repo := project(t)
	gitCommit(t, repo)
	spec := "specs/flow/sign-up.md"
	impact := decode[struct {
		Scenarios map[string][]string `json:"scenarios"`
	}](t, mustRun(t, repo, "impact", spec))
	if len(impact.Scenarios) == 0 {
		t.Fatalf("%s has no scenarios: the fixture does not exercise the case", spec)
	}

	id, wt := startRunTasks(t, repo, []string{spec}, []map[string]any{task("partial", spec), task("rest", spec)})

	// One scenario short: not every scenario is covered yet.
	var anchors []string
	for anchor := range impact.Scenarios {
		anchors = append(anchors, anchor)
	}
	var partial strings.Builder
	partial.WriteString("package api\n\n")
	for _, anchor := range anchors[1:] {
		partial.WriteString("// @record:" + spec + "#" + anchor + "\n")
	}
	finishTask(t, repo, wt, id, "partial", map[string]string{"src/api/signup_test.go": partial.String()})
	finishTask(t, repo, wt, id, "rest", map[string]string{
		"src/api/signup_more_test.go": "package api\n\n// @record:" + spec + "#" + anchors[0] + "\n",
	})

	assertEvent(t, lastEvent(t, wt, spec), "implemented", "scenarios")
}

func TestRunTaskDoneWithoutEveryScenarioIsNotScenarios(t *testing.T) {
	repo := project(t)
	gitCommit(t, repo)
	spec := "specs/flow/sign-up.md"
	id, wt := startRunTasks(t, repo, []string{spec}, []map[string]any{task("one", spec)})
	finishTask(t, repo, wt, id, "one", map[string]string{"src/api/signup.go": "package api\n"})

	assertEvent(t, lastEvent(t, wt, spec), "implemented", "none")
}

func TestRunTaskDoneRunsFileChecksOnTheRecordsFilesWhenNothingChanged(t *testing.T) {
	repo := execFixture(t)
	if err := os.WriteFile(filepath.Join(repo, "src", "api", "handlers", "upload.go"), []byte("package handlers\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustRun(t, repo, "check", "add", "lint",
		"--command", "echo {files} > linted.txt", "--justified-by", complianceA, "--enforces", complianceA)
	gitCommitAll(t, repo, "lint")

	id, wt := startRunTasks(t, repo, []string{complianceA}, []map[string]any{task("a", complianceA)})
	mustRun(t, repo, "run", "task", "start", id, "a")
	out := decode[struct {
		Checks []runTaskDoneCheckJSON `json:"checks"`
	}](t, mustRun(t, repo, "run", "task", "done", id, "a"))

	if len(out.Checks) != 1 || out.Checks[0].Result != "passed" {
		t.Fatalf("checks = %+v, want lint to run and pass, not be skipped", out.Checks)
	}
	linted, err := os.ReadFile(filepath.Join(wt, "linted.txt"))
	if err != nil {
		t.Fatalf("lint did not run in the worktree: %v", err)
	}
	if !strings.Contains(string(linted), "src/api/handlers/upload.go") {
		t.Errorf("lint ran on %q, want the files of decision-a's component (src/api/...)", strings.TrimSpace(string(linted)))
	}
	assertEvent(t, lastEvent(t, wt, complianceA), "adopted", "checks")
}

func TestRunWithAReasonWritesNoCompliance(t *testing.T) {
	repo := execFixture(t)
	start := decode[runStartOutput](t, mustRun(t, repo, "run", "start", "--reason", "fix a typo"))
	mustRun(t, repo, "run", "tasks", "set", start.Run.ID, "--tasks", taskListJSON(t, []map[string]any{task("typo")}))
	finishTask(t, repo, start.Run.Worktree, start.Run.ID, "typo", map[string]string{"src/api/handlers/a.go": "package handlers\n"})

	if _, err := os.Stat(filepath.Join(start.Run.Worktree, ".openrecord", "compliance")); err == nil {
		t.Errorf("a --reason run wrote compliance")
	}
}

func TestRunGapAddWritesBlocked(t *testing.T) {
	cases := map[string]struct {
		args []string
		want complianceBlockJSON
	}{
		"missing carries the question": {
			args: []string{"--kind", "missing"},
			want: complianceBlockJSON{Kind: "missing", Note: "Which error wins?"},
		},
		"pending carries the record": {
			args: []string{"--kind", "pending", "--record", complianceB},
			want: complianceBlockJSON{Kind: "pending", Record: complianceB},
		},
		"contradicts carries the record and the question": {
			args: []string{"--kind", "contradicts", "--record", complianceB},
			want: complianceBlockJSON{Kind: "contradicts", Record: complianceB, Note: "Which error wins?"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			repo := execFixture(t)
			id, wt := startRunTasks(t, repo, []string{complianceA, complianceB}, []map[string]any{
				task("a", complianceA), task("b", complianceB),
			})
			args := append([]string{
				"run", "gap", "add", id, "--id", "g1", "--question", "Which error wins?",
				"--evidence", complianceA, "--blocks", "a",
			}, tc.args...)
			mustRun(t, repo, args...)

			got := lastEvent(t, wt, complianceA)
			if got.Event != "blocked" || len(got.BlockedBy) != 1 || got.BlockedBy[0] != tc.want {
				t.Errorf("event = %+v, want blocked by [%+v]", got, tc.want)
			}
			if got.BodyHash == "" || got.Date == "" {
				t.Errorf("event = %+v, want a body-hash and a date", got)
			}
			// Only the blocked task's records.
			if _, ok := worktreeCompliance(t, wt, complianceB); ok {
				t.Errorf("%s got an event, but its task was not blocked", complianceB)
			}
			if _, ok := worktreeCompliance(t, repo, complianceA); ok {
				t.Errorf("blocked was written in the main checkout, not only in the run's worktree")
			}
		})
	}
}

func TestRunGapResolveWritesNothing(t *testing.T) {
	repo := execFixture(t)
	id, wt := startRunTasks(t, repo, []string{complianceA, complianceB}, []map[string]any{task("a", complianceA), task("b", complianceB)})
	mustRun(t, repo, "run", "gap", "add", id, "--id", "g1", "--question", "Which error wins?",
		"--kind", "missing", "--evidence", complianceA, "--blocks", "a")
	mustRun(t, repo, "run", "gap", "resolve", id, "g1", "--record", complianceB)

	file, _ := worktreeCompliance(t, wt, complianceA)
	if len(file.Events) != 1 || file.Events[0].Event != "blocked" {
		t.Errorf("events = %+v, want only the blocked one: resolving writes nothing", file.Events)
	}

	// The task's later close leaves the blocked event behind.
	finishTask(t, repo, wt, id, "a", nil)
	assertEvent(t, lastEvent(t, wt, complianceA), "adopted", "none")
}

type runListJSON struct {
	Runs []struct {
		ID    string `json:"id"`
		State string `json:"state"`
		Merge string `json:"merge"`
	} `json:"runs"`
}

// listedState is a run's state and merge as `run list` reports them, as
// "state/merge" (merge empty when absent).
func listedState(t *testing.T, repo, id string) string {
	t.Helper()
	for _, entry := range decode[runListJSON](t, mustRun(t, repo, "run", "list")).Runs {
		if entry.ID == id {
			return entry.State + "/" + entry.Merge
		}
	}
	t.Fatalf("run %s is not in run list", id)
	return ""
}

// statusState is the same pair as `run status` reports it.
func statusState(t *testing.T, repo, id string) string {
	t.Helper()
	status := decode[struct {
		Run struct {
			State string `json:"state"`
		} `json:"run"`
		Merge string `json:"merge"`
	}](t, mustRun(t, repo, "run", "status", id))
	return status.Run.State + "/" + status.Merge
}

// closedRun finishes one task over decision-a, commits it and closes the
// run, leaving its branch unmerged.
func closedRun(t *testing.T, repo string) (string, string) {
	t.Helper()
	id, wt := startRunTasks(t, repo, []string{complianceA}, []map[string]any{task("a", complianceA)})
	finishTask(t, repo, wt, id, "a", nil)
	gitCommitAll(t, wt, "run "+id)
	mustRun(t, repo, "run", "close", id)
	return id, wt
}

func TestRunStateAwaitingMergeThenMerged(t *testing.T) {
	repo := execFixture(t)
	id, _ := closedRun(t, repo)

	for name, got := range map[string]string{"run list": listedState(t, repo, id), "run status": statusState(t, repo, id)} {
		if got != "closed/awaiting" {
			t.Errorf("%s state/merge = %q, want closed/awaiting: its branch is not merged into HEAD", name, got)
		}
	}
	// Never stored: run.json keeps what the run itself knows.
	raw, err := os.ReadFile(filepath.Join(repo, ".openrecord", "runs", id, "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"state": "closed"`) {
		t.Errorf("run.json does not keep state closed:\n%s", raw)
	}

	gitIn(t, repo, "-c", "user.name=test", "-c", "user.email=test@example.com", "merge", "-q", "--no-edit", "run/"+id)
	for name, got := range map[string]string{"run list": listedState(t, repo, id), "run status": statusState(t, repo, id)} {
		if got != "closed/merged" {
			t.Errorf("%s state/merge = %q after the merge, want closed/merged", name, got)
		}
	}
}

func TestRunStateFollowsTheCurrentBranch(t *testing.T) {
	repo := execFixture(t)
	gitIn(t, repo, "branch", "before-merge")
	id, _ := closedRun(t, repo)
	gitIn(t, repo, "-c", "user.name=test", "-c", "user.email=test@example.com", "merge", "-q", "--no-edit", "run/"+id)

	gitIn(t, repo, "checkout", "-q", "before-merge")
	if got := listedState(t, repo, id); got != "closed/awaiting" {
		t.Errorf("state/merge on a branch without the merge = %q, want closed/awaiting", got)
	}
	gitIn(t, repo, "checkout", "-q", "-")
	if got := listedState(t, repo, id); got != "closed/merged" {
		t.Errorf("state/merge back on the merged branch = %q, want closed/merged", got)
	}
}

func TestRunStateWithItsBranchGoneIsClosed(t *testing.T) {
	repo := execFixture(t)
	id, _ := closedRun(t, repo)
	gitIn(t, repo, "branch", "-D", "run/"+id)
	for name, got := range map[string]string{"run list": listedState(t, repo, id), "run status": statusState(t, repo, id)} {
		if got != "closed/" {
			t.Errorf("%s state/merge = %q, want closed with no merge: with no branch there is nothing to wait for", name, got)
		}
	}
}

func TestRunStateOpenAndAbandonedUnchanged(t *testing.T) {
	repo := execFixture(t)
	id, _ := startRunTasks(t, repo, []string{complianceA}, []map[string]any{task("a", complianceA)})
	if got := listedState(t, repo, id); got != "open/" {
		t.Errorf("state/merge = %q, want open with no merge", got)
	}
	mustRun(t, repo, "run", "abandon", id)
	if got := listedState(t, repo, id); got != "abandoned/" {
		t.Errorf("state/merge = %q, want abandoned with no merge", got)
	}
}

func TestRoadmapHoldsTheRecordsOfARunAwaitingMerge(t *testing.T) {
	repo := execFixture(t)
	id, _ := closedRun(t, repo)

	roadmap := roadmapOf(t, repo)
	held := false
	for _, wave := range roadmap.Waves {
		for _, entry := range wave {
			if entry.Path == complianceA {
				held = entry.Run == id
			}
		}
	}
	if !held {
		t.Errorf("%s is not marked with run %s while its run awaits merge: %+v", complianceA, id, roadmap.Waves)
	}
	// A bare run start never takes it again.
	out := decode[runStartOutput](t, mustRun(t, repo, "run", "start"))
	if contains(out.Run.Scope, complianceA) {
		t.Errorf("run start took %s again while its run awaits merge: %v", complianceA, out.Run.Scope)
	}
	mustRun(t, repo, "run", "abandon", out.Run.ID)

	// Merged: its compliance reaches HEAD, and it is done.
	gitIn(t, repo, "-c", "user.name=test", "-c", "user.email=test@example.com", "merge", "-q", "--no-edit", "run/"+id)
	for _, wave := range roadmapOf(t, repo).Waves {
		for _, entry := range wave {
			if entry.Path == complianceA {
				t.Errorf("%s is still in the roadmap after its run was merged", complianceA)
			}
		}
	}
}

func TestRoadmapFreesTheRecordsOfARunWhoseBranchIsGone(t *testing.T) {
	repo := execFixture(t)
	id, _ := closedRun(t, repo)
	gitIn(t, repo, "branch", "-D", "run/"+id)
	for _, wave := range roadmapOf(t, repo).Waves {
		for _, entry := range wave {
			if entry.Path == complianceA && entry.Run != "" {
				t.Errorf("%s is still held by %s after its branch was deleted unmerged", complianceA, entry.Run)
			}
		}
	}
}

// commitIfDirty commits whatever the main checkout has pending, so a run's
// branch merges back into it cleanly.
func commitIfDirty(t *testing.T, repo string) {
	t.Helper()
	if gitIn(t, repo, "status", "--porcelain") != "" {
		gitCommitAll(t, repo, "pending store changes")
	}
}

// adoptViaRun gets records a fulfilled compliance event the only way there
// is (task 22): a run whose one task covers them, closed as audited with no
// code change, merged back into the main checkout. The first time a record
// goes through it, the event is adopted; every later time, verified.
func adoptViaRun(t *testing.T, repo string, records ...string) {
	t.Helper()
	commitIfDirty(t, repo)
	id, wt := startRunTasks(t, repo, records, []map[string]any{task("verify", records...)})
	finishTask(t, repo, wt, id, "verify", nil, "--audited")
	mergeRun(t, repo, wt, id)
}

// blockViaRun gets record a blocked compliance event through a run whose
// task a gap blocks, then merges that run back into the main checkout.
func blockViaRun(t *testing.T, repo, record string, gapArgs ...string) {
	t.Helper()
	commitIfDirty(t, repo)
	id, wt := startRunTasks(t, repo, []string{record}, []map[string]any{task("blocked", record)})
	args := append([]string{
		"run", "gap", "add", id, "--id", "g1", "--question", "What is missing?",
		"--evidence", record, "--blocks", "blocked",
	}, gapArgs...)
	mustRun(t, repo, args...)
	mergeRun(t, repo, wt, id)
}

// A compliance write that fails leaves the task in progress, never done
// with no event, so a retry can still log it.
func TestRunTaskDoneWithAComplianceWriteFailureStaysInProgress(t *testing.T) {
	repo := execFixture(t)
	id, wt := startRunTasks(t, repo, []string{complianceA}, []map[string]any{task("a", complianceA)})
	// A blocked event first, so the record's compliance file already exists.
	mustRun(t, repo, "run", "gap", "add", id, "--id", "g1", "--question", "Which error wins?",
		"--kind", "missing", "--evidence", complianceA, "--blocks", "a")
	mustRun(t, repo, "run", "gap", "resolve", id, "g1", "--record", complianceB)
	mustRun(t, repo, "run", "task", "start", id, "a")

	dir := filepath.Join(wt, ".openrecord", "compliance", "decisions", "api", "structure")
	file := filepath.Join(dir, "decision-a.json")
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(file, 0o644) })

	code, stdout, stderr := run(t, repo, "run", "task", "done", id, "a")
	if code == exitOK {
		t.Fatalf("run task done exited 0 although its compliance write failed: %s", stdout)
	}
	if got := taskState(t, repo, id, "a"); got != "in_progress" {
		t.Errorf("task state = %q after a failed compliance write, want in_progress: %s", got, stderr)
	}
	after, _ := os.ReadFile(file)
	if string(after) != string(before) {
		t.Errorf("the compliance file changed although the write failed")
	}

	if err := os.Chmod(file, 0o644); err != nil {
		t.Fatal(err)
	}
	mustRun(t, repo, "run", "task", "done", id, "a")
	file2, _ := worktreeCompliance(t, wt, complianceA)
	if len(file2.Events) != 2 || file2.Events[1].Event != "adopted" {
		t.Errorf("events after the retry = %+v, want blocked then adopted, once", file2.Events)
	}
}

func taskState(t *testing.T, repo, id, taskID string) string {
	t.Helper()
	status := decode[struct {
		Tasks struct {
			Items []struct {
				ID    string `json:"id"`
				State string `json:"state"`
			} `json:"items"`
		} `json:"tasks"`
	}](t, mustRun(t, repo, "run", "status", id))
	for _, item := range status.Tasks.Items {
		if item.ID == taskID {
			return item.State
		}
	}
	t.Fatalf("no task %s in run %s", taskID, id)
	return ""
}
