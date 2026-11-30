package governance

import (
	"encoding/json"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// TestImpactOnlyFiltersBothModes is approved test case 7: --only trims
// sections in both modes, the identity key always stays, and a section
// name that is not valid in that mode is a usage error.
func TestImpactOnlyFiltersBothModes(t *testing.T) {
	repo := impactFilesFixture(t)

	t.Run("files mode keeps the identity key and only what was asked", func(t *testing.T) {
		code, raw, stdout := impactFilesRaw(t, repo, "--files", "src/api/handlers/upload.go", "--only", "specs")
		if code != harness.ExitOK {
			t.Fatalf("impact --files exited %d: %s", code, stdout)
		}
		if _, ok := raw["files"]; !ok {
			t.Errorf("the identity key \"files\" is absent even though --only did not name it")
		}
		if _, ok := raw["specs"]; !ok {
			t.Errorf("--only specs dropped \"specs\" itself")
		}
		if _, ok := raw["decisions"]; ok {
			t.Errorf("--only specs left \"decisions\" in, want it trimmed")
		}
	})

	t.Run("files mode rejects a section that does not exist in files mode", func(t *testing.T) {
		code, stdout, stderr := harness.Run(t, repo, "impact", "--files", "src/api/handlers/upload.go", "--only", "qualified_by")
		if code != harness.ExitFailure {
			t.Fatalf("impact --files --only qualified_by exited %d, want a usage error (stdout: %s, stderr: %s)", code, stdout, stderr)
		}
	})

	record := "specs/flow/upload-file.md"
	t.Run("record mode keeps the identity key and only what was asked", func(t *testing.T) {
		code, raw, stdout := impactRaw(t, repo, record)
		if code != harness.ExitOK {
			t.Fatalf("impact exited %d: %s", code, stdout)
		}
		_ = raw
		code, stdout2, stderr2 := harness.Run(t, repo, "impact", record, "--only", "verified_by")
		if code != harness.ExitOK {
			t.Fatalf("impact --only verified_by exited %d: %s %s", code, stdout2, stderr2)
		}
		var trimmed map[string]json.RawMessage
		if err := json.Unmarshal([]byte(stdout2), &trimmed); err != nil {
			t.Fatal(err)
		}
		if _, ok := trimmed["record"]; !ok {
			t.Errorf("the identity key \"record\" is absent even though --only did not name it")
		}
		if _, ok := trimmed["verified_by"]; !ok {
			t.Errorf("--only verified_by dropped \"verified_by\" itself")
		}
		if _, ok := trimmed["qualified_by"]; ok {
			t.Errorf("--only verified_by left \"qualified_by\" in, want it trimmed")
		}
	})

	t.Run("record mode rejects a section that does not exist in record mode", func(t *testing.T) {
		code, stdout, stderr := harness.Run(t, repo, "impact", record, "--only", "specs")
		if code != harness.ExitFailure {
			t.Fatalf("impact --only specs exited %d, want a usage error (stdout: %s, stderr: %s)", code, stdout, stderr)
		}
	})
}
