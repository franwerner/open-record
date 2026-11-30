package e2e

// Without --repo, openrecord finds its repository by walking up from the
// working directory to the nearest directory holding .openrecord/, never
// past the git repository's root. See docs/reference/README.md#the-repository.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runFrom runs the binary with dir as its working directory and no --repo
// at all, the way a person or an agent runs it from a shell.
func runFrom(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	command := exec.Command(binary, args...)
	command.Dir = dir
	var stdout, stderr strings.Builder
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("running %v: %v", args, err)
	}
	return code, stdout.String(), stderr.String()
}

func TestRepoIsFoundAboveTheWorkingDirectory(t *testing.T) {
	repo := execFixture(t)
	sub := filepath.Join(repo, "src", "api", "handlers")

	code, stdout, stderr := runFrom(t, sub, "run", "start", "--reason", "from a subdirectory")
	if code != exitOK {
		t.Fatalf("run start from %s exited %d: %s %s", sub, code, stdout, stderr)
	}
	id := decode[runStartOutput](t, stdout).Run.ID
	if _, err := os.Stat(filepath.Join(repo, ".openrecord", "runs", id, "run.json")); err != nil {
		t.Errorf("the run was not written into the repository's own store: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sub, ".openrecord")); err == nil {
		t.Errorf("a store was created in the working directory %s instead of found above it", sub)
	}
}

func TestRepoDiscoveryStopsAtTheGitRoot(t *testing.T) {
	outer := execFixture(t) // a store of its own, above everything below
	before, err := os.ReadFile(filepath.Join(outer, ".openrecord", "components.json"))
	if err != nil {
		t.Fatal(err)
	}
	inner := filepath.Join(outer, "vendor", "other")
	if err := os.MkdirAll(filepath.Join(inner, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", inner, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}

	cwd := filepath.Join(inner, "src")
	code, stdout, stderr := runFrom(t, cwd, "component", "add", "web", "--path", ".", "--title", "Web", "--description", "Another project.")
	if code != exitOK {
		t.Fatalf("component add exited %d: %s %s", code, stdout, stderr)
	}
	after, err := os.ReadFile(filepath.Join(outer, ".openrecord", "components.json"))
	if err != nil || string(after) != string(before) {
		t.Errorf("component add in a separate git repository wrote into the store above it")
	}
	if _, err := os.Stat(filepath.Join(cwd, ".openrecord", "components.json")); err != nil {
		t.Errorf("with no store up to its git root, the working directory should stay the repository: %v", err)
	}
}

func TestExplicitRepoIsUsedAsGiven(t *testing.T) {
	repo := execFixture(t)
	other := t.TempDir()
	code, stdout, stderr := runFrom(t, filepath.Join(repo, "src"), "--repo", other, "run", "start", "--reason", "x")
	if code == exitOK {
		t.Errorf("--repo %s (no store) succeeded from inside another repository; it must not walk anywhere", other)
	}
	if !strings.Contains(stdout+stderr, "components") {
		t.Errorf("output = %s %s, want the missing-store error for %s", stdout, stderr, other)
	}
	if _, err := os.Stat(filepath.Join(repo, ".openrecord", "runs")); err == nil {
		t.Errorf("--repo %s wrote a run into %s, the repository the command ran from", other, repo)
	}
}
