package search

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

const (
	recordA = "decisions/api/security/a.md"
	recordB = "decisions/api/security/b.md"
	recordC = "decisions/api/security/c.md"
	recordD = "decisions/api/security/d.md"
	recordE = "decisions/api/security/e.md"
)

// securityStore is a store with five decisions under decisions/api/security
// and the concern's index, which search never scopes.
func securityStore(t *testing.T) string {
	t.Helper()
	repo := project(t)
	for _, path := range []string{recordA, recordB, recordC, recordD, recordE} {
		writeRecord(t, repo, path, "about "+path, "nothing to see")
	}
	writeRecord(t, repo, "decisions/api/security/"+store.IndexFile, "the group", "token everywhere")
	return repo
}

func request(t *testing.T, repo string, literal ...string) Request {
	t.Helper()
	if len(literal) == 0 {
		literal = []string{"absent-term"}
	}
	return Request{
		For:         []string{"decisions/api/security"},
		Coordinates: []store.Coordinate{mustCoordinate(t, "decisions/api/security")},
		Literal:     literal,
		Semantic:    "meaning",
		Context:     "the task",
		Omit:        []string{},
		Repo:        repo,
		Main:        repo,
	}
}

func deps(q *fakeQmd, scorer *fakeScorer) Deps {
	return Deps{Qmd: q, Scorer: scorer, Clock: fixedClock{now: searchTime}}
}

var apiCollection = []string{"proj-decisions-api"}

func paths(records []Record) []string {
	out := make([]string, len(records))
	for index, record := range records {
		out[index] = record.Path
	}
	return out
}

func TestLiteralTermsNeedsOneToTen(t *testing.T) {
	_, err := LiteralTerms(nil)
	if f := wantCode(t, err, finding.CodeUsage); f.Message != "search needs --literal" {
		t.Errorf("message = %q", f.Message)
	}
	eleven := strings.Split("a b c d e f g h i j k", " ")
	_, err = LiteralTerms(eleven)
	if f := wantCode(t, err, finding.CodeUsage); f.Message != "search allows at most 10 --literal terms, got 11" {
		t.Errorf("message = %q", f.Message)
	}
	terms, err := LiteralTerms(eleven[:10])
	if err != nil || !reflect.DeepEqual(terms, eleven[:10]) {
		t.Errorf("ten terms = %v, %v; want them back unchanged", terms, err)
	}
}

func TestRunRefusesWhenQmdIsMissingOrBroken(t *testing.T) {
	repo := securityStore(t)
	broken := false
	for name, status := range map[string]QmdStatus{
		"qmd is not installed; install it with `openrecord qmd install`":                          {},
		"qmd is on the PATH but does not run; reinstall it with `openrecord qmd install --force`": {Installed: true, Usable: &broken},
	} {
		scorer := &fakeScorer{}
		_, err := Run(deps(&fakeQmd{status: status}, scorer), request(t, repo))
		if f := wantCode(t, err, finding.CodeQmdUnavailable); f.Message != name {
			t.Errorf("message = %q, want %q", f.Message, name)
		}
		if scorer.calls != 0 {
			t.Errorf("scorer called %d times with qmd unavailable", scorer.calls)
		}
	}
}

// qmd's directory is made ready before qmd is probed against it: a probe
// against a missing directory would report a working qmd as broken. One
// that cannot be prepared stops the search before qmd runs.
func TestRunPreparesQmdsDirectoryBeforeProbing(t *testing.T) {
	repo := securityStore(t)
	q := readyQmd(apiCollection)
	if _, err := Run(deps(q, &fakeScorer{}), request(t, repo)); err != nil {
		t.Fatal(err)
	}
	if len(q.calls) < 2 || q.calls[0] != "prepare" || q.calls[1] != "probe" {
		t.Errorf("calls = %v, want prepare then probe first", q.calls)
	}

	broken := &fakeQmd{dir: "/abs/.qmd", prepareErr: errors.New("permission denied"), status: QmdStatus{Installed: true}}
	scorer := &fakeScorer{}
	_, err := Run(deps(broken, scorer), request(t, repo))
	if f := wantCode(t, err, finding.CodeUsage); f.Message != "preparing /abs/.qmd: permission denied" {
		t.Errorf("message = %q", f.Message)
	}
	if !reflect.DeepEqual(broken.calls, []string{"prepare"}) || scorer.calls != 0 {
		t.Errorf("calls = %v, scorer calls = %d; want only prepare", broken.calls, scorer.calls)
	}
}

