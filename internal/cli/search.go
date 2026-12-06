package cli

import (
	"flag"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/governance"
	"github.com/franwerner/open-record/internal/infra/embeddings"
	"github.com/franwerner/open-record/internal/infra/jev"
	"github.com/franwerner/open-record/internal/search"
	"github.com/franwerner/open-record/internal/store"
)

// searchOutput and searchRecord are what `search` writes to stdout, named
// here for the command's tests.
type (
	searchOutput = search.Output
	searchRecord = search.Record
)

// verbatim collects a repeatable flag: unlike `repeated`, it never splits on
// commas — a coordinate, a literal term or a record path may legitimately
// contain one. Each occurrence is kept exactly as given, once trimmed; a
// blank value is dropped rather than kept as an empty entry.
type verbatim []string

func (v *verbatim) String() string { return strings.Join(*v, ",") }

func (v *verbatim) Set(value string) error {
	if trimmed := strings.TrimSpace(value); trimmed != "" {
		*v = append(*v, trimmed)
	}
	return nil
}

type searchOptions struct {
	where    *verbatim
	literal  *verbatim
	semantic *string
	context  *string
	omit     *verbatim
}

func searchFlags(flags *flag.FlagSet) *searchOptions {
	options := &searchOptions{where: &verbatim{}, literal: &verbatim{}, omit: &verbatim{}}
	flags.Var(options.where, "for", "coordinate inside the store, like decisions/api/security — repeatable")
	flags.Var(options.literal, "literal", "a literal term to match verbatim — repeatable, 1 to 10")
	options.semantic = flags.String("semantic", "", "a query for meaning, embedded and compared with every scoped record — required")
	options.context = flags.String("context", "", "the task text every record is scored against — required")
	flags.Var(options.omit, "omit", "a scoped path to exclude from scoring — repeatable")
	return options
}

func runSearch(env Env, args []string) error {
	flags := flagSet("search")
	options := searchFlags(flags)
	if err := parseFlags(flags, args); err != nil {
		return err
	}

	coordinates, err := searchCoordinates(*options.where)
	if err != nil {
		return err
	}
	literalTerms, err := search.LiteralTerms(*options.literal)
	if err != nil {
		return err
	}
	semantic := strings.TrimSpace(*options.semantic)
	if semantic == "" {
		return Errorf(finding.CodeUsage, "search needs --semantic")
	}
	contextText := strings.TrimSpace(*options.context)
	if contextText == "" {
		return Errorf(finding.CodeUsage, "search needs --context")
	}
	if rest := flags.Args(); len(rest) > 0 {
		return Errorf(finding.CodeUsage, "search takes no positional arguments; did you mean --literal %s", rest[0])
	}

	// Both clients before anything is sent: a missing key, read for the
	// meaning pass first since it runs first, must send nothing to either
	// endpoint.
	cacheDir, err := embeddingsCacheDir(env)
	if err != nil {
		return err
	}
	embedder, err := embeddings.FromEnv(env.Vars.Getenv, cacheDir)
	if err != nil {
		return Errorf(finding.CodeEmbeddingsUnavailable, "%v; see `openrecord embeddings status`", err)
	}
	client, err := jev.FromEnv(env.Vars.Getenv)
	if err != nil {
		return Errorf(finding.CodeJevUnavailable, "%v", err)
	}

	output, err := search.Run(searchDeps(embedder, client), search.Request{
		For:         []string(*options.where),
		Coordinates: coordinates,
		Literal:     literalTerms,
		Semantic:    semantic,
		Context:     contextText,
		Omit:        []string(*options.omit),
		Repo:        env.Repo,
		Main:        env.Main,
	})
	if err != nil {
		return err
	}
	return env.WriteJSON(output)
}

// searchCoordinates validates every --for value through the one rule grep and
// search share, so a bare `decisions` or an unknown store is rejected
// identically regardless of how many values were given.
func searchCoordinates(raw []string) ([]store.Coordinate, error) {
	if len(raw) == 0 {
		return nil, Errorf(finding.CodeUsage, "search needs --for: there is no unscoped search")
	}
	coordinates := make([]store.Coordinate, 0, len(raw))
	for _, value := range raw {
		coordinate, err := governance.LookupCoordinate("search", value)
		if err != nil {
			return nil, err
		}
		coordinates = append(coordinates, coordinate)
	}
	return coordinates, nil
}
