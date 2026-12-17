package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/search"
)

func TestQmdChunkerKeepsAShortDocumentWhole(t *testing.T) {
	text := "---\ntitle: x\n---\n\n## Context\n\nShort.\n"
	pieces := qmdChunkDocument(text)
	if len(pieces) != 1 || pieces[0].Text != text || pieces[0].Pos != 0 {
		t.Fatalf("pieces = %#v, want the whole text once", pieces)
	}
}

func TestQmdChunkerCutsALongDocumentAtAHeading(t *testing.T) {
	paragraph := strings.Repeat("word ", 100) + "\n\n"
	text := "## One\n\n" + strings.Repeat(paragraph, 6) + "## Two\n\n" + strings.Repeat(paragraph, 6)
	pieces := qmdChunkDocument(text)
	if len(pieces) < 2 {
		t.Fatalf("got %d pieces, want the document cut", len(pieces))
	}
	if !strings.HasPrefix(text[pieces[0].Pos+len(pieces[0].Text):], "\n## Two") {
		t.Fatalf("first piece ends at %q, want the cut right before the second heading",
			firstBytes([]byte(text[pieces[0].Pos+len(pieces[0].Text):]), 20))
	}
	if pieces[1].Pos >= pieces[0].Pos+len(pieces[0].Text) {
		t.Fatalf("second piece starts at %d, want it to overlap the first", pieces[1].Pos)
	}
}

func TestPartChunksGiveAHeaderAndOneChunkPerPartWithFileLines(t *testing.T) {
	raw := "---\ntitle: Pay\ndescription: Paying a cart.\n---\n\n## Purpose\n\nPay.\n\n## Scenarios\n\n" +
		"### Scenario: Declined\n\n- **GIVEN** a\n- **WHEN** b\n- **THEN** c\n"
	_, rest, _ := strings.Cut(raw, "---\n\n")
	r := record{
		Path: "specs/flow/pay.md", Kind: "flow", Title: "Pay", Description: "Paying a cart.",
		Raw: raw, Body: rest,
	}
	r.BodyLine = bodyLine(r.Raw, r.Body)

	plain := partChunks(r, false)
	if len(plain) != 3 {
		t.Fatalf("got %d chunks, want header, Purpose and one scenario", len(plain))
	}
	if plain[0].Text != "Pay\nPaying a cart." || plain[0].Line != 1 {
		t.Errorf("header chunk = %#v", plain[0])
	}
	if plain[1].Line != 6 || !strings.HasPrefix(plain[1].Text, "## Purpose") {
		t.Errorf("Purpose chunk = %#v, want line 6", plain[1])
	}
	if plain[2].Line != 12 || !strings.HasPrefix(plain[2].Text, "### Scenario: Declined") {
		t.Errorf("scenario chunk = %#v, want line 12", plain[2])
	}
	for _, c := range plain {
		if strings.Contains(c.Text, "title:") {
			t.Errorf("chunk %q carries frontmatter", c.Text)
		}
	}

	withContext := partChunks(r, true)
	if want := "Spec flow · \"Pay\" · Scenario: Declined\n"; !strings.HasPrefix(withContext[2].Text, want) {
		t.Errorf("scenario chunk with context = %q, want it to open with %q", withContext[2].Text, want)
	}
}

func TestEmbedderCachesByModelAndText(t *testing.T) {
	sent := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer key" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}
		var body struct {
			Model string   `json:"model"`
			Input []string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		sent += len(body.Input)
		type item struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		}
		var data []item
		for index, input := range body.Input {
			data = append(data, item{Index: index, Embedding: []float32{float32(len(input)), 1}})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data}) //nolint:errcheck // test server
	}))
	defer server.Close()

	cache := t.TempDir()
	e := &embedder{Endpoint: server.URL, Key: "key", Model: "m1", CacheDir: cache}
	first, err := e.Embed([]string{"ab", "abc"})
	if err != nil {
		t.Fatal(err)
	}
	if first[0][0] != 2 || first[1][0] != 3 {
		t.Fatalf("vectors = %v, want each text's own", first)
	}
	if _, err := e.Embed([]string{"abc", "ab"}); err != nil {
		t.Fatal(err)
	}
	if sent != 2 {
		t.Fatalf("sent %d texts after a second call over the same texts, want 2", sent)
	}

	other := &embedder{Endpoint: server.URL, Key: "key", Model: "m2", CacheDir: cache}
	if _, err := other.Embed([]string{"ab"}); err != nil {
		t.Fatal(err)
	}
	if sent != 3 {
		t.Fatalf("sent %d texts, want another model to embed the text again", sent)
	}

	leftovers, _ := filepath.Glob(filepath.Join(cache, ".vector-*"))
	if len(leftovers) != 0 {
		t.Fatalf("temporary files left in the cache: %v", leftovers)
	}
}

func TestEmbedderReportsAFailingEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "no credits", http.StatusPaymentRequired)
	}))
	defer server.Close()
	e := &embedder{Endpoint: server.URL, Key: "key", Model: "m", CacheDir: t.TempDir()}
	if _, err := e.Embed([]string{"x"}); err == nil || !strings.Contains(err.Error(), "402") {
		t.Fatalf("err = %v, want the status named", err)
	}
}

func TestMetrics(t *testing.T) {
	scored := []scoredChunk{
		{chunk: chunk{Record: "a"}, Score: 0.9},
		{chunk: chunk{Record: "b"}, Score: 0.8},
		{chunk: chunk{Record: "a"}, Score: 0.7},
		{chunk: chunk{Record: "c"}, Score: 0.6},
	}
	records := rankRecords(scored)
	if len(records) != 3 || records[0].Path != "a" || records[2].Path != "c" {
		t.Fatalf("ranked = %#v", records)
	}
	hits := topFragmentRecords(scored, 2)
	if len(hits) != 2 {
		t.Fatalf("hits among the top 2 chunks = %d, want a and b", len(hits))
	}

	got := evaluate(records, hits, []string{"c", "b", "z"})
	if formatRanks(got.Ranks) != "3, 2, -" {
		t.Errorf("ranks = %s", formatRanks(got.Ranks))
	}
	if got.RR != 0.5 {
		t.Errorf("RR = %v, want 1/2", got.RR)
	}
	if got.Recall3 != 2.0/3 || got.Recall5 != 2.0/3 {
		t.Errorf("recall@3 = %v, recall@5 = %v, want 2/3", got.Recall3, got.Recall5)
	}
	if got.HitRecall != 1.0/3 {
		t.Errorf("hit recall = %v, want 1/3", got.HitRecall)
	}
}

