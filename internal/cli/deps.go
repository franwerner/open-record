package cli

import (
	"github.com/franwerner/open-record/internal/infra/clock"
	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/infra/httpprobe"
	"github.com/franwerner/open-record/internal/infra/shell"
	"github.com/franwerner/open-record/internal/verify"
)

// verifyDeps wires the verify feature's ports to the real adapters: `sh -c`,
// git, an HTTP probe and the wall clock. Every verify use case cli calls
// receives these.
func verifyDeps() verify.Deps {
	return verify.Deps{Shell: shell.Runner{}, Git: git.Runner{}, HTTP: httpprobe.Client{}, Clock: clock.System{}}
}
