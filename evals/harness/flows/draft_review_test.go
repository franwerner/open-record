package flows

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
	"github.com/franwerner/open-record/evals/harness/fakeclaude"
)

// c02 is the input of draft-review's example c02: a decision filed in shop's integration folder.
func c02() *harness.OMap[any] {
	draft := harness.NewOMap[any]()
	draft.Set("title", "Sending Shopfront email through a single hosted delivery service")
	draft.Set("description", "All transactional mail goes out via one external delivery service.")
	draft.Set("body", "## Context\n\nMail.\n\n## Decision\n\nOne provider.")
	in := harness.NewOMap[any]()
	in.Set("store", "shop")
	in.Set("component", "shopfront")
	in.Set("kind", "decision")
	in.Set("folder", "decisions/shopfront/integration")
	in.Set("draft", draft)
	return in
}

func folderScope() *harness.OMap[any] {
	o := harness.NewOMap[any]()
	o.Set("scope", "folder")
	return o
}

func fakeArgv(harness.SessionOptions) []string { return fakeclaude.Argv() }

func TestAFlowWhoseSessionFailsKeepsTheError(t *testing.T) {
	fakeclaude.Exit(t)
	got := harness.AskFlow(draftReview{}, c02(), folderScope(), fakeArgv)
	if got.Answer != nil || !strings.Contains(got.Error, "session ended") {
		t.Fatalf("%+v", got)
	}
	if !reflect.DeepEqual(got.Transcript, [][]harness.Turn{{}}) {
		t.Errorf("transcript %v", got.Transcript)
	}
}

func TestAFlowAnsweredByASessionGivesItsAnswer(t *testing.T) {
	all, err := harness.FixtureRecords("shop", "shopfront")
	if err != nil {
		t.Fatal(err)
	}
	var judged []map[string]any
	for _, r := range all {
		if harness.Group(r.Path) != "decisions/shopfront/integration" {
			continue
		}
		rel := "no"
		if strings.HasSuffix(r.Path, "transactional-email-provider.md") {
			rel = "covers"
		}
		judged = append(judged, map[string]any{"n": len(judged) + 1, "about": "x", "why": "y", "relation": rel})
	}
	answer, _ := json.Marshal(map[string]any{"records": judged})
	fakeclaude.Answers(t, string(answer))
	got := harness.AskFlow(draftReview{}, c02(), folderScope(), fakeArgv)
	if got.Error != "" {
		t.Fatal(got.Error)
	}
	if keys := got.Answer.Records.Keys(); !reflect.DeepEqual(keys, []string{"decisions/shopfront/integration/notifications/transactional-email-provider.md"}) {
		t.Errorf("%v", keys)
	}
	if *got.Answer.Outcome != "covered" {
		t.Errorf("outcome %s", *got.Answer.Outcome)
	}
	if scope, _ := got.Answer.Meta.Get("scope"); int(scope) != len(judged) {
		t.Errorf("scope %v", scope)
	}
	if got.Tok != [3]float64{15, 100, 7} || len(got.Transcript[0]) != 1 {
		t.Errorf("tok %v, transcript %v", got.Tok, got.Transcript)
	}
}

func TestSameTypeKeepsAHomeOnlyOfTheDraftsOwnType(t *testing.T) {
	records := harness.NewOMap[harness.Relation]()
	records.Set("specs/flow/a.md", harness.Relation{Relation: "covers"})
	records.Set("decisions/shopfront/b.md", harness.Relation{Relation: "edit"})
	records.Set("specs/rule/c.md", harness.Relation{Relation: "clash"})
	o := DraftOutcome(records)
	got, err := sameType(harness.Answer{Records: records, Outcome: &o}, c02())
	if err != nil {
		t.Fatal(err)
	}
	if keys := got.Records.Keys(); !reflect.DeepEqual(keys, []string{"decisions/shopfront/b.md", "specs/rule/c.md"}) || *got.Outcome != "edit" {
		t.Errorf("%v %s", keys, *got.Outcome)
	}
}
