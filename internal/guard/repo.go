package guard

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/franwerner/open-record/internal/runs"
	"github.com/franwerner/open-record/internal/store"
)

// hookRepo is the repository a hook judges against: Claude Code's
// CLAUDE_PROJECT_DIR (the root the session started at), unless `--repo`
// was given explicitly. Never the working directory alone — an agent that
// `cd`-ed into src/ must not move the root along with it.
//
// A session started in a subdirectory gets that subdirectory as
// CLAUDE_PROJECT_DIR, which has no .openrecord/ of its own, so without an
// explicit `--repo` the root is found the same way every command finds it
// (store.DiscoverRepo): the nearest directory holding one, never past the
// git root. When none is found, nothing is gated.
func hookRepo(h Hook) string {
	if h.RepoExplicit {
		return h.Repo
	}
	start := h.Repo
	if dir := strings.TrimSpace(h.ProjectDir); dir != "" {
		start = dir
	}
	return store.DiscoverRepo(start)
}

// repoRelative reports path relative to repo, slash-separated, and whether
// it lies inside repo at all (repo itself does not count: it is not a file
// anyone edits). A relative path is resolved against cwd first, or against
// repo when cwd is empty.
func repoRelative(repo, path, cwd string) (string, bool) {
	if !filepath.IsAbs(path) {
		base := cwd
		if base == "" {
			base = repo
		}
		path = filepath.Join(base, path)
	}
	// Both sides resolved through symlinks first: the same repository can
	// be spelled through a link on one side and its real path on the other
	// (a symlinked home, macOS's /tmp → /private/tmp), and comparing the
	// strings alone would read a file inside as outside — which here means
	// an edit the gate never sees.
	rel, err := filepath.Rel(runs.ResolveExisting(repo), runs.ResolveExisting(path))
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// fileRepo is the openrecord repository path belongs to: the nearest
// directory holding .openrecord/ above the file, within its own git
// repository (a worktree's root counts as one). A relative path resolves
// against cwd, or the session's repository. With no store above the file,
// the session's repository stands, and decideCodeEdit leaves it ungated.
func fileRepo(sessionRepo, path, cwd string) string {
	if !filepath.IsAbs(path) {
		base := cwd
		if base == "" {
			base = sessionRepo
		}
		path = filepath.Join(base, path)
	}
	dir := runs.ResolveExisting(filepath.Dir(path))
	found := store.DiscoverRepo(dir)
	if isDir(filepath.Join(found, store.Root)) {
		return found
	}
	return sessionRepo
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
