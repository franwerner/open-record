package governance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

type (
	impactRecordRef struct {
		Path        string `json:"path"`
		Status      string `json:"status"`
		Description string `json:"description"`
	}
	impactActorRef struct {
		ID          string `json:"id"`
		Kind        string `json:"kind"`
		Description string `json:"description"`
	}
	impactDependsOnNode struct {
		Path        string                `json:"path"`
		Status      string                `json:"status"`
		Description string                `json:"description"`
		DependsOn   []impactDependsOnNode `json:"depends_on"`
	}
	impactDependentNode struct {
		Path        string                `json:"path"`
		Status      string                `json:"status"`
		Description string                `json:"description"`
		Dependents  []impactDependentNode `json:"dependents"`
	}
	impactServedByEntry struct {
		Path        string                `json:"path"`
		Status      string                `json:"status"`
		Description string                `json:"description"`
		DependsOn   []impactDependsOnNode `json:"depends_on"`
		Dependents  []impactDependentNode `json:"dependents"`
	}
	impactQualifiedByEntry struct {
		Path         string                        `json:"path"`
		Status       string                        `json:"status"`
		Description  string                        `json:"description"`
		Qualifies    []string                      `json:"qualifies"`
		Verification map[string]impactVerification `json:"verification"`
	}
	impactQualifiesEntry struct {
		Path        string `json:"path"`
		Status      string `json:"status"`
		Description string `json:"description"`
		Anchor      string `json:"anchor"`
	}
	impactCheckRef struct {
		ID      string `json:"id"`
		Command string `json:"command"`
		Needs   string `json:"needs"`
	}
	// impactVerification is one scenario anchor's verification state —
	// `verification`'s value type everywhere it appears, record mode and
	// files mode alike.
	impactVerification struct {
		Checks     []impactCheckRef `json:"checks"`
		Sandboxes  []string         `json:"sandboxes"`
		VerifiedIn string           `json:"verified_in"`
	}
	// impactRejection is the shape `impact` writes when validate found an
	// error: no neighbourhood, just the raw argument and the findings.
	impactRejection struct {
		Record   string            `json:"record"`
		Findings []harness.Finding `json:"findings"`
	}
)

// impactRaw runs `impact`, decodes its stdout into a key→raw-JSON map so a
// test can assert a key is present (even empty) or absent, which a typed
// struct alone cannot tell apart, and returns the exit code alongside it.
func impactRaw(t *testing.T, repo, target string) (int, map[string]json.RawMessage, string) {
	t.Helper()
	code, stdout, stderr := harness.Run(t, repo, "impact", target)
	if code != harness.ExitOK {
		return code, nil, stdout + stderr
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
		t.Fatalf("impact output is not a JSON object: %v\n%s", err, stdout)
	}
	return code, raw, stdout
}

// impactField decodes raw[key] into T, failing the test if the key is
// absent or malformed — for a section the test asserts must be present.
func impactField[T any](t *testing.T, raw map[string]json.RawMessage, key string) T {
	t.Helper()
	var value T
	data, ok := raw[key]
	if !ok {
		t.Fatalf("%q is absent from impact's output, want it present", key)
	}
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatalf("%q does not decode: %v\n%s", key, err, data)
	}
	return value
}

