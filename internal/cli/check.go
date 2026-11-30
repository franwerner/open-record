package cli

import (
	"flag"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
	"github.com/franwerner/open-record/internal/verify"
)

type checkAddOptions struct {
	command, justifiedBy, needs *string
	enforces, config            *repeated
}

func checkAddFlags(flags *flag.FlagSet) *checkAddOptions {
	options := &checkAddOptions{enforces: &repeated{}, config: &repeated{}}
	options.command = flags.String("command", "",
		"the command this check runs — required; a literal {files} token marks it on-change, its absence marks it pre-merge-only")
	options.justifiedBy = flags.String("justified-by", "",
		"the decision that justifies this tool — required, a path to a decision record")
	flags.Var(options.enforces, "enforces",
		"a record path or a store group coordinate this check is responsible for, repeatable")
	flags.Var(options.config, "config", "a repository-relative configuration file this tool reads, repeatable")
	options.needs = flags.String("needs", "",
		"the id of the sandbox (sandbox.json) this check needs running before its command can produce anything")
	return options
}

func runCheckAdd(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("check add")
	options := checkAddFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument("check add", subject, "an id")
	if err != nil {
		return err
	}
	command := strings.TrimSpace(*options.command)
	justifiedBy := strings.TrimSpace(*options.justifiedBy)
	enforces := []string(*options.enforces)
	config := []string(*options.config)
	needs := strings.TrimSpace(*options.needs)

	if command == "" {
		return Errorf(finding.CodeUsage, "check add needs --command: a check with nothing to run verifies nothing")
	}
	if justifiedBy == "" {
		return Errorf(finding.CodeUsage,
			"check add needs --justified-by: the decision that justifies running this tool, so no entry floats with no origin")
	}

	item := store.Check{ID: id, Command: command, JustifiedBy: justifiedBy, Enforces: enforces, Config: config, Needs: needs}
	if err := verify.AddCheck(env.Repo, item); err != nil {
		return err
	}
	return env.WriteJSON(map[string]any{
		"declared":     id,
		"command":      command,
		"justified_by": justifiedBy,
		"enforces":     []string(enforces),
		"config":       []string(config),
		"needs":        needs,
		"on_change":    store.OnChange(command),
	})
}

func runCheckRemove(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("check remove")
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument("check remove", subject, "an id")
	if err != nil {
		return err
	}

	if err := verify.RemoveCheck(env.Repo, id); err != nil {
		return err
	}
	return env.WriteJSON(map[string]any{"removed": id})
}
