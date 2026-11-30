package runs

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
	"github.com/franwerner/open-record/internal/verify"
)

const twoTasks = `[{"id":"t1","title":"storage","records":["` + baseDecision + `"]},` +
	`{"id":"t2","title":"cache","records":["` + childDecision + `"],"depends_on":["t1"]}]`

// taskRun is the fixture store with an open run over both decisions and
// two tasks, t2 depending on t1, in a repository fakeGit calls clean.
func taskRun(t *testing.T) (string, Deps, fakes) {
	t.Helper()
	repo := runsStore(t)
	d, f := newDeps()
	f.git.repo = true
	openRun(t, repo, "run-1", baseDecision, childDecision)
	setTasks(t, d, repo, "run-1", twoTasks)
	return repo, d, f
}

func task(repo, id string) TaskInput {
	return TaskInput{Repo: repo, Main: repo, RunID: "run-1", TaskID: id}
}

func TestSetTasksRefusesAStateAndAPlanRecordNoTaskCovers(t *testing.T) {
	repo := runsStore(t)
	d, _ := newDeps()
	openRun(t, repo, "run-1", baseDecision, childDecision)
	for tasks, code := range map[string]string{
		`[{"id":"t1","title":"x","records":["` + baseDecision + `"],"state":"done"}]`: finding.CodeTaskStateForbidden,
		`[{"id":"t1","title":"x","records":["` + baseDecision + `"]}]`:                finding.CodeTaskCoverageMissing,
	} {
		read := func() ([]byte, error) { return []byte(tasks), nil }
		if _, err := SetTasks(d, SetTasksInput{Main: repo, RunID: "run-1", Read: read}); codeOf(err) != code {
			t.Errorf("%s: err = %v, want %s", tasks, err, code)
		}
	}
	if _, err := store.LoadTasks(repo, "run-1"); !store.IsTasksUndeclared(err) {
		t.Errorf("a refused task list was saved: %v", err)
	}
}

func TestTaskStartAndDoneMoveAndRefuseStates(t *testing.T) {
	repo, d, f := taskRun(t)

	if _, err := StartTask(d, StartTaskInput{TaskInput: task(repo, "t2")}); codeOf(err) != finding.CodeTaskDependencyNotDone {
		t.Fatalf("start t2 before t1: err = %v, want %s", err, finding.CodeTaskDependencyNotDone)
	}
	if _, err := DoneTask(d, DoneTaskInput{TaskInput: task(repo, "t1")}); codeOf(err) != finding.CodeTaskNotInProgress {
		t.Fatalf("done t1 while pending: err = %v, want %s", err, finding.CodeTaskNotInProgress)
	}
	view, err := StartTask(d, StartTaskInput{TaskInput: task(repo, "t1")})
	if err != nil || view.State != store.TaskInProgress {
		t.Fatalf("start t1 = %+v, %v", view, err)
	}
	if _, err := StartTask(d, StartTaskInput{TaskInput: task(repo, "t1")}); codeOf(err) != finding.CodeTaskNotPending {
		t.Fatalf("start t1 twice: err = %v, want %s", err, finding.CodeTaskNotPending)
	}

	// A task in progress refuses store writes in the repository it works in.
	if err := RefuseStoreWrite(d, repo, "record write"); codeOf(err) != finding.CodeStoreWriteDuringTask {
		t.Errorf("store write during t1: err = %v, want %s", err, finding.CodeStoreWriteDuringTask)
	}

	done, err := DoneTask(d, DoneTaskInput{TaskInput: task(repo, "t1")})
	if err != nil || done.Task.State != store.TaskDone || done.Task.Files == nil {
		t.Fatalf("done t1 = %+v, %v", done, err)
	}
	// Nothing changed and nothing was fulfilled before: the record is adopted.
	compliance, err := store.LoadCompliance(repo, baseDecision)
	if err != nil || len(compliance.Events) != 1 || compliance.Events[0].Event != store.EventAdopted || compliance.Events[0].Date != "2026-03-04" {
		t.Fatalf("compliance of %s = %+v, %v; want one adopted event dated by the clock", baseDecision, compliance, err)
	}
	if err := RefuseStoreWrite(d, repo, "record write"); err != nil {
		t.Errorf("store write with no task open: %v", err)
	}

	// t2's check fails: the task stays in progress, and nothing is logged.
	if _, err := StartTask(d, StartTaskInput{TaskInput: task(repo, "t2")}); err != nil {
		t.Fatal(err)
	}
	f.checks.failing["run-unit"] = true
	_, err = DoneTask(d, DoneTaskInput{TaskInput: task(repo, "t2")})
	refusal, ok := err.(Refusal)
	if !ok {
		t.Fatalf("done t2 with a failing check: err = %v, want a Refusal", err)
	}
	if report, _ := refusal.Report.(verify.CheckRunOutput); len(report.Checks) != 1 || report.Checks[0].Result != "failed" {
		t.Errorf("report = %#v, want unit failed", refusal.Report)
	}
	if state := taskState(t, repo, "run-1", "t2"); state != store.TaskInProgress {
		t.Errorf("t2 is %s after a failed done, want in_progress", state)
	}
	if _, err := store.LoadCompliance(repo, childDecision); !store.IsComplianceUndeclared(err) {
		t.Errorf("compliance logged for a task whose checks failed: %v", err)
	}

	f.checks.failing["run-unit"] = false
	done, err = DoneTask(d, DoneTaskInput{TaskInput: task(repo, "t2"), Audited: true})
	if err != nil || len(done.Checks) != 1 || done.Checks[0].Result != "passed" {
		t.Fatalf("done t2 = %+v, %v", done, err)
	}
	compliance, err = store.LoadCompliance(repo, childDecision)
	if err != nil || len(compliance.Events) != 1 {
		t.Fatalf("compliance of %s: %+v, %v", childDecision, compliance, err)
	}
	if got := compliance.Events[0].VerifiedWith; len(got) != 2 || got[0] != store.VerifiedWithChecks || got[1] != store.VerifiedWithAudit {
		t.Errorf("verified_with = %v, want checks and audit", got)
	}
}

