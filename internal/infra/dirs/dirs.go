// Package dirs creates directories on the real file system. It is the
// adapter behind runs' Dirs port (docs/ARCHITECTURE.md): the one directory a
// feature creates outside .openrecord/ is the parent of a run's worktree.
package dirs

import "os"

// Local is the real file system, as a value satisfying runs' Dirs port.
type Local struct{}

// MkdirAll creates dir and every missing parent, mode 0755.
func (Local) MkdirAll(dir string) error { return os.MkdirAll(dir, 0o755) }
