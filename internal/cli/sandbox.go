package cli

import (
	"flag"
	"fmt"
	"strings"

	"github.com/franwerner/open-record/internal/store"
	"github.com/franwerner/open-record/internal/verify"
)

// sandboxOptions is shared by `sandbox add` and `sandbox edit`: every field
// a sandbox carries except its id, which is positional and immutable.
type sandboxOptions struct {
	description                                         *string
	components, setup, exercise, approximates, observes *repeated
	start                                               *string
	readyHTTP, readyLog, readyTimeout                   *string
	logsSource, logsFormat                              *string
	stop                                                *string
}

func sandboxFlags(flags *flag.FlagSet) *sandboxOptions {
	options := &sandboxOptions{
		components: &repeated{}, setup: &repeated{}, exercise: &repeated{},
		approximates: &repeated{}, observes: &repeated{},
	}
	options.description = flags.String("description", "", "what this sandbox is for — required")
	flags.Var(options.components, "component", "a component this sandbox brings up, repeatable; must be declared in components.json")
	flags.Var(options.setup, "setup", "a command that prepares the environment, repeatable")
	options.start = flags.String("start", "", "how to start it, when setup does not already bring everything up")
	options.readyHTTP = flags.String("ready-http", "", "a URL that answers once it is up — exactly one of --ready-http/--ready-log")
	options.readyLog = flags.String("ready-log", "", "a line to wait for in the output once it is up — exactly one of --ready-http/--ready-log")
	options.readyTimeout = flags.String("ready-timeout", "",
		fmt.Sprintf("how long to wait for ready, in whole seconds — optional, defaults to %d", store.DefaultReadyTimeout))
	flags.Var(options.exercise, "exercise", "a command that makes the system produce real output, repeatable")
	flags.Var(options.approximates, "approximates", "a quality scenario this load approximates, specs/quality/<name>.md#<anchor>, repeatable")
	flags.Var(options.observes, "observes", "a decision this output is judged against, repeatable")
	options.logsSource = flags.String("logs-source", "", "where to read its output — required")
	options.logsFormat = flags.String("logs-format", "",
		"the output's format, one of "+strings.Join(store.LogsFormats, "|")+" — optional, defaults to "+store.DefaultLogsFormat)
	options.stop = flags.String("stop", "", "how to tear it down — required")
	return options
}

// sandboxFields hands the flags as given to verify, which applies them:
// text untrimmed, --ready-timeout as raw text, and a repeatable flag nil
// when it was never given.
func sandboxFields(options *sandboxOptions) verify.SandboxFields {
	return verify.SandboxFields{
		Description:  *options.description,
		Components:   []string(*options.components),
		Setup:        []string(*options.setup),
		Start:        *options.start,
		ReadyHTTP:    *options.readyHTTP,
		ReadyLog:     *options.readyLog,
		ReadyTimeout: *options.readyTimeout,
		Exercise:     []string(*options.exercise),
		Approximates: []string(*options.approximates),
		Observes:     []string(*options.observes),
		LogsSource:   *options.logsSource,
		LogsFormat:   *options.logsFormat,
		Stop:         *options.stop,
	}
}

func sandboxOutput(verb, id string, item store.Sandbox) map[string]any {
	return map[string]any{
		verb:           id,
		"description":  item.Description,
		"components":   item.Components,
		"setup":        item.Setup,
		"start":        item.Start,
		"ready":        item.Ready,
		"exercise":     item.Exercise,
		"approximates": item.Approximates,
		"observes":     item.Observes,
		"logs":         item.Logs,
		"stop":         item.Stop,
	}
}

func runSandboxAdd(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("sandbox add")
	options := sandboxFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument("sandbox add", subject, "an id")
	if err != nil {
		return err
	}
	item, err := verify.AddSandbox(env.Repo, id, sandboxFields(options))
	if err != nil {
		return err
	}
	return env.WriteJSON(sandboxOutput("declared", id, item))
}

func runSandboxEdit(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("sandbox edit")
	options := sandboxFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument("sandbox edit", subject, "an id")
	if err != nil {
		return err
	}
	item, err := verify.EditSandbox(env.Repo, id, sandboxFields(options))
	if err != nil {
		return err
	}
	return env.WriteJSON(sandboxOutput("edited", id, item))
}

func runSandboxRemove(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("sandbox remove")
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument("sandbox remove", subject, "an id")
	if err != nil {
		return err
	}
	if err := verify.RemoveSandbox(env.Repo, id); err != nil {
		return err
	}
	return env.WriteJSON(map[string]any{"removed": id})
}
