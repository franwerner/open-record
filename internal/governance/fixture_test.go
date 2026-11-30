package governance

import (
	"os"
	"path"
	"path/filepath"
	"testing"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/store"
)

// The fixture below is a small store written straight through the store
// package: two components, a chain of two decisions, a flow spec they serve,
// a quality spec qualifying the flow, and a check enforcing the later
// decision. Every use-case test reads the same neighbourhood, so a test only
// states what it expects of it.

const (
	baseDecision  = "decisions/api/data/storage.md"
	childDecision = "decisions/api/data/cache.md"
	flowSpec      = "specs/flow/upload.md"
	qualitySpec   = "specs/quality/upload-speed.md"
	enforcingID   = "cache-lint"
)

const decisionBody = "## Context\n\nx\n\n## Decision\n\nx\n\n## Alternatives\n\nx\n\n## Consequences\n\nx\n"

const flowBody = "## Purpose\n\n@actor:visitor uploads a file.\n\n## Main flow\n\n1. @actor:visitor sends the file.\n" +
	"2. The system stores it.\n\n## Branches\n\n- **[2] The file is too large** → 413, nothing is stored.\n\n" +
	"## Scenarios\n\n### Scenario: Upload succeeds\n\n- **GIVEN** a\n- **WHEN** b\n- **THEN** c\n"

const qualityBody = "## Purpose\n\nx\n\n## Scenarios\n\n### Scenario: Large file upload\n\n" +
	"- **GIVEN** a\n- **WHEN** b\n- **THEN** c\n- **MEASURE** p95 < 10s\n- **VERIFIED-IN** pre-release — nightly load test\n"

func governedStore(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()

	components := store.Components{Components: []store.Component{
		{ID: "api", Paths: []string{"src/api"}},
		{ID: "web", Paths: []string{"src/web"}},
	}}
	for _, dir := range []string{"src/api", "src/web"} {
		if err := os.MkdirAll(filepath.Join(repo, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := components.Save(repo); err != nil {
		t.Fatal(err)
	}
	actors := store.Actors{Actors: []store.Actor{{ID: "visitor", Kind: store.ActorHuman, Description: "d"}}}
	if err := actors.Save(repo); err != nil {
		t.Fatal(err)
	}

	for _, level := range []string{"decisions/api", "decisions/api/data", "specs/flow", "specs/quality"} {
		writeFile(t, repo, level+"/"+store.IndexFile, store.RenderIndex(store.Index{Title: level, Description: "d"}))
	}

	writeRecord(t, repo, baseDecision, store.Record{
		Title: "t", Description: "where files live", Status: "accepted", Body: decisionBody,
	})
	writeRecord(t, repo, childDecision, store.Record{
		Title: "t", Description: "cache in front", Status: "accepted", Body: decisionBody,
		Serves: []string{flowSpec}, DependsOn: []string{baseDecision},
	})
	writeRecord(t, repo, flowSpec, store.Record{
		Title: "t", Description: "upload a file", Status: "accepted", Body: flowBody,
		Components: []string{"api"}, InitiatedBy: []string{"visitor"},
	})
	writeRecord(t, repo, qualitySpec, store.Record{
		Title: "t", Description: "uploads are fast", Status: "accepted", Body: qualityBody,
		Components: []string{"web"}, Qualifies: []string{flowSpec},
	})

	checks := store.Checks{Checks: []store.Check{{
		ID: enforcingID, Command: "true", JustifiedBy: baseDecision, Enforces: []string{childDecision},
	}}}
	if err := checks.Save(repo); err != nil {
		t.Fatal(err)
	}

	findings, err := check.Store(repo, store.Coordinate{}, git.Runner{})
	if err != nil {
		t.Fatal(err)
	}
	if finding.HasError(findings) {
		t.Fatalf("the fixture store does not validate: %v", findings)
	}
	return repo
}

func writeRecord(t *testing.T, repo, relative string, record store.Record) {
	t.Helper()
	coordinate, err := store.ParseCoordinate(path.Dir(relative))
	if err != nil {
		t.Fatal(err)
	}
	record.BodyHash = store.BodyHash(record.Body)
	writeFile(t, repo, relative, store.RenderRecord(record, coordinate.Kind))
}

func writeFile(t *testing.T, repo, relative string, content []byte) {
	t.Helper()
	full := filepath.Join(repo, store.Root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, content, 0o644); err != nil {
		t.Fatal(err)
	}
}
