package runs

import (
	"os"
	"path/filepath"
	"strings"
)

// MainCheckout maps repo onto the main checkout of the git repository it
// belongs to: repo itself in the main checkout (or outside git), and, from
// a linked worktree, the same relative place inside the main checkout —
// `git rev-parse --git-common-dir` names the main checkout's .git, shared
// by every worktree. The part of .openrecord/ git ignores (runs/,
// .searches/, .env) exists only there.
func MainCheckout(g Git, repo string) string {
	resolved, err := filepath.EvalSymlinks(repo)
	if err != nil {
		return repo
	}
	top, err := gitOutput(g, resolved, "rev-parse", "--show-toplevel")
	if err != nil {
		return repo
	}
	common, err := gitOutput(g, resolved, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil || filepath.Base(common) != ".git" {
		return repo
	}
	rel, err := filepath.Rel(top, resolved)
	if err != nil || strings.HasPrefix(rel, "..") {
		return repo
	}
	mainTop := filepath.Dir(common)
	if mainTop == top {
		return repo
	}
	return filepath.Join(mainTop, rel)
}

// gitOutput is git's stdout, trimmed.
func gitOutput(g Git, dir string, args ...string) (string, error) {
	out, err := g.Output(dir, args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// gitCombined is git's stdout and stderr, trimmed.
func gitCombined(g Git, dir string, args ...string) (string, error) {
	out, err := g.Combined(dir, args...)
	return strings.TrimSpace(string(out)), err
}

// worktreesDir is where every run's worktree of the repository whose main
// checkout's top is mainTop lives: <parent>/<repo>-worktrees, next to it.
func worktreesDir(mainTop string) string {
	return filepath.Join(filepath.Dir(mainTop), filepath.Base(mainTop)+"-worktrees")
}

// WorktreesDirFor is worktreesDir for the repository repo belongs to,
// resolved through its main checkout; outside git, repo itself stands in
// for the main checkout's top.
func WorktreesDirFor(d Deps, repo string) string {
	main := MainCheckout(d.Git, repo)
	top := main
	if resolved, err := filepath.EvalSymlinks(main); err == nil {
		if got, err := gitOutput(d.Git, resolved, "rev-parse", "--show-toplevel"); err == nil {
			top = got
		}
	}
	return worktreesDir(top)
}

// ResolveExisting resolves every symlink in path, including when path
// itself does not exist yet (a Write creating a file, maybe inside a new
// directory): the deepest ancestor that exists is resolved and the rest
// is appended unchanged. Falls back to the cleaned path when nothing along
// it can be resolved.
func ResolveExisting(path string) string {
	path = filepath.Clean(path)
	var rest []string
	current := path
	for {
		if resolved, err := filepath.EvalSymlinks(current); err == nil {
			return filepath.Join(append([]string{resolved}, rest...)...)
		}
		parent := filepath.Dir(current)
		if parent == current {
			return path
		}
		rest = append([]string{filepath.Base(current)}, rest...)
		current = parent
	}
}

// SamePath reports whether a and b name the same directory, through
// symlinks.
func SamePath(a, b string) bool {
	return ResolveExisting(a) == ResolveExisting(b)
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
