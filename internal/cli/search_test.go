package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// embeddingsDouble is a local embeddings endpoint: it answers every text
// with {0, 1}, or {0, -1} when the text contains one of away — so a record
// whose chunks all carry an away marker ranks below every other one — and
// counts the requests and texts it was sent.
type embeddingsDouble struct {
	mu       sync.Mutex
	requests int
	texts    []string
}

func (d *embeddingsDouble) sent() (int, []string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.requests, append([]string(nil), d.texts...)
}

// stubEmbeddingsEndpoint starts an embeddingsDouble and points the
// embeddings client seam at it for the running test. The key is left to the
// test: stubJevEndpoint sets it.
func stubEmbeddingsEndpoint(t *testing.T, away ...string) *embeddingsDouble {
	t.Helper()
	double := &embeddingsDouble{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Input []string `json:"input"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		double.mu.Lock()
		double.requests++
		double.texts = append(double.texts, body.Input...)
		double.mu.Unlock()
		data := make([]map[string]any, len(body.Input))
		for index, text := range body.Input {
			vector := []float32{0, 1}
			for _, marker := range away {
				if strings.Contains(text, marker) {
					vector = []float32{0, -1}
				}
			}
			data[index] = map[string]any{"index": index, "embedding": vector}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	t.Cleanup(server.Close)
	t.Setenv("OPENRECORD_EMBEDDINGS_ENDPOINT", server.URL)
	return double
}

// writeSearchRecord writes a record with an empty title and description, so
// Jev's instruction falls back to the record's path as its title — which is
// what stubJev below keys its scores on.
func writeSearchRecord(t *testing.T, repo, path, body string) {
	t.Helper()
	writeRecord(t, filepath.Join(repo, store.Root, filepath.FromSlash(path)),
		"---\ntitle: \"\"\ndescription: \"\"\nstatus: accepted\n---\n\n"+body+"\n")
}

// writeSearchRecordWithDescription is writeSearchRecord with a caller-chosen
// description, used to inflate one item's token estimate past the default
// chunk budget without touching its title (and so without touching the path
// stubJev keys its scores on).
func writeSearchRecordWithDescription(t *testing.T, repo, path, description, body string) {
	t.Helper()
	writeRecord(t, filepath.Join(repo, store.Root, filepath.FromSlash(path)),
		"---\ntitle: \"\"\ndescription: "+description+"\nstatus: accepted\n---\n\n"+body+"\n")
}

// jevTitlePattern recovers the path Jev was asked about from the instruction
// text runSearch sends: with an empty title, jev.instructionFor falls back to
// item.Path, which is exactly what is quoted after `Record `.
var jevTitlePattern = regexp.MustCompile(`Record "([^"]*)":`)

