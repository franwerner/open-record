package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Task 21: `run roadmap` — what is left to implement, in waves ordered by the
// relations the store already declares, and a bare `run start` taking its
// next wave. See docs/cli.md#run-roadmap.

type (
	roadmapEntryJSON struct {
		Path string `json:"path"`
		Run  string `json:"run,omitempty"`
	}
	roadmapBlockJSON struct {
		Kind   string `json:"kind"`
		Record string `json:"record,omitempty"`
		Note   string `json:"note,omitempty"`
	}
	roadmapBlockedJSON struct {
		Path      string             `json:"path"`
		BlockedBy []roadmapBlockJSON `json:"blocked_by"`
	}
	roadmapJSON struct {
		Waves   [][]roadmapEntryJSON `json:"waves"`
		Blocked []roadmapBlockedJSON `json:"blocked"`
	}
)

const (
	roadmapBase    = "decisions/api/structure/base.md"
	roadmapChild   = "decisions/api/structure/child.md"
	roadmapLonely  = "decisions/api/structure/lonely.md"
	roadmapUpload  = "specs/rule/upload.md"
	roadmapQuality = "specs/quality/upload-fast.md"
)

// roadmapFixture builds, with `openrecord` commands only, a git repository
// whose store holds one chain over every relation the roadmap follows —
// base ← child (depends-on), child → upload (serves), upload ← upload-fast
// (qualifies) — plus lonely, a decision with no relation at all.
func roadmapFixture(t *testing.T) string {
	t.Helper()
	repo := bare(t)
	if err := os.MkdirAll(filepath.Join(repo, "src", "api", "handlers"), 0o755); err != nil {
		t.Fatal(err)
	}
	mustRun(t, repo, "component", "add", "api", "--path", "src/api",
		"--title", "API", "--description", "The HTTP surface.")
	mustRun(t, repo, "level", "add", "decisions/api/structure")
	mustRun(t, repo, "level", "add", "specs/rule")
	mustRun(t, repo, "level", "add", "specs/quality")

	decisionBody := impactDecisionBody()
	mustRun(t, repo, "record", "write", roadmapUpload,
		"--title", "Upload a file", "--description", "A user uploads a file.",
		"--status", "accepted", "--components", "api", "--body-file", anchorsBody(t, "roadmap-upload.md", complianceSpecBody()))
	mustRun(t, repo, "record", "write", roadmapQuality,
		"--title", "Upload is fast", "--description", "p95 under 10s.",
		"--status", "accepted", "--components", "api", "--qualifies", roadmapUpload,
		"--body-file", anchorsBody(t, "roadmap-quality.md", qualityBody("pre-release — nightly load test in CI")))
	mustRun(t, repo, "record", "write", roadmapBase,
		"--title", "Base", "--description", "A decision everything else leans on.",
		"--status", "accepted", "--body-file", anchorsBody(t, "roadmap-base.md", decisionBody))
	mustRun(t, repo, "record", "write", roadmapChild,
		"--title", "Child", "--description", "Leans on base, serves the upload.",
		"--status", "accepted", "--depends-on", roadmapBase, "--serves", roadmapUpload,
		"--body-file", anchorsBody(t, "roadmap-child.md", decisionBody))
	mustRun(t, repo, "record", "write", roadmapLonely,
		"--title", "Lonely", "--description", "Related to nothing.",
		"--status", "accepted", "--body-file", anchorsBody(t, "roadmap-lonely.md", decisionBody))

	gitCommit(t, repo)
	return repo
}

func roadmapOf(t *testing.T, repo string) roadmapJSON {
	t.Helper()
	return decode[roadmapJSON](t, mustRun(t, repo, "run", "roadmap"))
}

// wavePaths flattens the roadmap's waves to paths only, one string per wave,
// so a whole ordering is compared in one assertion.
func wavePaths(roadmap roadmapJSON) []string {
	waves := []string{}
	for _, wave := range roadmap.Waves {
		var paths []string
		for _, entry := range wave {
			paths = append(paths, entry.Path)
		}
		waves = append(waves, strings.Join(paths, ","))
	}
	return waves
}

