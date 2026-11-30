package runs

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

func TestGapBlocksTasksAndResolvingItReleasesThem(t *testing.T) {
	repo, d, _ := taskRun(t)
	if err := os.WriteFile(filepath.Join(repo, "src/api/x.go"), []byte("package api\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	add := func(id string, blocks ...string) (store.Gap, error) {
		return AddGap(d, AddGapInput{
			Repo: repo, Main: repo, RunID: "run-1", ID: " " + id + " ", Question: " which engine? ",
			Kind: store.GapKindPending, Record: childDecision,
			Evidence: []string{baseDecision, "src/api/x.go:1"}, Blocks: blocks,
		})
	}

	gap, err := add("engine", "t2")
	if err != nil {
		t.Fatal(err)
	}
	if gap.ID != "engine" || gap.Question != "which engine?" || gap.State != store.GapStateOpen {
		t.Errorf("gap = %+v, want trimmed id and question, open", gap)
	}
	if _, err := add("other", "t2"); err != nil {
		t.Fatal(err)
	}
	if _, err := add("engine"); codeOf(err) != finding.CodeGapDuplicate {
		t.Errorf("same id twice: err = %v, want %s", err, finding.CodeGapDuplicate)
	}
	if state := taskState(t, repo, "run-1", "t2"); state != store.TaskBlocked {
		t.Fatalf("t2 is %s, want blocked", state)
	}
	// The blocked record logs `blocked`, once per gap.
	compliance, err := store.LoadCompliance(repo, childDecision)
	if err != nil || len(compliance.Events) != 2 || compliance.Events[0].Event != store.EventBlocked ||
		compliance.Events[0].BlockedBy[0].Record != childDecision {
		t.Fatalf("compliance of %s = %+v, %v", childDecision, compliance, err)
	}
	gaps, err := OpenGaps(repo)
	if err != nil || len(gaps) != 2 || gaps[0].Gap.ID != "engine" {
		t.Errorf("open gaps = %+v, %v", gaps, err)
	}

	resolve := func(id, record string) (store.Gap, error) {
		return ResolveGap(ResolveGapInput{Repo: repo, Main: repo, RunID: "run-1", GapID: id, Record: record})
	}
	if _, err := resolve("engine", "decisions/api/nope.md"); codeOf(err) != finding.CodeGapRecordNotFound {
		t.Errorf("resolve by a missing record: err = %v", err)
	}
	if _, err := resolve("engine", baseDecision); err != nil {
		t.Fatal(err)
	}
	// Another open gap still blocks t2.
	if state := taskState(t, repo, "run-1", "t2"); state != store.TaskBlocked {
		t.Errorf("t2 is %s with one gap still open, want blocked", state)
	}
	if _, err := resolve("engine", baseDecision); codeOf(err) != finding.CodeUsage {
		t.Errorf("resolving a resolved gap: err = %v", err)
	}
	if _, err := resolve("other", baseDecision); err != nil {
		t.Fatal(err)
	}
	if state := taskState(t, repo, "run-1", "t2"); state != store.TaskPending {
		t.Errorf("t2 is %s once every gap is resolved, want pending", state)
	}
}

func TestGapCannotBlockADoneTask(t *testing.T) {
	repo, d, _ := taskRun(t)
	if _, err := StartTask(d, StartTaskInput{TaskInput: task(repo, "t1")}); err != nil {
		t.Fatal(err)
	}
	if _, err := DoneTask(d, DoneTaskInput{TaskInput: task(repo, "t1")}); err != nil {
		t.Fatal(err)
	}
	_, err := AddGap(d, AddGapInput{
		Repo: repo, Main: repo, RunID: "run-1", ID: "late", Question: "q", Kind: store.GapKindMissing,
		Evidence: []string{baseDecision}, Blocks: []string{"t1"},
	})
	if codeOf(err) != finding.CodeGapBlocksNotFound {
		t.Fatalf("err = %v, want %s", err, finding.CodeGapBlocksNotFound)
	}
	if ids, _ := store.GapIDs(repo, "run-1"); len(ids) != 0 {
		t.Errorf("gaps saved: %v", ids)
	}
}

func TestEndRefusesATaskInProgressThenAbandonEndsTheRun(t *testing.T) {
	repo, d, _ := taskRun(t)
	if _, err := StartTask(d, StartTaskInput{TaskInput: task(repo, "t1")}); err != nil {
		t.Fatal(err)
	}
	if _, err := End(d, EndInput{Main: repo, RunID: "run-1", Name: "run close"}); codeOf(err) != finding.CodeUsage {
		t.Fatalf("close with t1 in progress: err = %v", err)
	}
	out, err := End(d, EndInput{Main: repo, RunID: "run-1", Name: "run abandon", Abandon: true})
	if err != nil || out.State != store.RunStateAbandoned {
		t.Fatalf("abandon = %+v, %v", out, err)
	}
	run, err := store.LoadRun(repo, "run-1")
	if err != nil || run.Ended != "2026-03-04" {
		t.Errorf("run = %+v, %v; want ended on the clock's date", run, err)
	}
	if _, err := StartTask(d, StartTaskInput{TaskInput: task(repo, "t2")}); codeOf(err) != finding.CodeRunNotOpen {
		t.Errorf("start on an abandoned run: err = %v, want %s", err, finding.CodeRunNotOpen)
	}
	// An ended run holds nothing.
	if err := RefuseStoreWrite(d, repo, "record write"); err != nil {
		t.Errorf("store write after abandon: %v", err)
	}
}
