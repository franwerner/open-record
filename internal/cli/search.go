package cli

import (
	"flag"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/infra/embeddings"
	"github.com/franwerner/open-record/internal/infra/jev"
	"github.com/franwerner/open-record/internal/search"
)

// searchOutput and searchRecord are what `search` writes to stdout, named
// here for the command's tests.
type (
	searchOutput = search.Output
	searchRecord = search.Record
)

// verbatim collects a repeatable flag: unlike `repeated`, it never splits on
// commas — a coordinate, a literal term, a question or a record path may
// legitimately contain one. Each occurrence is kept exactly as given, once
// trimmed; a blank value is dropped rather than kept as an empty entry.
type verbatim []string

func (v *verbatim) String() string { return strings.Join(*v, ",") }

func (v *verbatim) Set(value string) error {
	if trimmed := strings.TrimSpace(value); trimmed != "" {
		*v = append(*v, trimmed)
	}
	return nil
}

type searchOptions struct {
	where     *verbatim
	literal   *verbatim
	questions *verbatim
	context   *string
	omit      *verbatim
}

func searchFlags(flags *flag.FlagSet) *searchOptions {
	options := &searchOptions{where: &verbatim{}, literal: &verbatim{}, questions: &verbatim{}, omit: &verbatim{}}
	flags.Var(options.where, "for", "coordinate inside the store, like decisions/api/security — repeatable; none searches the whole store")
	flags.Var(options.literal, "literal", "a literal term to match verbatim — repeatable, 1 to 10")
	flags.Var(options.questions, "question", "a question to the embedded store, compared with every scoped record — repeatable, 1 to 10")
	options.context = flags.String("context", "", "the task, in one line, every record is scored against by Jev — required")
	flags.Var(options.omit, "omit", "a scoped path to exclude from scoring — repeatable")
	return options
}

func runSearch(env Env, args []string) error {
	flags := flagSet("search")
	options := searchFlags(flags)
	if err := parseFlags(flags, args); err != nil {
		return err
	}

	coordinates, err := search.Coordinates(*options.where)
	if err != nil {
		return err
	}
	literalTerms, err := search.LiteralTerms(*options.literal)
	if err != nil {
		return err
	}
	questions, err := search.Questions(*options.questions)
	if err != nil {
		return err
	}
	contextText := strings.TrimSpace(*options.context)
	if contextText == "" {
		return Errorf(finding.CodeUsage, "search needs --context")
	}
	if rest := flags.Args(); len(rest) > 0 {
		return Errorf(finding.CodeUsage, "search takes no positional arguments; did you mean --literal %s", rest[0])
	}

	deps, err := searchClients(env)
	if err != nil {
		return err
	}

	output, err := search.Run(deps, search.Request{
		For:         []string(*options.where),
		Coordinates: coordinates,
		Literal:     literalTerms,
		Questions:   questions,
		Context:     contextText,
		Omit:        []string(*options.omit),
		Repo:        env.Repo,
		Main:        env.Main,
		Session:     sessionEnv(),
	})
	if err != nil {
		return err
	}
	return env.WriteJSON(output)
}

// searchClients builds both clients before anything is sent: a missing key,
// read for the meaning pass first since it runs first, must send nothing to
// either endpoint. `search` and a ranked `impact --files` share it.
func searchClients(env Env) (search.Deps, error) {
	cacheDir, err := embeddingsCacheDir(env)
	if err != nil {
		return search.Deps{}, err
	}
	embedder, err := embeddings.FromEnv(env.Vars.Getenv, cacheDir)
	if err != nil {
		return search.Deps{}, Errorf(finding.CodeEmbeddingsUnavailable, "%v; see `openrecord embeddings status`", err)
	}
	client, err := jev.FromEnv(env.Vars.Getenv)
	if err != nil {
		return search.Deps{}, Errorf(finding.CodeJevUnavailable, "%v", err)
	}
	return searchDeps(embedder, client), nil
}