func assertWaves(t *testing.T, roadmap roadmapJSON, want ...string) {
	t.Helper()
	if got := wavePaths(roadmap); strings.Join(got, " | ") != strings.Join(want, " | ") {
		t.Errorf("waves =\n  %s\nwant\n  %s", strings.Join(got, " | "), strings.Join(want, " | "))
	}
}

func blockedByPath(roadmap roadmapJSON, path string) (roadmapBlockedJSON, bool) {
	for _, entry := range roadmap.Blocked {
		if entry.Path == path {
			return entry, true
		}
	}
	return roadmapBlockedJSON{}, false
}

func TestRunRoadmapOrdersWavesByRelations(t *testing.T) {
	repo := roadmapFixture(t)
	roadmap := roadmapOf(t, repo)

	assertWaves(t, roadmap,
		roadmapBase+","+roadmapLonely,
		roadmapChild,
		roadmapUpload,
		roadmapQuality)
	if roadmap.Blocked == nil || len(roadmap.Blocked) != 0 {
		t.Errorf("blocked = %#v, want an empty list (not null)", roadmap.Blocked)
	}
}

func TestRunRoadmapEmptyStoreHasNoWaves(t *testing.T) {
	repo := bare(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api",
		"--title", "API", "--description", "The HTTP surface.")
	gitCommit(t, repo)
	roadmap := roadmapOf(t, repo)
	if roadmap.Waves == nil || len(roadmap.Waves) != 0 {
		t.Errorf("waves = %#v, want an empty list (not null)", roadmap.Waves)
	}
}

func TestRunRoadmapSkipsUpToDateAndKeepsOutdated(t *testing.T) {
	repo := roadmapFixture(t)
	mustRun(t, repo, "compliance", "log", roadmapBase, "--event", "adopted", "--verified-with", "audit")

	// base is up to date, so child no longer waits on anything.
	assertWaves(t, roadmapOf(t, repo),
		roadmapChild+","+roadmapLonely,
		roadmapUpload,
		roadmapQuality)

	// Edited after it was logged: outdated, so it is work again.
	mustRun(t, repo, "record", "edit", roadmapBase,
		"--section", "## Consequences", "--body-file", anchorsBody(t, "roadmap-edit.md", "## Consequences\n\nSomething changed.\n"))
	assertWaves(t, roadmapOf(t, repo),
		roadmapBase+","+roadmapLonely,
		roadmapChild,
		roadmapUpload,
		roadmapQuality)
}

