package claudesession

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// fakeClaude puts a shell script named claude first in PATH.
func fakeClaude(t *testing.T, script string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake is a shell script")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "claude"), []byte("#!/bin/sh\n"+script), 0o755); err != nil { //nolint:gosec // G306: an executable
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

const echoTurns = `n=0
while read -r line; do
  n=$((n+1))
  echo '{"type":"system"}'
  echo "{\"type\":\"result\",\"is_error\":false,\"result\":\"turn $n in $(pwd) session=$CLAUDE_CODE_SESSION_ID\"}"
done
`

func TestASessionAnswersTurnByTurnInAnEmptyDirectoryItRemoves(t *testing.T) {
	fakeClaude(t, echoTurns)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "the-agents")
	session, err := Launcher{}.Open("system")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"turn 1 in ", "turn 2 in "} {
		got, err := session.Ask("hello\nthere")
		if err != nil || !strings.HasPrefix(got, want) || !strings.HasSuffix(got, "session=") {
			t.Errorf("answer = %q, %v; want %q... with no inherited session", got, err, want)
		}
	}
	if entries, err := os.ReadDir(session.dir); err != nil || len(entries) != 0 {
		t.Errorf("the session's directory holds %v, %v; want it empty", entries, err)
	}
	session.Close()
	session.Close()
	if _, err := os.Stat(session.dir); !os.IsNotExist(err) {
		t.Errorf("the directory was left behind: %v", err)
	}
	if _, err := session.Ask("more"); err == nil {
		t.Error("a closed session answered")
	}
}

func TestAskReportsWhyThereIsNoAnswer(t *testing.T) {
	for name, c := range map[string]struct{ script, want string }{
		"failed turn": {`read -r line; echo '{"type":"result","is_error":true,"result":"OAuth session expired"}'`, "OAuth session expired"},
		"exit":        {`read -r line; echo "unknown option --tools" >&2; exit 1`, "unknown option --tools"},
	} {
		fakeClaude(t, c.script)
		session, err := Launcher{}.Open("system")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := session.Ask("hello"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to say %q", name, err, c.want)
		}
		session.Close()
	}
}

func TestAskGivesUpAfterTheLimit(t *testing.T) {
	fakeClaude(t, "exec sleep 30")
	session, err := Launcher{}.Open("system")
	if err != nil {
		t.Fatal(err)
	}
	session.timeout = 50 * time.Millisecond
	if _, err := session.Ask("hello"); err == nil || !strings.Contains(err.Error(), "no answer in 50ms") {
		t.Errorf("err = %v, want the limit", err)
	}
	if _, err := os.Stat(session.dir); !os.IsNotExist(err) {
		t.Errorf("the directory was left behind: %v", err)
	}
}

func TestOpenSaysWhenClaudeCodeIsMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := (Launcher{}).Open("system"); err == nil || !strings.Contains(err.Error(), "no claude in PATH") {
		t.Errorf("err = %v", err)
	}
}

func TestEnvironmentKeepsTheLoginAndDropsTheCallingSession(t *testing.T) {
	got := strings.Join(environment([]string{
		"HOME=/h", "CLAUDECODE=1", "CLAUDE_CODE_SESSION_ID=x", "CLAUDE_CODE_ENTRYPOINT=cli",
		"CLAUDE_CONFIG_DIR=/c", "CLAUDE_CODE_OAUTH_TOKEN=t", "CLAUDE_CODE_USE_BEDROCK=1", "ANTHROPIC_API_KEY=k",
		"CLAUDE_EFFORT=low", "CLAUDE_PID=1", "AI_AGENT=x", "CLAUDE_CODE_GIT_BASH_PATH=b",
	}), " ")
	if want := "HOME=/h CLAUDE_CONFIG_DIR=/c CLAUDE_CODE_OAUTH_TOKEN=t CLAUDE_CODE_USE_BEDROCK=1 ANTHROPIC_API_KEY=k CLAUDE_CODE_GIT_BASH_PATH=b"; got != want {
		t.Errorf("environment = %s, want %s", got, want)
	}
}

func TestTheWholeSessionHasALimitToo(t *testing.T) {
	fakeClaude(t, echoTurns)
	session, err := Launcher{}.Open("system")
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if _, err := session.Ask("hello"); err != nil {
		t.Fatal(err)
	}
	session.deadline = time.Now().Add(-time.Second)
	if _, err := session.Ask("hello"); err == nil || !strings.Contains(err.Error(), "no answer in") {
		t.Errorf("err = %v, want the session's limit", err)
	}
}
