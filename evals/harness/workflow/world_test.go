package workflow

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// sinceWorld runs through sudo -i, which expands $ in an outer shell: it must use no shell variable.
func TestTheWorldDiffUsesNoShellVariable(t *testing.T) {
	if strings.Contains(sinceWorld, "$") {
		t.Errorf("sinceWorld uses $: %s", sinceWorld)
	}
}

// What the agent committed after the world's tag counts as changed, as do its uncommitted and untracked files.
func TestTheWorldDiffSeesCommitsMadeAfterTheWorld(t *testing.T) {
	dir := t.TempDir()
	run := func(cmd string) string {
		t.Helper()
		c := exec.Command("bash", "-c", cmd)
		c.Dir = dir
		c.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v: %s", cmd, err, out)
		}
		return string(out)
	}
	git := "git -c user.name=x -c user.email=x@x "
	run("git init -q && echo a > a && echo k > kept && " + git + "add -A && " + git + "commit -qm world && git tag " + worldTag)
	run("echo b > b && echo c > a && " + git + "add -A && " + git + "commit -qm agent && echo d > d && rm kept")
	if err := os.WriteFile(filepath.Join(dir, "e"), []byte("e"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.TrimSpace(run(sinceWorld)), "\n")
	want := []string{"M  a", "A  b", "D  kept", "?? d", "?? e"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
