package cli

import (
	"flag"
	"strings"
	"time"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/governance"
	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/search"
	"github.com/franwerner/open-record/internal/store"
)

type impactOptions struct {
	only *string
}

// impactFlags registers `--only`. `--files` is deliberately not registered
// here as a live flag — extractFiles (below) strips every `--files`
// occurrence out of the argument list before flag.Parse ever runs, because
// the standard library's flag.Var accepts exactly one value per
// occurrence, never a run of several. A placeholder is registered anyway,
// purely so `--help` still lists it; flag.Parse never actually sees a
// `--files` token to assign it.
func impactFlags(flags *flag.FlagSet) *impactOptions {
	options := &impactOptions{}
	flags.Var(&repeated{}, "files", "one or more code files this task will touch — `--files a b c`, repeated, or comma-separated — mutually exclusive with a record path")
	options.only = flags.String("only", "", "comma-separated section names to keep; the identity key always stays")
	return options
}

// extractFiles pulls `--files` (and `-files`, bare or `=value`) out of args
// before flag.Parse ever sees it. Its approved syntax, `--files
// <file...>`, takes every following non-flag token as its own file — not
// just the first, which is all the standard flag package would give a
// `--files a b` invocation on its own, silently stranding "b" as a
// trailing positional flag.Parse stops at and never reports. Repeating the
// flag (`--files a --files b`) still works, and so does comma-separating
// one token (`--files a,b`) — each captured token is split the same way
// `repeated.Set` already splits every other comma-separated flag in this
// CLI, so the three spellings are interchangeable and may be mixed freely.
func extractFiles(args []string) (files []string, rest []string) {
	isFilesFlag := func(arg string) bool { return arg == "--files" || arg == "-files" }
	addToken := func(token string) {
		for _, part := range strings.Split(token, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				files = append(files, trimmed)
			}
		}
	}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case isFilesFlag(arg):
			index++
			for index < len(args) && !strings.HasPrefix(args[index], "-") {
				addToken(args[index])
				index++
			}
			index-- // the outer loop's own increment accounts for this step
		case strings.HasPrefix(arg, "--files="):
			addToken(strings.TrimPrefix(arg, "--files="))
		case strings.HasPrefix(arg, "-files="):
			addToken(strings.TrimPrefix(arg, "-files="))
		default:
			rest = append(rest, arg)
		}
	}
	return files, rest
}

func runImpact(env Env, args []string) error {
	subject, rest := splitPositional(args)
	filesFromFlag, remaining := extractFiles(rest)

	flags := flagSet("impact")
	options := impactFlags(flags)
	if err := parseFlags(flags, remaining); err != nil {
		return err
	}
	// Every `--files` token was already removed above, so anything
	// flag.Parse still has left over is a stray positional — never silently
	// dropped, never guessed to be a file it was never attached to.
	if leftover := flags.Args(); len(leftover) > 0 {
		return Errorf(finding.CodeUsage, "impact: unexpected argument(s): %s", strings.Join(leftover, " "))
	}

	files := filesFromFlag
	only := splitOnly(*options.only)

	if len(subject) > 0 && len(files) > 0 {
		return Errorf(finding.CodeUsage, "impact takes a record path or --files, never both")
	}
	if len(subject) == 0 && len(files) == 0 {
		return Errorf(finding.CodeUsage, "impact needs a record path or one or more --files")
	}

	if len(files) > 0 {
		if err := governance.ValidateOnly("files", only); err != nil {
			return err
		}
		return runImpactFiles(env, files, only)
	}

	if err := governance.ValidateOnly("record", only); err != nil {
		return err
	}
	target, err := oneArgument("impact", subject, "a record path")
	if err != nil {
		return err
	}
	return runImpactRecord(env, target, only)
}

// splitOnly splits --only's comma-separated value into its section names,
// trimmed, dropping anything empty — the same shape `repeated` already
// gives a repeatable flag, inlined here since `--only` is given once.
func splitOnly(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var result []string
	for _, part := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func runImpactRecord(env Env, target string, only []string) error {
	output, rejected, err := governance.ImpactRecord(git.Runner{}, env.Repo, target, only)
	if err != nil {
		return err
	}
	if rejected != nil {
		if err := env.WriteJSON(map[string]any{
			"record":   target,
			"findings": rejected,
		}); err != nil {
			return err
		}
		return errExitWithReport
	}
	if err := grantImpact(env, []string{target}, output); err != nil {
		return err
	}
	return env.WriteJSON(output)
}

func runImpactFiles(env Env, files []string, only []string) error {
	output, rejected, err := governance.ImpactFiles(git.Runner{}, env.Repo, files, only)
	if err != nil {
		return err
	}
	if rejected != nil {
		if err := env.WriteJSON(map[string]any{
			"files":    files,
			"findings": rejected,
		}); err != nil {
			return err
		}
		return errExitWithReport
	}
	if err := grantImpact(env, files, output); err != nil {
		return err
	}
	return env.WriteJSON(output)
}

// grantImpact, inside a Claude Code session, stores the query as a grant of
// the records it returned and adds its id to the output (task 27); outside
// one it does nothing.
func grantImpact(env Env, input []string, output governance.Output) error {
	session := sessionEnv()
	if !store.ValidID(session) {
		return nil
	}
	id := search.NewID(time.Now())
	if err := governance.GrantImpact(env.Main, session, id, input, output); err != nil {
		return err
	}
	output["id"] = id
	return nil
}
