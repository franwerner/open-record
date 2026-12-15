//go:build unix

package governance

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/franwerner/open-record/e2e/harness"
)

// Interrupting the command ends the reviewer too: no process, temporary
// directory, review or grant is left.
func TestImpactForReviewLeavesNothingWhenInterrupted(t *testing.T) {
	repo := impactFilesFixture(t)
	pidFile, temp := filepath.Join(t.TempDir(), "pid"), t.TempDir()
	cmd := exec.Command(harness.Binary, "impact", "--files", reviewFile, "--for-review", "--context", "c")
	cmd.Dir = repo
	cmd.Env = append(append(os.Environ(), harness.StubReviewer(t, harness.Reviewer{Hang: pidFile})...), "TMPDIR="+temp)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := 0
	for range 200 {
		if raw, err := os.ReadFile(pidFile); err == nil && len(raw) > 0 {
			pid, _ = strconv.Atoi(string(raw))
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if pid == 0 {
		t.Fatal("the reviewer never started")
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil || !strings.Contains(stderr.String(), `"reviewer-unavailable"`) {
		t.Errorf("exit %v, stderr %s; want a reviewer-unavailable failure", err, stderr.String())
	}
	if err := syscall.Kill(pid, 0); err == nil {
		t.Errorf("the reviewer's process %d is still running", pid)
	}
	if left, _ := os.ReadDir(temp); len(left) != 0 {
		t.Errorf("left in the temporary directory: %v", left)
	}
	if _, err := os.Stat(filepath.Join(repo, ".openrecord", ".searches")); !os.IsNotExist(err) {
		t.Errorf("a review was stored: %v", err)
	}
}