func TestTheFixtureLoadsAndEveryLabelExists(t *testing.T) {
	records, err := loadRecords(fixtureStore(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(records) < 30 {
		t.Fatalf("loaded %d records, want the whole fixture", len(records))
	}
	queries, err := loadQueries("queries.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range queries {
		if len(q.Literal) == 0 || q.Semantic == "" || q.Context == "" || len(q.Relevant) == 0 {
			t.Errorf("%s is incomplete", q.ID)
		}
		for _, path := range q.Relevant {
			if _, err := os.Stat(filepath.Join(fixtureRecords, path)); err != nil {
				t.Errorf("%s labels %s, which is not in the fixture", q.ID, path)
			}
		}
	}
}

// staticScorer gives every record the same low score, so only the literal and
// semantic passes decide what is served beyond the top three.
type staticScorer struct{}

func (staticScorer) Score(_ string, items []search.Item) (map[string]float64, error) {
	scores := map[string]float64{}
	for _, item := range items {
		scores[item.Path] = 0.01
	}
	return scores, nil
}
func (staticScorer) Model() string { return "static" }

// keywordEmbedder gives a text the vector [1, 0] when it mentions the
// keyword and [0, 1] otherwise, so records that mention it rank first.
type keywordEmbedder struct{ keyword string }

func (e keywordEmbedder) Embed(texts []string) ([][]float32, error) {
	vectors := make([][]float32, len(texts))
	for index, text := range texts {
		vectors[index] = []float32{0, 1}
		if strings.Contains(strings.ToLower(text), e.keyword) {
			vectors[index] = []float32{1, 0}
		}
	}
	return vectors, nil
}

func TestFullSearchRunsTheProductSearch(t *testing.T) {
	storeDir := fixtureStore(t)
	records, err := loadRecords(storeDir)
	if err != nil {
		t.Fatal(err)
	}
	searcher, err := newFullSearch(storeDir, records, keywordEmbedder{keyword: "sandbox"}, staticScorer{})
	if err != nil {
		t.Fatal(err)
	}
	defer searcher.Close()

	q := query{ID: "t", Context: "c", Semantic: "sandbox", Literal: []string{"zzz-no-such-term"}}
	served, err := searcher.Serve(q)
	if err != nil {
		t.Fatal(err)
	}
	want := "decisions/verify/data/checks-and-sandbox-registries.md"
	if recallIn(served, []string{want}) != 1 {
		t.Fatalf("served %v, want %s, which mentions the keyword", served, want)
	}
	if len(served) > 13 {
		t.Fatalf("served %d records, want at most the 10 semantic hits plus the top 3 by score", len(served))
	}
}

// fixtureRecords holds the sources of the fixture the queries are labelled
// against.
var fixtureRecords = filepath.Join("..", "..", "evals", "fixtures", "openrecord-docs", "records")

// fixtureStore writes the fixture's sources as store files in a temporary
// directory: the frontmatter a write would give them, without running the
// binary, which is enough for loading records and for search.Run's scope,
// literal pass and serving rule. evals/harness/fixture.py is what builds the real
// store.
func fixtureStore(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	err := filepath.WalkDir(fixtureRecords, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		header, body, ok := strings.Cut(string(raw), "\n---\n")
		if !ok {
			t.Fatalf("%s has no header separator", path)
		}
		var lines []string
		for _, line := range strings.Split(header, "\n") {
			key, value, _ := strings.Cut(line, ":")
			value = strings.TrimSpace(value)
			switch key {
			case "components", "initiated-by":
				value = "[" + strings.Join(strings.Fields(value), ", ") + "]"
			case "description", "title":
				value = strconv.Quote(value)
			}
			lines = append(lines, key+": "+value)
		}
		lines = append(lines, "status: accepted")
		relative, err := filepath.Rel(fixtureRecords, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dir, relative)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		content := "---\n" + strings.Join(lines, "\n") + "\n---\n\n" + body
		return os.WriteFile(target, []byte(content), 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestFixtureQueriesBecomeOneQueryPerLevel(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "decisions", "x", "data")
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	entry := `{"target": "decisions/x/data/y.md", "also": ["specs/flow/z.md"], "situation": "s",
	  "queries": [{"level": "ambiguous", "prompt": "Customers see two charges"},
	              {"level": "concrete", "prompt": "A retried capture after a timeout charged the card twice"}]}`
	if err := os.WriteFile(filepath.Join(path, "y.json"), []byte(entry), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "empty.json"), []byte(`{"target": "decisions/x/data/empty.md", "queries": []}`), 0o644); err != nil {
		t.Fatal(err)
	}

	queries, err := loadQueries(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(queries) != 2 {
		t.Fatalf("got %d queries, want one per prompt", len(queries))
	}
	q := queries[1]
	if q.ID != "decisions/x/data/y#concrete" || q.Level != "concrete" || q.Context != q.Semantic ||
		len(q.Relevant) != 1 || q.Relevant[0] != "decisions/x/data/y.md" {
		t.Fatalf("query = %#v", q)
	}
	if got := strings.Join(q.Literal, ","); got != "retried,capture,timeout" {
		t.Errorf("literal terms = %s", got)
	}
}

func TestLiteralTermsFallsBackToTheFirstWord(t *testing.T) {
	if got := literalTerms("Why so slow?"); len(got) != 1 || got[0] != "why" {
		t.Errorf("literal terms = %v", got)
	}
}

func TestBreakdownSplitsServedRecordsBySource(t *testing.T) {
	records := []search.Record{
		{Path: "a"},
		{Path: "b", Literal: &search.Literal{}},
		{Path: "c", Semantic: &search.Semantic{}},
		{Path: "d", Literal: &search.Literal{}, Semantic: &search.Semantic{}},
	}
	got := breakdown(records, []string{"c", "z"})
	want := served{Recall: 0.5, Total: 4, JevOnly: 1, LiteralOnly: 1, SemanticOnly: 1, Several: 1}
	if got != want {
		t.Fatalf("breakdown = %+v, want %+v", got, want)
	}
}