// impactFixture builds, from scratch with `openrecord` commands only, a
// store exercising every section `impact` reports:
//
//   - a depends-on chain four decisions deep (postgres ← pgx ←
//     atlas-migrations ← connection-pool-sizing), so both `depends_on`
//     (queried on the bottom) and `dependents` (queried on the top) are at
//     least three levels deep;
//   - connection-pool-sizing also `serves` the sign-up flow, so
//     `served_by` carries both chains nested inside it;
//   - four quality specs qualifying the sign-up flow, one for each
//     `verification` coverage state: VERIFIED-IN, a check's whole-file
//     `enforces`, a sandbox's `approximates`, and none at all;
//   - a check enforcing the flow itself, needing a sandbox — `verified_by`
//     with `needs`;
//   - a plain source file (not a record, so annotation.Scan reads it)
//     carrying `@record:` annotations whole and anchored.
func impactFixture(t *testing.T) string {
	t.Helper()
	repo := harness.Bare(t)

	harness.MustRun(t, repo, "component", "add", "api", "--path", "src/api",
		"--title", "API", "--description", "The HTTP surface.")
	harness.MustRun(t, repo, "actor", "add", "visitor", "--kind", "human",
		"--description", "A person with no account yet.")

	harness.MustRun(t, repo, "level", "add", "specs/flow")
	harness.MustRun(t, repo, "level", "add", "specs/quality")
	harness.MustRun(t, repo, "level", "add", "decisions/api/data")

	decisionBody := harness.AnchorsBody(t, "decision.md", harness.ImpactDecisionBody())

	harness.MustRun(t, repo, "record", "write", "decisions/api/data/postgres.md",
		"--title", "Postgres is the system of record",
		"--description", "Account data is stored in Postgres.",
		"--status", "accepted", "--body-file", decisionBody)

	harness.MustRun(t, repo, "record", "write", "decisions/api/data/pgx.md",
		"--title", "pgx is the Postgres driver",
		"--description", "Database access goes through pgx, never database/sql.",
		"--status", "accepted", "--depends-on", "decisions/api/data/postgres.md",
		"--body-file", decisionBody)

	harness.MustRun(t, repo, "record", "write", "decisions/api/data/atlas-migrations.md",
		"--title", "Schema changes go through Atlas",
		"--description", "Every schema change is an Atlas migration, applied in order.",
		"--status", "accepted", "--depends-on", "decisions/api/data/pgx.md",
		"--body-file", decisionBody)

	harness.MustRun(t, repo, "record", "write", "specs/flow/sign-up.md",
		"--title", "Sign-up",
		"--description", "A visitor registers with an email and password.",
		"--status", "accepted", "--components", "api", "--initiated-by", "visitor",
		"--body-file", harness.AnchorsBody(t, "sign-up.md", harness.ImpactFlowBody()))

	harness.MustRun(t, repo, "record", "write", "decisions/api/data/connection-pool-sizing.md",
		"--title", "The pool is sized for sign-up's peak",
		"--description", "The connection pool is sized to sign-up's measured peak, not a guess.",
		"--status", "accepted", "--depends-on", "decisions/api/data/atlas-migrations.md",
		"--serves", "specs/flow/sign-up.md",
		"--body-file", decisionBody)

	harness.MustRun(t, repo, "record", "write", "specs/quality/q-verified.md",
		"--title", "Sign-up is fast", "--description", "Sign-up stays fast under load.",
		"--status", "accepted", "--components", "api",
		"--qualifies", "specs/flow/sign-up.md",
		"--body-file", harness.AnchorsBody(t, "q-verified.md", harness.ImpactQualityBody("Fast enough", "pre-release")))

	harness.MustRun(t, repo, "record", "write", "specs/quality/q-checked.md",
		"--title", "Sign-up is deterministically checked", "--description", "A deterministic check covers sign-up.",
		"--status", "accepted", "--components", "api",
		"--qualifies", "specs/flow/sign-up.md#account-is-created",
		"--body-file", harness.AnchorsBody(t, "q-checked.md", harness.ImpactQualityBody("Enforced scenario", "")))

	harness.MustRun(t, repo, "record", "write", "specs/quality/q-sandboxed.md",
		"--title", "Sign-up holds under a local load test", "--description", "A sandbox approximates sign-up under load.",
		"--status", "accepted", "--components", "api",
		"--qualifies", "specs/flow/sign-up.md",
		"--body-file", harness.AnchorsBody(t, "q-sandboxed.md", harness.ImpactQualityBody("Approximated scenario", "")))

	harness.MustRun(t, repo, "record", "write", "specs/quality/q-none.md",
		"--title", "Sign-up stays simple", "--description", "Nothing verifies this yet.",
		"--status", "accepted", "--components", "api",
		"--qualifies", "specs/flow/sign-up.md",
		"--body-file", harness.AnchorsBody(t, "q-none.md", harness.ImpactQualityBody("Not covered yet", "")))

	harness.MustRun(t, repo, "sandbox", "add", "signup-env",
		"--description", "A running API, for the e2e check.",
		"--component", "api", "--start", "docker compose up",
		"--ready-http", "http://localhost:8080/health",
		"--logs-source", "docker compose logs", "--stop", "docker compose down")

	harness.MustRun(t, repo, "sandbox", "add", "perf-sandbox",
		"--description", "A local load test approximating sign-up.",
		"--component", "api", "--start", "docker compose up",
		"--ready-http", "http://localhost:8080/health",
		"--exercise", "k6 run load.js",
		"--approximates", "specs/quality/q-sandboxed.md#approximated-scenario",
		"--logs-source", "docker compose logs", "--stop", "docker compose down")

	harness.MustRun(t, repo, "check", "add", "load-test-check",
		"--command", "k6 run load.js --out json",
		"--justified-by", "decisions/api/data/postgres.md",
		"--enforces", "specs/quality/q-checked.md")

	harness.MustRun(t, repo, "check", "add", "e2e-signup",
		"--command", "go test ./e2e/signup",
		"--justified-by", "decisions/api/data/postgres.md",
		"--enforces", "specs/flow/sign-up.md",
		"--needs", "signup-env")

	// A plain source file, not a record — annotation.Scan excludes every
	// *.md file, so this is the only shape a `@record:` mention can take.
	annotations := "// @record:specs/flow/sign-up.md\n" +
		"// @record:specs/flow/sign-up.md#account-is-created\n"
	if err := os.MkdirAll(filepath.Join(repo, "tests"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "tests", "signup.spec.ts"), []byte(annotations), 0o644); err != nil {
		t.Fatal(err)
	}

	return repo
}