// stubJevEndpoint starts a local Jev double, scoring each question by the
// path its instruction names — looked up in scores, or fallback when absent
// — and points the client seam and the key at it for the running test.
func stubJevEndpoint(t *testing.T, scores map[string]float64, fallback float64) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Questions map[string]struct {
				Instructions string `json:"instructions"`
			} `json:"questions"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		answers := make(map[string]map[string]float64, len(body.Questions))
		for name, question := range body.Questions {
			score := fallback
			if match := jevTitlePattern.FindStringSubmatch(question.Instructions); match != nil {
				if s, ok := scores[match[1]]; ok {
					score = s
				}
			}
			answers[name] = map[string]float64{"noul": score}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"answers": answers})
	}))
	t.Cleanup(server.Close)
	t.Setenv("OPENROUTER_API_KEY", "a-key")
	t.Setenv("OPENRECORD_JEV_ENDPOINT", server.URL)
}

// searchArgs builds a complete, valid invocation, letting one test override a
// single flag's value (or drop it entirely with an empty override map that
// still names the flag) — so a flag-validation test only has to say what is
// different about it.
func searchArgs(overrides map[string]string, extra ...string) []string {
	base := map[string]string{"--for": "decisions/api", "--literal": "term", "--question": "a query", "--context": "the task"}
	for flag, value := range overrides {
		if value == "" {
			delete(base, flag)
			continue
		}
		base[flag] = value
	}
	args := []string{"search"}
	for flag, value := range base {
		args = append(args, flag, value)
	}
	args = append(args, extra...)
	return args
}

func TestSearchRequiresEveryFlag(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")

	for _, flag := range []string{"--literal", "--question", "--context"} {
		t.Run(flag, func(t *testing.T) {
			code, _, stderr := runIn(t, repo, searchArgs(map[string]string{flag: ""})...)
			if code == exitOK {
				t.Fatalf("search without %s was accepted", flag)
			}
			result := decode[finding.Finding](t, stderr)
			if result.Code != finding.CodeUsage {
				t.Errorf("code = %q, want %q", result.Code, finding.CodeUsage)
			}
			name := strings.TrimPrefix(flag, "--")
			if !strings.Contains(result.Message, name) {
				t.Errorf("message does not name %s: %q", flag, result.Message)
			}
		})
	}
}

func TestSearchRejectsMoreThanTenLiteralTerms(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")

	args := []string{"search", "--for", "decisions/api", "--question", "q", "--context", "c"}
	for i := 0; i < 11; i++ {
		args = append(args, "--literal", strings.Repeat("x", i+1))
	}
	code, _, stderr := runIn(t, repo, args...)
	if code == exitOK {
		t.Fatal("11 --literal values were accepted")
	}
	result := decode[finding.Finding](t, stderr)
	if result.Code != finding.CodeUsage || !strings.Contains(result.Message, "10") {
		t.Errorf("message = %q, want a usage failure naming the limit of 10", result.Message)
	}
}

func TestSearchRejectsMoreThanTenQuestions(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")

	args := []string{"search", "--for", "decisions/api", "--literal", "x", "--context", "c"}
	for i := 0; i < 11; i++ {
		args = append(args, "--question", strings.Repeat("q", i+1))
	}
	code, _, stderr := runIn(t, repo, args...)
	if code == exitOK {
		t.Fatal("11 --question values were accepted")
	}
	result := decode[finding.Finding](t, stderr)
	if result.Code != finding.CodeUsage || result.Message != "search allows at most 10 --question values, got 11" {
		t.Errorf("finding = %+v, want a usage failure naming the limit of 10", result)
	}
}

// --semantic was replaced by --question (task 28, S14) with no alias: it is
// an unknown flag like any other.
func TestSearchRejectsTheRemovedSemanticFlag(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")

	code, _, stderr := runIn(t, repo, searchArgs(map[string]string{"--question": ""}, "--semantic", "a query")...)
	if code == exitOK {
		t.Fatal("--semantic was accepted")
	}
	result := decode[finding.Finding](t, stderr)
	if result.Code != finding.CodeUsage || !strings.Contains(result.Message, "semantic") {
		t.Errorf("finding = %+v, want the unknown-flag usage failure naming semantic", result)
	}
}

// A question may contain a comma: --question never splits one.
func TestSearchQuestionCommaStaysInOneQuestion(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")
	writeSearchRecord(t, repo, "decisions/api/security/a.md", "anything")
	stubEmbeddingsEndpoint(t)
	stubJevEndpoint(t, nil, 0.0)

	report := decode[searchOutput](t, mustRun(t, repo,
		searchArgs(map[string]string{"--question": "who signs, and who checks, a token"}, "--question", "second")...))
	raw, err := os.ReadFile(filepath.Join(repo, ".openrecord", ".searches", report.ID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var stored struct {
		Inputs struct {
			Questions []string `json:"questions"`
		} `json:"inputs"`
	}
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatal(err)
	}
	if want := []string{"who signs, and who checks, a token", "second"}; !reflect.DeepEqual(stored.Inputs.Questions, want) {
		t.Errorf("stored questions = %q, want %q", stored.Inputs.Questions, want)
	}
}

func TestSearchRejectsAPositionalArgument(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")

	// The positional argument must come after every flag: flag.Parse stops
	// consuming flags at the first non-flag token, so putting it first would
	// leave --for (etc.) unparsed instead of exercising this check.
	code, _, stderr := runIn(t, repo, searchArgs(nil, "extra")...)
	if code == exitOK {
		t.Fatal("a positional argument was accepted")
	}
	result := decode[finding.Finding](t, stderr)
	if result.Code != finding.CodeUsage {
		t.Errorf("code = %q, want %q", result.Code, finding.CodeUsage)
	}
}

func TestSearchLiteralCommaStaysInOneTerm(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")
	writeSearchRecord(t, repo, "decisions/api/security/a.md", "this record says a,b together")
	writeSearchRecord(t, repo, "decisions/api/security/b.md", "this record only says a alone")
	stubEmbeddingsEndpoint(t)
	stubJevEndpoint(t, nil, 0.0)

	report := decode[searchOutput](t, mustRun(t, repo,
		searchArgs(map[string]string{"--literal": "a,b"})...))

	var a, b *searchRecord
	for index := range report.Records {
		switch report.Records[index].Path {
		case "decisions/api/security/a.md":
			a = &report.Records[index]
		case "decisions/api/security/b.md":
			b = &report.Records[index]
		}
	}
	if a == nil || a.Literal == nil {
		t.Fatalf("the record containing the literal \"a,b\" was not matched: %+v", report.Records)
	}
	if b != nil && b.Literal != nil {
		t.Errorf("\"a,b\" was split into separate terms — the comma leaked into a second match: %+v", b)
	}
}

// The meaning pass serves the top 10 records by their best chunk; with 15
// records, the five whose chunks point away from the query are not among
// them, score low with Jev too, and are discarded in path order.
func TestSearchServesTheTopSemanticHitsAndDiscardsTheRestInPathOrder(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")
	var away []string
	for index := range 15 {
		path := fmt.Sprintf("decisions/api/security/r%02d.md", index)
		if index >= 10 {
			writeSearchRecordWithDescription(t, repo, path, "far away", "far away too")
			away = append(away, path)
			continue
		}
		writeSearchRecord(t, repo, path, "nothing special here")
	}
	stubEmbeddingsEndpoint(t, "far away")
	stubJevEndpoint(t, nil, 0.05)

	report := decode[searchOutput](t, mustRun(t, repo,
		searchArgs(map[string]string{"--literal": "unmatched-term"})...))

	if len(report.Records) != 10 {
		t.Fatalf("records = %d, want the 10 semantic hits: %+v", len(report.Records), report.Records)
	}
	for _, record := range report.Records {
		if record.Semantic == nil {
			t.Errorf("%s served without its semantic hit", record.Path)
		}
	}
	if !reflect.DeepEqual(report.Discarded, away) {
		t.Errorf("discarded = %v, want %v in path order", report.Discarded, away)
	}
}

// RS-1 "Key from .env": with the key declared only in `.openrecord/.env`
// and the process environment genuinely unset (unsetenv, not merely
// emptied), the key must still reach Jev's Authorization header — proving
// FromEnv is read through env.Vars.Getenv (the merged dotenv+process view),
// never through the process environment directly.
func TestSearchReadsTheKeyFromDotenvWhenProcessEnvIsUnset(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")
	writeSearchRecord(t, repo, "decisions/api/security/a.md", "nothing special here")
	stubEmbeddingsEndpoint(t)

	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		var body struct {
			Questions map[string]any `json:"questions"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		answers := make(map[string]map[string]float64, len(body.Questions))
		for name := range body.Questions {
			answers[name] = map[string]float64{"noul": 0.5}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"answers": answers})
	}))
	t.Cleanup(server.Close)

	unsetenv(t, "OPENROUTER_API_KEY")
	t.Setenv("OPENRECORD_JEV_ENDPOINT", server.URL)
	if err := os.MkdirAll(filepath.Join(repo, store.Root), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, store.Root, ".env"), []byte("OPENROUTER_API_KEY=dotenv-only-key\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	report := decode[searchOutput](t, mustRun(t, repo,
		searchArgs(map[string]string{"--literal": "unmatched-term"})...))
	if len(report.Records) == 0 {
		t.Fatal("nothing was served")
	}
	if gotAuth != "Bearer dotenv-only-key" {
		t.Errorf("authorization = %q, want the key declared only in .openrecord/.env", gotAuth)
	}
}

