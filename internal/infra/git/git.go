// Package git runs the git binary. It is the only place outside qmd that
// starts a git process, so the code deciding what to ask git never also
// decides how a process is started (docs/ARCHITECTURE.md).
//
// Each function runs `git <args>` with dir as its working directory; an empty
// dir means the current one. Errors are exec's own: a non-zero exit is an
// *exec.ExitError, unchanged.
package git

import "os/exec"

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