// TestImpactFunctionalSpec is acceptance criterion 1: every section of a
// functional spec resolves to exact values.
func TestImpactFunctionalSpec(t *testing.T) {
	repo := impactFixture(t)
	code, raw, stdout := impactRaw(t, repo, "specs/flow/sign-up.md")
	if code != harness.ExitOK {
		t.Fatalf("impact exited %d: %s", code, stdout)
	}

	record := impactField[impactRecordRef](t, raw, "record")
	if record != (impactRecordRef{
		Path: "specs/flow/sign-up.md", Status: "accepted",
		Description: "A visitor registers with an email and password.",
	}) {
		t.Errorf("record = %+v", record)
	}

	initiatedBy := impactField[[]impactActorRef](t, raw, "initiated_by")
	if len(initiatedBy) != 1 || initiatedBy[0].ID != "visitor" || initiatedBy[0].Kind != "human" {
		t.Errorf("initiated_by = %+v", initiatedBy)
	}

	qualifiedBy := impactField[[]impactQualifiedByEntry](t, raw, "qualified_by")
	byPath := map[string]impactQualifiedByEntry{}
	for _, item := range qualifiedBy {
		byPath[item.Path] = item
	}
	if len(qualifiedBy) != 4 {
		t.Fatalf("qualified_by has %d entries, want 4: %+v", len(qualifiedBy), qualifiedBy)
	}
	if got := byPath["specs/quality/q-verified.md"].Qualifies; len(got) != 0 {
		t.Errorf("q-verified.md qualifies (whole spec) = %v, want empty", got)
	}
	if got := byPath["specs/quality/q-checked.md"].Qualifies; len(got) != 1 || got[0] != "account-is-created" {
		t.Errorf("q-checked.md qualifies = %v, want [account-is-created]", got)
	}

	servedBy := impactField[[]impactServedByEntry](t, raw, "served_by")
	if len(servedBy) != 1 || servedBy[0].Path != "decisions/api/data/connection-pool-sizing.md" {
		t.Fatalf("served_by = %+v", servedBy)
	}
	chain := servedBy[0]
	if len(chain.DependsOn) != 1 || chain.DependsOn[0].Path != "decisions/api/data/atlas-migrations.md" {
		t.Fatalf("served_by[0].depends_on = %+v", chain.DependsOn)
	}
	if len(chain.DependsOn[0].DependsOn) != 1 || chain.DependsOn[0].DependsOn[0].Path != "decisions/api/data/pgx.md" {
		t.Fatalf("served_by[0].depends_on[0].depends_on = %+v", chain.DependsOn[0].DependsOn)
	}
	if len(chain.Dependents) != 0 {
		t.Errorf("connection-pool-sizing.md has no dependents, got %+v", chain.Dependents)
	}

	verifiedBy := impactField[[]impactCheckRef](t, raw, "verified_by")
	if len(verifiedBy) != 1 || verifiedBy[0].ID != "e2e-signup" || verifiedBy[0].Needs != "signup-env" {
		t.Errorf("verified_by = %+v", verifiedBy)
	}

	annotatedIn := impactField[[]string](t, raw, "annotated_in")
	if len(annotatedIn) != 1 {
		t.Errorf("annotated_in = %v, want one mention", annotatedIn)
	}
	scenarios := impactField[map[string][]string](t, raw, "scenarios")
	mentions, ok := scenarios["account-is-created"]
	if !ok {
		t.Errorf("scenarios has no entry for account-is-created: %+v", scenarios)
	} else if len(mentions) != 1 {
		t.Errorf("scenarios[account-is-created] = %v, want one mention", mentions)
	}

	if got := byPath["specs/quality/q-verified.md"].Verification["fast-enough"].VerifiedIn; got != "pre-release" {
		t.Errorf("q-verified.md verification[fast-enough].verified_in = %q, want pre-release", got)
	}
	if got := byPath["specs/quality/q-checked.md"].Verification["enforced-scenario"]; len(got.Checks) != 1 || got.Checks[0].ID != "load-test-check" {
		t.Errorf("q-checked.md verification[enforced-scenario].checks = %+v, want [load-test-check]", got.Checks)
	}
	if got := byPath["specs/quality/q-sandboxed.md"].Verification["approximated-scenario"]; len(got.Sandboxes) != 1 || got.Sandboxes[0] != "perf-sandbox" {
		t.Errorf("q-sandboxed.md verification[approximated-scenario].sandboxes = %v, want [perf-sandbox]", got.Sandboxes)
	}
	if got := byPath["specs/quality/q-none.md"].Verification["not-covered-yet"]; len(got.Checks) != 0 || len(got.Sandboxes) != 0 || got.VerifiedIn != "" {
		t.Errorf("q-none.md verification[not-covered-yet] = %+v, want nothing covering it", got)
	}
}