func TestSearchServingEveryRecordAboveThreshold(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")
	for _, name := range []string{"a", "b", "c", "d", "e"} {
		writeSearchRecord(t, repo, "decisions/api/security/"+name+".md", "nothing special")
	}
	stubEmbeddingsEndpoint(t)
	stubJevEndpoint(t, nil, 0.5)

	report := decode[searchOutput](t, mustRun(t, repo,
		searchArgs(map[string]string{"--literal": "unmatched-term"})...))

	if len(report.Records) != 5 {
		t.Fatalf("records = %d, want 5 (all above the threshold)", len(report.Records))
	}
	if len(report.Discarded) != 0 {
		t.Fatalf("discarded = %v, want none", report.Discarded)
	}
}

func TestSearchServingSmallScope(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")
	writeSearchRecord(t, repo, "decisions/api/security/a.md", "x")
	writeSearchRecord(t, repo, "decisions/api/security/b.md", "x")
	stubEmbeddingsEndpoint(t)
	stubJevEndpoint(t, nil, 0.0)

	report := decode[searchOutput](t, mustRun(t, repo,
		searchArgs(map[string]string{"--literal": "unmatched-term"})...))

	if len(report.Records) != 2 {
		t.Fatalf("records = %d, want 2 (the whole scope)", len(report.Records))
	}
	if len(report.Discarded) != 0 {
		t.Errorf("discarded = %v, want empty", report.Discarded)
	}
}

