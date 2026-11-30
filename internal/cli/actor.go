package cli

import (
	"flag"

	"github.com/franwerner/open-record/internal/records"
	"github.com/franwerner/open-record/internal/store"
)

type actorAddOptions struct {
	kind, description *string
	aliases           *repeated
}

func actorAddFlags(flags *flag.FlagSet) *actorAddOptions {
	options := &actorAddOptions{aliases: &repeated{}}
	options.kind = flags.String("kind", "", "human, external-system or time — required")
	options.description = flags.String("description", "", "what this actor is, for a reader deciding whether it fits — required")
	flags.Var(options.aliases, "alias", "a word prose tends to name this actor with, repeatable")
	return options
}

func runActorAdd(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("actor add")
	options := actorAddFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument("actor add", subject, "an id")
	if err != nil {
		return err
	}
	actor := store.Actor{ID: id, Kind: *options.kind, Description: *options.description, Aliases: *options.aliases}
	if err := records.AddActor(env.Repo, actor); err != nil {
		return err
	}
	return env.WriteJSON(map[string]any{
		"declared":    actor.ID,
		"kind":        actor.Kind,
		"description": actor.Description,
		"aliases":     actor.Aliases,
	})
}

type actorEditOptions struct {
	kind, description *string
	aliases           *repeated
}

func actorEditFlags(flags *flag.FlagSet) *actorEditOptions {
	options := &actorEditOptions{aliases: &repeated{}}
	options.kind = flags.String("kind", "", "replace the kind — refused if it would break a spec already naming this actor")
	options.description = flags.String("description", "", "replace the description")
	flags.Var(options.aliases, "alias", "replace the alias list, repeatable")
	return options
}

func runActorEdit(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("actor edit")
	options := actorEditFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument("actor edit", subject, "an id")
	if err != nil {
		return err
	}
	actor, err := records.EditActor(env.Repo, id, *options.kind, *options.description, *options.aliases)
	if err != nil {
		return err
	}
	return env.WriteJSON(map[string]any{
		"edited":      id,
		"kind":        actor.Kind,
		"description": actor.Description,
		"aliases":     actor.Aliases,
	})
}

func runActorRemove(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("actor remove")
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument("actor remove", subject, "an id")
	if err != nil {
		return err
	}
	if err := records.RemoveActor(env.Repo, id); err != nil {
		return err
	}
	return env.WriteJSON(map[string]any{"removed": id})
}
