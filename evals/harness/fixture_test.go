package harness_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
)

func write(t *testing.T, path, text string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

// A fixture's files/ tree is copied into the built project as is, modes kept, and a fixture with no records/
// builds. openrecord is a stand-in that accepts every command: what is tested is fixture.py's copy.
func TestAFixtureCopiesItsFilesWithTheirModesAndNeedsNoRecords(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("no python3")
	}
	dir := t.TempDir()
	fixtures := filepath.Join(dir, "fixtures")
	write(t, filepath.Join(fixtures, "tiny", "project.json"), `{"name": "tiny", "components": [{"id": "api", "path": "src/api", "title": "API", "description": "d"}]}`, 0o644)
	write(t, filepath.Join(fixtures, "tiny", "files", "scripts", "check.sh"), "#!/bin/sh\nexit 0\n", 0o755)
	write(t, filepath.Join(fixtures, "tiny", "files", "src", "api", "upload.go"), "package api\n", 0o640)
	fake := filepath.Join(dir, "openrecord")
	write(t, fake, "#!/bin/sh\necho '{}'\n", 0o755)
	into := filepath.Join(dir, "project")
	build := exec.Command("python3", filepath.Join(harness.Evals(), "harness", "fixture.py"), "build", "tiny", "--into", into, "--openrecord", fake) //nolint:gosec // G204: the repository's fixture builder
	build.Env = append(os.Environ(), "EVALS_FIXTURES="+fixtures)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for file, mode := range map[string]os.FileMode{"scripts/check.sh": 0o755, "src/api/upload.go": 0o640, "src/api/.keep": 0o644} {
		info, err := os.Stat(filepath.Join(into, filepath.FromSlash(file)))
		if err != nil {
			t.Errorf("%s: %v", file, err)
			continue
		}
		if file != "src/api/.keep" && info.Mode().Perm() != mode {
			t.Errorf("%s: mode %v, want %v", file, info.Mode().Perm(), mode)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(into, "scripts", "check.sh")); string(b) != "#!/bin/sh\nexit 0\n" { //nolint:gosec // G304: the project just built
		t.Errorf("%q", b)
	}
}
