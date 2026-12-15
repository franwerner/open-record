package governance

import (
	"reflect"
	"testing"
	"time"

	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/search"
)

type fixedNow struct{ now time.Time }

func (c fixedNow) Now() time.Time { return c.now }

var reviewNow = fixedNow{time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)}

func TestImpactFilesForReview_handsTheWholeScopeMinusWhatTheFilterDiscards(t *testing.T) {
	repo := governedStore(t)
	filter := &fakeFilter{answers: map[string][]string{childDecision: {`{"discard": [4]}`}}}
	task := ReviewTask{
		Context: "cache uploads", Questions: []string{"where files are stored"}, Main: repo,
		Session: "0f8fad5b-d9cb-469f-a165-70867728950e",
	}

	out, rejected, err := ImpactFilesForReview(git.Runner{}, filter, reviewNow, repo, []string{"src/api/upload.go"}, task)
	if err != nil || rejected != nil {
		t.Fatalf("err = %v, rejected = %v", err, rejected)
	}

	wantRecords := []FilterRecord{
		{Path: childDecision, Title: "t", Description: "cache in front"},
		{Path: baseDecision, Title: "t", Description: "where files live"},
		{Path: flowSpec, Title: "t", Description: "upload a file"},
	}
	if !reflect.DeepEqual(out.Records, wantRecords) {
		t.Errorf("records = %+v, want %+v", out.Records, wantRecords)
	}
	if out.Discarded != 1 || out.Model != "fake/filter-1" || out.ID == "" {
		t.Errorf("discarded %d, model %q, id %q", out.Discarded, out.Model, out.ID)
	}
	if !reflect.DeepEqual(out.Files, map[string][]string{"src/api/upload.go": {"api"}}) {
		t.Errorf("files = %v", out.Files)
	}
	if len(filter.users) != 1 {
		t.Errorf("filter calls = %d, want 1", len(filter.users))
	}

	stored, err := search.Load(repo, out.ID)
	if err != nil {
		t.Fatal(err)
	}
	var served, discarded []string
	for _, e := range stored.Served {
		served = append(served, e.Path)
	}
	for _, e := range stored.Discarded {
		discarded = append(discarded, e.Path)
	}
	if !reflect.DeepEqual(served, []string{childDecision, baseDecision, flowSpec}) || !reflect.DeepEqual(discarded, []string{qualitySpec}) {
		t.Errorf("stored served %v, discarded %v", served, discarded)
	}
	if stored.Model != "fake/filter-1" || stored.Session != task.Session || stored.Inputs.Context != "cache uploads" ||
		!reflect.DeepEqual(stored.Inputs.Files, []string{"src/api/upload.go"}) ||
		!reflect.DeepEqual(stored.Inputs.Questions, []string{"where files are stored"}) {
		t.Errorf("stored = %+v", stored)
	}
}

func TestImpactFilesForReview_callsNothingWhenTheFilesNameNoRecord(t *testing.T) {
	repo := governedStore(t)
	filter := &fakeFilter{}

	out, rejected, err := ImpactFilesForReview(git.Runner{}, filter, reviewNow, repo, []string{"docs/readme.md"}, ReviewTask{Context: "c", Main: repo})
	if err != nil || rejected != nil {
		t.Fatalf("err = %v, rejected = %v", err, rejected)
	}
	if len(filter.users) != 0 || out.ID != "" || out.Model != "" || len(out.Records) != 0 || out.Records == nil || out.Discarded != 0 {
		t.Errorf("out = %+v, calls = %d; want an empty list, no id, no call", out, len(filter.users))
	}
}