func TestRunRoadmapIgnoresPossiblyStale(t *testing.T) {
	repo := roadmapFixture(t)
	mustRun(t, repo, "compliance", "log", roadmapLonely, "--event", "adopted", "--verified-with", "audit")
	gitCommitAll(t, repo, "log lonely")
	// An uncommitted change under api's path: lonely's code moved since.
	if err := os.WriteFile(filepath.Join(repo, "src", "api", "handlers", "new.go"), []byte("package handlers\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	status := decode[complianceStatusJSON](t, mustRun(t, repo, "compliance", "status"))
	if !contains(status.PossiblyStale, roadmapLonely) {
		t.Fatalf("possibly_stale = %v, want %s: the fixture did not produce the case under test", status.PossiblyStale, roadmapLonely)
	}

	assertWaves(t, roadmapOf(t, repo),
		roadmapBase,
		roadmapChild,
		roadmapUpload,
		roadmapQuality)
}

func TestRunRoadmapMovesBlockedAndItsDependentsAside(t *testing.T) {
	repo := roadmapFixture(t)
	mustRun(t, repo, "compliance", "log", roadmapChild, "--event", "blocked", "--blocked-by", "missing:nothing decides the retry policy")
	roadmap := roadmapOf(t, repo)

	// The rest of child's old wave, and of wave 0, carries on.
	assertWaves(t, roadmap, roadmapBase+","+roadmapLonely)

	want := map[string]roadmapBlockJSON{
		roadmapChild:   {Kind: "missing", Note: "nothing decides the retry policy"},
		roadmapUpload:  {Kind: "depends", Record: roadmapChild},
		roadmapQuality: {Kind: "depends", Record: roadmapUpload},
	}
	if len(roadmap.Blocked) != len(want) {
		t.Errorf("blocked = %+v, want exactly %d entries", roadmap.Blocked, len(want))
	}
	for path, block := range want {
		entry, ok := blockedByPath(roadmap, path)
		if !ok {
			t.Errorf("%s is not in blocked: %+v", path, roadmap.Blocked)
			continue
		}
		if len(entry.BlockedBy) != 1 || entry.BlockedBy[0] != block {
			t.Errorf("%s blocked_by = %+v, want [%+v]", path, entry.BlockedBy, block)
		}
	}
}

func TestRunRoadmapLeavesPendingOutAndBlocksItsDependents(t *testing.T) {
	repo := roadmapFixture(t)
	draft := "decisions/api/structure/draft.md"
	export := "specs/rule/export.md"
	mustRun(t, repo, "record", "write", export,
		"--title", "Export a report", "--description", "A user exports a report.",
		"--status", "accepted", "--components", "api", "--body-file", anchorsBody(t, "roadmap-export.md", complianceSpecBody()))
	mustRun(t, repo, "record", "write", draft,
		"--title", "Draft", "--description", "Nobody settled this yet.",
		"--status", "pending", "--serves", export,
		"--body-file", anchorsBody(t, "roadmap-draft.md", impactDecisionBody()))
	roadmap := roadmapOf(t, repo)

	for _, wave := range roadmap.Waves {
		for _, entry := range wave {
			if entry.Path == draft || entry.Path == export {
				t.Errorf("%s is in a wave: %v", entry.Path, wavePaths(roadmap))
			}
		}
	}
	if _, ok := blockedByPath(roadmap, draft); ok {
		t.Errorf("the pending record itself is in blocked: %+v", roadmap.Blocked)
	}
	entry, ok := blockedByPath(roadmap, export)
	if !ok {
		t.Fatalf("%s is not in blocked: %+v", export, roadmap.Blocked)
	}
	if len(entry.BlockedBy) != 1 || entry.BlockedBy[0] != (roadmapBlockJSON{Kind: "pending", Record: draft}) {
		t.Errorf("blocked_by = %+v, want [{pending %s}]", entry.BlockedBy, draft)
	}
	// Nothing else moved.
	assertWaves(t, roadmap,
		roadmapBase+","+roadmapLonely,
		roadmapChild,
		roadmapUpload,
		roadmapQuality)
}

func TestRunRoadmapMarksRecordsInAnOpenRun(t *testing.T) {
	repo := roadmapFixture(t)
	id := decode[runStartOutput](t, mustRun(t, repo, "run", "start", "--scope", roadmapBase)).Run.ID
	roadmap := roadmapOf(t, repo)

	if len(roadmap.Waves) == 0 {
		t.Fatalf("no waves: %+v", roadmap)
	}
	for _, entry := range roadmap.Waves[0] {
		switch entry.Path {
		case roadmapBase:
			if entry.Run != id {
				t.Errorf("%s run = %q, want %q", entry.Path, entry.Run, id)
			}
		default:
			if entry.Run != "" {
				t.Errorf("%s run = %q, want none", entry.Path, entry.Run)
			}
		}
	}

	// Closed runs no longer hold their records.
	mustRun(t, repo, "run", "abandon", id)
	for _, entry := range roadmapOf(t, repo).Waves[0] {
		if entry.Run != "" {
			t.Errorf("%s run = %q after the run was abandoned, want none", entry.Path, entry.Run)
		}
	}
}

func TestRunRoadmapTakesNoArguments(t *testing.T) {
	repo := roadmapFixture(t)
	code, stdout, stderr := run(t, repo, "run", "roadmap", "decisions")
	if code != exitFailure {
		t.Errorf("exit = %d, want %d: %s %s", code, exitFailure, stdout, stderr)
	}
}
