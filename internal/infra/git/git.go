// Package git runs the git binary. It is the only place outside qmd that
// starts a git process, so the code deciding what to ask git never also
// decides how a process is started (docs/ARCHITECTURE.md).
//
// Each function runs `git <args>` with dir as its working directory; an empty
// dir means the current one. Errors are exec's own: a non-zero exit is an
// *exec.ExitError, unchanged.
package git

import (
	"os"
	"os/exec"
	"path/filepath"
)

// Output returns git's stdout. Stderr is captured into the error on failure.
func Output(dir string, args ...string) ([]byte, error) {
	return command(dir, args).Output()
}

// Combined returns stdout and stderr interleaved, as a person would see them.
func Combined(dir string, args ...string) ([]byte, error) {
	return command(dir, args).CombinedOutput()
}

// Run discards every output and reports only whether git succeeded.
func Run(dir string, args ...string) error {
	return command(dir, args).Run()
}

func command(dir string, args []string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	return cmd
}

// IsRepo reports whether dir is a git repository: whether dir/.git exists,
// as a directory or as a worktree's file.
func IsRepo(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// Runner is this package as a value, for the features that declare a Git
// port (docs/ARCHITECTURE.md) instead of calling git directly.
type Runner struct{}

// Output runs Output.
func (Runner) Output(dir string, args ...string) ([]byte, error) { return Output(dir, args...) }

// IsRepo runs IsRepo.
func (Runner) IsRepo(dir string) bool { return IsRepo(dir) }

// Combined runs Combined.
func (Runner) Combined(dir string, args ...string) ([]byte, error) { return Combined(dir, args...) }

// Run runs Run.
func (Runner) Run(dir string, args ...string) error { return Run(dir, args...) }
