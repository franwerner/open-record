package search

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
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
		Questions:   []string{"meaning"},
		Context:     "the task",
		Omit:        []string{},
		Repo:        repo,
		Main:        repo,
	}
}

func deps(e *fakeEmbedder, scorer *fakeScorer) Deps {
	return Deps{Embedder: e, Scorer: scorer, Clock: fixedClock{now: searchTime}}
}

// query and away are the query's vector and one pointing away from it, so a
// chunk given away ranks below every chunk left at the fake's default.
var (
	query = []float32{1, 0}
	away  = []float32{-1, 0}
)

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

// The serving rule on its own, with no semantic hit: the floor of three by
// score, ties by path, and the rest discarded in path order.
func TestServeKeepsTheFloorOfThreeAndDiscardsTheRestInPathOrder(t *testing.T) {
	scope := []scopedFile{{Path: recordA}, {Path: recordB}, {Path: recordC}, {Path: recordD}, {Path: recordE}}
	scores := map[string]float64{recordE: 0.1, recordC: 0.15, recordA: 0.05, recordB: 0.05, recordD: 0.0}

	records, discarded := serve(scope, scores, map[string]Literal{}, map[string]Semantic{}, map[string]Part{})
	if want := []string{recordC, recordE, recordA}; !reflect.DeepEqual(paths(records), want) {
		t.Errorf("served = %v, want %v (score descending, ties by path)", paths(records), want)
	}
	if want := []string{recordB, recordD}; !reflect.DeepEqual(discarded, want) {
		t.Errorf("discarded = %v, want %v", discarded, want)
	}
}

// Above the floor of three, a record is served for its score only when it
// scores above 0.5.
func TestServeServesAboveTheFloorOnlyScoresAboveOneHalf(t *testing.T) {
	scope := []scopedFile{{Path: recordA}, {Path: recordB}, {Path: recordC}, {Path: recordD}, {Path: recordE}}
	scores := map[string]float64{recordA: 0.9, recordB: 0.8, recordC: 0.7, recordD: 0.51, recordE: 0.5}

	records, discarded := serve(scope, scores, map[string]Literal{}, map[string]Semantic{}, map[string]Part{})
	if want := []string{recordA, recordB, recordC, recordD}; !reflect.DeepEqual(paths(records), want) {
		t.Errorf("served = %v, want %v", paths(records), want)
	}
	if want := []string{recordE}; !reflect.DeepEqual(discarded, want) {
		t.Errorf("discarded = %v, want %v: 0.5 is not above the threshold", discarded, want)
	}
}

