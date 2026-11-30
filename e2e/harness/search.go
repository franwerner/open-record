package harness

import (
	"strings"
	"testing"
)

// MustRunWith is mustRun with a replaced environment.
func MustRunWith(t *testing.T, repo string, env []string, args ...string) string {
	t.Helper()
	code, stdout, stderr := RunWith(t, repo, env, args...)
	if code != ExitOK {
		t.Fatalf("`openrecord %s` exited %d\nstdout: %s\nstderr: %s", strings.Join(args, " "), code, stdout, stderr)
	}
	return stdout
}
