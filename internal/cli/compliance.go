package cli

import (
	"flag"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/verify"
)

// complianceStatusOptions is `compliance status`'s only flag — `--files`
// is pulled out by extractFiles before flag.Parse ever sees it, the same
// way impact/check run/sandbox run already do; a placeholder is registered
// anyway purely so `--help` lists it.
func complianceStatusFlags(flags *flag.FlagSet) *struct{} {
	flags.Var(&repeated{}, "files", "one or more code files to scope the report to — the records governing them, not the whole store")
	return &struct{}{}
}

func runComplianceStatus(env Env, args []string) error {
	subject, rest := splitPositional(args)
	filesFromFlag, remaining := extractFiles(rest)
	flags := flagSet("compliance status")
	complianceStatusFlags(flags)
	if err := parseFlags(flags, remaining); err != nil {
		return err
	}
	if len(subject) > 0 {
		return Errorf(finding.CodeUsage, "compliance status takes no positional argument, got %s", strings.Join(subject, " "))
	}
	if leftover := flags.Args(); len(leftover) > 0 {
		return Errorf(finding.CodeUsage, "compliance status: unexpected argument(s): %s", strings.Join(leftover, " "))
	}

	report, rejected, err := verify.ComplianceStatus(verifyDeps(), env.Repo, filesFromFlag)
	if err != nil {
		return err
	}
	if rejected != nil {
		output := map[string]any{"findings": rejected}
		if len(filesFromFlag) > 0 {
			output["files"] = filesFromFlag
		}
		if err := env.WriteJSON(output); err != nil {
			return err
		}
		return errExitWithReport
	}

	output := map[string]any{
		"unknown":        report.Unknown,
		"outdated":       report.Outdated,
		"blocked":        report.Blocked,
		"possibly_stale": report.PossiblyStale,
		"up_to_date":     report.UpToDate,
	}
	if len(filesFromFlag) > 0 {
		output["files"] = report.Files
	}
	return env.WriteJSON(output)
}