// TestImpactQualitySpec is acceptance criterion 2: qualifies, served_by,
// verified_by, annotated_in, scenarios, and a quality spec's own
// verification.
func TestImpactQualitySpec(t *testing.T) {
	repo := impactFixture(t)
	code, raw, stdout := impactRaw(t, repo, "specs/quality/q-checked.md")
	if code != harness.ExitOK {
		t.Fatalf("impact exited %d: %s", code, stdout)
	}

	qualifies := impactField[[]impactQualifiesEntry](t, raw, "qualifies")
	if len(qualifies) != 1 || qualifies[0].Path != "specs/flow/sign-up.md" || qualifies[0].Anchor != "account-is-created" {
		t.Errorf("qualifies = %+v", qualifies)
	}

	// q-checked.md is served by nothing in this fixture — present, empty.
	servedBy := impactField[[]impactServedByEntry](t, raw, "served_by")
	if len(servedBy) != 0 {
		t.Errorf("served_by = %+v, want empty", servedBy)
	}

	verifiedBy := impactField[[]impactCheckRef](t, raw, "verified_by")
	if len(verifiedBy) != 1 || verifiedBy[0].ID != "load-test-check" {
		t.Errorf("verified_by = %+v", verifiedBy)
	}

	annotatedIn := impactField[[]string](t, raw, "annotated_in")
	if len(annotatedIn) != 0 {
		t.Errorf("q-checked.md has no annotation naming it, got annotated_in = %v", annotatedIn)
	}

	verification := impactField[map[string]impactVerification](t, raw, "verification")
	if len(verification) != 1 {
		t.Fatalf("verification = %+v, want exactly one anchor", verification)
	}
	entry, ok := verification["enforced-scenario"]
	if !ok {
		t.Fatalf("verification has no entry for enforced-scenario: %+v", verification)
	}
	if len(entry.Checks) != 1 || entry.Checks[0].ID != "load-test-check" {
		t.Errorf("verification[enforced-scenario].checks = %+v", entry.Checks)
	}
}

