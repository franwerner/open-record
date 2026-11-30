package search

import (
	"os"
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
type Request struct {
	For         []string
	Coordinates []store.Coordinate
	Literal     []string
	Semantic    string
	Context     string
	Omit        []string
	Repo        string
	Main        string
}

// Run is `search`: it makes qmd's directory ready, checks qmd runs, scopes
// the store, scans the scope for
// every literal term, asks qmd for the semantic query and the scorer for
// every scoped record against the context, serves the records the serving
// rule keeps, and stores the search — served records with the content they
// had when served — so `review` can work through it.
func Run(deps Deps, in Request) (Output, error) {
	// Before the probe: probing against a missing directory would report a
	// working qmd as broken.
	if err := deps.Qmd.Prepare(); err != nil {
		return Output{}, finding.Errorf(finding.CodeUsage, "preparing %s: %v", deps.Qmd.Dir(), err)
	}
	qmdStatus := deps.Qmd.Probe()
	if !qmdStatus.Installed {
		return Output{}, finding.Errorf(finding.CodeQmdUnavailable, "qmd is not installed; install it with `openrecord qmd install`")
	}
	if qmdStatus.Usable != nil && !*qmdStatus.Usable {
		return Output{}, finding.Errorf(finding.CodeQmdUnavailable, "qmd is on the PATH but does not run; reinstall it with `openrecord qmd install --force`")
	}

	scope, omitted, err := searchScope(in.Repo, in.Coordinates, in.Omit)
	if err != nil {
		return Output{}, err
	}

	literalHits, err := scanLiteral(in.Repo, scope, in.Literal)
	if err != nil {
		return Output{}, err
	}

	project := filepath.Base(in.Repo)
	semanticHits, err := scanSemantic(deps.Qmd, project, in.Coordinates, in.Semantic)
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

	records, discarded := serve(scope, scores, literalHits, semanticHits)

	read := readStoreFile(in.Repo)
	served := make([]Entry, 0, len(records))
	for _, record := range records {
		content, err := read(record.Path)
		if err != nil {
			return Output{}, err
		}
		served = append(served, Entry{Path: record.Path, Content: content, Literal: record.Literal, Semantic: record.Semantic})
	}
	discardedEntries := make([]Entry, 0, len(discarded))
	for _, path := range discarded {
		discardedEntries = append(discardedEntries, Entry{Path: path})
	}

	now := deps.Clock.Now()
	inputs := Inputs{For: in.For, Literal: in.Literal, Semantic: in.Semantic, Context: in.Context, Omit: in.Omit}
	stored := New(NewID(now), deps.Scorer.Model(), inputs, served, discardedEntries, now)
	if err := Save(in.Main, stored); err != nil {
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

// readStoreFile reads a record by its store-relative path: a served record's
// snapshot when a search is stored, and review open's discarded branch,
// which is never a snapshot, so the current file is read fresh on every
// call.
func readStoreFile(repo string) func(string) (string, error) {
	return func(path string) (string, error) {
		raw, err := os.ReadFile(filepath.Join(repo, store.Root, filepath.FromSlash(path)))
		if err != nil {
			return "", err
		}
		return string(raw), nil
	}
}
