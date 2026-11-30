package governance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

type (
	impactFileDecisionRef struct {
		Path        string           `json:"path"`
		Status      string           `json:"status"`
		Description string           `json:"description"`
		VerifiedBy  []impactCheckRef `json:"verified_by"`
		AnnotatedIn []string         `json:"annotated_in"`
	}
	impactFileSpecRef struct {
		Path         string                        `json:"path"`
		Status       string                        `json:"status"`
		Description  string                        `json:"description"`
		Components   []string                      `json:"components"`
		Qualifies    []string                      `json:"qualifies"`
		VerifiedBy   []impactCheckRef              `json:"verified_by"`
		AnnotatedIn  []string                      `json:"annotated_in"`
		Scenarios    map[string][]string           `json:"scenarios"`
		Verification map[string]impactVerification `json:"verification"`
	}
	// impactFilesRejection is the shape `impact --files` writes when
	// validate found an error: no neighbourhood, just the raw arguments and
	// the findings.
	impactFilesRejection struct {
		Files    []string          `json:"files"`
		Findings []harness.Finding `json:"findings"`
	}
)

func impactFilesFlowBody() string {
	return `## Purpose

A @actor:visitor uploads a file through the API and sees it reflected in the web UI.

## Main flow

1. The @actor:visitor selects a file and submits it.
2. The system stores the file and shows it in the UI.

## Scenarios

### Scenario: Upload succeeds

- **GIVEN** a @actor:visitor with a file under the size limit
- **WHEN** they submit it
- **THEN** the file is stored and shown

### Scenario: Format not allowed

- **GIVEN** a @actor:visitor with a file in a disallowed format
- **WHEN** they submit it
- **THEN** the upload is rejected
`
}

// impactFilesFixture builds, from scratch with `openrecord` commands only, a
// store exercising `impact --files`:
//
//   - four components: `root` (declared as ".", so it owns every path),
//     `api` (src/api), `web` (src/web), and `ops` (src/ops, which owns
//     neither file any test here asks about);
//   - one accepted decision under root, one accepted and one pending
//     decision under api, one accepted decision under web;
//   - a flow spec naming api and web, with one scenario annotated by a
//     test file and one left without a test;
//   - a quality spec filed under `ops` — naming none of api/web/root —
//     that qualifies the flow spec, which is exactly what has to pull it
//     into `specs` one hop away even though its own `components` would
//     not; covered by a sandbox's `approximates`.
func impactFilesFixture(t *testing.T) string {
	t.Helper()
	repo := harness.Bare(t)

	harness.MustRun(t, repo, "component", "add", "root", "--path", ".",
		"--title", "Root", "--description", "The whole repository, not owned by any one surface.")
	harness.MustRun(t, repo, "component", "add", "api", "--path", "src/api",
		"--title", "API", "--description", "The HTTP surface.")
	harness.MustRun(t, repo, "component", "add", "web", "--path", "src/web",
		"--title", "Web", "--description", "The browser surface.")
	harness.MustRun(t, repo, "component", "add", "ops", "--path", "src/ops",
		"--title", "Ops", "--description", "Infrastructure, owning neither file this fixture asks about.")
	harness.MustRun(t, repo, "actor", "add", "visitor", "--kind", "human",
		"--description", "A person with no account yet.")

	harness.MustRun(t, repo, "level", "add", "decisions/root/structure")
	harness.MustRun(t, repo, "level", "add", "decisions/api/uploads",
		"--title", "Uploads", "--description", "How the API accepts and stores uploaded files.")
	harness.MustRun(t, repo, "level", "add", "decisions/web/ui",
		"--title", "UI", "--description", "How the web surface presents itself to a visitor.")
	harness.MustRun(t, repo, "level", "add", "specs/flow")
	harness.MustRun(t, repo, "level", "add", "specs/quality")

	decisionBody := harness.ImpactDecisionBody()

	harness.MustRun(t, repo, "record", "write", "decisions/root/structure/go.md",
		"--title", "Go is the implementation language",
		"--description", "The service is written in Go.",
		"--status", "accepted", "--body-file", harness.AnchorsBody(t, "root-decision.md", decisionBody))

	harness.MustRun(t, repo, "record", "write", "decisions/api/uploads/size-limit.md",
		"--title", "Uploads are capped at 50MB",
		"--description", "An upload over 50MB is rejected before it reaches storage.",
		"--status", "accepted", "--body-file", harness.AnchorsBody(t, "size-limit.md", decisionBody))

	harness.MustRun(t, repo, "record", "write", "decisions/api/uploads/virus-scan.md",
		"--title", "Whether uploads need a virus scan",
		"--description", "Not decided: whether an uploaded file is scanned before it is stored.",
		"--status", "pending", "--body-file", harness.AnchorsBody(t, "virus-scan.md", decisionBody))

	harness.MustRun(t, repo, "record", "write", "decisions/web/ui/upload-button.md",
		"--title", "The upload button disables while uploading",
		"--description", "The upload control disables itself for the duration of the request.",
		"--status", "accepted", "--body-file", harness.AnchorsBody(t, "upload-button.md", decisionBody))

	harness.MustRun(t, repo, "record", "write", "specs/flow/upload-file.md",
		"--title", "Upload a file",
		"--description", "A visitor uploads a file through the API and sees it in the web UI.",
		"--status", "accepted", "--components", "api,web", "--initiated-by", "visitor",
		"--body-file", harness.AnchorsBody(t, "upload-file.md", impactFilesFlowBody()))

	harness.MustRun(t, repo, "record", "write", "specs/quality/upload-speed.md",
		"--title", "Uploads are fast",
		"--description", "An upload finishes quickly even near the size limit.",
		"--status", "accepted", "--components", "ops",
		"--qualifies", "specs/flow/upload-file.md",
		"--body-file", harness.AnchorsBody(t, "upload-speed.md", harness.ImpactQualityBody("Upload speed", "")))

	harness.MustRun(t, repo, "sandbox", "add", "upload-sandbox",
		"--description", "A running API, for the load check.",
		"--component", "api", "--start", "docker compose up",
		"--ready-http", "http://localhost:8080/health",
		"--exercise", "k6 run upload.js",
		"--approximates", "specs/quality/upload-speed.md#upload-speed",
		"--logs-source", "docker compose logs", "--stop", "docker compose down")

	harness.MustRun(t, repo, "check", "add", "lint-go",
		"--command", "golangci-lint run {files}",
		"--justified-by", "decisions/root/structure/go.md",
		"--enforces", "decisions/root/structure/go.md")

	harness.MustRun(t, repo, "check", "add", "e2e-upload",
		"--command", "go test ./e2e/upload/...",
		"--justified-by", "decisions/root/structure/go.md",
		"--enforces", "specs/flow/upload-file.md")

	// A plain source file, not a record — annotates one of the flow's two
	// scenarios, leaving the other without a test.
	annotation := "// @record:specs/flow/upload-file.md#upload-succeeds\n"
	if err := os.MkdirAll(filepath.Join(repo, "tests"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "tests", "upload.spec.ts"), []byte(annotation), 0o644); err != nil {
		t.Fatal(err)
	}

	return repo
}

