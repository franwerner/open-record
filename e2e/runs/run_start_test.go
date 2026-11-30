package runs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// --- 1: `run start` creates runs/<id>/, hashes, a .gitignore; a
//        nonexistent scope path or a broken store refuses, nothing
//        written. ---

func TestRunStartCreatesPlanForAGroup(t *testing.T) {
	repo := harness.ExecFixture(t)

	code, stdout, stderr := harness.Run(t, repo, "run", "start", "--scope", "decisions/api/structure")
	if code != harness.ExitOK {
		t.Fatalf("run start exited %d: %s %s", code, stdout, stderr)
	}
	out := harness.Decode[harness.RunStartOutput](t, stdout)

	if out.Run.ID == "" || out.Run.State != "open" || out.Run.Created == "" {
		t.Errorf("run = %+v, want a non-empty id, state open, a created date", out.Run)
	}
	if out.Run.Commit == "" {
		t.Errorf("run.commit is empty in a git repository")
	}
	if len(out.Run.Scope) != 1 || out.Run.Scope[0] != "decisions/api/structure" {
		t.Errorf("run.scope = %v, want exactly what was requested", out.Run.Scope)
	}

	var paths []string
	for _, record := range out.Plan.Records {
		paths = append(paths, record.Path)
	}
	sort.Strings(paths)
	want := []string{"decisions/api/structure/decision-a.md", "decisions/api/structure/decision-b.md"}
	if strings.Join(paths, ",") != strings.Join(want, ",") {
		t.Errorf("plan.records paths = %v, want %v", paths, want)
	}

	runDir := filepath.Join(repo, ".openrecord", "runs", out.Run.ID)
	for _, name := range []string{"run.json", "plan.json"} {
		raw, err := os.ReadFile(filepath.Join(runDir, name))
		if err != nil {
			t.Fatalf("reading %s: %v", name, err)
		}
		var decoded map[string]any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("%s is not valid JSON: %v", name, err)
		}
		if decoded["hash"] == nil || decoded["hash"] == "" {
			t.Errorf("%s has no hash", name)
		}
	}

	if _, err := os.Stat(filepath.Join(repo, ".openrecord", "runs", ".gitignore")); err != nil {
		t.Errorf("runs/.gitignore was not created: %v", err)
	}
	if status := harness.GitStatusPorcelain(t, repo); strings.Contains(status, "runs/") {
		t.Errorf("git status mentions runs/, so it is not ignored:\n%s", status)
	}
}

func TestRunStartCreatesPlanForARecord(t *testing.T) {
	repo := harness.ExecFixture(t)
	code, stdout, stderr := harness.Run(t, repo, "run", "start", "--scope", "decisions/api/structure/decision-a.md")
	if code != harness.ExitOK {
		t.Fatalf("run start exited %d: %s %s", code, stdout, stderr)
	}
	out := harness.Decode[harness.RunStartOutput](t, stdout)
	if len(out.Plan.Records) != 1 || out.Plan.Records[0].Path != "decisions/api/structure/decision-a.md" {
		t.Errorf("plan.records = %+v, want exactly decision-a", out.Plan.Records)
	}
}

func TestRunStartNonexistentScopeRefusesAndWritesNothing(t *testing.T) {
	repo := harness.ExecFixture(t)
	code, stdout, stderr := harness.Run(t, repo, "run", "start", "--scope", "decisions/api/structure/does-not-exist.md")
	if code == harness.ExitOK {
		t.Fatalf("run start with a nonexistent scope exited 0: %s", stdout)
	}
	if code != harness.ExitFailure {
		t.Errorf("run start with a bad scope exited %d, want %d (usage): %s %s", code, harness.ExitFailure, stdout, stderr)
	}
	runsDir := filepath.Join(repo, ".openrecord", "runs")
	if entries, err := os.ReadDir(runsDir); err == nil && len(entries) > 0 {
		t.Errorf("runs/ has entries after a refused `run start`: %v", entries)
	}
}

