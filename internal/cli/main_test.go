package cli

import (
	"fmt"
	"os"
	"testing"
)

// TestMain points CLAUDE_CONFIG_DIR at a temporary directory for the whole
// package: `openrecord protect` also writes the user's Claude Code
// settings (issue 19, option A), and no test may ever write the real
// ~/.claude of whoever runs the suite — it once did, leaving hooks that
// called openrecord in every session of that user.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "openrecord-cli-claude-config")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.Setenv("CLAUDE_CONFIG_DIR", dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// A suite run inside a Claude Code session must not behave as that
	// session: search and impact would grant it records (task 27). A test
	// that needs a session sets one itself.
	if err := os.Unsetenv("CLAUDE_CODE_SESSION_ID"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