func TestRunScoresEveryScopedRecordAndStampsTheSearch(t *testing.T) {
	repo := securityStore(t)
	scorer := &fakeScorer{scores: map[string]float64{recordE: 0.1}}

	out, err := Run(deps(&fakeEmbedder{}, scorer), request(t, repo))
	if err != nil {
		t.Fatal(err)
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

	out, err := Run(deps(&fakeEmbedder{}, &fakeScorer{scores: scores}), request(t, repo, "token", "secret", "absent"))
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
}

// The meaning pass: every scoped record is cut into chunks, the chunks and
// the --question go to the embedder in one call, question last, and each
// record found is served with its best chunk's line and first line.
func TestRunServesTheSemanticHitsFromTheEmbedder(t *testing.T) {
	repo := securityStore(t)
	writeRecord(t, repo, recordB, "about b", "## Context\n\nnothing\n\n## Decision\n\nthe part that matches\nsecond line")
	decision := "## Decision\n\nthe part that matches\nsecond line"
	embedder := &fakeEmbedder{vectors: map[string][]float32{"meaning": query, decision: query}}

	out, err := Run(deps(embedder, &fakeScorer{}), request(t, repo))
	if err != nil {
		t.Fatal(err)
	}
	if len(embedder.calls) != 1 {
		t.Fatalf("embedder called %d times, want once", len(embedder.calls))
	}
	sent := embedder.calls[0]
	if sent[len(sent)-1] != "meaning" {
		t.Errorf("last text sent = %q, want the --question", sent[len(sent)-1])
	}
	for _, text := range sent {
		if strings.Contains(text, "the group") || strings.Contains(text, "status:") {
			t.Errorf("sent %q: the index and frontmatter are never embedded", text)
		}
	}
	if want := 5 + 2 + 1; len(sent) != want { // five headers, b's two sections, the query
		t.Errorf("sent %d texts, want %d: %q", len(sent), want, sent)
	}
	byPath := map[string]Record{}
	for _, record := range out.Records {
		byPath[record.Path] = record
	}
	if got := byPath[recordB].Semantic; got == nil || *got != (Semantic{Line: 11, Text: "## Decision"}) {
		t.Errorf("semantic hit on b = %+v, want its Decision section at line 11", got)
	}
	if got := byPath[recordA].Semantic; got == nil || *got != (Semantic{Line: 1, Text: "t"}) {
		t.Errorf("semantic hit on a = %+v, want its header (the title) at line 1", got)
	}
}

// The meaning pass keeps the top SemanticHits records by best chunk; one
// ranked below them is no semantic hit, and is served only if it earns it.
func TestRunKeepsOnlyTheTopSemanticHits(t *testing.T) {
	repo := project(t)
	var all []string
	for index := range SemanticHits + 1 {
		path := "decisions/api/security/r" + string(rune('a'+index)) + ".md"
		writeRecord(t, repo, path, "about "+path, "nothing to see")
		all = append(all, path)
	}
	last := all[len(all)-1]
	embedder := &fakeEmbedder{vectors: map[string][]float32{"meaning": query, "t\nabout " + last: away}}
	scorer := &fakeScorer{scores: map[string]float64{all[0]: 0.5, all[1]: 0.5, all[2]: 0.5}}

	out, err := Run(deps(embedder, scorer), request(t, repo))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(out.Discarded, []string{last}) {
		t.Errorf("discarded = %v, want only %s, ranked below the top %d", out.Discarded, last, SemanticHits)
	}
	if len(out.Records) != SemanticHits {
		t.Errorf("served %d records, want %d", len(out.Records), SemanticHits)
	}
	for _, record := range out.Records {
		if record.Semantic == nil {
			t.Errorf("%s served without its semantic hit", record.Path)
		}
	}
}

// Several questions: they all go to the embedder in the same call, after
// the chunks and in order; every record is served by its best chunk against
// whichever question fits it, and that chunk is its part.
func TestRunServesEachRecordByItsBestQuestion(t *testing.T) {
	repo := securityStore(t)
	writeRecord(t, repo, recordA, "about a", "## Context\n\nnothing\n\n## Decision\n\nanswers the second question")
	writeRecord(t, repo, recordB, "about b", "## Context\n\nanswers the first question\n\n## Decision\n\nnothing")
	aDecision := "## Decision\n\nanswers the second question"
	bContext := "## Context\n\nanswers the first question"
	second := []float32{0, -1}
	embedder := &fakeEmbedder{vectors: map[string][]float32{
		"first": query, "second": second, aDecision: second, bContext: query,
	}}
	in := request(t, repo)
	in.Questions = []string{"first", "second"}

	out, err := Run(deps(embedder, &fakeScorer{}), in)
	if err != nil {
		t.Fatal(err)
	}
	if len(embedder.calls) != 1 {
		t.Fatalf("embedder called %d times, want once", len(embedder.calls))
	}
	sent := embedder.calls[0]
	if got := sent[len(sent)-2:]; !reflect.DeepEqual(got, []string{"first", "second"}) {
		t.Errorf("last texts sent = %q, want both questions, in order", got)
	}
	byPath := map[string]Record{}
	for _, record := range out.Records {
		byPath[record.Path] = record
	}
	if got := byPath[recordA].Part; got == nil || *got != (Part{Line: 11, Text: aDecision}) {
		t.Errorf("a's part = %+v, want its Decision, closest to the second question", got)
	}
	if got := byPath[recordB].Part; got == nil || *got != (Part{Line: 7, Text: bContext}) {
		t.Errorf("b's part = %+v, want its Context, closest to the first question", got)
	}
	stored, err := Load(repo, out.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(stored.Inputs.Questions, []string{"first", "second"}) {
		t.Errorf("stored questions = %q, want both", stored.Inputs.Questions)
	}
}

// Asking more questions never serves more semantic hits: the top
// SemanticHits records by their best chunk against any question, not the
// top SemanticHits per question.
func TestRunKeepsTheTopSemanticHitsAcrossQuestions(t *testing.T) {
	repo := project(t)
	var all []string
	vectors := map[string][]float32{"first": query, "second": {0, 1}}
	for index := range SemanticHits + 1 {
		path := "decisions/api/security/r" + string(rune('a'+index)) + ".md"
		writeRecord(t, repo, path, "about "+path, "nothing to see")
		all = append(all, path)
		if index%2 == 0 {
			vectors["t\nabout "+path] = query // the rest stay at {0, 1}, the second question
		}
	}
	in := request(t, repo)
	in.Questions = []string{"first", "second"}

	out, err := Run(deps(&fakeEmbedder{vectors: vectors}, &fakeScorer{}), in)
	if err != nil {
		t.Fatal(err)
	}
	hits := 0
	for _, record := range out.Records {
		if record.Semantic != nil {
			hits++
		}
	}
	if hits != SemanticHits {
		t.Errorf("%d semantic hits, want %d whatever the number of questions", hits, SemanticHits)
	}
	if !reflect.DeepEqual(out.Discarded, []string{all[len(all)-1]}) {
		t.Errorf("discarded = %v, want only the last by path, every record tying at its best question", out.Discarded)
	}
}

// A failed embeddings request fails the whole search before Jev is asked
// and before anything is stored.
func TestRunFailsWhenTheEmbedderFails(t *testing.T) {
	repo := securityStore(t)
	scorer := &fakeScorer{}
	_, err := Run(deps(&fakeEmbedder{err: errors.New("embeddings: HTTP 401: no")}, scorer), request(t, repo))
	if f := wantCode(t, err, finding.CodeEmbeddingsUnavailable); f.Message != "embeddings: HTTP 401: no; see `openrecord embeddings status`" {
		t.Errorf("message = %q", f.Message)
	}
	if scorer.calls != 0 {
		t.Errorf("scorer called %d times after the meaning pass failed", scorer.calls)
	}
	if _, err := os.Stat(filepath.Join(repo, store.Root, ".searches")); !os.IsNotExist(err) {
		t.Errorf(".searches exists (%v); a failed search stores nothing", err)
	}
}

// Task 28 S17: a model that cannot be reached may be the guard's sandbox,
// which has no network and keeps any call piped or chained with other
// commands; the finding says so and says to run the command on its own.
func TestNetworkAdviceNamesTheSandboxAndTheWayOut(t *testing.T) {
	for _, want := range []string{"sandbox", "no network", "`|`", "`;`", "`&&`", "redirect", "`$(...)`", "`openrecord` command on its own"} {
		if !strings.Contains(NetworkAdvice, want) {
			t.Errorf("NetworkAdvice lacks %q: %s", want, NetworkAdvice)
		}
	}
}

func TestRunStoresTheSearchWithServedParts(t *testing.T) {
	repo := securityStore(t)
	scorer := &fakeScorer{scores: map[string]float64{recordA: 0.9}}
	in := request(t, repo, "zzz")
	in.Omit = []string{recordB}

	out, err := Run(deps(&fakeEmbedder{}, scorer), in)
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
	wantInputs := Inputs{For: in.For, Literal: in.Literal, Questions: []string{"meaning"}, Context: "the task", Omit: in.Omit}
	if !reflect.DeepEqual(stored.Inputs, wantInputs) {
		t.Errorf("inputs = %+v, want %+v", stored.Inputs, wantInputs)
	}
	// Four records are scoped once b is omitted, and in a store this small
	// every one is among the top semantic hits, so every one is served.
	if len(stored.Served) != 4 || stored.Served[0].Part == nil {
		t.Errorf("served = %+v, want 4 entries with their parts", stored.Served)
	}
	for _, entry := range stored.Discarded {
		if entry.Part != nil {
			t.Errorf("discarded %s carries a part; only served records do", entry.Path)
		}
	}
	raw, err := os.ReadFile(filepath.Join(repo, store.Root, ".searches", out.ID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "nothing to see") || strings.Contains(string(raw), `"content"`) {
		t.Errorf("the stored search snapshots record files: %s", raw)
	}
}

func TestRunOmitRemovesScopedRecordsAndCountsOnlyThose(t *testing.T) {
	repo := securityStore(t)
	in := request(t, repo)
	in.Omit = []string{"/" + store.Root + "/" + recordA, recordB, "decisions/api/security/nope.md", "  "}
	embedder := &fakeEmbedder{}

	out, err := Run(deps(embedder, &fakeScorer{}), in)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range embedder.calls[0] {
		if strings.Contains(text, "about "+recordA) || strings.Contains(text, "about "+recordB) {
			t.Errorf("embedded %q; an omitted record is never embedded", text)
		}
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

func TestRunMapsScorerFailures(t *testing.T) {
	repo := securityStore(t)
	_, err := Run(deps(&fakeEmbedder{}, &fakeScorer{err: errors.New("jev: context too long for one request")}), request(t, repo))
	if f := wantCode(t, err, finding.CodeUsage); f.Message != "jev: context too long for one request" {
		t.Errorf("message = %q", f.Message)
	}
	_, err = Run(deps(&fakeEmbedder{}, &fakeScorer{err: errors.New("jev: 503")}), request(t, repo))
	if f := wantCode(t, err, finding.CodeJevUnavailable); f.Message != "jev: 503; see `openrecord jev status`" {
		t.Errorf("message = %q", f.Message)
	}
}

// Task 28 S17: only a request that got no answer at all may be the
// sandbox; an HTTP status or a short answer reached the model, so the
// finding does not send the agent to the sandbox.
func TestOnlyAnUnreachableModelGetsTheSandboxAdvice(t *testing.T) {
	repo := securityStore(t)
	denied := fmt.Errorf("embeddings: %w", &url.Error{Op: "Post", URL: "https://openrouter.ai/api/v1/embeddings", Err: errors.New("user denied")})
	_, err := Run(deps(&fakeEmbedder{err: denied}, &fakeScorer{}), request(t, repo))
	if f := wantCode(t, err, finding.CodeEmbeddingsUnavailable); !strings.HasSuffix(f.Message, ". "+NetworkAdvice) {
		t.Errorf("unreachable embeddings: message = %q, want the sandbox advice", f.Message)
	}
	_, err = Run(deps(&fakeEmbedder{}, &fakeScorer{err: &url.Error{Op: "Post", URL: "https://openrouter.ai/api/v1/chat/completions", Err: errors.New("user denied")}}), request(t, repo))
	if f := wantCode(t, err, finding.CodeJevUnavailable); !strings.HasSuffix(f.Message, ". "+NetworkAdvice) {
		t.Errorf("unreachable Jev: message = %q, want the sandbox advice", f.Message)
	}
	short := errors.New("embeddings: endpoint returned 60 vectors for 61 inputs")
	_, err = Run(deps(&fakeEmbedder{err: short}, &fakeScorer{}), request(t, repo))
	if f := wantCode(t, err, finding.CodeEmbeddingsUnavailable); strings.Contains(f.Message, NetworkAdvice) {
		t.Errorf("a short answer reached the model: message = %q", f.Message)
	}
}

func TestRunEmbedsTheRecordsOfASpecsCoordinate(t *testing.T) {
	repo := project(t)
	writeRecord(t, repo, "specs/flow/x.md", "x", "body")
	in := request(t, repo)
	in.Coordinates = []store.Coordinate{mustCoordinate(t, "specs/flow")}

	out, err := Run(deps(&fakeEmbedder{}, &fakeScorer{}), in)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Records) != 1 || out.Records[0].Path != "specs/flow/x.md" || out.Records[0].Semantic == nil {
		t.Errorf("served = %+v, want specs/flow/x.md with its semantic hit", out.Records)
	}
}

// A scoped record whose frontmatter does not parse is reported by validate,
// never by search: search leaves it out of the meaning pass and still
// answers, as it did before the meaning pass was its own.
func TestRunLeavesAnUnparseableRecordOutOfTheMeaningPass(t *testing.T) {
	repo := securityStore(t)
	broken := filepath.Join(repo, store.Root, "decisions", "api", "security", "broken.md")
	if err := os.WriteFile(broken, []byte("just text, no frontmatter\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	embedder := &fakeEmbedder{}

	out, err := Run(deps(embedder, &fakeScorer{}), request(t, repo))
	if err != nil {
		t.Fatalf("search failed on one unparseable record: %v", err)
	}
	for _, record := range out.Records {
		if record.Path == "decisions/api/security/broken.md" && record.Semantic != nil {
			t.Errorf("the unparseable record got a semantic hit: %+v", record)
		}
	}
}

// Every served record carries its best part — the chunk closest to the
// question, whole, with the line it starts at — whatever served it:
// a semantic hit, Jev's score alone, or a literal hit alone. The stored
// search keeps the same part.
func TestRunGivesEveryServedRecordItsBestPart(t *testing.T) {
	repo := project(t)
	var top []string
	for index := range SemanticHits {
		path := "decisions/api/security/r" + string(rune('a'+index)) + ".md"
		writeRecord(t, repo, path, "about "+path, "nothing to see")
		top = append(top, path)
	}
	byJev := "decisions/api/security/x-jev.md"
	byLiteral := "decisions/api/security/y-literal.md"
	writeRecord(t, repo, byJev, "about jev", "## Context\n\nnothing\n\n## Decision\n\nthe closest part\nsecond line")
	writeRecord(t, repo, byLiteral, "about literal", "the TOKEN is here")
	decision := "## Decision\n\nthe closest part\nsecond line"
	embedder := &fakeEmbedder{vectors: map[string][]float32{
		"meaning":               query,
		"t\nabout jev":          away,
		"## Context\n\nnothing": away,
		decision:                {-1, 0.5},
		"t\nabout literal":      away,
	}}
	scorer := &fakeScorer{scores: map[string]float64{byJev: 0.9}}

	out, err := Run(deps(embedder, scorer), request(t, repo, "token"))
	if err != nil {
		t.Fatal(err)
	}
	if len(embedder.calls) != 1 {
		t.Errorf("embedder called %d times, want once: the parts cost no extra request", len(embedder.calls))
	}
	byPath := map[string]Record{}
	for _, record := range out.Records {
		byPath[record.Path] = record
	}
	want := map[string]Part{
		top[0]:    {Line: 1, Text: "t\nabout " + top[0]},
		byJev:     {Line: 11, Text: decision},
		byLiteral: {Line: 1, Text: "t\nabout literal"},
	}
	for path, part := range want {
		record, served := byPath[path]
		if !served {
			t.Fatalf("%s not served: %v", path, paths(out.Records))
		}
		if record.Part == nil || *record.Part != part {
			t.Errorf("part of %s = %+v, want %+v", path, record.Part, part)
		}
	}
	if byPath[byJev].Semantic != nil || byPath[byLiteral].Semantic != nil {
		t.Errorf("records ranked below the top %d carry a semantic hit", SemanticHits)
	}
	if byPath[byLiteral].Literal == nil {
		t.Error("the literal hit was lost")
	}
	for _, record := range out.Records {
		if record.Part == nil {
			t.Errorf("%s served without its part", record.Path)
		}
	}

	stored, err := Load(repo, out.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range stored.Served {
		if part, ok := want[entry.Path]; ok && (entry.Part == nil || *entry.Part != part) {
			t.Errorf("stored part of %s = %+v, want %+v", entry.Path, entry.Part, part)
		}
	}
}

// The benches name the serving rule a recorded run measured from this
// constant, so its value is pinned where the rule is documented.
func TestServingThresholdIsAHalf(t *testing.T) {
	if ServingThreshold != 0.5 {
		t.Errorf("ServingThreshold = %v, want 0.5", ServingThreshold)
	}
}

// Task 27: a search made in a Claude session grants that session its served
// records, never the discarded ones, and stores the session with the search.
// Task 28 S16: a search run in a session stores the session with the search
// and grants nothing; reading follows the review (review mark).
func TestRunInASessionStoresTheSessionAndGrantsNothing(t *testing.T) {
	repo := securityStore(t)
	in := request(t, repo)
	in.Session = "session-1"

	out, err := Run(deps(&fakeEmbedder{}, &fakeScorer{}), in)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Records) == 0 {
		t.Fatal("the fixture must serve something for this test to mean anything")
	}
	if _, err := os.Stat(filepath.Join(repo, store.Root, store.GrantsDir)); !os.IsNotExist(err) {
		t.Errorf("a search wrote grants before any review: %v", err)
	}
	stored, err := Load(repo, out.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Session != "session-1" {
		t.Errorf("stored search session = %q", stored.Session)
	}
}

func TestRunWithoutASessionGrantsNothing(t *testing.T) {
	repo := securityStore(t)
	if _, err := Run(deps(&fakeEmbedder{}, &fakeScorer{}), request(t, repo)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(repo, store.Root, store.GrantsDir)); !os.IsNotExist(err) {
		t.Errorf("a search outside a session wrote grants: %v", err)
	}
}