// TestImpactDecision is acceptance criterion 3: serves, depends_on and
// dependents, the chain at least three levels deep in both directions.
func TestImpactDecision(t *testing.T) {
	repo := impactFixture(t)

	t.Run("depends_on, queried from the bottom of the chain", func(t *testing.T) {
		code, raw, stdout := impactRaw(t, repo, "decisions/api/data/connection-pool-sizing.md")
		if code != harness.ExitOK {
			t.Fatalf("impact exited %d: %s", code, stdout)
		}
		serves := impactField[[]impactRecordRef](t, raw, "serves")
		if len(serves) != 1 || serves[0].Path != "specs/flow/sign-up.md" {
			t.Errorf("serves = %+v", serves)
		}
		dependsOn := impactField[[]impactDependsOnNode](t, raw, "depends_on")
		depth := 0
		node := dependsOnPeek(dependsOn)
		for node != nil {
			depth++
			if len(node.DependsOn) == 0 {
				break
			}
			next := dependsOnPeek(node.DependsOn)
			node = next
		}
		if depth < 3 {
			t.Fatalf("depends_on chain is %d levels deep, want at least 3: %+v", depth, dependsOn)
		}
		if dependsOn[0].Path != "decisions/api/data/atlas-migrations.md" {
			t.Errorf("depends_on[0] = %+v", dependsOn[0])
		}
	})

	t.Run("dependents, queried from the top of the chain", func(t *testing.T) {
		code, raw, stdout := impactRaw(t, repo, "decisions/api/data/postgres.md")
		if code != harness.ExitOK {
			t.Fatalf("impact exited %d: %s", code, stdout)
		}
		dependents := impactField[[]impactDependentNode](t, raw, "dependents")
		depth := 0
		node := dependentPeek(dependents)
		for node != nil {
			depth++
			if len(node.Dependents) == 0 {
				break
			}
			node = dependentPeek(node.Dependents)
		}
		if depth < 3 {
			t.Fatalf("dependents chain is %d levels deep, want at least 3: %+v", depth, dependents)
		}
		if dependents[0].Path != "decisions/api/data/pgx.md" {
			t.Errorf("dependents[0] = %+v", dependents[0])
		}
	})
}

func dependsOnPeek(nodes []impactDependsOnNode) *impactDependsOnNode {
	if len(nodes) == 0 {
		return nil
	}
	return &nodes[0]
}

func dependentPeek(nodes []impactDependentNode) *impactDependentNode {
	if len(nodes) == 0 {
		return nil
	}
	return &nodes[0]
}

// TestImpactOneHop is acceptance criterion 4: every link stops at one hop
// except depends-on — a second-hop link never appears.
func TestImpactOneHop(t *testing.T) {
	repo := impactFixture(t)
	_, raw, _ := impactRaw(t, repo, "specs/flow/sign-up.md")

	// q-verified.md's own served_by (were it served by some decision)
	// would be a second hop from sign-up.md through qualified_by — the
	// qualified_by entry carries no such field at all. `verification` is
	// not a second hop: it is the quality spec's own per-anchor state,
	// deliberately nested here instead of in a section of its own.
	qualifiedBy := impactField[[]json.RawMessage](t, raw, "qualified_by")
	for _, item := range qualifiedBy {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(item, &fields); err != nil {
			t.Fatal(err)
		}
		for _, forbidden := range []string{"served_by", "depends_on", "dependents", "verified_by", "annotated_in", "scenarios"} {
			if _, present := fields[forbidden]; present {
				t.Errorf("qualified_by entry carries %q, a second hop: %s", forbidden, item)
			}
		}
	}

	// served_by's own decision (connection-pool-sizing.md) must not carry
	// a second served_by/qualified_by of its own — served_by only ever
	// expands depends_on/dependents.
	servedBy := impactField[[]json.RawMessage](t, raw, "served_by")
	for _, item := range servedBy {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(item, &fields); err != nil {
			t.Fatal(err)
		}
		for _, forbidden := range []string{"served_by", "qualified_by", "serves", "verified_by"} {
			if _, present := fields[forbidden]; present {
				t.Errorf("served_by entry carries %q, a second hop: %s", forbidden, item)
			}
		}
	}
}

