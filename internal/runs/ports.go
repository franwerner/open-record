// Package runs is the runs feature (docs/ARCHITECTURE.md): a run's whole
// life cycle — `run start` with its worktree and plan, `run roadmap`, the
// task list and each task's start and done, gaps, `run status`/`list`,
// `run close`/`abandon` — the sessions inside runs, the rule that refuses a
// store write while a task is in progress, and `workspace prepare`. It
// reaches the outside world only through the ports below; cli builds the
// real ones and reads the process environment for it.
package runs

import (
	"time"

	"github.com/franwerner/open-record/internal/verify"
)

// Git runs git: worktree add/remove, branch, rev-parse, status, cat-file,
// show, ls-files and merge-base. Output returns stdout, Combined stdout and
// stderr interleaved, Run only whether git succeeded; IsRepo reports whether
// dir is a git repository at all.
type Git interface {
	IsRepo(dir string) bool
	Output(dir string, args ...string) ([]byte, error)
	Combined(dir string, args ...string) ([]byte, error)
	Run(dir string, args ...string) error
}

// Shell runs a workspace's prepare command through `sh -c` in dir and
// returns what it printed.
type Shell interface {
	Combined(dir, command string) ([]byte, error)
}

// Dirs creates directories outside the store: the parent a run's worktree
// is placed in, next to the main checkout.
type Dirs interface {
	MkdirAll(dir string) error
}

// Clock tells the time a run, a task or a session is stamped with.
type Clock interface {
	Now() time.Time
}

// Deps bundles every port runs' use cases need. Checks are the ports verify
// runs a task's checks with; its Git is always replaced by this Git, so one
// fake answers every git question a use case asks.
type Deps struct {
	Git    Git
	Shell  Shell
	Clock  Clock
	Dirs   Dirs
	Checks verify.Deps
}

// verify is the verify.Deps runs hands to verify.
func (d Deps) verify() verify.Deps {
	deps := d.Checks
	deps.Git = d.Git
	return deps
}

// today is the date every run artifact records, in UTC.
func (d Deps) today() string {
	return d.Clock.Now().UTC().Format("2006-01-02")
}

// Refusal is a use case failing with a report: cli writes Report on stdout
// as JSON and exits non-zero without repeating itself on stderr — a store
// that does not validate, a task's checks that did not pass.
type Refusal struct {
	Report any
}

func (Refusal) Error() string { return "refused with a report on stdout" }
