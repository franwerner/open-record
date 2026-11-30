package runs

import (
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

func TestRoadmapPlacesRecordsInWavesAfterWhatTheyDependOn(t *testing.T) {
	repo := runsStore(t)
	d, _ := newDeps()
	openRun(t, repo, "run-1", baseDecision)

	result, err := Roadmap(d, repo, repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Waves) != 2 || len(result.Waves[0]) != 1 || len(result.Waves[1]) != 1 || len(result.Blocked) != 0 {
		t.Fatalf("roadmap = %+v, want storage then cache, nothing blocked", result)
	}
	if first := result.Waves[0][0]; first.Path != baseDecision || first.Run != "run-1" {
		t.Errorf("wave 0 = %+v, want %s held by run-1", first, baseDecision)
	}
	if second := result.Waves[1][0]; second.Path != childDecision || second.Run != "" {
		t.Errorf("wave 1 = %+v, want %s held by no run", second, childDecision)
	}
}

func TestRoadmapBlocksARecordAndWhatDependsOnIt(t *testing.T) {
	repo := runsStore(t)
	blocked := store.Compliance{Events: []store.ComplianceEvent{{
		Event: store.EventBlocked, BodyHash: store.BodyHash(decisionBody), Date: "2026-03-04",
		BlockedBy: []store.ComplianceBlock{{Kind: store.BlockedByMissing, Note: "which engine?"}},
	}}}
	if err := blocked.Save(repo, baseDecision); err != nil {
		t.Fatal(err)
	}
	mustValidate(t, repo)
	d, _ := newDeps()

	result, err := Roadmap(d, repo, repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Waves) != 0 || len(result.Blocked) != 2 {
		t.Fatalf("roadmap = %+v, want no wave and both blocked", result)
	}
	byPath := map[string]store.ComplianceBlock{}
	for _, entry := range result.Blocked {
		byPath[entry.Path] = entry.BlockedBy[0]
	}
	if got := byPath[baseDecision]; got.Kind != store.BlockedByMissing || got.Note != "which engine?" {
		t.Errorf("%s blocked by %+v, want its own missing event", baseDecision, got)
	}
	if got := byPath[childDecision]; got.Kind != "depends" || got.Record != baseDecision {
		t.Errorf("%s blocked by %+v, want depends on %s", childDecision, got, baseDecision)
	}

	_, err = Start(d, StartInput{Repo: repo, Main: repo, Limit: DefaultRunLimit})
	if codeOf(err) != finding.CodeRoadmapEmpty || !strings.Contains(err.Error(), "every record left is blocked (2)") {
		t.Errorf("bare start: err = %v, want roadmap-empty naming two blocked", err)
	}
}

func TestRoadmapRefusesAStoreThatDoesNotValidate(t *testing.T) {
	repo := runsStore(t)
	writeFile(t, repo, "decisions/api/broken.md", []byte("no front matter\n"))
	d, _ := newDeps()

	_, err := Roadmap(d, repo, repo)
	refusal, ok := err.(Refusal)
	if !ok {
		t.Fatalf("err = %v, want a Refusal carrying the findings", err)
	}
	if report, _ := refusal.Report.(map[string]any); report["findings"] == nil {
		t.Errorf("report = %#v, want findings", refusal.Report)
	}
}

func TestBareStartTakesNothingWhenWaveZeroIsHeld(t *testing.T) {
	repo := runsStore(t)
	d, _ := newDeps()
	openRun(t, repo, "run-1", baseDecision)

	_, err := Start(d, StartInput{Repo: repo, Main: repo, Limit: DefaultRunLimit})
	if codeOf(err) != finding.CodeRoadmapEmpty {
		t.Fatalf("err = %v, want roadmap-empty naming the holding run", err)
	}
}
