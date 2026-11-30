package cli

import (
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/records"
)

func runValidate(env Env, args []string) error {
	flags := flagSet("validate")
	where := coordinateFlag(flags)
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	report, err := records.Validate(git.Runner{}, env.Repo, *where)
	if err != nil {
		return err
	}
	if err := env.WriteJSON(report); err != nil {
		return err
	}
	// The classification is for the agent, the exit code is for the pipeline.
	// Reporting on stdout and still failing is what lets one run serve both.
	if finding.HasError(report.Findings) {
		return errExitWithReport
	}
	return nil
}

// errExitWithReport fails the run without writing anything more: the findings
// are already on stdout, and repeating them on stderr would double every entry
// in a CI log.
var errExitWithReport = silentError{}

type silentError struct{}

func (silentError) Error() string { return "" }
