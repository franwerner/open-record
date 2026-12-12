package search

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// Output is the one thing `search` writes to stdout.
type Output struct {
	ID        string   `json:"id"`
	Model     string   `json:"model"`
	Records   []Record `json:"records"`
	Discarded []string `json:"discarded"`
	Omitted   int      `json:"omitted"`
}

// Request is what `search` was asked, already parsed: For holds the --for
// values as given (stored with the search), Coordinates the coordinates they
// resolved to, Literal the validated --literal terms, Questions the
// validated --question values. Repo is the checkout
// the store is read from, Main the main checkout the search is stored in.
// Session is the Claude Code session running it, "" outside one.
type Request struct {
	For         []string
	Coordinates []store.Coordinate
	Literal     []string
	Questions   []string
	Context     string
	Omit        []string
	Repo        string
	Main        string
	Session     string
}

// Run is `search`: it scopes the store from --for and --omit, ranks the
// scope (rank) and stores the result (keep), so `review` can work through
// it.
func Run(deps Deps, in Request) (Output, error) {
	scope, omitted, err := searchScope(in.Repo, in.Coordinates, in.Omit)
	if err != nil {
		return Output{}, err
	}

	records, discarded, err := rank(deps, in.Repo, scope, in.Literal, in.Questions, in.Context)
	if err != nil {
		return Output{}, err
	}

	inputs := Inputs{For: in.For, Literal: in.Literal, Questions: in.Questions, Context: in.Context, Omit: in.Omit}
	stored, err := keep(deps, in.Main, in.Session, inputs, records, discarded)
	if err != nil {
		return Output{}, err
	}

	return Output{
		ID:        stored.ID,
		Model:     stored.Model,
		Records:   records,
		Discarded: discarded,
		Omitted:   omitted,
	}, nil
}

// ScopeRequest is a search over a scope its caller already chose, record by
// record: `impact --files` ranks the records it found for some files this
// way (task 28). Paths are store paths of records (decisions/... or
// specs/...); Files are the code files that chose them, stored with the
// search. Literal may be empty; Questions holds at least one question.
type ScopeRequest struct {
	Paths     []string
	Files     []string
	Literal   []string
	Questions []string
	Context   string
	Repo      string
	Main      string
	Session   string
}

// RunScope ranks the given records exactly as a search ranks its scope and
// stores the result the same way, so it is reviewed, measured and granted
// like any search. Duplicate paths count once.
func RunScope(deps Deps, in ScopeRequest) (Output, error) {
	seen := map[string]bool{}
	var paths []string
	for _, path := range in.Paths {
		if !seen[path] {
			seen[path] = true
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	scope := make([]scopedFile, 0, len(paths))
	for _, path := range paths {
		kind := store.Decisions
		if strings.HasPrefix(path, string(store.Specs)+"/") {
			kind = store.Specs
		}
		scope = append(scope, scopedFile{Path: path, Kind: kind})
	}

	records, discarded, err := rank(deps, in.Repo, scope, in.Literal, in.Questions, in.Context)
	if err != nil {
		return Output{}, err
	}

	literal := in.Literal
	if literal == nil {
		literal = []string{}
	}
	inputs := Inputs{For: []string{}, Files: in.Files, Literal: literal, Questions: in.Questions, Context: in.Context}
	stored, err := keep(deps, in.Main, in.Session, inputs, records, discarded)
	if err != nil {
		return Output{}, err
	}
	return Output{ID: stored.ID, Model: stored.Model, Records: records, Discarded: discarded}, nil
}

// rank is everything a search does after its scope is known, whoever chose
// the scope: it scans the scope for every literal term, embeds the scope's
// chunks and every question and ranks the records by their best chunk
// against any question,
// asks the scorer for every scoped record against the context, and returns
// the records the serving rule keeps — each with its best part — and the
// rest of the scope as discarded.
func rank(deps Deps, repo string, scope []scopedFile, literal, questions []string, context string) ([]Record, []string, error) {
	literalHits, err := scanLiteral(repo, scope, literal)
	if err != nil {
		return nil, nil, err
	}

	// Before Jev: a meaning pass that cannot run fails the search before
	// anything is scored, served or stored.
	semanticHits, parts, err := scanSemantic(deps.Embedder, repo, scope, questions)
	if err != nil {
		return nil, nil, err
	}

	items := make([]Item, 0, len(scope))
	for _, file := range scope {
		record, _ := store.ReadRecord(filepath.Join(repo, store.Root, filepath.FromSlash(file.Path)), file.Kind)
		items = append(items, Item{Path: file.Path, Title: record.Title, Description: record.Description})
	}

	scores, err := deps.Scorer.Score(context, items)
	if err != nil {
		if strings.Contains(err.Error(), "context too long") {
			return nil, nil, finding.Errorf(finding.CodeUsage, "%v", err)
		}
		return nil, nil, finding.Errorf(finding.CodeJevUnavailable, "%v; see `openrecord jev status`", err)
	}

	records, discarded := serve(scope, scores, literalHits, semanticHits, parts)
	return records, discarded, nil
}

// keep stores a ranked search under a new id in the main checkout and, when
// a Claude Code session ran it, grants that session its served records and
// only those (task 27).
func keep(deps Deps, main, session string, inputs Inputs, records []Record, discarded []string) (*Search, error) {
	served := make([]Entry, 0, len(records))
	for _, record := range records {
		served = append(served, Entry{Path: record.Path, Literal: record.Literal, Semantic: record.Semantic, Part: record.Part})
	}
	discardedEntries := make([]Entry, 0, len(discarded))
	for _, path := range discarded {
		discardedEntries = append(discardedEntries, Entry{Path: path})
	}

	now := deps.Clock.Now()
	stored := New(NewID(now), deps.Scorer.Model(), inputs, served, discardedEntries, now)
	if store.ValidID(session) {
		stored.Session = session
	}
	if err := Save(main, stored); err != nil {
		return nil, err
	}
	if stored.Session != "" {
		grant := store.Grant{ID: stored.ID, Source: "search", Records: make([]string, 0, len(served))}
		for _, entry := range served {
			grant.Records = append(grant.Records, entry.Path)
		}
		if err := store.AddGrant(main, stored.Session, grant); err != nil {
			return nil, err
		}
	}
	return stored, nil
}