func TestSearchServingALowScoreLiteralHitStillServes(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")
	writeSearchRecord(t, repo, "decisions/api/security/high1.md", "x")
	writeSearchRecord(t, repo, "decisions/api/security/high2.md", "x")
	writeSearchRecord(t, repo, "decisions/api/security/high3.md", "x")
	writeSearchRecord(t, repo, "decisions/api/security/low.md", "this one mentions needle")
	writeSearchRecord(t, repo, "decisions/api/security/discarded.md", "x")
	stubEmbeddingsEndpoint(t)
	stubJevEndpoint(t, map[string]float64{
		"decisions/api/security/high1.md":     0.9,
		"decisions/api/security/high2.md":     0.8,
		"decisions/api/security/high3.md":     0.7,
		"decisions/api/security/low.md":       0.01,
		"decisions/api/security/discarded.md": 0.02,
	}, 0.0)

	report := decode[searchOutput](t, mustRun(t, repo,
		searchArgs(map[string]string{"--literal": "needle"})...))

	// Five records are all among the top semantic hits, so all five are
	// served; the low-scoring one is last and carries its literal match.
	if len(report.Records) != 5 {
		t.Fatalf("records = %d, want 5: %+v", len(report.Records), report.Records)
	}
	last := report.Records[len(report.Records)-1]
	if last.Path != "decisions/api/security/low.md" || last.Literal == nil {
		t.Errorf("the low-scoring literal hit is not last and carrying its match: %+v", last)
	}
}

