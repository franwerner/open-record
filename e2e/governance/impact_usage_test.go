package governance

import (
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// TestImpactUsageErrors covers --files together with a positional record,
// and --files with no files — both a usage error, never a silent default.
func TestImpactUsageErrors(t *testing.T) {
	repo := impactFilesFixture(t)

	t.Run("a positional record and --files together", func(t *testing.T) {
		code, stdout, stderr := harness.Run(t, repo, "impact", "specs/flow/upload-file.md", "--files", "src/api/handlers/upload.go")
		if code != harness.ExitFailure {
			t.Fatalf("exited %d, want a usage error (stdout: %s, stderr: %s)", code, stdout, stderr)
		}
	})

	t.Run("neither a positional record nor --files", func(t *testing.T) {
		code, stdout, stderr := harness.Run(t, repo, "impact")
		if code != harness.ExitFailure {
			t.Fatalf("exited %d, want a usage error (stdout: %s, stderr: %s)", code, stdout, stderr)
		}
	})

	t.Run("a stray positional after --only in record mode is a usage error, never dropped", func(t *testing.T) {
		code, stdout, stderr := harness.Run(t, repo, "impact", "specs/flow/upload-file.md", "--only", "verified_by", "stray")
		if code != harness.ExitFailure {
			t.Fatalf("exited %d, want a usage error (stdout: %s, stderr: %s)", code, stdout, stderr)
		}
	})

	t.Run("a stray positional after --only in files mode is a usage error, never dropped", func(t *testing.T) {
		code, stdout, stderr := harness.Run(t, repo, "impact", "--files", "src/api/handlers/upload.go", "--only", "specs", "stray")
		if code != harness.ExitFailure {
			t.Fatalf("exited %d, want a usage error (stdout: %s, stderr: %s)", code, stdout, stderr)
		}
	})
}
