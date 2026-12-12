package search

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/franwerner/open-record/internal/store"
)

// Task 28: RunScope ranks exactly the records it is given, once each, and
// stores them as a search that names the files that chose them.
func TestRunScopeRanksOnlyTheGivenRecords(t *testing.T) {
	repo := securityStore(t)
	scorer := &fakeScorer{}

	out, err := RunScope(deps(&fakeEmbedder{}, scorer), ScopeRequest{
		Paths:     []string{recordB, recordA, recordB},
		Files:     []string{"src/api/auth.go"},
		Questions: []string{"meaning"},
		Context:   "the task",
		Repo:      repo,
		Main:      repo,
	})
	if err != nil {
		t.Fatal(err)
	}
	var scored []string
	for _, item := range scorer.items {
		scored = append(scored, item.Path)
	}
	if !reflect.DeepEqual(scored, []string{recordA, recordB}) {
		t.Errorf("scored %v, want only the two given records, once each, in path order", scored)
	}
	stored, err := Load(repo, out.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(stored.Inputs.Files, []string{"src/api/auth.go"}) || stored.Inputs.For == nil || stored.Inputs.Literal == nil {
		t.Errorf("stored inputs = %+v, want the files and empty (not null) for and literal", stored.Inputs)
	}
}

// Task 28 S16: a ranked impact grants nothing when it runs, as a search.
func TestRunScopeInASessionGrantsNothing(t *testing.T) {
	repo := securityStore(t)

	out, err := RunScope(deps(&fakeEmbedder{}, &fakeScorer{}), ScopeRequest{
		Paths: []string{recordA, recordB}, Questions: []string{"meaning"}, Context: "the task", Repo: repo, Main: repo, Session: "session-28",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Records) == 0 {
		t.Fatal("the fixture must serve something for this test to mean anything")
	}
	if _, err := os.Stat(filepath.Join(repo, store.Root, store.GrantsDir)); !os.IsNotExist(err) {
		t.Errorf("a ranked impact wrote grants before any review: %v", err)
	}
	stored, err := Load(repo, out.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Session != "session-28" {
		t.Errorf("stored search session = %q", stored.Session)
	}
}
