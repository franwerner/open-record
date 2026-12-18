package workflow

import (
	"strings"
	"testing"
)

// The agent under test may use the MCP servers the shipped skills need: openrecord-implement stops when it has
// no code exploration tool (codegraph) or no library documentation tool (context7).
func TestAgentFlagsAllowTheToolsTheSkillsNeed(t *testing.T) {
	want := "--allowedTools 'Bash Edit Write Read Glob Grep mcp__codegraph mcp__context7'"
	if !strings.Contains(agentFlags, want) {
		t.Fatalf("agent flags %q do not contain %q", agentFlags, want)
	}
	for _, flag := range []string{"-p", "--output-format stream-json", "--verbose", "--permission-mode acceptEdits"} {
		if !strings.Contains(agentFlags, flag) {
			t.Errorf("agent flags %q lost %q", agentFlags, flag)
		}
	}
}
