package cli

import (
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/governance"
)

type grepReport struct {
	Term    string             `json:"term"`
	For     string             `json:"for"`
	Matches []governance.Match `json:"matches"`
}

func runGrep(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("grep")
	where := coordinateFlag(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	term, err := oneArgument("grep", subject, "a term")
	if err != nil {
		return err
	}
	if strings.TrimSpace(term) == "" {
		return Errorf(finding.CodeUsage, "a literal search needs a term")
	}
	coordinate, err := governance.LookupCoordinate("grep", *where)
	if err != nil {
		return err
	}
	matches, err := governance.LiteralMatches(env.Repo, coordinate, term)
	if err != nil {
		return err
	}
	return env.WriteJSON(grepReport{Term: term, For: coordinate.String(), Matches: matches})
}