// impactFilesRaw runs `impact --files ...`, decoding its stdout into a
// key→raw-JSON map, the same shape impactRaw gives record mode.
func impactFilesRaw(t *testing.T, repo string, args ...string) (int, map[string]json.RawMessage, string) {
	t.Helper()
	full := append([]string{"impact"}, args...)
	code, stdout, stderr := harness.Run(t, repo, full...)
	if code != harness.ExitOK {
		return code, nil, stdout + stderr
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
		t.Fatalf("impact --files output is not a JSON object: %v\n%s", err, stdout)
	}
	return code, raw, stdout
}

// TestImpactFilesSingleFileComponents is approved test case 1: a single
// file resolves every component containing it (including root), decisions
// group by component, and specs include every spec naming it — plus, one
// hop further, the quality spec that qualifies it despite naming a
// different component itself (approved test case 6).
func TestImpactFilesSingleFileComponents(t *testing.T) {
	repo := impactFilesFixture(t)
	code, raw, stdout := impactFilesRaw(t, repo, "--files", "src/api/handlers/upload.go")
	if code != harness.ExitOK {
		t.Fatalf("impact --files exited %d: %s", code, stdout)
	}

	files := impactField[map[string][]string](t, raw, "files")
	if got := files["src/api/handlers/upload.go"]; len(got) != 2 || got[0] != "api" || got[1] != "root" {
		t.Errorf("files[upload.go] = %v, want [api root]", got)
	}

	decisions := impactField[map[string][]impactFileDecisionRef](t, raw, "decisions")
	if _, ok := decisions["web"]; ok {
		t.Errorf("decisions has a \"web\" key; nothing requested touches web: %+v", decisions["web"])
	}
	if len(decisions["root"]) != 1 || decisions["root"][0].Path != "decisions/root/structure/go.md" {
		t.Errorf("decisions[root] = %+v", decisions["root"])
	}
	api := decisions["api"]
	if len(api) != 2 {
		t.Fatalf("decisions[api] has %d entries, want 2: %+v", len(api), api)
	}
	if api[0].Path != "decisions/api/uploads/size-limit.md" || api[0].Status != "accepted" {
		t.Errorf("decisions[api][0] = %+v", api[0])
	}
	if api[1].Path != "decisions/api/uploads/virus-scan.md" || api[1].Status != "pending" {
		t.Errorf("decisions[api][1] = %+v", api[1])
	}

	specs := impactField[[]impactFileSpecRef](t, raw, "specs")
	byPath := map[string]impactFileSpecRef{}
	for _, item := range specs {
		byPath[item.Path] = item
	}
	if _, ok := byPath["specs/flow/upload-file.md"]; !ok {
		t.Fatalf("specs has no entry for upload-file.md: %+v", specs)
	}
	// The one-hop rule: upload-speed.md names only "ops", not "api" — it is
	// included solely because it qualifies upload-file.md, which is.
	speed, ok := byPath["specs/quality/upload-speed.md"]
	if !ok {
		t.Fatalf("specs has no entry for upload-speed.md, a quality spec qualifying an included spec: %+v", specs)
	}
	if len(speed.Components) != 1 || speed.Components[0] != "ops" {
		t.Errorf("upload-speed.md components = %v, want [ops] — it must not be rewritten to look like it names api", speed.Components)
	}
}

