package guard

import (
	"errors"
	"io/fs"
	"path/filepath"
	"time"

	"github.com/franwerner/open-record/internal/infra/dirs"
	"github.com/franwerner/open-record/internal/runs"
)

// fakeConfig is ClaudeConfig in memory: files by path, and every directory
// it was asked to create.
type fakeConfig struct {
	files map[string][]byte
	dirs  map[string]bool
	// failWrite makes every WriteFile fail.
	failWrite bool
}

func newFakeConfig() *fakeConfig {
	return &fakeConfig{files: map[string][]byte{}, dirs: map[string]bool{}}
}

func (c *fakeConfig) ReadFile(path string) ([]byte, error) {
	data, ok := c.files[path]
	if !ok {
		return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
	}
	return append([]byte{}, data...), nil
}

func (c *fakeConfig) MkdirAll(dir string) error {
	c.dirs[filepath.Clean(dir)] = true
	return nil
}

func (c *fakeConfig) WriteFile(path string, data []byte) error {
	if c.failWrite {
		return errors.New("disk full")
	}
	c.files[path] = append([]byte{}, data...)
	return nil
}

// noGit is a runs.Git outside any repository: every command fails.
type noGit struct{}

func (noGit) IsRepo(string) bool { return false }
func (noGit) Output(string, ...string) ([]byte, error) {
	return nil, errors.New("not a git repository")
}

func (noGit) Combined(string, ...string) ([]byte, error) {
	return nil, errors.New("not a git repository")
}
func (noGit) Run(string, ...string) error { return errors.New("not a git repository") }

type fixedClock struct{}

func (fixedClock) Now() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }

func fakeDeps(config *fakeConfig) Deps {
	return Deps{Runs: runs.Deps{Git: noGit{}, Clock: fixedClock{}, Dirs: dirs.Local{}}, Config: config}
}
