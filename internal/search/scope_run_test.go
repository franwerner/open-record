package search

import (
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

func TestRunScopeGrantsTheSessionItsServedRecordsOnly(t *testing.T) {
	repo := project(t)
	var all []string
	for index := range SemanticHits + 1 {
		path := "decisions/api/security/r" + string(rune('a'+index)) + ".md"
		writeRecord(t, repo, path, "about "+path, "nothing to see")
		all = append(all, path)
	}
	embedder := &fakeEmbedder{vectors: map[string][]float32{"meaning": query, "t\nabout " + all[len(all)-1]: away}}

	out, err := RunScope(deps(embedder, &fakeScorer{}), ScopeRequest{
		Paths: all, Questions: []string{"meaning"}, Context: "the task", Repo: repo, Main: repo, Session: "session-28",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Discarded) == 0 {
		t.Fatal("the fixture must discard something for this test to mean anything")
	}
	granted, err := store.GrantedRecords(repo, "session-28")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, record := range out.Records {
		want[record.Path] = true
	}
	if !reflect.DeepEqual(granted, want) {
		t.Errorf("granted %v, want exactly the served %v", granted, want)
	}
}
