// The `quality` spec type (task 04): a fifth spec
// type for a non-functional attribute of behaviour that already exists —
// one that needs a percentile, a load or a measurement window rather than a
// per-case yes or no — linked to the functional spec it characterizes with
// `qualifies`. The rule itself lives in internal/check/quality.go and
// internal/check/body.go (MEASURE/VERIFIED-IN); this proves `record
// write`/`record edit`/`validate` behave exactly as decided against the
// built binary and a realistic fixture.
package records

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
	"github.com/franwerner/open-record/internal/store"
)

// qualityRejection mirrors anchorsRejection (anchors_test.go): the shape
// writeRejected emits, decoded as raw keys so a present-but-null
// "written"/"edited" and an absent one are told apart.
type qualityRejection struct {
	Path     string            `json:"path"`
	Findings []harness.Finding `json:"findings"`
}

func TestQuality(t *testing.T) {
	repo := harness.Project(t)
	harness.MustRun(t, repo, "level", "add", "specs/quality")

	t.Run("qualifies a whole functional spec -> accepted", func(t *testing.T) {
		body := harness.AnchorsBody(t, "whole-file.md", harness.QualityBody("pre-release — nightly load test in CI"))
		stdout := harness.MustRun(t, repo, "record", "write", "specs/quality/upload-is-fast.md",
			"--title", "Upload is fast", "--description", "p95 under 10s.",
			"--status", "accepted", "--components", "api",
			"--qualifies", "specs/flow/sign-up.md",
			"--body-file", body)
		written := harness.Decode[writeReportWithAnchors](t, stdout)
		if written.Written == nil || *written.Written != "specs/quality/upload-is-fast.md" {
			t.Fatalf("write did not succeed: %s", stdout)
		}
	})

	t.Run("qualifies spec#anchor -> accepted", func(t *testing.T) {
		body := harness.AnchorsBody(t, "anchored.md", harness.QualityBody("pre-release — nightly load test in CI"))
		stdout := harness.MustRun(t, repo, "record", "write", "specs/quality/upload-is-fast-anchored.md",
			"--title", "Upload is fast", "--description", "p95 under 10s.",
			"--status", "accepted", "--components", "api",
			"--qualifies", "specs/lifecycle/order.md#a-paid-order-can-still-be-cancelled-before-picking",
			"--body-file", body)
		written := harness.Decode[writeReportWithAnchors](t, stdout)
		if written.Written == nil {
			t.Fatalf("write did not succeed: %s", stdout)
		}
	})

	t.Run("no qualifies at all, only components -> accepted", func(t *testing.T) {
		body := harness.AnchorsBody(t, "no-qualifies.md", harness.QualityBody("pre-release — nightly load test in CI"))
		stdout := harness.MustRun(t, repo, "record", "write", "specs/quality/availability.md",
			"--title", "Availability", "--description", "99.9% of requests succeed.",
			"--status", "accepted", "--components", "api",
			"--body-file", body)
		written := harness.Decode[writeReportWithAnchors](t, stdout)
		if written.Written == nil {
			t.Fatalf("write did not succeed: %s", stdout)
		}
	})

	t.Run("qualifies a nonexistent spec -> rejected, file not written", func(t *testing.T) {
		target := "specs/quality/missing-target.md"
		body := harness.AnchorsBody(t, "missing-target.md", harness.QualityBody("pre-release — nightly load test in CI"))
		code, stdout, _ := harness.Run(t, repo, "record", "write", target,
			"--title", "t", "--description", "d", "--status", "accepted", "--components", "api",
			"--qualifies", "specs/flow/does-not-exist.md",
			"--body-file", body)
		if code == harness.ExitOK {
			t.Fatalf("qualifies at a nonexistent spec was accepted: %s", stdout)
		}
		rejection := harness.Decode[qualityRejection](t, stdout)
		if codes := harness.FindingCodes(rejection.Findings); !harness.Contains(codes, "qualifies-not-found") {
			t.Errorf("findings = %v, want qualifies-not-found", codes)
		}
		if _, err := os.Stat(filepath.Join(repo, ".openrecord", filepath.FromSlash(target))); err == nil {
			t.Error("file was created despite the rejection")
		}
	})

	t.Run("qualifies a nonexistent anchor -> rejected, file not written", func(t *testing.T) {
		target := "specs/quality/missing-anchor.md"
		body := harness.AnchorsBody(t, "missing-anchor.md", harness.QualityBody("pre-release — nightly load test in CI"))
		code, stdout, _ := harness.Run(t, repo, "record", "write", target,
			"--title", "t", "--description", "d", "--status", "accepted", "--components", "api",
			"--qualifies", "specs/flow/sign-up.md#no-such-scenario",
			"--body-file", body)
		if code == harness.ExitOK {
			t.Fatalf("qualifies at a nonexistent anchor was accepted: %s", stdout)
		}
		rejection := harness.Decode[qualityRejection](t, stdout)
		if codes := harness.FindingCodes(rejection.Findings); !harness.Contains(codes, "qualifies-anchor-not-found") {
			t.Errorf("findings = %v, want qualifies-anchor-not-found", codes)
		}
		if _, err := os.Stat(filepath.Join(repo, ".openrecord", filepath.FromSlash(target))); err == nil {
			t.Error("file was created despite the rejection")
		}
	})

	t.Run("qualifies another quality spec -> rejected", func(t *testing.T) {
		// specs/quality/availability.md already exists from the subtest above.
		target := "specs/quality/quality-on-quality.md"
		body := harness.AnchorsBody(t, "quality-on-quality.md", harness.QualityBody("pre-release — nightly load test in CI"))
		code, stdout, _ := harness.Run(t, repo, "record", "write", target,
			"--title", "t", "--description", "d", "--status", "accepted", "--components", "api",
			"--qualifies", "specs/quality/availability.md",
			"--body-file", body)
		if code == harness.ExitOK {
			t.Fatalf("qualifies pointing at a quality spec was accepted: %s", stdout)
		}
		rejection := harness.Decode[qualityRejection](t, stdout)
		if codes := harness.FindingCodes(rejection.Findings); !harness.Contains(codes, "qualifies-not-functional") {
			t.Errorf("findings = %v, want qualifies-not-functional", codes)
		}
	})

	t.Run("a scenario missing MEASURE -> rejected", func(t *testing.T) {
		body := harness.AnchorsBody(t, "no-measure.md", `## Purpose

x

## Scenarios

### Scenario: No measure here

- **GIVEN** a
- **WHEN** b
- **THEN** c
`)
		code, stdout, _ := harness.Run(t, repo, "record", "write", "specs/quality/no-measure.md",
			"--title", "t", "--description", "d", "--status", "accepted", "--components", "api",
			"--body-file", body)
		if code == harness.ExitOK {
			t.Fatalf("a quality scenario with no MEASURE was accepted: %s", stdout)
		}
		rejection := harness.Decode[qualityRejection](t, stdout)
		if codes := harness.FindingCodes(rejection.Findings); !harness.Contains(codes, "malformed-scenario") {
			t.Errorf("findings = %v, want malformed-scenario", codes)
		}
	})

	t.Run("an unexpected section in a quality spec -> rejected", func(t *testing.T) {
		body := harness.AnchorsBody(t, "extra-section.md", harness.QualityBody("pre-release — nightly load test in CI")+"\n## Main flow\n\n1. x\n")
		code, stdout, _ := harness.Run(t, repo, "record", "write", "specs/quality/extra-section.md",
			"--title", "t", "--description", "d", "--status", "accepted", "--components", "api",
			"--body-file", body)
		if code == harness.ExitOK {
			t.Fatalf("a quality spec with ## Main flow was accepted: %s", stdout)
		}
		rejection := harness.Decode[qualityRejection](t, stdout)
		if codes := harness.FindingCodes(rejection.Findings); !harness.Contains(codes, "unexpected-section") {
			t.Errorf("findings = %v, want unexpected-section", codes)
		}
	})

	t.Run("VERIFIED-IN with an invalid value -> rejected", func(t *testing.T) {
		body := harness.AnchorsBody(t, "bad-verified-in.md", harness.QualityBody("staging — a dashboard"))
		code, stdout, _ := harness.Run(t, repo, "record", "write", "specs/quality/bad-verified-in.md",
			"--title", "t", "--description", "d", "--status", "accepted", "--components", "api",
			"--body-file", body)
		if code == harness.ExitOK {
			t.Fatalf("an out-of-domain VERIFIED-IN value was accepted: %s", stdout)
		}
		rejection := harness.Decode[qualityRejection](t, stdout)
		if codes := harness.FindingCodes(rejection.Findings); !harness.Contains(codes, "verified-in-invalid") {
			t.Errorf("findings = %v, want verified-in-invalid", codes)
		}
	})

	t.Run("VERIFIED-IN inside a non-quality spec -> rejected", func(t *testing.T) {
		body := harness.AnchorsBody(t, "verified-in-elsewhere.md", `## Purpose

x

## Rule

At most 60 per minute.

## Scenarios

### Scenario: over the limit

- **GIVEN** a client
- **WHEN** it exceeds the limit
- **THEN** it gets 429
- **VERIFIED-IN** manual — someone checked
`)
		code, stdout, _ := harness.Run(t, repo, "record", "write", "specs/rule/verified-in-elsewhere.md",
			"--title", "t", "--description", "d", "--status", "accepted", "--components", "api",
			"--body-file", body)
		if code == harness.ExitOK {
			t.Fatalf("VERIFIED-IN on a rule spec was accepted: %s", stdout)
		}
		rejection := harness.Decode[qualityRejection](t, stdout)
		if codes := harness.FindingCodes(rejection.Findings); !harness.Contains(codes, "verified-in-not-quality") {
			t.Errorf("findings = %v, want verified-in-not-quality", codes)
		}
	})

	t.Run("no VERIFIED-IN line -> warning, write still succeeds; adding one clears it", func(t *testing.T) {
		target := "specs/quality/unverified.md"
		unverified := harness.AnchorsBody(t, "unverified.md", harness.QualityBody(""))
		stdout := harness.MustRun(t, repo, "record", "write", target,
			"--title", "t", "--description", "d", "--status", "accepted", "--components", "api",
			"--body-file", unverified)
		written := harness.Decode[writeReportWithAnchors](t, stdout)
		if written.Written == nil {
			t.Fatalf("write did not succeed: %s", stdout)
		}
		report := harness.Decode[harness.WriteReport](t, stdout)
		if !harness.Contains(harness.FindingCodes(report.Warnings), "quality-unverified") {
			t.Errorf("warnings = %+v, want quality-unverified", report.Warnings)
		}

		verified := harness.AnchorsBody(t, "verified.md", harness.QualityBody("manual — someone checked by hand"))
		stdout = harness.MustRun(t, repo, "record", "write", target,
			"--title", "t", "--description", "d", "--status", "accepted", "--components", "api",
			"--body-file", verified)
		report = harness.Decode[harness.WriteReport](t, stdout)
		if harness.Contains(harness.FindingCodes(report.Warnings), "quality-unverified") {
			t.Errorf("warnings = %+v, want quality-unverified cleared", report.Warnings)
		}
	})

	t.Run("validate catches every one of the above on records already on disk", func(t *testing.T) {
		// Planted by hand, the one deliberate exception (same as
		// anchors_test.go's planted duplicate): these are shapes `record
		// write` already refuses to create, so proving `validate` also
		// catches them needs a file placed directly on disk.
		plant := func(t *testing.T, relative, body string) {
			t.Helper()
			full := filepath.Join(repo, ".openrecord", filepath.FromSlash(relative))
			rendered := "---\n" +
				"title: Planted (do not commit)\n" +
				"description: Deliberately broken on disk for a validate check.\n" +
				"status: accepted\n" +
				"components: [api]\n" +
				"body-hash: " + store.BodyHash(body) + "\n" +
				"---\n\n" + body
			if err := os.WriteFile(full, []byte(rendered), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Remove(full) })
		}

		plant(t, "specs/quality/planted-no-measure.md", `## Purpose

x

## Scenarios

### Scenario: no measure

- **GIVEN** a
- **WHEN** b
- **THEN** c
`)
		plant(t, "specs/quality/planted-bad-verified-in.md", harness.QualityBody("staging — a dashboard"))

		_, stdout, _ := harness.Run(t, repo, "validate")
		report := harness.Decode[harness.ValidateReport](t, stdout)

		byPath := map[string][]string{}
		for _, item := range report.Findings {
			byPath[item.Path] = append(byPath[item.Path], item.Code)
		}
		if !harness.Contains(byPath["specs/quality/planted-no-measure.md"], "malformed-scenario") {
			t.Errorf("findings for planted-no-measure.md = %v, want malformed-scenario", byPath["specs/quality/planted-no-measure.md"])
		}
		if !harness.Contains(byPath["specs/quality/planted-bad-verified-in.md"], "verified-in-invalid") {
			t.Errorf("findings for planted-bad-verified-in.md = %v, want verified-in-invalid", byPath["specs/quality/planted-bad-verified-in.md"])
		}
	})

	t.Run("renaming the qualified scenario breaks the qualifies anchor, caught by validate", func(t *testing.T) {
		flowTarget := "specs/flow/rename-source.md"
		flowBody := harness.AnchorsBody(t, "rename-source.md", `## Purpose

@actor:visitor does x

## Main flow

1. x

## Scenarios

### Scenario: Original name

- **GIVEN** a
- **WHEN** b
- **THEN** c
`)
		harness.MustRun(t, repo, "record", "write", flowTarget,
			"--title", "t", "--description", "d", "--status", "accepted", "--components", "api",
			"--initiated-by", "visitor", "--body-file", flowBody)

		qualityTarget := "specs/quality/depends-on-rename.md"
		qualityFile := harness.AnchorsBody(t, "depends-on-rename.md", harness.QualityBody("pre-release — nightly load test in CI"))
		harness.MustRun(t, repo, "record", "write", qualityTarget,
			"--title", "t", "--description", "d", "--status", "accepted", "--components", "api",
			"--qualifies", "specs/flow/rename-source.md#original-name",
			"--body-file", qualityFile)

		// Before the rename, validate is clean of qualifies-anchor-not-found.
		_, stdout, _ := harness.Run(t, repo, "validate")
		before := harness.Decode[harness.ValidateReport](t, stdout)
		for _, item := range before.Findings {
			if item.Path == qualityTarget && item.Code == "qualifies-anchor-not-found" {
				t.Fatalf("qualifies-anchor-not-found reported before the rename: %+v", item)
			}
		}

		renamed := harness.AnchorsBody(t, "renamed.md", `### Scenario: Renamed

- **GIVEN** a
- **WHEN** b
- **THEN** c
`)
		harness.MustRun(t, repo, "record", "edit", flowTarget, "--section", "## Scenarios", "--body-file", renamed)

		_, stdout, _ = harness.Run(t, repo, "validate")
		after := harness.Decode[harness.ValidateReport](t, stdout)
		var found bool
		for _, item := range after.Findings {
			if item.Path == qualityTarget && item.Code == "qualifies-anchor-not-found" {
				found = true
			}
		}
		if !found {
			t.Errorf("validate did not report the broken qualifies anchor on %s: %+v", qualityTarget, after.Findings)
		}
	})
}