// TestImpactFilesUnionAcrossSameComponent is approved test case 2: several
// files of the same component produce the union, nothing repeated.
func TestImpactFilesUnionAcrossSameComponent(t *testing.T) {
	repo := impactFilesFixture(t)
	code, raw, stdout := impactFilesRaw(t, repo, "--files", "src/api/handlers/upload.go", "--files", "src/api/handlers/download.go")
	if code != harness.ExitOK {
		t.Fatalf("impact --files exited %d: %s", code, stdout)
	}
	decisions := impactField[map[string][]impactFileDecisionRef](t, raw, "decisions")
	if len(decisions["api"]) != 2 {
		t.Errorf("decisions[api] = %+v, want exactly 2 (no duplicates across the two files)", decisions["api"])
	}
	specs := impactField[[]impactFileSpecRef](t, raw, "specs")
	count := 0
	for _, item := range specs {
		if item.Path == "specs/flow/upload-file.md" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("upload-file.md appears %d times in specs, want exactly 1", count)
	}
}

// TestImpactFilesDifferentComponents is approved test case 3: files of
// different components union their decisions, and a spec naming both
// appears exactly once with every component it names.
func TestImpactFilesDifferentComponents(t *testing.T) {
	repo := impactFilesFixture(t)
	code, raw, stdout := impactFilesRaw(t, repo,
		"--files", "src/api/handlers/upload.go", "--files", "src/web/upload/form.tsx")
	if code != harness.ExitOK {
		t.Fatalf("impact --files exited %d: %s", code, stdout)
	}

	decisions := impactField[map[string][]impactFileDecisionRef](t, raw, "decisions")
	for _, id := range []string{"root", "api", "web"} {
		if len(decisions[id]) == 0 {
			t.Errorf("decisions[%s] is empty, want at least one entry", id)
		}
	}
	if len(decisions["root"]) != 1 {
		t.Errorf("decisions[root] = %+v, want exactly one (never repeated)", decisions["root"])
	}

	specs := impactField[[]impactFileSpecRef](t, raw, "specs")
	var flow *impactFileSpecRef
	count := 0
	for index, item := range specs {
		if item.Path == "specs/flow/upload-file.md" {
			count++
			flow = &specs[index]
		}
	}
	if count != 1 {
		t.Fatalf("upload-file.md appears %d times in specs, want exactly 1", count)
	}
	if len(flow.Components) != 2 || flow.Components[0] != "api" || flow.Components[1] != "web" {
		t.Errorf("upload-file.md components = %v, want [api web]", flow.Components)
	}
}

