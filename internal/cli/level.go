package cli

import (
	"flag"

	"github.com/franwerner/open-record/internal/records"
)

type levelAddOptions struct{ title, description *string }

func levelAddFlags(flags *flag.FlagSet) *levelAddOptions {
	return &levelAddOptions{
		title:       flags.String("title", "", "what the level is called — defaulted for a concern or a spec type"),
		description: flags.String("description", "", "when a reader should descend here — defaulted for a concern or a spec type"),
	}
}

func runLevelAdd(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("level add")
	options := levelAddFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	raw, err := oneArgument("level add", subject, "a coordinate")
	if err != nil {
		return err
	}
	added, err := records.AddLevel(env.Repo, raw, *options.title, *options.description)
	if err != nil {
		return err
	}
	return env.WriteJSON(map[string]any{
		"created":     added.Coordinate,
		"title":       added.Index.Title,
		"description": added.Index.Description,
		"source":      added.Source,
	})
}
