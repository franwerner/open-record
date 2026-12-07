package runs

import (
	"reflect"
	"testing"

	"github.com/franwerner/open-record/internal/store"
)

func TestOpenRunRecordsAreTheOpenRunsPlans(t *testing.T) {
	repo := runsStore(t)
	openRun(t, repo, "r-open", "decisions/api/x.md", "specs/flow/y.md")
	openRun(t, repo, "r-closed", "decisions/api/closed.md")
	closed, err := store.LoadRun(repo, "r-closed")
	if err != nil {
		t.Fatal(err)
	}
	closed.State = store.RunStateClosed
	if err := closed.Save(repo); err != nil {
		t.Fatal(err)
	}

	got := OpenRunRecords(repo)
	want := map[string]bool{"decisions/api/x.md": true, "specs/flow/y.md": true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want only the open run's plan records %v", got, want)
	}
}

func TestOpenRunRecordsWithNoRunsIsEmpty(t *testing.T) {
	if got := OpenRunRecords(t.TempDir()); len(got) != 0 {
		t.Errorf("no runs: got %v", got)
	}
}
