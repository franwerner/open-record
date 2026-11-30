package store

import (
	"os"
	"path/filepath"
)

// DiscoverRepo is the repository a command runs against when no `--repo`
// names one: the nearest directory at or above dir that holds a
// `.openrecord/` directory, so a command run from src/api works on the
// store at the root. The walk never goes past the root of the git
// repository dir is in — a project with no store yet must not find, and
// write into, an unrelated store in some directory above it (another
// project's, one in the home directory). With no store found, dir itself
// stands, exactly as before discovery existed: that is where the first
// `component add` creates one.
func DiscoverRepo(dir string) string {
	current := filepath.Clean(dir)
	for {
		if info, err := os.Stat(filepath.Join(current, Root)); err == nil && info.IsDir() {
			return current
		}
		if _, err := os.Stat(filepath.Join(current, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(current)
		if parent == current {
			return dir
		}
		current = parent
	}
}
