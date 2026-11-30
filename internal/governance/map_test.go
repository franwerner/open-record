package governance

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// mapStore builds a small but complete store: two components, one with a
// subgroup, and one spec — the shape every Map test below reads.
func mapStore(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()

	write := func(relative, contents string) {
		t.Helper()
		full := filepath.Join(repo, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	index := func(relative, title, description string) {
		write(relative+"/"+store.IndexFile, "---\ntitle: "+title+"\ndescription: "+description+"\n---\n")
	}

	for _, dir := range []string{"src/api", "src/ui"} {
		if err := os.MkdirAll(filepath.Join(repo, filepath.FromSlash(dir)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	set := store.Components{Components: []store.Component{
		{ID: "api", Paths: []string{"src/api"}},
		{ID: "root", Paths: []string{"."}},
	}}
	if err := set.Save(repo); err != nil {
		t.Fatal(err)
	}

	decisionBody := "## Context\n\nx\n"
	specBody := "## Purpose\n\nx\n"

	index(store.Root+"/decisions/api", "API", "The HTTP surface.")
	index(store.Root+"/decisions/api/security", "Security", "Auth, permissions, limits.")
	index(store.Root+"/decisions/api/security/rate-limits", "Rate limits", "How limits are computed.")
	write(store.Root+"/decisions/api/security/token-identity.md",
		"---\ntitle: Identity travels in a signed token\ndescription: Identity is a signed token, not a session.\nstatus: accepted\nbody-hash: "+store.BodyHash(decisionBody)+"\n---\n\n"+decisionBody)
	write(store.Root+"/decisions/api/security/rate-limits/at-the-gateway.md",
		"---\ntitle: Rate limiting at the gateway\ndescription: Applied at the gateway, not per handler.\nstatus: accepted\nbody-hash: "+store.BodyHash(decisionBody)+"\n---\n\n"+decisionBody)
	index(store.Root+"/decisions/root", "Root", "Tooling and CI.")
	index(store.Root+"/specs/flow", "Flow", "Operations an actor triggers.")
	write(store.Root+"/specs/flow/user-signup.md",
		"---\ntitle: User signup\ndescription: A visitor registers with email and password.\nstatus: accepted\ncomponents: [api]\nbody-hash: "+store.BodyHash(specBody)+"\n---\n\n"+specBody)
	return repo
}

func TestMapListsTheTwoStoresAtTheRoot(t *testing.T) {
	entries, findings, err := Map(mapStore(t), store.Coordinate{})
	if err != nil || len(findings) != 0 {
		t.Fatalf("err = %v, findings = %+v", err, findings)
	}
	if len(entries) != 2 || entries[0].Path != "decisions" || entries[1].Path != "specs" {
		t.Fatalf("root = %+v", entries)
	}
	for _, entry := range entries {
		if entry.Kind != store.EntryGroup || entry.Title == "" || entry.Description == "" {
			t.Errorf("a store is a described group, got %+v", entry)
		}
	}
}

func TestMapListsDeclaredComponentsAndFixedTypes(t *testing.T) {
	repo := mapStore(t)

	entries, _, err := Map(repo, store.Coordinate{Kind: store.Decisions})
	if err != nil {
		t.Fatal(err)
	}
	// `root` is declared and holds no records: it must still be listed, because
	// "nothing filed here yet" and "this surface does not exist" differ.
	if len(entries) != 2 || entries[0].Path != "decisions/api" || entries[1].Path != "decisions/root" {
		t.Errorf("component level = %+v", entries)
	}

	entries, _, err = Map(repo, store.Coordinate{Kind: store.Specs})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(store.SpecTypes) {
		t.Errorf("spec types = %d entries, want %d (all five exist whether or not they are on disk)", len(entries), len(store.SpecTypes))
	}
	// Counting them is not enough: a listing that advertises a level a reader
	// cannot open, or one it cannot decide on, is worse than not listing it.
	for _, entry := range entries {
		if entry.Description == "" {
			t.Errorf("%s is listed with no description; the descent decides on descriptions", entry.Path)
		}
		coordinate, parseErr := store.ParseCoordinate(entry.Path)
		if parseErr != nil {
			t.Errorf("%s is not a coordinate: %v", entry.Path, parseErr)
			continue
		}
		if _, _, openErr := Map(repo, coordinate); openErr != nil {
			t.Errorf("%s is advertised as a group but cannot be opened: %v", entry.Path, openErr)
		}
	}
}

func TestMapMarksGroupsAndRecords(t *testing.T) {
	repo := mapStore(t)
	entries, findings, err := Map(repo, store.Coordinate{Kind: store.Decisions, Segments: []string{"api", "security"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Errorf("clean fixture produced findings: %+v", findings)
	}
	if len(entries) != 2 {
		t.Fatalf("entries = %+v", entries)
	}
	if entries[0].Kind != store.EntryGroup || entries[0].Path != "decisions/api/security/rate-limits" {
		t.Errorf("first entry should be the subgroup, got %+v", entries[0])
	}
	if entries[1].Kind != store.EntryRecord || entries[1].Status != store.Accepted {
		t.Errorf("second entry should be an accepted record, got %+v", entries[1])
	}
	if entries[1].Description == "" {
		t.Error("a record entry must carry its description; it is what a reader decides on")
	}
}

func TestMapRejectsNesting(t *testing.T) {
	repo := mapStore(t)
	deep := filepath.Join(repo, store.Root, "decisions", "api", "security", "rate-limits", "deeper")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	_, findings, err := Map(repo, store.Coordinate{Kind: store.Decisions, Segments: []string{"api", "security", "rate-limits"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) == 0 || findings[0].Code != "unexpected-nesting" {
		t.Errorf("over-deep directory was not reported: %+v", findings)
	}
}

func TestMapListsADeclaredEmptyLevelAndRefusesAnUnknownOne(t *testing.T) {
	repo := mapStore(t)
	entries, _, err := Map(repo, store.Coordinate{Kind: store.Specs, Segments: []string{"rule"}})
	if err != nil || entries == nil || len(entries) != 0 {
		t.Errorf("a declared empty level is an empty listing, got %+v, %v", entries, err)
	}

	_, _, err = Map(repo, store.Coordinate{Kind: store.Decisions, Segments: []string{"nope"}})
	var refused finding.Finding
	if !errors.As(err, &refused) || refused.Code != finding.CodeInvalidCoordinate {
		t.Errorf("an unknown level must be refused as invalid-coordinate, got %v", err)
	}

	// Feeding a record path back in names the record and the level holding it.
	_, _, err = Map(repo, store.Coordinate{Kind: store.Decisions, Segments: []string{"api", "security", "token-identity"}})
	if !errors.As(err, &refused) || refused.Path != "decisions/api/security/token-identity.md" {
		t.Errorf("a record path must point at the record, got %v", err)
	}
}

func TestLookupCoordinateRefusesNoScopeAndABareDecisions(t *testing.T) {
	for _, raw := range []string{"", "   ", "decisions"} {
		_, err := LookupCoordinate("grep", raw)
		var refused finding.Finding
		if !errors.As(err, &refused) || refused.Code != finding.CodeUsage {
			t.Errorf("--for %q: want a usage finding, got %v", raw, err)
		}
	}
	if _, err := LookupCoordinate("search", "nowhere"); err == nil {
		t.Error("an unknown store must be refused")
	}
	for raw, want := range map[string]string{"decisions/api": "decisions/api", "specs": "specs", "specs/flow": "specs/flow"} {
		coordinate, err := LookupCoordinate("grep", raw)
		if err != nil || coordinate.String() != want {
			t.Errorf("--for %q = %v, %v; want %s", raw, coordinate, err, want)
		}
	}
}
