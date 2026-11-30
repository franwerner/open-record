package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunUsesDirAndReportsTheExit(t *testing.T) {
	dir := t.TempDir()
	if err := Run(dir, "touch made"); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "made")); err != nil {
		t.Errorf("the command did not run in dir: %v", err)
	}
	if err := Run(dir, "exit 3"); err == nil {
		t.Error("a failing command reported success")
	}
}

func TestCombinedInterleavesStdoutAndStderr(t *testing.T) {
	out, err := Combined(t.TempDir(), "echo out; echo err >&2")
	if err != nil {
		t.Fatalf("Combined: %v", err)
	}
	if got := string(out); !strings.Contains(got, "out") || !strings.Contains(got, "err") {
		t.Errorf("Combined = %q, want both streams", got)
	}
}

func TestRunnerRunsInDir(t *testing.T) {
	dir := t.TempDir()
	if err := (Runner{}).Run(dir, "test -d ."); err != nil {
		t.Errorf("Runner.Run: %v", err)
	}
	if err := (Runner{}).Run(dir, "exit 3"); err == nil {
		t.Error("a failing command reported success")
	}
}

func TestRunnerCombinedIsCombined(t *testing.T) {
	out, err := Runner{}.Combined(t.TempDir(), "echo out; echo err >&2; exit 2")
	if err == nil || !strings.Contains(string(out), "out") || !strings.Contains(string(out), "err") {
		t.Errorf("Runner.Combined = %q, %v; want both streams and the failure", out, err)
	}
}
