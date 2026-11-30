package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/infra/shell"
	"github.com/franwerner/open-record/internal/store"
)

// Issue 20: every run works in its own git worktree — a sibling checkout of
// the repository, on a branch of its own — so two runs, or a run and the
// person, never edit the same files. The binary owns its whole life cycle;
// nobody runs `git worktree add`/`remove` by hand. See docs/reference/cli-run.md#run-start.

// ignoredStoreEntries are the top-level names under .openrecord/ that git
// ignores and a worktree never carries: they live in the main checkout only
// (see mainCheckout).
var ignoredStoreEntries = map[string]bool{"runs": true, ".searches": true, ".qmd": true, ".env": true}

// runWorktree is where a run's worktree goes and what it is called.
type runWorktree struct {
	// Top is the worktree's own root: <parent>/<repo>-worktrees/<run-id>,
	// next to the main checkout, never inside it.
	Top string
	// Repo is the openrecord repository inside it — Top itself unless the
	// store sits in a subdirectory of the git repository.
	Repo   string
	Branch string
}

// planRunWorktree names the worktree for runID without touching anything.
// repo is the repository `run start` runs in; main is its main checkout.
func planRunWorktree(repo, main, runID string) (runWorktree, error) {
	resolved, err := filepath.EvalSymlinks(repo)
	if err != nil {
		return runWorktree{}, err
	}
	top, err := gitOutput(resolved, "rev-parse", "--show-toplevel")
	if err != nil {
		return runWorktree{}, Errorf(finding.CodeUsage, "run start: %s is not inside a git repository: %v", repo, err)
	}
	rel, err := filepath.Rel(top, resolved)
	if err != nil {
		return runWorktree{}, err
	}
	mainResolved, err := filepath.EvalSymlinks(main)
	if err != nil {
		return runWorktree{}, err
	}
	mainTop, err := gitOutput(mainResolved, "rev-parse", "--show-toplevel")
	if err != nil {
		return runWorktree{}, err
	}
	worktreeTop := filepath.Join(worktreesDir(mainTop), runID)
	return runWorktree{Top: worktreeTop, Repo: filepath.Join(worktreeTop, rel), Branch: "run/" + runID}, nil
}

// createRunWorktree creates the worktree on a new branch from repo's HEAD,
// mirrors the store as it stands in repo (uncommitted records included:
// they are what the run implements) and runs the prepare commands. On any
// failure it removes whatever it created and reports why; on success the
// caller owns the cleanup (removeRunWorktree) if a later step fails.
func createRunWorktree(repo string, wt runWorktree) error {
	if err := os.MkdirAll(filepath.Dir(wt.Top), 0o755); err != nil {
		return Errorf(finding.CodeUsage, "run start: create %s: %v", filepath.Dir(wt.Top), err)
	}
	if out, err := gitCombined(repo, "worktree", "add", "-q", "-b", wt.Branch, wt.Top, "HEAD"); err != nil {
		return Errorf(finding.CodeUsage, "run start: git worktree add failed: %v: %s", err, out)
	}
	if err := mirrorStore(filepath.Join(repo, store.Root), filepath.Join(wt.Repo, store.Root)); err != nil {
		removeRunWorktree(repo, wt)
		return Errorf(finding.CodeUsage, "run start: copy the store into the worktree: %v", err)
	}
	if err := prepareWorktree(repo, wt.Repo); err != nil {
		removeRunWorktree(repo, wt)
		return err
	}
	return nil
}

// removeRunWorktree undoes createRunWorktree: the worktree and its branch.
// Best effort — it runs only on a path that is already failing.
func removeRunWorktree(repo string, wt runWorktree) {
	_, _ = gitCombined(repo, "worktree", "remove", "--force", wt.Top)
	_, _ = gitCombined(repo, "branch", "-D", wt.Branch)
}

// prepareWorktree runs workspace.json's prepare commands, in order, inside
// the worktree, stopping at the first one that fails.
func prepareWorktree(repo, worktreeRepo string) error {
	workspace, err := store.LoadWorkspace(repo)
	if err != nil {
		if store.IsWorkspaceUndeclared(err) {
			return nil
		}
		return err
	}
	for _, command := range workspace.Prepare {
		out, err := shell.Combined(worktreeRepo, command)
		if err != nil {
			return Errorf(finding.CodeUsage, "run start: preparing the worktree failed at %q (%v); nothing was kept. Output:\n%s",
				command, err, tail(string(out), 2000))
		}
	}
	return nil
}

// mirrorStore makes dst's versioned part of .openrecord/ exactly src's:
// everything but the ignored entries is removed from dst, then copied over
// from src.
func mirrorStore(src, dst string) error {
	if entries, err := os.ReadDir(dst); err == nil {
		for _, entry := range entries {
			if ignoredStoreEntries[entry.Name()] {
				continue
			}
			if err := os.RemoveAll(filepath.Join(dst, entry.Name())); err != nil {
				return err
			}
		}
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if ignoredStoreEntries[entry.Name()] {
			continue
		}
		if err := copyPath(filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

func copyPath(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if info.IsDir() {
		if err := os.MkdirAll(dst, info.Mode().Perm()); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := copyPath(filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func gitCombined(dir string, args ...string) (string, error) {
	out, err := git.Combined(dir, args...)
	return strings.TrimSpace(string(out)), err
}

func tail(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	return "…" + text[len(text)-limit:]
}

// worktreesDir is where every run's worktree of the repository whose main
// checkout's top is mainTop lives: <parent>/<repo>-worktrees, next to it.
func worktreesDir(mainTop string) string {
	return filepath.Join(filepath.Dir(mainTop), filepath.Base(mainTop)+"-worktrees")
}

// worktreesDirFor is worktreesDir for the repository repo belongs to,
// resolved through its main checkout; outside git, repo itself stands in
// for the main checkout's top.
func worktreesDirFor(repo string) string {
	main := mainCheckout(repo)
	top := main
	if resolved, err := filepath.EvalSymlinks(main); err == nil {
		if got, err := gitOutput(resolved, "rev-parse", "--show-toplevel"); err == nil {
			top = got
		}
	}
	return worktreesDir(top)
}