func TestTaskDoneRestoresComplianceWhenTheTaskCannotBeSaved(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes a read-only file anyway")
	}
	repo, d, _ := taskRun(t)
	if _, err := StartTask(d, StartTaskInput{TaskInput: task(repo, "t1")}); err != nil {
		t.Fatal(err)
	}
	execution := filepath.Join(repo, filepath.FromSlash(store.TaskExecutionFilePath("run-1", "t1")))
	if err := os.Chmod(execution, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(execution, 0o644) })

	if _, err := DoneTask(d, DoneTaskInput{TaskInput: task(repo, "t1")}); err == nil {
		t.Fatal("done succeeded although the task could not be saved")
	}
	if _, err := store.LoadCompliance(repo, baseDecision); !store.IsComplianceUndeclared(err) {
		t.Errorf("compliance written before the failed save was left behind: %v", err)
	}
	if state := taskState(t, repo, "run-1", "t1"); state != store.TaskInProgress {
		t.Errorf("t1 is %s, want still in_progress", state)
	}
}

func TestWriteComplianceRestoresTheFilesItWroteWhenALaterOneFails(t *testing.T) {
	repo := runsStore(t)
	d, _ := newDeps()
	// storage already has a compliance file; cache's directory cannot be
	// created, so its write fails after storage's succeeded.
	before := store.Compliance{Events: []store.ComplianceEvent{{
		Event: store.EventImplemented, BodyHash: store.BodyHash(decisionBody), Date: "2026-01-01",
		VerifiedWith: []string{store.VerifiedWithNone},
	}}}
	if err := before.Save(repo, baseDecision); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(compliancePathIn(repo, baseDecision))
	if err != nil {
		t.Fatal(err)
	}
	event := func(record string) pendingCompliance {
		prepared, err := prepareComplianceEvent(repo, record, store.ComplianceEvent{
			Event: store.EventVerified, BodyHash: store.BodyHash(decisionBody), Date: d.today(),
			VerifiedWith: []string{store.VerifiedWithNone},
		})
		if err != nil {
			t.Fatal(err)
		}
		return prepared
	}
	pending := []pendingCompliance{event(baseDecision), event(childDecision)}
	childFile := compliancePathIn(repo, childDecision)
	if err := os.MkdirAll(childFile, 0o755); err != nil { // a directory where the file goes
		t.Fatal(err)
	}

	if err := writeCompliance(repo, pending); err == nil {
		t.Fatal("writeCompliance succeeded over a directory")
	}
	after, err := os.ReadFile(compliancePathIn(repo, baseDecision))
	if err != nil || string(after) != string(original) {
		t.Errorf("storage's compliance after the rollback:\n%s\nwant the original:\n%s", after, original)
	}
}
