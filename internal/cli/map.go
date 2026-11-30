package cli

import (
	"flag"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/governance"
	"github.com/franwerner/open-record/internal/store"
)

type mapReport struct {
	For     string            `json:"for"`
	Entries []store.Entry     `json:"entries"`
	Notes   []finding.Finding `json:"notes,omitempty"`
}

// coordinateFlag is the one flag map, validate and grep share. One
// definition, so the three cannot describe the same thing differently.
// search registers its own repeatable --for instead: it scopes to the union
// of several coordinates, so a single string flag cannot say what it needs.
func coordinateFlag(flags *flag.FlagSet) *string {
	return flags.String("for", "", "coordinate inside the store, like decisions/api/security")
}

func runMap(env Env, args []string) error {
	flags := flagSet("map")
	where := coordinateFlag(flags)
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	if rest := flags.Args(); len(rest) > 0 {
		return Errorf(finding.CodeUsage, "map takes no positional arguments; did you mean --for %s", rest[0])
	}

	coordinate, err := store.ParseCoordinate(*where)
	if err != nil {
		return err
	}
	entries, notes, err := governance.Map(env.Repo, coordinate)
	if err != nil {
		return err
	}
	if entries == nil {
		entries = []store.Entry{}
	}
	return env.WriteJSON(mapReport{For: coordinate.String(), Entries: entries, Notes: notes})
}