// TestImpactNonApplicableSectionsAreAbsent is acceptance criterion 5.
func TestImpactNonApplicableSectionsAreAbsent(t *testing.T) {
	repo := impactFixture(t)

	t.Run("a decision has no initiated_by, qualified_by, qualifies, scenarios or verification", func(t *testing.T) {
		_, raw, _ := impactRaw(t, repo, "decisions/api/data/postgres.md")
		for _, absent := range []string{"initiated_by", "qualified_by", "qualifies", "scenarios", "verification", "served_by"} {
			if _, present := raw[absent]; present {
				t.Errorf("decision carries %q, which does not apply to a decision", absent)
			}
		}
		for _, present := range []string{"serves", "depends_on", "dependents", "verified_by", "annotated_in"} {
			if _, ok := raw[present]; !ok {
				t.Errorf("decision is missing %q, which does apply to a decision", present)
			}
		}
	})

	t.Run("a quality spec has no initiated_by, serves or dependents/depends_on of its own", func(t *testing.T) {
		_, raw, _ := impactRaw(t, repo, "specs/quality/q-verified.md")
		for _, absent := range []string{"initiated_by", "serves", "depends_on", "dependents"} {
			if _, present := raw[absent]; present {
				t.Errorf("quality spec carries %q, which does not apply to it", absent)
			}
		}
		for _, present := range []string{"qualifies", "served_by", "verified_by", "annotated_in", "scenarios", "verification"} {
			if _, ok := raw[present]; !ok {
				t.Errorf("quality spec is missing %q", present)
			}
		}
	})

	t.Run("a flow spec has initiated_by; a rule-less functional check never serves/depends_on", func(t *testing.T) {
		_, raw, _ := impactRaw(t, repo, "specs/flow/sign-up.md")
		for _, absent := range []string{"serves", "depends_on", "dependents", "qualifies"} {
			if _, present := raw[absent]; present {
				t.Errorf("flow spec carries %q, which does not apply to it", absent)
			}
		}
	})
}

// TestImpactRecordShape is acceptance criterion 6: every listed record
// carries path/status/description; a pending one shows status pending.
func TestImpactRecordShape(t *testing.T) {
	repo := impactFixture(t)

	// A pending decision, depending on the accepted chain's top — never
	// the target of a depends-on itself, which validate would refuse.
	harness.MustRun(t, repo, "record", "write", "decisions/api/data/read-replica.md",
		"--title", "A read replica might help", "--description", "Not decided: whether reads need their own node.",
		"--status", "pending", "--depends-on", "decisions/api/data/postgres.md",
		"--body-file", harness.AnchorsBody(t, "pending.md", harness.ImpactDecisionBody()))

	_, raw, _ := impactRaw(t, repo, "decisions/api/data/postgres.md")
	dependents := impactField[[]impactDependentNode](t, raw, "dependents")
	var pending *impactDependentNode
	for index := range dependents {
		if dependents[index].Path == "decisions/api/data/read-replica.md" {
			pending = &dependents[index]
		}
	}
	if pending == nil {
		t.Fatalf("dependents has no entry for read-replica.md: %+v", dependents)
	}
	if pending.Status != "pending" {
		t.Errorf("read-replica.md status = %q, want pending", pending.Status)
	}
	if pending.Description == "" {
		t.Errorf("read-replica.md description is empty")
	}
}

