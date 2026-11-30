package harness

import (
	"os/exec"
	"strings"
	"testing"
)

// GitCommit is GitInit followed by GitCommitAll, for the tests below that need a real commit underneath
// an uncommitted or ignored file to mean anything — `gitInit` alone is only
// enough for a test that just wants git's own view of what is ignored.
func GitCommit(t *testing.T, repo string) {
	t.Helper()
	GitInit(t, repo)
	GitCommitAll(t, repo, "initial")
}

// GitCommitAll stages and commits everything currently in repo, with an
// inline identity so this never depends on the machine's own git config.
func GitCommitAll(t *testing.T, repo, message string) {
	t.Helper()
	add := exec.Command("git", "add", "-A")
	add.Dir = repo
	if out, err := add.CombinedOutput(); err != nil {
		t.Fatalf("git add failed: %v\n%s", err, out)
	}
	commit := exec.Command("git", "-c", "user.name=test", "-c", "user.email=test@example.com",
		"commit", "-q", "-m", message)
	commit.Dir = repo
	if out, err := commit.CombinedOutput(); err != nil {
		t.Fatalf("git commit failed: %v\n%s", err, out)
	}
}

// CommitIfDirty commits whatever the main checkout has pending, so a run's
// branch merges back into it cleanly.
func CommitIfDirty(t *testing.T, repo string) {
	t.Helper()
	if GitIn(t, repo, "status", "--porcelain") != "" {
		GitCommitAll(t, repo, "pending store changes")
	}
}

func GitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput() //nolint:gosec // G204: the test harness runs git with the arguments each test chooses
	if err != nil {
		t.Fatalf("git %v in %s: %v %s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

// GitInit makes repo a git repository, the way a real project is one.
func GitInit(t *testing.T, repo string) {
	t.Helper()
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = repo
	if err := cmd.Run(); err != nil {
		t.Skipf("git is not available to run this check: %v", err)
	}
}

// GitStatusPorcelain reports git's own view of the repository — ignored
// paths are omitted by default, the same as a plain `git status` a person
// would run.
func GitStatusPorcelain(t *testing.T, repo string) string {
	t.Helper()
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git status failed: %v\n%s", err, out)
	}
	return string(out)
}