func TestRunServesTheFloorOfThreeAndDiscardsTheRestInPathOrder(t *testing.T) {
	repo := securityStore(t)
	scorer := &fakeScorer{scores: map[string]float64{recordE: 0.1, recordC: 0.15, recordA: 0.05, recordB: 0.05, recordD: 0.0}}

	out, err := Run(deps(readyQmd(apiCollection), scorer), request(t, repo))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{recordC, recordE, recordA}; !reflect.DeepEqual(paths(out.Records), want) {
		t.Errorf("served = %v, want %v (score descending, ties by path)", paths(out.Records), want)
	}
	if want := []string{recordB, recordD}; !reflect.DeepEqual(out.Discarded, want) {
		t.Errorf("discarded = %v, want %v", out.Discarded, want)
	}
	if len(scorer.items) != 5 {
		t.Errorf("scored %d items, want the 5 records and never the index", len(scorer.items))
	}
	if out.Model != "fake/model-1" || !strings.HasPrefix(out.ID, "20261130T120000Z-") {
		t.Errorf("id/model = %q/%q, want the clock's stamp and the scorer's model", out.ID, out.Model)
	}
}

func TestRunServesEveryRecordAboveTheThresholdAndEveryHit(t *testing.T) {
	repo := securityStore(t)
	writeRecord(t, repo, recordD, "d", "line one\nthe TOKEN is here\nand token again, Secret too")
	scores := map[string]float64{recordA: 0.9, recordB: 0.8, recordC: 0.7, recordE: 0.21}
	q := readyQmd(apiCollection,
		Hit{File: "qmd://proj-decisions-api/security/b.md", Line: 4, Snippet: "  first  \nsecond"},
		Hit{File: "qmd://proj-decisions-api/security/b.md", Line: 9, Snippet: "later hit"},
		Hit{File: "qmd://proj-decisions-api/security/" + store.IndexFile, Line: 1, Snippet: "group"},
		Hit{File: "qmd://other-collection/security/a.md", Line: 1, Snippet: "unknown"},
		Hit{File: "no-slash", Line: 1, Snippet: "x"},
	)

	out, err := Run(deps(q, &fakeScorer{scores: scores}), request(t, repo, "token", "secret", "absent"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{recordA, recordB, recordC, recordE, recordD}; !reflect.DeepEqual(paths(out.Records), want) {
		t.Fatalf("served = %v, want %v", paths(out.Records), want)
	}
	if len(out.Discarded) != 0 {
		t.Errorf("discarded = %v, want none", out.Discarded)
	}
	byPath := map[string]Record{}
	for _, record := range out.Records {
		byPath[record.Path] = record
	}
	wantLiteral := Literal{Terms: []string{"token", "secret"}, Line: 8, Text: "the TOKEN is here", Hits: 2} // line 8 of the file, frontmatter included
	if got := byPath[recordD].Literal; got == nil || !reflect.DeepEqual(*got, wantLiteral) {
		t.Errorf("literal hit on d = %+v, want %+v", got, wantLiteral)
	}
	if got := byPath[recordB].Semantic; got == nil || *got != (Semantic{Line: 4, Text: "first"}) {
		t.Errorf("semantic hit on b = %+v, want qmd's first hit, first snippet line", got)
	}
	if byPath[recordA].Semantic != nil || byPath[recordA].Literal != nil {
		t.Errorf("a = %+v, want served on score alone", byPath[recordA])
	}
	if !reflect.DeepEqual(q.queried, apiCollection) {
		t.Errorf("queried %v, want %v", q.queried, apiCollection)
	}
}

func TestRunStoresTheSearchWithServedSnapshots(t *testing.T) {
	repo := securityStore(t)
	scorer := &fakeScorer{scores: map[string]float64{recordA: 0.9}}
	in := request(t, repo, "zzz")
	in.Omit = []string{recordB}

	out, err := Run(deps(readyQmd(apiCollection), scorer), in)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := Load(repo, out.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !stored.CreatedAt.Equal(searchTime) || stored.Model != "fake/model-1" {
		t.Errorf("stored at %v by %q, want the clock's time and the scorer's model", stored.CreatedAt, stored.Model)
	}
	wantInputs := Inputs{For: in.For, Literal: in.Literal, Semantic: "meaning", Context: "the task", Omit: in.Omit}
	if !reflect.DeepEqual(stored.Inputs, wantInputs) {
		t.Errorf("inputs = %+v, want %+v", stored.Inputs, wantInputs)
	}
	if len(stored.Served) != 3 || !strings.Contains(stored.Served[0].Content, "nothing to see") {
		t.Errorf("served = %+v, want 3 entries with their content snapshotted", stored.Served)
	}
	for _, entry := range stored.Discarded {
		if entry.Content != "" {
			t.Errorf("discarded %s carries content; it is read only when opened", entry.Path)
		}
	}
}

func TestRunOmitRemovesScopedRecordsAndCountsOnlyThose(t *testing.T) {
	repo := securityStore(t)
	in := request(t, repo)
	in.Omit = []string{"/" + store.Root + "/" + recordA, recordB, "decisions/api/security/nope.md", "  "}

	out, err := Run(deps(readyQmd(apiCollection), &fakeScorer{}), in)
	if err != nil {
		t.Fatal(err)
	}
	if out.Omitted != 2 {
		t.Errorf("omitted = %d, want 2 (a and b; an unscoped path counts zero)", out.Omitted)
	}
	all := append(paths(out.Records), out.Discarded...)
	for _, path := range all {
		if path == recordA || path == recordB {
			t.Errorf("%s was omitted but still appears", path)
		}
	}
}

func TestRunRefusesWhenTheIndexIsMissingBeforeScoring(t *testing.T) {
	repo := securityStore(t)
	coordinates := []store.Coordinate{mustCoordinate(t, "decisions/api/security"), mustCoordinate(t, "specs")}
	for want, registered := range map[string][]string{
		"no qmd index for this project yet; run `openrecord qmd index`":       nil,
		"qmd index is missing proj-specs; run `openrecord qmd index`":         {"proj-decisions-api"},
		"qmd index is missing proj-decisions-api; run `openrecord qmd index`": {"proj-specs", "unrelated"},
	} {
		scorer := &fakeScorer{}
		in := request(t, repo)
		in.Coordinates = coordinates
		_, err := Run(deps(readyQmd(registered), scorer), in)
		if f := wantCode(t, err, finding.CodeQmdNotIndexed); f.Message != want {
			t.Errorf("message = %q, want %q", f.Message, want)
		}
		if scorer.calls != 0 {
			t.Errorf("scorer called before the index check passed")
		}
	}
}

func TestRunReportsEachQmdFailure(t *testing.T) {
	repo := securityStore(t)
	boom := errors.New("boom")
	cases := map[string]*fakeQmd{
		"qmd collection list: boom; see `openrecord qmd status`":            {status: QmdStatus{Installed: true}, listErr: boom},
		"qmd capabilities: boom; see `openrecord qmd status`":               {status: QmdStatus{Installed: true}, registered: apiCollection, embedErr: boom},
		"qmd's embedding model is unavailable; see `openrecord qmd status`": {status: QmdStatus{Installed: true}, registered: apiCollection},
		"qmd query: boom; see `openrecord qmd status`":                      {status: QmdStatus{Installed: true}, registered: apiCollection, embed: true, queryErr: boom},
	}
	for want, q := range cases {
		_, err := Run(deps(q, &fakeScorer{}), request(t, repo))
		if f := wantCode(t, err, finding.CodeQmdUnavailable); f.Message != want {
			t.Errorf("message = %q, want %q", f.Message, want)
		}
	}
}

func TestRunMapsScorerFailures(t *testing.T) {
	repo := securityStore(t)
	_, err := Run(deps(readyQmd(apiCollection), &fakeScorer{err: errors.New("jev: context too long for one request")}), request(t, repo))
	if f := wantCode(t, err, finding.CodeUsage); f.Message != "jev: context too long for one request" {
		t.Errorf("message = %q", f.Message)
	}
	_, err = Run(deps(readyQmd(apiCollection), &fakeScorer{err: errors.New("jev: 503")}), request(t, repo))
	if f := wantCode(t, err, finding.CodeJevUnavailable); f.Message != "jev: 503; see `openrecord jev status`" {
		t.Errorf("message = %q", f.Message)
	}
}

func TestRunQueriesTheSpecsCollectionForASpecsCoordinate(t *testing.T) {
	repo := project(t)
	writeRecord(t, repo, "specs/flow/x.md", "x", "body")
	in := request(t, repo)
	in.Coordinates = []store.Coordinate{mustCoordinate(t, "specs/flow")}
	q := readyQmd([]string{"proj-specs"})

	out, err := Run(deps(q, &fakeScorer{}), in)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(q.queried, []string{"proj-specs"}) {
		t.Errorf("queried %v, want the specs collection for a specs coordinate", q.queried)
	}
	if !reflect.DeepEqual(paths(out.Records), []string{"specs/flow/x.md"}) {
		t.Errorf("served = %v", paths(out.Records))
	}
}
