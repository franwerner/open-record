package cli

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/infra/emit"
	"github.com/franwerner/open-record/internal/setup"
)

// sharedPlaceholder and sharedDir are setup's: how a bundled file names the
// shared files, and the directory under a deploy target that holds them.
const (
	sharedPlaceholder = setup.SharedPlaceholder
	sharedDir         = setup.SharedDir
)

// deployReport is the JSON `deploy` writes: setup.DeployReport with each
// change in emit's own shape.
type deployReport struct {
	Into    string         `json:"into"`
	Changes []emit.Change  `json:"changes"`
	Counts  map[string]int `json:"counts"`
}

// runDeploy is `openrecord deploy [PATH]`: the bundled skills, subagents and
// shared files, installed into a Claude Code configuration directory
// (setup.Deploy). It takes no flags; PATH defaults to the user's Claude
// configuration directory.
func runDeploy(env Env, args []string) error {
	into, err := noFlagsOnePath("deploy", args)
	if err != nil {
		return err
	}
	if into == "" {
		if into, err = claudeConfigDir(); err != nil {
			return err
		}
	}
	report, err := setup.Deploy(setupDeps(env), setup.DeployInput{Into: into, Version: version})
	if err != nil {
		return err
	}
	var changes []emit.Change
	for _, change := range report.Changes {
		changes = append(changes, emit.Change{Path: change.Path, Action: emit.Action(change.Action), Note: change.Note})
	}
	return env.WriteJSON(deployReport{Into: report.Into, Changes: changes, Counts: report.Counts})
}

// noFlagsOnePath reads the arguments of a command that takes at most one
// path and no flag at all: any flag is a usage error, never ignored.
func noFlagsOnePath(name string, args []string) (string, error) {
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			return "", Errorf(finding.CodeUsage, "%s takes no flags, got %s", name, arg)
		}
	}
	switch len(args) {
	case 0:
		return "", nil
	case 1:
		return args[0], nil
	default:
		return "", Errorf(finding.CodeUsage, "%s takes at most one path, got %d: %s",
			name, len(args), strings.Join(args, " "))
	}
}

// claudeConfigDir is the user's Claude Code configuration directory:
// $CLAUDE_CONFIG_DIR, or ~/.claude.
func claudeConfigDir() (string, error) {
	if dir := strings.TrimSpace(os.Getenv("CLAUDE_CONFIG_DIR")); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", Errorf(finding.CodeUsage, "cannot find the home directory for the Claude Code configuration: %v", err)
	}
	return filepath.Join(home, ".claude"), nil
}