func TestSearchOmitRemovesAndCounts(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")
	writeSearchRecord(t, repo, "decisions/api/security/a.md", "x")
	writeSearchRecord(t, repo, "decisions/api/security/b.md", "x")
	stubEmbeddingsEndpoint(t)
	stubJevEndpoint(t, nil, 0.0)

	report := decode[searchOutput](t, mustRun(t, repo,
		searchArgs(map[string]string{"--literal": "unmatched-term"}, "--omit", "decisions/api/security/a.md")...))

	if report.Omitted != 1 {
		t.Errorf("omitted = %d, want 1", report.Omitted)
	}
	for _, record := range report.Records {
		if record.Path == "decisions/api/security/a.md" {
			t.Error("the omitted record was still served")
		}
	}
	for _, path := range report.Discarded {
		if path == "decisions/api/security/a.md" {
			t.Error("the omitted record was still discarded")
		}
	}
	if len(report.Records)+len(report.Discarded) != 1 {
		t.Errorf("want exactly one remaining scoped record, got %d served and %d discarded", len(report.Records), len(report.Discarded))
	}
}

func TestSearchOmitOfAnUnscopedPathCountsZero(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")
	writeSearchRecord(t, repo, "decisions/api/security/a.md", "x")
	stubEmbeddingsEndpoint(t)
	stubJevEndpoint(t, nil, 0.0)

	report := decode[searchOutput](t, mustRun(t, repo,
		searchArgs(map[string]string{"--literal": "unmatched-term"}, "--omit", "decisions/api/security/never-found.md")...))

	if report.Omitted != 0 {
		t.Errorf("omitted = %d, want 0", report.Omitted)
	}
}

// A literal term matching only a level's INDEX.md must serve nothing on that
// basis: groups are never in scope, so the index is never scanned at all.
func TestSearchGroupOnlyLiteralHitServesNothing(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API",
		"--description", "A very-distinctive-zzqux word only the index carries.")
	writeSearchRecord(t, repo, "decisions/api/security/a.md", "nothing related here")
	stubEmbeddingsEndpoint(t)
	stubJevEndpoint(t, nil, 0.0)

	report := decode[searchOutput](t, mustRun(t, repo,
		searchArgs(map[string]string{"--literal": "zzqux"})...))

	for _, record := range report.Records {
		if record.Literal != nil {
			t.Errorf("a literal hit confined to an INDEX.md leaked into a served record: %+v", record)
		}
	}
}

// The precondition order is flags, then the key: a missing key fails the
// meaning pass, which runs first, before anything reaches either endpoint,
// and nothing is stored.
func TestSearchChecksTheKeyBeforeAnyRequest(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")
	writeSearchRecord(t, repo, "decisions/api/security/a.md", "x")

	var called bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer server.Close()
	embeddings := stubEmbeddingsEndpoint(t)

	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("OPENRECORD_JEV_ENDPOINT", server.URL)

	code, _, stderr := runIn(t, repo, searchArgs(nil)...)
	if code == exitOK {
		t.Fatal("search with no key was accepted")
	}
	if requests, _ := embeddings.sent(); called || requests != 0 {
		t.Errorf("Jev called %v, embeddings requests %d; want nothing sent without a key", called, requests)
	}
	result := decode[finding.Finding](t, stderr)
	if result.Code != finding.CodeEmbeddingsUnavailable {
		t.Errorf("code = %q, want %q", result.Code, finding.CodeEmbeddingsUnavailable)
	}
	if !strings.Contains(result.Message, "OPENROUTER_API_KEY") || !strings.Contains(result.Message, "openrecord embeddings status") {
		t.Errorf("message = %q, want it to name the key and `openrecord embeddings status`", result.Message)
	}
	wantNoStoredSearch(t, repo)
}

// An embeddings endpoint that fails fails the whole search before Jev is
// asked, and nothing is stored.
func TestSearchFailsWhenTheEmbeddingsRequestFails(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")
	writeSearchRecord(t, repo, "decisions/api/security/a.md", "x")

	embeddings := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream down", http.StatusBadGateway)
	}))
	defer embeddings.Close()
	var jevCalled bool
	jevServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		jevCalled = true
	}))
	defer jevServer.Close()
	t.Setenv("OPENROUTER_API_KEY", "a-key")
	t.Setenv("OPENRECORD_EMBEDDINGS_ENDPOINT", embeddings.URL)
	t.Setenv("OPENRECORD_JEV_ENDPOINT", jevServer.URL)

	code, _, stderr := runIn(t, repo, searchArgs(nil)...)
	if code == exitOK {
		t.Fatal("search with a failing embeddings endpoint was accepted")
	}
	result := decode[finding.Finding](t, stderr)
	if result.Code != finding.CodeEmbeddingsUnavailable || !strings.Contains(result.Message, "HTTP 502") {
		t.Errorf("finding = %+v, want %s naming the HTTP 502", result, finding.CodeEmbeddingsUnavailable)
	}
	if jevCalled {
		t.Error("Jev was asked after the meaning pass failed")
	}
	wantNoStoredSearch(t, repo)
}

