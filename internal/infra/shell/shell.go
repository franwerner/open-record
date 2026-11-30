// Package shell runs a command line through `sh -c`: the prepare commands a
// workspace declares and the commands a check or sandbox registers. It is the
// only place that starts a shell (docs/ARCHITECTURE.md).
package shell

import "os/exec"

// Run runs command in dir and reports only whether it succeeded. Stdout and
// stderr are left unset, so the child never inherits this process's streams.
func Run(dir, command string) error {
	return build(dir, command).Run()
}

// Combined runs command in dir and returns stdout and stderr interleaved.
func Combined(dir, command string) ([]byte, error) {
	return build(dir, command).CombinedOutput()
}

func build(dir, command string) *exec.Cmd {
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = dir
	return cmd
}

// Runner is this package as a value, for the features that declare a Shell
// port (docs/ARCHITECTURE.md) instead of starting `sh -c` directly.
type Runner struct{}

// Run runs Run.
func (Runner) Run(dir, command string) error { return Run(dir, command) }

// Combined runs Combined.
func (Runner) Combined(dir, command string) ([]byte, error) { return Combined(dir, command) }
