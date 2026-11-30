// Package verify is the verify feature (docs/ARCHITECTURE.md): running the
// checks and sandboxes a store declares (`check run`, `sandbox run`),
// declaring and removing them (`check add/remove`, `sandbox add/edit/remove`),
// reading each record's compliance (`compliance status`), and answering from
// the shipped concerns and verification catalogues (`concerns`,
// `verification`). It reaches the outside world only through the ports
// below; cli builds the real ones.
package verify

import "time"

// Shell runs a command line through `sh -c` in dir and reports only whether
// it succeeded — every check, setup, start, exercise and stop command.
type Shell interface {
	Run(dir, command string) error
}

// Git is what compliance reads from git: whether dir is a repository at all,
// and a git command's stdout.
type Git interface {
	IsRepo(dir string) bool
	Output(dir string, args ...string) ([]byte, error)
}

// HTTP requests url once, giving up after timeout, and returns the response's
// status code — a sandbox's ready.http probe.
type HTTP interface {
	Get(url string, timeout time.Duration) (status int, err error)
}

// Clock tells the time a step started and ended, and waits between ready
// probes.
type Clock interface {
	Now() time.Time
	Sleep(d time.Duration)
}

// Deps bundles every port verify's use cases need.
type Deps struct {
	Shell Shell
	Git   Git
	HTTP  HTTP
	Clock Clock
}

// since is time.Since read off deps' clock.
func (d Deps) since(start time.Time) float64 {
	return d.Clock.Now().Sub(start).Seconds()
}