// Jev failing is still jev-unavailable once the meaning pass has run.
func TestSearchFailsWithJevUnavailableWhenJevFails(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")
	writeSearchRecord(t, repo, "decisions/api/security/a.md", "x")
	stubEmbeddingsEndpoint(t)
	jevServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "no", http.StatusInternalServerError)
	}))
	defer jevServer.Close()
	t.Setenv("OPENROUTER_API_KEY", "a-key")
	t.Setenv("OPENRECORD_JEV_ENDPOINT", jevServer.URL)

	code, _, stderr := runIn(t, repo, searchArgs(nil)...)
	if code == exitOK {
		t.Fatal("search with a failing Jev was accepted")
	}
	result := decode[finding.Finding](t, stderr)
	if result.Code != finding.CodeJevUnavailable || !strings.Contains(result.Message, "openrecord jev status") {
		t.Errorf("finding = %+v, want %s naming `openrecord jev status`", result, finding.CodeJevUnavailable)
	}
	wantNoStoredSearch(t, repo)
}

// A served record carries its best chunk's line and first line, and that
// chunk whole as its part; the vectors
// are cached in the main checkout's .openrecord/.embeddings, so a second
// identical search sends nothing to the embeddings endpoint.
func TestSearchServesTheSemanticLineAndCachesTheVectors(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")
	writeSearchRecordWithDescription(t, repo, "decisions/api/security/a.md", "far away",
		"## Context\n\nfar away\n\n## Decision\n\nthe decision itself")
	embeddings := stubEmbeddingsEndpoint(t, "far away")
	stubJevEndpoint(t, nil, 0.0)

	report := decode[searchOutput](t, mustRun(t, repo, searchArgs(nil)...))
	if len(report.Records) != 1 || report.Records[0].Semantic == nil {
		t.Fatalf("records = %+v, want a.md with its semantic hit", report.Records)
	}
	// The header and the Context section point away; the Decision section,
	// line 11 of the file, is the best chunk.
	if got := *report.Records[0].Semantic; got.Line != 11 || got.Text != "## Decision" {
		t.Errorf("semantic = %+v, want the Decision section at line 11", got)
	}
	if got := report.Records[0].Part; got == nil || got.Line != 11 || got.Text != "## Decision\n\nthe decision itself" {
		t.Errorf("part = %+v, want the whole Decision section at line 11", got)
	}
	cache := filepath.Join(repo, store.Root, ".embeddings")
	entries, err := os.ReadDir(cache)
	if err != nil {
		t.Fatalf("no vector cache at %s: %v", cache, err)
	}
	if len(entries) != 4+1 { // three chunks, the query, and the cache's .gitignore
		t.Errorf("cache holds %d entries, want 5", len(entries))
	}
	first, _ := embeddings.sent()
	mustRun(t, repo, searchArgs(nil)...)
	if again, _ := embeddings.sent(); again != first {
		t.Errorf("a second identical search sent %d more requests, want none", again-first)
	}
}

// wantNoStoredSearch fails if a search was stored under repo.
func wantNoStoredSearch(t *testing.T, repo string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(repo, store.Root, ".searches")); !os.IsNotExist(err) {
		t.Errorf(".searches exists (%v); a failed search stores nothing", err)
	}
}