// TestImpactStoreErrorBlocks is acceptance criterion 7: an error anywhere
// in the store refuses with findings and no neighbourhood, exit 1.
func TestImpactStoreErrorBlocks(t *testing.T) {
	repo := impactFixture(t)

	// Corrupt an unrelated record directly on disk — appending a byte
	// after the body changes what BodyHash computes without touching the
	// stamped value, which check.Record always catches as
	// body-hash-mismatch regardless of what else in the file changed.
	// This is the one way to introduce a store-wide error without going
	// through a command that would itself refuse to write it.
	broken := filepath.Join(repo, ".openrecord", "decisions", "api", "data", "pgx.md")
	raw, err := os.ReadFile(broken)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(broken, append(raw, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := harness.Run(t, repo, "impact", "specs/flow/sign-up.md")
	if code != harness.ExitFailure {
		t.Fatalf("impact exited %d, want %d (stdout: %s, stderr: %s)", code, harness.ExitFailure, stdout, stderr)
	}
	report := harness.Decode[impactRejection](t, stdout)
	if report.Record != "specs/flow/sign-up.md" {
		t.Errorf("report.record = %q, want the requested path", report.Record)
	}
	if !harness.FindingsHaveError(report.Findings) {
		t.Errorf("findings has no error: %+v", report.Findings)
	}

	var raw2 map[string]json.RawMessage
	if err := json.Unmarshal([]byte(stdout), &raw2); err != nil {
		t.Fatal(err)
	}
	for _, section := range []string{"served_by", "qualified_by", "depends_on", "verified_by", "annotated_in", "scenarios", "verification", "initiated_by"} {
		if _, present := raw2[section]; present {
			t.Errorf("a rejected impact carries %q; want no neighbourhood at all", section)
		}
	}
}

// TestImpactWarningsOnlyStillBuildsNeighbourhood is acceptance criterion
// 8: warnings only (quality-unverified, here) still exit 0 with the full
// neighbourhood.
func TestImpactWarningsOnlyStillBuildsNeighbourhood(t *testing.T) {
	repo := impactFixture(t)

	// q-none.md's scenario carries no VERIFIED-IN and nothing covers it —
	// validate reports quality-unverified, a warning, which must not
	// block impact.
	validateCode, validateOut, _ := harness.Run(t, repo, "validate")
	if validateCode != harness.ExitOK {
		t.Fatalf("fixture's own validate exited %d, want 0 (warnings only): %s", validateCode, validateOut)
	}
	report := harness.Decode[harness.ValidateReport](t, validateOut)
	foundWarning := false
	for _, item := range report.Findings {
		if item.Code == "quality-unverified" {
			foundWarning = true
		}
		if item.Severity == "error" {
			t.Fatalf("fixture has an error finding, expected warnings only: %+v", item)
		}
	}
	if !foundWarning {
		t.Fatalf("fixture has no quality-unverified warning, test no longer exercises this path")
	}

	code, raw, stdout := impactRaw(t, repo, "specs/flow/sign-up.md")
	if code != harness.ExitOK {
		t.Fatalf("impact exited %d on a warnings-only store: %s", code, stdout)
	}
	qualifiedBy := impactField[[]impactQualifiedByEntry](t, raw, "qualified_by")
	if len(qualifiedBy) != 4 {
		t.Errorf("qualified_by = %+v, want the full neighbourhood (4 quality specs)", qualifiedBy)
	}
}

// TestImpactNonexistentRecord is acceptance criterion 9: a nonexistent
// record is a usage error, exit 2.
func TestImpactNonexistentRecord(t *testing.T) {
	repo := impactFixture(t)
	code, stdout, stderr := harness.Run(t, repo, "impact", "specs/flow/does-not-exist.md")
	if code != 2 {
		t.Fatalf("impact exited %d, want 2 (stdout: %s, stderr: %s)", code, stdout, stderr)
	}
	var report harness.Finding
	if err := json.Unmarshal([]byte(stderr), &report); err != nil {
		t.Fatalf("stderr is not a finding: %v\n%s", err, stderr)
	}
	if report.Code != "record-not-found" {
		t.Errorf("code = %q, want record-not-found", report.Code)
	}
}

// TestImpactNoChecks is acceptance criterion 10: no checks.json at all
// still exits 0, with verified_by empty.
func TestImpactNoChecks(t *testing.T) {
	repo := harness.Bare(t)
	harness.MustRun(t, repo, "component", "add", "api", "--path", "src/api",
		"--title", "API", "--description", "The HTTP surface.")
	harness.MustRun(t, repo, "level", "add", "decisions/api/data")
	harness.MustRun(t, repo, "record", "write", "decisions/api/data/postgres.md",
		"--title", "Postgres is the system of record",
		"--description", "Account data is stored in Postgres.",
		"--status", "accepted", "--body-file", harness.AnchorsBody(t, "decision.md", harness.ImpactDecisionBody()))

	if _, err := os.Stat(filepath.Join(repo, ".openrecord", "checks.json")); err == nil {
		t.Fatal("checks.json unexpectedly exists")
	}

	code, raw, stdout := impactRaw(t, repo, "decisions/api/data/postgres.md")
	if code != harness.ExitOK {
		t.Fatalf("impact exited %d with no checks.json: %s", code, stdout)
	}
	verifiedBy := impactField[[]impactCheckRef](t, raw, "verified_by")
	if len(verifiedBy) != 0 {
		t.Errorf("verified_by = %+v, want empty with no checks.json", verifiedBy)
	}
}
