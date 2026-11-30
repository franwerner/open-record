// Package guard is the guard feature (docs/ARCHITECTURE.md): the Claude
// Code hooks `run guard start|action|finish` (alias `hook check|stop`) — the
// decisions behind them — and `protect`, which merges those hooks, deny
// rules and the sandbox into the project's and the user's Claude Code
// settings. It reads runs through the runs feature, never the other way
// round, and reaches files outside .openrecord/ only through ClaudeConfig.
package guard

import "github.com/franwerner/open-record/internal/runs"

// ClaudeConfig reads and writes a Claude Code settings file by path — the
// project's .claude/settings.json, the user's settings.json — and creates
// the directories they and the run worktrees live in. ReadFile reports a
// missing file with an error matching fs.ErrNotExist.
type ClaudeConfig interface {
	ReadFile(path string) ([]byte, error)
	MkdirAll(dir string) error
	WriteFile(path string, data []byte) error
}

// Deps bundles every port guard's use cases need: the runs feature's own,
// for every question about runs, tasks and sessions, and ClaudeConfig.
type Deps struct {
	Runs   runs.Deps
	Config ClaudeConfig
}

// Hook is what every hook command knows about where it runs, read by cli:
// the repository the command resolved, whether `--repo` named it, and
// Claude Code's CLAUDE_PROJECT_DIR and CLAUDE_CODE_SESSION_ID.
type Hook struct {
	Repo         string
	RepoExplicit bool
	ProjectDir   string
	SessionEnv   string
}
