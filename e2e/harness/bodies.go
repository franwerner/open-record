package harness

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// AnchorsBody writes content to a temp file and returns its path, the way
// every test here hands a body to `--body-file`.
func AnchorsBody(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// ComplianceSpecBody is a minimal, valid `rule` spec: `## Purpose` and
// `## Scenarios` are every spec's core, and `rule` requires nothing more.
func ComplianceSpecBody() string {
	return `## Purpose

A visitor is rate limited.

## Scenarios

### Scenario: Request is limited

- **GIVEN** a visitor over the limit
- **WHEN** they make another request
- **THEN** it is rejected
`
}

func ImpactDecisionBody() string {
	return "## Context\n\nx\n\n## Decision\n\nx\n\n## Alternatives\n\nx\n\n## Consequences\n\nx\n"
}

func ImpactFlowBody() string {
	return `## Purpose

A @actor:visitor registers for an account.

## Main flow

1. The @actor:visitor submits an email and password.
2. The system creates the account.

## Scenarios

### Scenario: Account is created

- **GIVEN** a @actor:visitor with a free email address
- **WHEN** they submit the sign-up form
- **THEN** the account is created
`
}

func ImpactQualityBody(scenario, verifiedIn string) string {
	body := fmt.Sprintf(`## Purpose

Measuring something about sign-up.

## Scenarios

### Scenario: %s

- **GIVEN** normal load
- **WHEN** a visitor signs up
- **THEN** it holds
- **MEASURE** p95 < 1s
`, scenario)
	if verifiedIn != "" {
		body += "- **VERIFIED-IN** " + verifiedIn + " — nightly report\n"
	}
	return body
}

// QualityBody is a well-formed `quality` spec body: one scenario with
// GIVEN/WHEN/THEN/MEASURE, and the given VERIFIED-IN line appended if not
// empty.
func QualityBody(verifiedIn string) string {
	body := `## Purpose

Uploads stay fast under normal load.

## Scenarios

### Scenario: Upload of a large file

- **GIVEN** operation under normal load
- **WHEN** a 50 MB file is uploaded
- **THEN** the upload completes and is confirmed
- **MEASURE** p95 < 10 seconds
`
	if verifiedIn != "" {
		body += "- **VERIFIED-IN** " + verifiedIn + "\n"
	}
	return body
}