// The output must not depend on how many Jev chunks the scope was split
// across. Each item's description is inflated well past the default token
// budget, forcing more than one request; the merged scores must still rank
// and serve exactly as a single request would.
func TestSearchMergesScoresAcrossMultipleJevChunks(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")

	big := strings.Repeat("x ", 15000)
	paths := []string{
		"decisions/api/security/a.md", "decisions/api/security/b.md", "decisions/api/security/c.md",
		"decisions/api/security/d.md", "decisions/api/security/e.md",
	}
	for _, p := range paths {
		writeSearchRecordWithDescription(t, repo, p, big, "irrelevant body")
	}
	stubEmbeddingsEndpoint(t)
	stubJevEndpoint(t, map[string]float64{
		paths[0]: 0.9, paths[1]: 0.1, paths[2]: 0.95, paths[3]: 0.05, paths[4]: 0.3,
	}, 0.0)

	report := decode[searchOutput](t, mustRun(t, repo,
		searchArgs(map[string]string{"--literal": "unmatched-term"})...))

	// Every record is a semantic hit, so all five are served, in the order
	// of the scores merged across the split.
	want := []string{paths[2], paths[0], paths[4], paths[1], paths[3]}
	if len(report.Records) != len(want) {
		t.Fatalf("records = %+v, want paths %v", report.Records, want)
	}
	for index, p := range want {
		if report.Records[index].Path != p {
			t.Errorf("records[%d] = %s, want %s — scores must survive the chunk split correctly ordered", index, report.Records[index].Path, p)
		}
	}
}

// Unlike TestSearchMergesScoresAcrossMultipleJevChunks, where every
// description is large enough to force a split but still fits the budget on
// its own, this one description alone exceeds the default 32000-token
// budget: no split can help, so chunkPlan must fail before any Jev request
// is sent, and runSearch must map that into a usage failure naming "context
// too long" rather than jev-unavailable — distinguishing "the question is
// too big" from "Jev could not be reached".
func TestSearchFailsWithUsageWhenADescriptionExceedsTheBudget(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")

	// ~180000 runes / 3.5 ≈ 51400 estimated tokens for this one description
	// alone, well past the 32000-token default budget with margin for the
	// fixed wording instructionFor wraps around it.
	tooBig := strings.Repeat("x ", 90000)
	writeSearchRecordWithDescription(t, repo, "decisions/api/security/a.md", tooBig, "irrelevant body")
	stubEmbeddingsEndpoint(t)
	// Never actually contacted: chunkPlan refuses before Score sends
	// anything. Still pointed at a loopback double, not the real default
	// endpoint, so a regression that did send a request could not reach out.
	stubJevEndpoint(t, nil, 0)

	code, _, stderr := runIn(t, repo, searchArgs(nil)...)
	if code == exitOK {
		t.Fatal("search with a description past the token budget was accepted")
	}
	result := decode[finding.Finding](t, stderr)
	if result.Code != finding.CodeUsage {
		t.Errorf("code = %q, want %q (not %q — this is a bad request, not an unreachable Jev)", result.Code, finding.CodeUsage, finding.CodeJevUnavailable)
	}
	if !strings.Contains(result.Message, "context too long") {
		t.Errorf("message = %q, want it to name %q", result.Message, "context too long")
	}
}

// wholeStoreRepo declares two components and files one decision under each
// and one spec, so a scope can be checked against every part of the store.
func wholeStoreRepo(t *testing.T) string {
	t.Helper()
	repo := project(t)
	mustRun(t, repo, "component", "add", "api", "--path", "src/api", "--title", "API", "--description", "d")
	mustRun(t, repo, "component", "add", "web", "--path", "src/web", "--title", "Web", "--description", "d")
	writeSearchRecord(t, repo, "decisions/api/security/a.md", "x")
	writeSearchRecord(t, repo, "decisions/web/ui/b.md", "x")
	writeSearchRecord(t, repo, "specs/flow/c.md", "x")
	stubEmbeddingsEndpoint(t)
	stubJevEndpoint(t, nil, 0.0)
	return repo
}

