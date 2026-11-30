// Package claudeconfig reads and writes Claude Code settings files — the
// project's .claude/settings.json and the user's own settings.json — the only
// files outside .openrecord/ the guard feature writes. It is the adapter
// behind guard's ClaudeConfig port (docs/ARCHITECTURE.md): it does exactly
// what it is asked, and every rule about what goes into a settings file stays
// in internal/guard.
package claudeconfig

import "os"

// Files is the real file system, as a value satisfying guard's ClaudeConfig
// port. Errors are the os package's own, unwrapped: a missing file reads as
// an error matching fs.ErrNotExist.
type Files struct{}

// ReadFile returns the file's bytes.
func (Files) ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }

// MkdirAll creates dir and every missing parent, mode 0755.
func (Files) MkdirAll(dir string) error { return os.MkdirAll(dir, 0o755) }

// WriteFile replaces the file's contents, creating it with mode 0644.
func (Files) WriteFile(path string, data []byte) error { return os.WriteFile(path, data, 0o644) }
