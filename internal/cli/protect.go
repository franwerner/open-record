package cli

import (
	"os"
	"path/filepath"

	"github.com/franwerner/open-record/internal/finding"
)

type protectReport struct {
	Project string      `json:"project"`
	Guard   guardReport `json:"guard"`
}

// runProtect is `openrecord protect [PATH]`: the Claude Code write guard
// (permissions, sandbox, hooks, the worktrees directory) merged into a
// project's .claude/settings.json, plus its user-level half. It takes no
// flags; PATH defaults to the repository the command runs in. See guard.go
// and docs/reference/cli-claude-code.md#protect.
func runProtect(env Env, args []string) error {
	project, err := noFlagsOnePath("protect", args)
	if err != nil {
		return err
	}
	if project == "" {
		project = env.Repo
	} else {
		if project, err = filepath.Abs(project); err != nil {
			return Errorf(finding.CodeUsage, "protect: %v", err)
		}
		if info, statErr := os.Stat(project); statErr != nil || !info.IsDir() {
			return Errorf(finding.CodeUsage, "protect needs a project directory; %s is not one", project)
		}
	}

	settings, err := loadGuardSettings(project)
	if err != nil {
		return err
	}
	changes, err := applyGuard(settings)
	if err != nil {
		return err
	}
	worktrees := worktreesDirFor(project)
	entry, relErr := filepath.Rel(project, worktrees)
	if relErr != nil {
		entry = worktrees
	}
	changes = append(changes, mergeGuardWorktrees(settings, filepath.ToSlash(entry)))

	userPath, err := userSettingsPath()
	if err != nil {
		return err
	}
	userSettings, err := loadUserSettings(userPath)
	if err != nil {
		return err
	}
	userChanges, err := applyUserGuard(userSettings)
	if err != nil {
		return err
	}

	if err := saveGuardSettings(project, settings); err != nil {
		return err
	}
	// Created empty: an additional directory that does not exist is of no
	// use to the sandbox, and runs fill it later.
	if err := os.MkdirAll(worktrees, 0o755); err != nil {
		return Errorf(finding.CodeUsage, "create %s: %v", worktrees, err)
	}
	if err := saveUserSettings(userPath, userSettings); err != nil {
		return err
	}
	return env.WriteJSON(protectReport{Project: project, Guard: guardReport{
		SettingsPath: guardSettingsPath, Changes: changes,
		UserSettingsPath: userPath, UserChanges: userChanges,
	}})
}