// scopeOf is every record a search scoped: served and discarded together.
func scopeOf(report searchOutput) []string {
	var paths []string
	for _, record := range report.Records {
		paths = append(paths, record.Path)
	}
	paths = append(paths, report.Discarded...)
	sort.Strings(paths)
	return paths
}

// storedFor reads back the --for values the one stored search recorded.
func storedFor(t *testing.T, repo, id string) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repo, store.Root, ".searches", id+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var stored struct {
		Inputs struct {
			For *[]string `json:"for"`
		} `json:"inputs"`
	}
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatal(err)
	}
	if stored.Inputs.For == nil {
		t.Fatalf("stored inputs.for is null, want a list: %s", raw)
	}
	return *stored.Inputs.For
}

// With no --for, a search covers the whole store: every spec and every
// component's decisions. A blank --for is the same as none.
func TestSearchWithoutForCoversTheWholeStore(t *testing.T) {
	want := []string{"decisions/api/security/a.md", "decisions/web/ui/b.md", "specs/flow/c.md"}
	for name, extra := range map[string][]string{
		"absent": nil,
		"empty":  {"--for", ""},
		"blank":  {"--for", "   "},
	} {
		t.Run(name, func(t *testing.T) {
			repo := wholeStoreRepo(t)
			args := append([]string{"search", "--literal", "unmatched-term", "--question", "q", "--context", "c"}, extra...)
			code, stdout, stderr := runIn(t, repo, args...)
			if code != exitOK {
				t.Fatalf("exit %d, stderr %s", code, stderr)
			}
			report := decode[searchOutput](t, stdout)
			if got := scopeOf(report); !reflect.DeepEqual(got, want) {
				t.Errorf("scope = %v, want %v", got, want)
			}
			if got := storedFor(t, repo, report.ID); len(got) != 0 {
				t.Errorf("stored for = %v, want an empty list", got)
			}
		})
	}
}

// A bare --for decisions is every component's decisions, and no spec.
func TestSearchForBareDecisionsCoversEveryComponent(t *testing.T) {
	repo := wholeStoreRepo(t)
	report := decode[searchOutput](t, mustRun(t, repo,
		"search", "--for", "decisions", "--literal", "unmatched-term", "--question", "q", "--context", "c"))
	want := []string{"decisions/api/security/a.md", "decisions/web/ui/b.md"}
	if got := scopeOf(report); !reflect.DeepEqual(got, want) {
		t.Errorf("scope = %v, want %v", got, want)
	}
	if got := storedFor(t, repo, report.ID); !reflect.DeepEqual(got, []string{"decisions"}) {
		t.Errorf("stored for = %v, want [decisions]", got)
	}
}

// --for still narrows, and a coordinate that names nothing is still refused.
func TestSearchForStillNarrowsAndRefusesUnknownCoordinates(t *testing.T) {
	repo := wholeStoreRepo(t)
	report := decode[searchOutput](t, mustRun(t, repo,
		"search", "--for", "decisions/web", "--for", "specs", "--literal", "unmatched-term", "--question", "q", "--context", "c"))
	want := []string{"decisions/web/ui/b.md", "specs/flow/c.md"}
	if got := scopeOf(report); !reflect.DeepEqual(got, want) {
		t.Errorf("scope = %v, want %v", got, want)
	}

	for _, coordinate := range []string{"nowhere", "decisions/nope", "decisions/../.."} {
		t.Run(coordinate, func(t *testing.T) {
			code, _, stderr := runIn(t, repo,
				"search", "--for", coordinate, "--literal", "x", "--question", "q", "--context", "c")
			if code == exitOK {
				t.Fatalf("--for %s was accepted", coordinate)
			}
			if result := decode[finding.Finding](t, stderr); result.Code != finding.CodeInvalidCoordinate {
				t.Errorf("code = %q, want %q", result.Code, finding.CodeInvalidCoordinate)
			}
		})
	}
}
