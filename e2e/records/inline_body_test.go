package records

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

func TestRecordWriteAndEditTakeTheBodyInline(t *testing.T) {
	repo := harness.ExecFixture(t)
	harness.MustRun(t, repo, "record", "write", "decisions/api/structure/inline.md",
		"--title", "Inline", "--description", "Written with --body.", "--status", "accepted",
		"--body", harness.ImpactDecisionBody())
	raw, err := os.ReadFile(filepath.Join(repo, ".openrecord", "decisions", "api", "structure", "inline.md"))
	if err != nil || !strings.Contains(string(raw), "## Decision") {
		t.Fatalf("record write --body did not write the body: %v\n%s", err, raw)
	}

	harness.MustRun(t, repo, "record", "edit", "decisions/api/structure/inline.md",
		"--section", "## Context", "--body", "Changed inline.\n")
	raw, _ = os.ReadFile(filepath.Join(repo, ".openrecord", "decisions", "api", "structure", "inline.md"))
	if !strings.Contains(string(raw), "Changed inline.") {
		t.Errorf("record edit --section --body did not replace the section:\n%s", raw)
	}

	code, _, stderr := harness.Run(t, repo, "record", "write", "decisions/api/structure/both.md",
		"--title", "Both", "--description", "d", "--status", "accepted",
		"--body", "x", "--body-file", harness.WriteFile(t, "y"))
	if code == harness.ExitOK || !strings.Contains(stderr, "--body") {
		t.Errorf("--body with --body-file: exit %d, %s; want a usage error", code, stderr)
	}
}
