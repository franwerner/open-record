package governance

import (
	"reflect"
	"testing"
	"time"

	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/search"
	"github.com/franwerner/open-record/internal/store"
)

type fixedNow struct{ now time.Time }

func (c fixedNow) Now() time.Time { return c.now }

var reviewNow = fixedNow{time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)}

func TestImpactFilesForReview_handsOverWhatTheReviewerKeepsReviewedAndGranted(t *testing.T) {
	repo := governedStore(t)
	reviewer := &fakeReviewer{script: []string{
		`{"discard": [4]}`,
		`{"rules": [{"n": 1, "code": "a", "group": "governs"}, {"n": 2, "code": "b", "group": "no"}, {"n": 3, "code": "c", "group": "governs"}]}`,
		`{"rules": [{"n": 1, "code": "cache in front", "group": "governs"}, {"n": 2, "code": "none", "group": "related"}]}`,
	}}
	task := ReviewTask{
		Context: "cache uploads", Questions: []string{"where files are stored"}, Main: repo,
		Session: "0f8fad5b-d9cb-469f-a165-70867728950e",
	}

	out, rejected, err := ImpactFilesForReview(git.Runner{}, reviewer, reviewNow, repo, []string{"src/api/upload.go"}, task)
	if err != nil || rejected != nil {
		t.Fatalf("err = %v, rejected = %v", err, rejected)
	}

	wantRecords := []ReviewedRecord{
		{Path: childDecision, Title: "t", Description: "cache in front", Group: "governs", Note: "cache in front"},
		{Path: flowSpec, Title: "t", Description: "upload a file", Group: "related", Note: "none"},
	}
	if !reflect.DeepEqual(out.Records, wantRecords) {
		t.Errorf("records = %+v, want %+v", out.Records, wantRecords)
	}
	if out.Discarded != 2 || out.Model != "fake/reviewer-1" || out.ID == "" {
		t.Errorf("discarded %d, model %q, id %q", out.Discarded, out.Model, out.ID)
	}
	if !reflect.DeepEqual(out.Files, map[string][]string{"src/api/upload.go": {"api"}}) {
		t.Errorf("files = %v", out.Files)
	}

	stored, err := search.Load(repo, out.ID)
	if err != nil {
		t.Fatal(err)
	}
	var served, discarded []string
	for _, e := range stored.Served {
		served = append(served, e.Path+" "+e.Verdict+": "+e.Reason)
	}
	for _, e := range stored.Discarded {
		discarded = append(discarded, e.Path)
	}
	if !reflect.DeepEqual(served, []string{childDecision + " governs: cache in front", flowSpec + " related: none"}) ||
		!reflect.DeepEqual(discarded, []string{baseDecision, qualitySpec}) {
		t.Errorf("stored served %v, discarded %v", served, discarded)
	}
	if stored.Model != "fake/reviewer-1" || stored.CompletedAt == nil || stored.Session != task.Session || stored.Inputs.Context != "cache uploads" ||
		!reflect.DeepEqual(stored.Inputs.Files, []string{"src/api/upload.go"}) ||
		!reflect.DeepEqual(stored.Inputs.Questions, []string{"where files are stored"}) {
		t.Errorf("stored = %+v", stored)
	}

	granted, err := store.GrantedRecords(repo, task.Session)
	if err != nil || !reflect.DeepEqual(granted, map[string]bool{childDecision: true, flowSpec: true}) {
		t.Errorf("granted = %v, %v; want both records handed over", granted, err)
	}
}

func TestImpactFilesForReview_callsNothingWhenTheFilesNameNoRecord(t *testing.T) {
	repo := governedStore(t)
	reviewer := &fakeReviewer{}

	out, rejected, err := ImpactFilesForReview(git.Runner{}, reviewer, reviewNow, repo, []string{"docs/readme.md"}, ReviewTask{Context: "c", Main: repo})
	if err != nil || rejected != nil {
		t.Fatalf("err = %v, rejected = %v", err, rejected)
	}
	if reviewer.opened != 0 || out.ID != "" || out.Model != "" || len(out.Records) != 0 || out.Records == nil || out.Discarded != 0 {
		t.Errorf("out = %+v, sessions = %d; want an empty list, no id, no session", out, reviewer.opened)
	}
}