// TestImpactFilesSpaceSeparatedSyntax covers the approved `--files
// <file...>` syntax directly: every non-flag argument after `--files`,
// until the next flag, is its own file — not just the first one, and
// never silently dropped. Both the bare space-separated form and the same
// form followed by another flag (`--only`) must return every file.
func TestImpactFilesSpaceSeparatedSyntax(t *testing.T) {
	repo := impactFilesFixture(t)

	t.Run("--files a b", func(t *testing.T) {
		code, raw, stdout := impactFilesRaw(t, repo,
			"--files", "src/api/handlers/upload.go", "src/web/upload/form.tsx")
		if code != harness.ExitOK {
			t.Fatalf("impact --files exited %d: %s", code, stdout)
		}
		files := impactField[map[string][]string](t, raw, "files")
		if _, ok := files["src/api/handlers/upload.go"]; !ok {
			t.Errorf("files is missing src/api/handlers/upload.go, the first of the two space-separated arguments: %+v", files)
		}
		if _, ok := files["src/web/upload/form.tsx"]; !ok {
			t.Errorf("files is missing src/web/upload/form.tsx, the second of the two space-separated arguments — it must not be silently dropped: %+v", files)
		}
	})

	t.Run("--files a b --only specs", func(t *testing.T) {
		code, raw, stdout := impactFilesRaw(t, repo,
			"--files", "src/api/handlers/upload.go", "src/web/upload/form.tsx", "--only", "specs")
		if code != harness.ExitOK {
			t.Fatalf("impact --files exited %d: %s", code, stdout)
		}
		if _, ok := raw["decisions"]; ok {
			t.Errorf("--only specs left \"decisions\" in, want it trimmed")
		}
		specs := impactField[[]impactFileSpecRef](t, raw, "specs")
		var sawFlow bool
		for _, item := range specs {
			if item.Path == "specs/flow/upload-file.md" {
				sawFlow = true
				if len(item.Components) != 2 || item.Components[0] != "api" || item.Components[1] != "web" {
					t.Errorf("upload-file.md components = %v, want [api web] — both space-separated files must have been resolved", item.Components)
				}
			}
		}
		if !sawFlow {
			t.Errorf("specs has no entry for upload-file.md: %+v", specs)
		}
	})

	t.Run("--files a --files b (repeated) still works", func(t *testing.T) {
		code, raw, stdout := impactFilesRaw(t, repo,
			"--files", "src/api/handlers/upload.go", "--files", "src/web/upload/form.tsx")
		if code != harness.ExitOK {
			t.Fatalf("impact --files exited %d: %s", code, stdout)
		}
		files := impactField[map[string][]string](t, raw, "files")
		if len(files) != 2 {
			t.Errorf("files = %+v, want both repeated --files occurrences resolved", files)
		}
	})

	t.Run("--files a,b (comma-separated) still works", func(t *testing.T) {
		code, raw, stdout := impactFilesRaw(t, repo,
			"--files", "src/api/handlers/upload.go,src/web/upload/form.tsx")
		if code != harness.ExitOK {
			t.Fatalf("impact --files exited %d: %s", code, stdout)
		}
		files := impactField[map[string][]string](t, raw, "files")
		if len(files) != 2 {
			t.Errorf("files = %+v, want both comma-separated entries resolved", files)
		}
	})
}

// TestImpactFilesRecordDetail is approved test case 5: a decision and a
// spec found through --files carry the full unified vocabulary — complete
// verified_by, annotated_in, scenarios (populated and empty), and a
// quality spec's own verification.
func TestImpactFilesRecordDetail(t *testing.T) {
	repo := impactFilesFixture(t)
	_, raw, stdout := impactFilesRaw(t, repo,
		"--files", "src/api/handlers/upload.go", "--files", "src/web/upload/form.tsx")
	if raw == nil {
		t.Fatalf("impact --files failed: %s", stdout)
	}

	decisions := impactField[map[string][]impactFileDecisionRef](t, raw, "decisions")
	root := decisions["root"][0]
	if len(root.VerifiedBy) != 1 || root.VerifiedBy[0].ID != "lint-go" || root.VerifiedBy[0].Command != "golangci-lint run {files}" {
		t.Errorf("root decision verified_by = %+v", root.VerifiedBy)
	}
	if len(root.AnnotatedIn) != 0 {
		t.Errorf("root decision annotated_in = %v, want none", root.AnnotatedIn)
	}

	specs := impactField[[]impactFileSpecRef](t, raw, "specs")
	byPath := map[string]impactFileSpecRef{}
	for _, item := range specs {
		byPath[item.Path] = item
	}

	flow := byPath["specs/flow/upload-file.md"]
	if len(flow.VerifiedBy) != 1 || flow.VerifiedBy[0].ID != "e2e-upload" {
		t.Errorf("upload-file.md verified_by = %+v", flow.VerifiedBy)
	}
	if len(flow.AnnotatedIn) != 0 {
		t.Errorf("upload-file.md annotated_in = %v, want none (the mention is anchored, not whole-record)", flow.AnnotatedIn)
	}
	if mentions := flow.Scenarios["upload-succeeds"]; len(mentions) != 1 {
		t.Errorf("upload-file.md scenarios[upload-succeeds] = %v, want one mention", mentions)
	}
	if mentions, ok := flow.Scenarios["format-not-allowed"]; !ok || len(mentions) != 0 {
		t.Errorf("upload-file.md scenarios[format-not-allowed] = %v, want [] (present, unannotated)", mentions)
	}

	speed := byPath["specs/quality/upload-speed.md"]
	entry, ok := speed.Verification["upload-speed"]
	if !ok {
		t.Fatalf("upload-speed.md verification has no entry for upload-speed: %+v", speed.Verification)
	}
	if len(entry.Checks) != 0 {
		t.Errorf("upload-speed.md verification[upload-speed].checks = %+v, want none", entry.Checks)
	}
	if len(entry.Sandboxes) != 1 || entry.Sandboxes[0] != "upload-sandbox" {
		t.Errorf("upload-speed.md verification[upload-speed].sandboxes = %v, want [upload-sandbox]", entry.Sandboxes)
	}
}

