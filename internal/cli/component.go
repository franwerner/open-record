package cli

import (
	"flag"

	"github.com/franwerner/open-record/internal/records"
)

type componentAddOptions struct {
	paths              *repeated
	title, description *string
}

func componentAddFlags(flags *flag.FlagSet) *componentAddOptions {
	options := &componentAddOptions{paths: &repeated{}}
	flags.Var(options.paths, "path", "a directory this surface owns, repeatable — at least one is required")
	options.title = flags.String("title", "", "what the surface is called — required")
	options.description = flags.String("description", "", "when a reader should descend here — required")
	return options
}

func runComponentAdd(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("component add")
	options := componentAddFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument("component add", subject, "an id")
	if err != nil {
		return err
	}
	added, err := records.AddComponent(env.Repo, id, *options.paths, *options.title, *options.description)
	if err != nil {
		return err
	}
	return env.WriteJSON(map[string]any{
		"declared": added.ID,
		"paths":    added.Paths,
		"index":    added.Index,
	})
}

type componentEditOptions struct {
	title, description *string
}

func componentEditFlags(flags *flag.FlagSet) *componentEditOptions {
	return &componentEditOptions{
		title:       flags.String("title", "", "replace what the surface is called"),
		description: flags.String("description", "", "replace when a reader should descend here"),
	}
}

func runComponentEdit(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("component edit")
	options := componentEditFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument("component edit", subject, "an id")
	if err != nil {
		return err
	}
	index, err := records.EditComponent(env.Repo, id, *options.title, *options.description)
	if err != nil {
		return err
	}
	return env.WriteJSON(map[string]any{
		"edited":      id,
		"title":       index.Title,
		"description": index.Description,
	})
}

func runComponentRemove(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("component remove")
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument("component remove", subject, "an id")
	if err != nil {
		return err
	}
	if err := records.RemoveComponent(env.Repo, id); err != nil {
		return err
	}
	return env.WriteJSON(map[string]any{"removed": id})
}

func runComponentOwners(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("component owners")
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	target, err := oneArgument("component owners", subject, "a repository path")
	if err != nil {
		return err
	}
	owners, err := records.ComponentOwners(env.Repo, target)
	if err != nil {
		return err
	}
	if !owners.Found {
		return env.WriteJSON(map[string]any{
			"path": target, "owner": nil, "declared": owners.Declared, "specs": owners.Specs,
		})
	}
	return env.WriteJSON(map[string]any{
		"path":  target,
		"owner": owners.Owner,
		"map":   owners.Map,
		"specs": owners.Specs,
	})
}
