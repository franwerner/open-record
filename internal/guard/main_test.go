package guard

import (
	"fmt"
	"os"
	"testing"
)

// TestMain points CLAUDE_CONFIG_DIR at a temporary directory for the whole
// package: guard writes Claude Code settings, and no test may ever reach
// the real ~/.claude of whoever runs the suite. Every test here goes
// through a fake ClaudeConfig; this is the backstop if one ever does not.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "openrecord-guard-claude-config")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.Setenv("CLAUDE_CONFIG_DIR", dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
