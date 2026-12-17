package harness

import (
	"os"
	"path/filepath"
	"sync"
)

// The repository is found from the eval binary's own place (scripts/check.sh builds it into .tools/bin/), or
// else from the working directory up (go run, go test): the first directory holding go.mod and
// evals/harness. The runner works from the caller's directory, so a path given to --from or compare is
// theirs, while cases, fixtures and history are always this repository's.
var (
	repoOnce sync.Once
	repo     string
)

// Repo is the repository's root.
func Repo() string {
	repoOnce.Do(func() {
		if exe, err := os.Executable(); err == nil {
			if exe, err = filepath.EvalSymlinks(exe); err == nil {
				repo = rootAbove(filepath.Dir(exe))
			}
		}
		if repo == "" {
			if wd, err := os.Getwd(); err == nil {
				repo = rootAbove(wd)
			}
		}
		if repo == "" {
			repo = "."
		}
	})
	return repo
}

func rootAbove(dir string) string {
	for {
		if isFile(filepath.Join(dir, "go.mod")) && isDir(filepath.Join(dir, "evals", "harness")) {
			return dir
		}
		up := filepath.Dir(dir)
		if up == dir {
			return ""
		}
		dir = up
	}
}

// Evals is the evals/ directory.
func Evals() string { return filepath.Join(Repo(), "evals") }

// Cases is evals/cases/.
func Cases() string { return filepath.Join(Evals(), "cases") }

// Rel is p relative to the repository, when it is inside it.
func Rel(p string) string {
	r := Repo() + string(filepath.Separator)
	if len(p) > len(r) && p[:len(r)] == r {
		return p[len(r):]
	}
	return p
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// Exists reports whether p exists.
func Exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// ReadFile reads a file of the repository or one the caller named.
func ReadFile(p string) ([]byte, error) {
	return os.ReadFile(p) //nolint:gosec // G304: a case, fixture or result file the harness or the caller names
}
