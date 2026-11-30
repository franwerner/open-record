package guard

import (
	"path/filepath"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/runs"
)

// ProtectReport is `protect`'s report: the project it protected and what
// the guard changed in its settings and in the user's.
type ProtectReport struct {
	Project string      `json:"project"`
	Guard   GuardReport `json:"guard"`
}

// ProtectInput is `protect` once its argument is resolved: Project is the
// absolute project directory; UserSettingsPath resolves the user's own
// Claude Code settings file ($CLAUDE_CONFIG_DIR/settings.json, or
// ~/.claude/settings.json), called only once the project's settings have
// merged cleanly.
type ProtectInput struct {
	Project          string
	UserSettingsPath func() (string, error)
}

// Protect merges the Claude Code write guard (permissions, sandbox, hooks,
// the worktrees directory) into the project's .claude/settings.json and its
// user-level half into the user's settings. Both documents are read and
// merged before anything is written, so a malformed one leaves both as they
// were; merging twice writes the same bytes. See settings.go and
// docs/reference/cli-claude-code.md#protect.
func Protect(d Deps, in ProtectInput) (ProtectReport, error) {
	project := in.Project
	settings, err := loadGuardSettings(d, project)
	if err != nil {
		return ProtectReport{}, err
	}
	changes, err := applyGuard(settings)
	if err != nil {
		return ProtectReport{}, err
	}
	worktrees := runs.WorktreesDirFor(d.Runs, project)
	entry, relErr := filepath.Rel(project, worktrees)
	if relErr != nil {
		entry = worktrees
	}
	changes = append(changes, mergeGuardWorktrees(settings, filepath.ToSlash(entry)))

	userPath, err := in.UserSettingsPath()
	if err != nil {
		return ProtectReport{}, err
	}
	userSettings, err := loadUserSettings(d, userPath)
	if err != nil {
		return ProtectReport{}, err
	}
	userChanges, err := applyUserGuard(userSettings)
	if err != nil {
		return ProtectReport{}, err
	}

	if err := saveGuardSettings(d, project, settings); err != nil {
		return ProtectReport{}, err
	}
	// Created empty: an additional directory that does not exist is of no
	// use to the sandbox, and runs fill it later.
	if err := d.Config.MkdirAll(worktrees); err != nil {
		return ProtectReport{}, finding.Errorf(finding.CodeUsage, "create %s: %v", worktrees, err)
	}
	if err := saveUserSettings(d, userPath, userSettings); err != nil {
		return ProtectReport{}, err
	}
	return ProtectReport{Project: project, Guard: GuardReport{
		SettingsPath: guardSettingsPath, Changes: changes,
		UserSettingsPath: userPath, UserChanges: userChanges,
	}}, nil
}