func TestRunStartRefusesOverABrokenStore(t *testing.T) {
	repo := harness.ExecFixture(t)
	// Break the store the same way other validate-first commands are
	// proved against: an undeclared component on a spec.
	components := filepath.Join(repo, ".openrecord", "components.json")
	raw, err := os.ReadFile(components)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(components, []byte(strings.Replace(string(raw), `"id": "api"`, `"id": "renamed"`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := harness.Run(t, repo, "run", "start", "--scope", "specs/rule")
	if code == harness.ExitOK {
		t.Fatalf("run start over a broken store exited 0: %s", stdout)
	}
	report := harness.Decode[map[string]any](t, stdout)
	if _, ok := report["findings"]; !ok {
		t.Errorf("stdout has no findings: %s %s", stdout, stderr)
	}
	runsDir := filepath.Join(repo, ".openrecord", "runs")
	if _, err := os.Stat(runsDir); err == nil {
		t.Errorf("runs/ was created over a broken store")
	}
}

// --- 2: plan compliance/possibly_stale, and outside_scope keeping an
//        outdated dependency while excluding an up-to-date one. ---

func TestRunStartPlanOutsideScope(t *testing.T) {
	repo := harness.Bare(t)
	if err := os.MkdirAll(filepath.Join(repo, "src", "api"), 0o755); err != nil {
		t.Fatal(err)
	}
	harness.MustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")
	harness.MustRun(t, repo, "level", "add", "decisions/api/structure")
	harness.MustRun(t, repo, "level", "add", "specs/rule")

	body := harness.ImpactDecisionBody()
	harness.MustRun(t, repo, "record", "write", "decisions/api/structure/depended-on.md",
		"--title", "Depended on", "--description", "d", "--status", "accepted",
		"--body-file", harness.AnchorsBody(t, "osa-dep.md", body))

	harness.MustRun(t, repo, "record", "write", "specs/rule/checkout.md",
		"--title", "Checkout", "--description", "d", "--status", "accepted", "--components", "api",
		"--body-file", harness.AnchorsBody(t, "osa-checkout.md", harness.ComplianceSpecBody()))

	harness.MustRun(t, repo, "record", "write", "decisions/api/structure/serving.md",
		"--title", "Serving", "--description", "d", "--status", "accepted",
		"--depends-on", "decisions/api/structure/depended-on.md",
		"--serves", "specs/rule/checkout.md",
		"--body-file", harness.AnchorsBody(t, "osa-serving.md", body))

	harness.GitCommit(t, repo)

	// decision-a (serving) is up to date; depended-on is unknown (never
	// logged) — outside_scope must include depended-on and exclude
	// serving.
	harness.AdoptViaRun(t, repo, "decisions/api/structure/serving.md")

	code, stdout, stderr := harness.Run(t, repo, "run", "start", "--scope", "specs/rule/checkout.md")
	if code != harness.ExitOK {
		t.Fatalf("run start exited %d: %s %s", code, stdout, stderr)
	}
	out := harness.Decode[harness.RunStartOutput](t, stdout)

	record, ok := planRecordByPath(out.Plan, "specs/rule/checkout.md")
	if !ok || record.Status != "accepted" {
		t.Errorf("plan.records does not carry checkout.md with its status: %+v", out.Plan.Records)
	}

	if _, excluded := outsideScopeByPath(out.Plan, "decisions/api/structure/serving.md"); excluded {
		t.Errorf("outside_scope includes serving.md, which is up_to_date and should be excluded")
	}
	dependedOn, included := outsideScopeByPath(out.Plan, "decisions/api/structure/depended-on.md")
	if !included {
		t.Fatalf("outside_scope is missing depended-on.md, which is unknown (not up to date): %+v", out.Plan.OutsideScope)
	}
	if dependedOn.Compliance != "unknown" {
		t.Errorf("depended-on.md compliance = %q, want unknown", dependedOn.Compliance)
	}
	found := false
	for _, needs := range dependedOn.NeededBy {
		if needs == "specs/rule/checkout.md" {
			found = true
		}
	}
	if !found {
		t.Errorf("depended-on.md needed_by = %v, want it to name checkout.md", dependedOn.NeededBy)
	}
}

// --- 3: `--scope` union of a group plus two loose records, one already
//        inside the group — deduplicated. ---

func TestRunStartScopeUnionDeduplicates(t *testing.T) {
	repo := harness.ExecFixture(t)
	code, stdout, stderr := harness.Run(t, repo, "run", "start", "--scope",
		"decisions/api/structure", "specs/rule/upload.md", "decisions/api/structure/decision-a.md")
	if code != harness.ExitOK {
		t.Fatalf("run start exited %d: %s %s", code, stdout, stderr)
	}
	out := harness.Decode[harness.RunStartOutput](t, stdout)

	var paths []string
	for _, record := range out.Plan.Records {
		paths = append(paths, record.Path)
	}
	sort.Strings(paths)
	want := []string{"decisions/api/structure/decision-a.md", "decisions/api/structure/decision-b.md", "specs/rule/upload.md"}
	if strings.Join(paths, ",") != strings.Join(want, ",") {
		t.Errorf("plan.records paths = %v, want %v (no duplicate of decision-a)", paths, want)
	}
}