// TestImpactFilesAcceptsNonexistentFile is half of approved test case 4: a
// file that does not exist on disk yet still resolves by path — resolution
// never requires the file to be there.
func TestImpactFilesAcceptsNonexistentFile(t *testing.T) {
	repo := impactFilesFixture(t)
	code, raw, stdout := impactFilesRaw(t, repo, "--files", "src/api/handlers/not-written-yet.go")
	if code != harness.ExitOK {
		t.Fatalf("impact --files exited %d on a nonexistent file: %s", code, stdout)
	}
	files := impactField[map[string][]string](t, raw, "files")
	got := files["src/api/handlers/not-written-yet.go"]
	if len(got) != 2 || got[0] != "api" || got[1] != "root" {
		t.Errorf("files[not-written-yet.go] = %v, want [api root]", got)
	}
}

// TestImpactFilesOutsideEveryComponentIsEmpty is the other half of approved
// test case 4: a file outside every declared component is accepted, with
// an empty owner list, never an error. Uses impactFixture (record mode's
// fixture), which declares only "api" — no root at ".", unlike
// impactFilesFixture — so a path outside src/api truly has no owner.
func TestImpactFilesOutsideEveryComponentIsEmpty(t *testing.T) {
	repo := impactFixture(t)
	code, raw, stdout := impactFilesRaw(t, repo, "--files", "docs/readme.md")
	if code != harness.ExitOK {
		t.Fatalf("impact --files exited %d on a file outside every component: %s", code, stdout)
	}
	files := impactField[map[string][]string](t, raw, "files")
	if got := files["docs/readme.md"]; len(got) != 0 {
		t.Errorf("files[readme.md] = %v, want []", got)
	}
	decisions := impactField[map[string][]impactFileDecisionRef](t, raw, "decisions")
	if len(decisions) != 0 {
		t.Errorf("decisions = %+v, want none", decisions)
	}
	specs := impactField[[]impactFileSpecRef](t, raw, "specs")
	if len(specs) != 0 {
		t.Errorf("specs = %+v, want none", specs)
	}
}

// TestImpactFilesStoreErrorBlocks is approved test case 8 (files mode): an
// error anywhere in the store refuses with findings and no neighbourhood,
// exit 1 — the same gate record mode runs.
func TestImpactFilesStoreErrorBlocks(t *testing.T) {
	repo := impactFilesFixture(t)

	broken := filepath.Join(repo, ".openrecord", "decisions", "api", "uploads", "size-limit.md")
	raw, err := os.ReadFile(broken)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(broken, append(raw, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := harness.Run(t, repo, "impact", "--files", "src/api/handlers/upload.go")
	if code != harness.ExitFailure {
		t.Fatalf("impact --files exited %d, want %d (stdout: %s, stderr: %s)", code, harness.ExitFailure, stdout, stderr)
	}
	report := harness.Decode[impactFilesRejection](t, stdout)
	if len(report.Files) != 1 || report.Files[0] != "src/api/handlers/upload.go" {
		t.Errorf("report.files = %v, want the requested argument", report.Files)
	}
	if !harness.FindingsHaveError(report.Findings) {
		t.Errorf("findings has no error: %+v", report.Findings)
	}

	var raw2 map[string]json.RawMessage
	if err := json.Unmarshal([]byte(stdout), &raw2); err != nil {
		t.Fatal(err)
	}
	for _, section := range []string{"decisions", "specs"} {
		if _, present := raw2[section]; present {
			t.Errorf("a rejected impact --files carries %q; want no neighbourhood at all", section)
		}
	}
}
