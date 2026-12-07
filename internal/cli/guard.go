package cli

import (
	"io"
	"os"
	"path/filepath"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/guard"
)

// The guard commands: the Claude Code hooks `run guard action|start|finish`
// (alias `hook check|stop`), each reading its event as JSON on stdin, and
// `protect`. Each calls one use case of internal/guard and writes its
// result. See docs/reference/cli-claude-code.md.

// hookEnv is what a hook knows about where it runs: the resolved
// repository, whether `--repo` named it, and Claude Code's own environment.
func hookEnv(env Env) guard.Hook {
	return guard.Hook{
		Repo: env.Repo, RepoExplicit: env.RepoExplicit,
		ProjectDir: os.Getenv("CLAUDE_PROJECT_DIR"), SessionEnv: sessionEnv(),
	}
}

// readHookStdin refuses arguments — a hook reads its event on stdin — and
// reads it.
func readHookStdin(name, event string, args []string) ([]byte, error) {
	if len(args) > 0 {
		return nil, Errorf(finding.CodeUsage, "%s takes no arguments, got %q — it reads the %s as JSON on stdin", name, args[0], event)
	}
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		return nil, Errorf(finding.CodeUsage, "%s: reading stdin: %v", name, err)
	}
	return raw, nil
}

func runHookCheck(env Env, args []string) error {
	raw, err := readHookStdin("hook check", "tool call", args)
	if err != nil {
		return err
	}
	decision, err := guard.Action(guardDeps(), hookEnv(env), raw)
	if err != nil {
		return err
	}
	return env.WriteJSON(decision)
}

func runHookStop(env Env, args []string) error {
	raw, err := readHookStdin("hook stop", "Stop event", args)
	if err != nil {
		return err
	}
	out, err := guard.Finish(guardDeps(), hookEnv(env), raw)
	if err != nil {
		return err
	}
	return env.WriteJSON(out)
}

// runGuardStart is the SessionStart hook: it never blocks a session from
// starting, so it always answers `{}`.
func runGuardStart(env Env, args []string) error {
	raw, err := readHookStdin("run guard start", "SessionStart event", args)
	if err != nil {
		return err
	}
	if err := guard.Start(guardDeps(), hookEnv(env), raw); err != nil {
		return err
	}
	return env.WriteJSON(map[string]any{})
}

// runGuardPrompt is the UserPromptSubmit hook: it never blocks a message and
// prints nothing, since what such a hook prints becomes context.
func runGuardPrompt(env Env, args []string) error {
	raw, err := readHookStdin("run guard prompt", "UserPromptSubmit event", args)
	if err != nil {
		return err
	}
	return guard.Prompt(guardDeps(), hookEnv(env), raw)
}

// runProtect is `openrecord protect [PATH]`: the Claude Code write guard
// merged into a project's .claude/settings.json, plus its user-level half
// (guard.Protect). It takes no flags; PATH defaults to the repository the
// command runs in.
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
	report, err := guard.Protect(guardDeps(), guard.ProtectInput{Project: project, UserSettingsPath: userSettingsPath})
	if err != nil {
		return err
	}
	return env.WriteJSON(report)
}

// userSettingsPath is the user's own Claude Code settings file:
// $CLAUDE_CONFIG_DIR/settings.json, or ~/.claude/settings.json.
func userSettingsPath() (string, error) {
	dir, err := claudeConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}
