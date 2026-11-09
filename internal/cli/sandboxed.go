package cli

import (
	"errors"
	"io/fs"
	"syscall"

	"github.com/franwerner/open-record/internal/finding"
)

// explainSandboxedWrite turns a write that failed on a read-only file
// system into what actually happened under `skills --emit ... --guard`:
// Claude Code's sandbox denies writes to .openrecord/, and only a call made
// of `openrecord` commands alone leaves it (docs/cli.md#--guard). An agent
// that chains the binary with anything else — `; echo "exit=$?"`, a pipe,
// a `cd` — stays sandboxed and gets a bare "read-only file system" it
// cannot act on. Any other error is returned unchanged.
func explainSandboxedWrite(err error) error {
	var pathErr *fs.PathError
	if !errors.As(err, &pathErr) || !errors.Is(pathErr.Err, syscall.EROFS) {
		return err
	}
	return Errorf(finding.CodeUsage,
		"cannot write %s: read-only file system. Under openrecord's Claude Code guard this is the sandbox: a "+
			"command leaves it only when every command in the call is `openrecord`. Run the `openrecord` command "+
			"on its own — not chained with `;`, `&&`, `|`, a `cd` or an `echo` — and read its exit code from "+
			"the result instead.", pathErr.Path)
}
