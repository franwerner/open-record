package cli

import (
	"os"

	"github.com/franwerner/open-record/internal/guard"
	"github.com/franwerner/open-record/internal/infra/claudeconfig"
	"github.com/franwerner/open-record/internal/infra/clock"
	"github.com/franwerner/open-record/internal/infra/dirs"
	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/infra/httpprobe"
	"github.com/franwerner/open-record/internal/infra/shell"
	"github.com/franwerner/open-record/internal/runs"
	"github.com/franwerner/open-record/internal/verify"
)

// verifyDeps wires the verify feature's ports to the real adapters: `sh -c`,
// git, an HTTP probe and the wall clock. Every verify use case cli calls
// receives these.
func verifyDeps() verify.Deps {
	return verify.Deps{Shell: shell.Runner{}, Git: git.Runner{}, HTTP: httpprobe.Client{}, Clock: clock.System{}}
}

// runsDeps wires the runs feature's ports: git, `sh -c` for a workspace's
// prepare commands, the wall clock, and verify's own for a task's checks.
func runsDeps() runs.Deps {
	return runs.Deps{Git: git.Runner{}, Shell: shell.Runner{}, Clock: clock.System{}, Dirs: dirs.Local{}, Checks: verifyDeps()}
}

// guardDeps wires the guard feature's ports: runs' own, and the Claude Code
// settings files on disk.
func guardDeps() guard.Deps {
	return guard.Deps{Runs: runsDeps(), Config: claudeconfig.Files{}}
}

// sessionEnv is CLAUDE_CODE_SESSION_ID, the session Claude Code sets in
// every Bash and hook subprocess — read here, from the process, never from
// `.openrecord/.env` (Env.Vars), which a project file could steer.
func sessionEnv() string {
	return os.Getenv("CLAUDE_CODE_SESSION_ID")
}

// mainCheckout is runs.MainCheckout over the real git: the main checkout of
// the repository repo belongs to, where the ignored half of .openrecord/
// lives.
func mainCheckout(repo string) string {
	return runs.MainCheckout(git.Runner{}, repo)
}
