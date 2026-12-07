package search

import (
	"path/filepath"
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
// resolved to, Literal the validated --literal terms. Repo is the checkout
// the store is read from, Main the main checkout the search is stored in.
// Session is the Claude Code session running it, "" outside one.
type Request struct {
	For         []string
	Coordinates []store.Coordinate
	Literal     []string
	Semantic    string
	Context     string
	Omit        []string
	Repo        string
	Main        string
	Session     string
}

// Run is `search`: it scopes the store, scans the scope for every literal
// term, embeds the scope's chunks and the semantic query and ranks the
// records by their best chunk, asks the scorer for every scoped record
// against the context, serves the records the serving rule keeps — each with
// its best part — and stores the search, so `review` can work through it.
func Run(deps Deps, in Request) (Output, error) {
	scope, omitted, err := searchScope(in.Repo, in.Coordinates, in.Omit)
	if err != nil {
		return Output{}, err
	}

	literalHits, err := scanLiteral(in.Repo, scope, in.Literal)
	if err != nil {
		return Output{}, err
	}

	// Before Jev: a meaning pass that cannot run fails the search before
	// anything is scored, served or stored.
	semanticHits, parts, err := scanSemantic(deps.Embedder, in.Repo, scope, in.Semantic)
	if err != nil {
		return Output{}, err
	}

	items := make([]Item, 0, len(scope))
	for _, file := range scope {
		record, _ := store.ReadRecord(filepath.Join(in.Repo, store.Root, filepath.FromSlash(file.Path)), file.Kind)
		items = append(items, Item{Path: file.Path, Title: record.Title, Description: record.Description})
	}

	scores, err := deps.Scorer.Score(in.Context, items)
	if err != nil {
		if strings.Contains(err.Error(), "context too long") {
			return Output{}, finding.Errorf(finding.CodeUsage, "%v", err)
		}
		return Output{}, finding.Errorf(finding.CodeJevUnavailable, "%v; see `openrecord jev status`", err)
	}

	records, discarded := serve(scope, scores, literalHits, semanticHits, parts)

	served := make([]Entry, 0, len(records))
	for _, record := range records {
		served = append(served, Entry{Path: record.Path, Literal: record.Literal, Semantic: record.Semantic, Part: record.Part})
	}
	discardedEntries := make([]Entry, 0, len(discarded))
	for _, path := range discarded {
		discardedEntries = append(discardedEntries, Entry{Path: path})
	}

	now := deps.Clock.Now()
	inputs := Inputs{For: in.For, Literal: in.Literal, Semantic: in.Semantic, Context: in.Context, Omit: in.Omit}
	stored := New(NewID(now), deps.Scorer.Model(), inputs, served, discardedEntries, now)
	if store.ValidID(in.Session) {
		stored.Session = in.Session
	}
	if err := Save(in.Main, stored); err != nil {
		return Output{}, err
	}
	// Task 27: the session may read what this search served, and only that.
	if stored.Session != "" {
		grant := store.Grant{ID: stored.ID, Source: "search", Records: make([]string, 0, len(served))}
		for _, entry := range served {
			grant.Records = append(grant.Records, entry.Path)
		}
		if err := store.AddGrant(in.Main, stored.Session, grant); err != nil {
			return Output{}, err
		}
	}

	return Output{
		ID:        stored.ID,
		Model:     stored.Model,
		Records:   records,
		Discarded: discarded,
		Omitted:   omitted,
	}, nil
}
