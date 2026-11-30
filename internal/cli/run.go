package cli

import (
	"flag"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/verify"
)

// `check run` and `sandbox run` (task 13b): argument parsing and output
// only; what they select, run and report is internal/verify.

// sandboxRunFlags registers `--files` — the only flag `sandbox run` takes.
// Like impactFlags' own `--files` placeholder, it is never what actually
// parses the tokens — extractFiles strips every `--files` occurrence out
// of the argument list before flag.Parse ever runs, for the same reason
// impact.go's extractFiles doc comment gives: the standard library's
// flag.Var accepts one value per occurrence, never a run of several. This
// registration exists purely so `--help` still lists it.
func sandboxRunFlags(flags *flag.FlagSet) *repeated {
	files := &repeated{}
	flags.Var(files, "files", "one or more code files to resolve sandboxes for — mutually exclusive with an id")
	return files
}

func runSandboxRun(env Env, args []string) error {
	subject, rest := splitPositional(args)
	filesFromFlag, remaining := extractFiles(rest)

	flags := flagSet("sandbox run")
	sandboxRunFlags(flags)
	if err := parseFlags(flags, remaining); err != nil {
		return err
	}
	if leftover := flags.Args(); len(leftover) > 0 {
		return Errorf(finding.CodeUsage, "sandbox run: unexpected argument(s): %s", strings.Join(leftover, " "))
	}
	if len(subject) > 0 && len(filesFromFlag) > 0 {
		return Errorf(finding.CodeUsage, "sandbox run takes an id or --files, never both")
	}
	if len(subject) == 0 && len(filesFromFlag) == 0 {
		return Errorf(finding.CodeUsage, "sandbox run needs an id or one or more --files")
	}

	result, rejected, err := verify.SandboxRun(verifyDeps(), env.Repo, verify.SandboxRunInput{IDs: subject, Files: filesFromFlag})
	if err != nil {
		return err
	}
	if rejected != nil {
		report := map[string]any{"findings": rejected}
		if len(subject) > 0 {
			report["id"] = subject[0]
		}
		if len(filesFromFlag) > 0 {
			report["files"] = filesFromFlag
		}
		if err := env.WriteJSON(report); err != nil {
			return err
		}
		return errExitWithReport
	}

	var output any = result.Files
	if result.Entry != nil {
		output = result.Entry
	}
	if err := env.WriteJSON(output); err != nil {
		return err
	}
	if !result.OK {
		return errExitWithReport
	}
	return nil
}

// checkRunFlags registers `--per-change` and, purely for `--help`'s
// benefit, `--files` — the real `--files` parsing happens through
// extractFiles before flag.Parse ever runs, the same way impactFlags'
// placeholder does.
func checkRunFlags(flags *flag.FlagSet) *bool {
	flags.Var(&repeated{}, "files", "one or more code files this check should run against — `--files a b c`, repeated, or comma-separated")
	return flags.Bool("per-change", false, "run only the selected checks whose command contains {files}")
}

func runCheckRun(env Env, args []string) error {
	subject, rest := splitPositional(args)
	filesFromFlag, remaining := extractFiles(rest)

	flags := flagSet("check run")
	perChange := checkRunFlags(flags)
	if err := parseFlags(flags, remaining); err != nil {
		return err
	}
	if leftover := flags.Args(); len(leftover) > 0 {
		return Errorf(finding.CodeUsage, "check run: unexpected argument(s): %s", strings.Join(leftover, " "))
	}

	var id string
	switch len(subject) {
	case 0:
	case 1:
		id = subject[0]
	default:
		return Errorf(finding.CodeUsage, "check run takes at most one id, got %d: %s", len(subject), strings.Join(subject, " "))
	}
	if id == "" && len(filesFromFlag) == 0 {
		return Errorf(finding.CodeUsage, "check run needs an id, --files, or both")
	}

	output, passed, rejected, err := verify.CheckRun(verifyDeps(), env.Repo,
		verify.CheckRunInput{ID: id, Files: filesFromFlag, PerChange: *perChange})
	if err != nil {
		return err
	}
	if rejected != nil {
		report := map[string]any{"findings": rejected}
		if id != "" {
			report["id"] = id
		}
		if len(filesFromFlag) > 0 {
			report["files"] = filesFromFlag
		}
		if err := env.WriteJSON(report); err != nil {
			return err
		}
		return errExitWithReport
	}

	if err := env.WriteJSON(output); err != nil {
		return err
	}
	if !passed {
		return errExitWithReport
	}
	return nil
}
