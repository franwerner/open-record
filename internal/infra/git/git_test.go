package git

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestOutputRunsGitInDir(t *testing.T) {
	dir := t.TempDir()
	if err := Run(dir, "init", "-q"); err != nil {
		t.Fatalf("git init: %v", err)
	}
	out, err := Output(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		t.Fatalf("rev-parse: %v", err)
	}
	want, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(out)); got != want {
		t.Errorf("toplevel = %q, want %q", got, want)
	}
}

func TestFailureIsExecExitErrorAndCombinedCarriesStderr(t *testing.T) {
	dir := t.TempDir()
	err := Run(dir, "rev-parse", "HEAD")
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatalf("outside a repository, err = %v, want *exec.ExitError", err)
	}
	out, err := Combined(dir, "rev-parse", "HEAD")
	if err == nil || !strings.Contains(string(out), "not a git repository") {
		t.Errorf("Combined = %q, %v; want git's own stderr and an error", out, err)
	}
}
