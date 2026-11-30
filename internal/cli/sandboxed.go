package cli

import (
	"errors"
	"io/fs"
	"strings"
	"syscall"

	"github.com/franwerner/open-record/internal/finding"
)

// sandboxAdvice is what a write blocked by the guard's sandbox means, and
// what to do instead.
const sandboxAdvice = "Under openrecord's Claude Code guard this is the sandbox: a command leaves it only when " +
	"every command in the call is `openrecord`. Run the `openrecord` command on its own — not chained with `;`, " +
	"`&&`, `|`, a `cd`, a `cat` or an `echo` — and read its exit code from the result instead."

// explainSandboxedWrite turns a write that failed on a read-only file
// system into what actually happened under `openrecord protect`:
// Claude Code's sandbox denies writes to .openrecord/, and only a call made
// of `openrecord` commands alone leaves it (docs/reference/cli-claude-code.md#protect). An agent
// that chains the binary with anything else — `; echo "exit=$?"`, a pipe,
// a `cd` — stays sandboxed and gets a bare "read-only file system" it
// cannot act on. The OS error arrives either as is, or already wrapped in
// a command's own finding (most store writers report "write <file>: ..."),
// so both are recognized. Any other error is returned unchanged.
func explainSandboxedWrite(err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) && errors.Is(pathErr.Err, syscall.EROFS) {
		return Errorf(finding.CodeUsage, "cannot write %s: read-only file system. %s", pathErr.Path, sandboxAdvice)
	}
	var item finding.Finding
	if errors.As(err, &item) && strings.Contains(item.Message, syscall.EROFS.Error()) &&
		!strings.Contains(item.Message, sandboxAdvice) {
		item.Message += ". " + sandboxAdvice
		return item
	}
	return err
}
