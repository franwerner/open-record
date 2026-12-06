package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/franwerner/open-record/internal/search"
)

func TestNumberLinesNumbersEveryBodyLineFromOne(t *testing.T) {
	got := numberLines("## Context\n\nMoney moves.\n")
	want := "1: ## Context\n2: \n3: Money moves."
	if got != want {
		t.Fatalf("numberLines = %q, want %q", got, want)
	}
}

func TestParseExcerptTakesTheLinesVerbatim(t *testing.T) {
	body := "## Context\n\n  Indented line.\nLast line.\n"
	cases := []struct {
		name    string
		answer  string
		excerpt string
		usable  bool
	}{
		{"range", `{"start_line": 2, "end_line": 3}`, "\n  Indented line.", true},
		{"single line without end", `{"start_line": 4}`, "Last line.", true},
		{"clamped past the end", `{"start_line": 3, "end_line": 99}`, "  Indented line.\nLast line.", true},
		{"end before start", `{"start_line": 3, "end_line": 1}`, "  Indented line.", true},
		{"start past the end", `{"start_line": 9, "end_line": 12}`, "Last line.", true},
		{"nothing relevant", `{"start_line": 0}`, "", true},
		{"fenced", "```json\n{\"start_line\": 1, \"end_line\": 1}\n```", "## Context", true},
		{"prose around", "Here it is: {\"start_line\": 4, \"end_line\": 4} done", "Last line.", true},
		{"malformed", `{"start_line": `, "", false},
		{"no start line", `{"end_line": 2}`, "", false},
		{"negative start", `{"start_line": -1, "end_line": 2}`, "", false},
		{"not json", "lines 2 to 3", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			excerpt, usable := parseExcerpt(c.answer, body)
			if excerpt != c.excerpt || usable != c.usable {
				t.Fatalf("parseExcerpt(%q) = %q, %v; want %q, %v", c.answer, excerpt, usable, c.excerpt, c.usable)
			}
		})
	}
}

func TestBestChunksKeepsEachRecordsClosestChunk(t *testing.T) {
	chunks := []search.Chunk{
		{Path: "a.md", Line: 1, Text: "a header"},
		{Path: "a.md", Line: 6, Text: "a section"},
		{Path: "b.md", Line: 1, Text: "b header"},
		{Path: "b.md", Line: 9, Text: "b section"},
	}
	vectors := [][]float32{{0, 1}, {1, 0}, {1, 1}, {0, 1}}
	got, err := bestChunks(chunks, vectors, []float32{1, 0})
	if err != nil {
		t.Fatal(err)
	}
	if got["a.md"] != "a section" || got["b.md"] != "b header" || len(got) != 2 {
		t.Fatalf("bestChunks = %v, want a's section and b's header", got)
	}
	if _, err := bestChunks(chunks, vectors[:3], []float32{1, 0}); err == nil {
		t.Fatal("bestChunks accepted fewer vectors than chunks")
	}
}

func TestParseReviewReadsThePaths(t *testing.T) {
	cases := []struct {
		name   string
		answer string
		paths  []string
		ok     bool
	}{
		{"plain", `{"paths": ["a.md", "b.md"]}`, []string{"a.md", "b.md"}, true},
		{"fenced", "```json\n{\"paths\": [\"a.md\"]}\n```", []string{"a.md"}, true},
		{"fenced without language", "```\n{\"paths\": []}\n```", []string{}, true},
		{"prose around", "The records that govern it:\n{\"paths\": [\"c.md\"]}\nThat is all.", []string{"c.md"}, true},
		{"duplicates and blanks", `{"paths": ["a.md", " a.md ", ""]}`, []string{"a.md"}, true},
		{"no paths key", `{"records": ["a.md"]}`, nil, false},
		{"malformed", `{"paths": [`, nil, false},
		{"empty", "", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			paths, ok := parseReview(c.answer)
			if ok != c.ok || strings.Join(paths, ",") != strings.Join(c.paths, ",") {
				t.Fatalf("parseReview(%q) = %v, %v; want %v, %v", c.answer, paths, ok, c.paths, c.ok)
			}
		})
	}
}

func TestJudgeCountsTheTargetAndTheExtraPaths(t *testing.T) {
	r := judge([]string{"t.md", "also.md", "x.md", "y.md"}, "t.md", []string{"also.md"})
	if !r.Found || r.Returned != 4 || r.Extra != 2 {
		t.Fatalf("judge = %+v, want found, 4 returned, 2 extra", r)
	}
	r = judge(nil, "t.md", nil)
	if r.Found || r.Returned != 0 || r.Extra != 0 {
		t.Fatalf("judge of nothing = %+v", r)
	}
}

func TestPercentileUsesTheNearestRank(t *testing.T) {
	values := []float64{5, 1, 4, 2, 3}
	if got := percentile(values, 50); got != 3 {
		t.Errorf("median = %v, want 3", got)
	}
	if got := percentile(values, 90); got != 5 {
		t.Errorf("p90 = %v, want 5", got)
	}
	if got := percentile(nil, 50); got != 0 {
		t.Errorf("median of nothing = %v, want 0", got)
	}
	if values[0] != 5 {
		t.Error("percentile sorted its argument in place")
	}
}

func TestSummarizeAggregatesOneModeOverQueriesAndLevels(t *testing.T) {
	results := []queryResult{
		{Level: "ambiguous", TargetServed: true, Reviews: map[string]reviewResult{
			"full": {Found: true, Returned: 3, Extra: 1, Usage: usage{Prompt: 1000, Completion: 10, Cost: 0.01}},
		}},
		{Level: "concrete", TargetServed: false, Reviews: map[string]reviewResult{
			"full": {Found: false, Returned: 1, Extra: 0, Usage: usage{Prompt: 3000, Completion: 30, Cost: 0.03}, Error: "unparseable"},
		}},
		{Level: "concrete", TargetServed: true, Reviews: map[string]reviewResult{
			"full": {Found: true, Returned: 2, Extra: 2, Usage: usage{Prompt: 2000, Completion: 20, Cost: 0.02}},
		}},
	}
	all := summarize(results, "full", "")
	if all.Queries != 3 || !near(all.Found, 2.0/3) || !near(all.Served, 2.0/3) || !near(all.Extra, 1) ||
		!near(all.Paths, 2) || !near(all.InputTokens, 2000) || !near(all.Cost, 0.06) || all.Errors != 1 {
		t.Fatalf("summary over all = %+v", all)
	}
	concrete := summarize(results, "full", "concrete")
	if concrete.Queries != 2 || !near(concrete.Found, 0.5) || !near(concrete.InputTokens, 2500) {
		t.Fatalf("summary over concrete = %+v", concrete)
	}
	if none := summarize(results, "full", "medium"); none.Queries != 0 {
		t.Fatalf("summary over medium = %+v, want no queries", none)
	}
}

func near(a, b float64) bool { return a-b < 1e-9 && b-a < 1e-9 }

// writeStore writes a small store: a target decision whose deciding line sits
// deep in its body, a second decision the query file accepts, and a flow.
func writeStore(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "project", ".openrecord")
	files := map[string]string{
		"decisions/pay/data/refunds.md": "---\ntitle: \"Refunds go back to the card\"\ndescription: \"A refund returns money to the card it came from.\"\n" +
			"components: [pay]\nstatus: accepted\n---\n\n## Context\n\nCustomers ask for refunds.\n\n## Decision\n\nThe MARKERXYZ rule holds.\n",
		"decisions/pay/data/ledger.md": "---\ntitle: \"Ledger\"\ndescription: \"Every movement is written.\"\n" +
			"components: [pay]\nstatus: accepted\n---\n\n## Context\n\nMoney moves.\n",
		"specs/flow/checkout.md": "---\ntitle: \"Checkout\"\ndescription: \"Paying for a cart.\"\n" +
			"components: [pay]\nstatus: accepted\n---\n\n## Purpose\n\nPay.\n",
	}
	for path, content := range files {
		target := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func writeQueries(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "queries")
	target := filepath.Join(dir, "decisions", "pay", "data")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	entry := `{"target": "decisions/pay/data/refunds.md", "also": ["decisions/pay/data/ledger.md"], "situation": "s",
	  "queries": [{"level": "ambiguous", "prompt": "Where does a refund go?"},
	              {"level": "concrete", "prompt": "Does a refund return money to the original card?"}]}`
	if err := os.WriteFile(filepath.Join(target, "refunds.json"), []byte(entry), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// fakeOpenRouter stands in for the embeddings, Jev and chat endpoints.
type fakeOpenRouter struct {
	mu           sync.Mutex
	embedTexts   int
	excerptCalls int
	reviewCalls  int
	temperatures []float64
}

func (f *fakeOpenRouter) embeddings(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Input []string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("embeddings request: %v", err)
		}
		f.mu.Lock()
		f.embedTexts += len(request.Input)
		f.mu.Unlock()
		type item struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		}
		data := make([]item, len(request.Input))
		for index, text := range request.Input {
			vector := []float32{0, 1}
			if strings.Contains(strings.ToLower(text), "refund") {
				vector = []float32{1, 0}
			}
			data[index] = item{Index: index, Embedding: vector}
		}
		writeJSON(t, w, map[string]any{"data": data, "usage": map[string]any{"prompt_tokens": 10 * len(request.Input), "cost": 0.0001}})
	}
}

func (f *fakeOpenRouter) jev(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Questions map[string]any `json:"questions"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("jev request: %v", err)
		}
		answers := map[string]any{}
		for name := range request.Questions {
			answers[name] = map[string]float64{"noul": 0.1}
		}
		writeJSON(t, w, map[string]any{"answers": answers, "usage": map[string]any{"prompt_tokens": 100, "completion_tokens": 3, "cost": 0.001}})
	}
}

var markerLine = regexp.MustCompile(`(?m)^(\d+): .*MARKERXYZ`)

func (f *fakeOpenRouter) chat(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer key" {
			t.Errorf("chat authorization = %q", r.Header.Get("Authorization"))
		}
		var request struct {
			Model       string   `json:"model"`
			Temperature *float64 `json:"temperature"`
			Messages    []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("chat request: %v", err)
		}
		var prompt strings.Builder
		for _, m := range request.Messages {
			prompt.WriteString(m.Content)
		}
		var content string
		var cost float64
		f.mu.Lock()
		switch request.Model {
		case defaultExcerptModel:
			f.excerptCalls++
			content = `{"start_line": 0}`
			if match := markerLine.FindStringSubmatch(prompt.String()); match != nil {
				content = `{"start_line": ` + match[1] + `, "end_line": ` + match[1] + `}`
			}
			cost = 0.0002
		case defaultReviewModel:
			f.reviewCalls++
			if request.Temperature == nil {
				f.temperatures = append(f.temperatures, -1)
			} else {
				f.temperatures = append(f.temperatures, *request.Temperature)
			}
			content = "```json\n{\"paths\": [\"decisions/pay/data/ledger.md\"]}\n```"
			if strings.Contains(prompt.String(), "MARKERXYZ") {
				content = `{"paths": ["decisions/pay/data/refunds.md", "specs/flow/checkout.md"]}`
			}
			cost = 0.003
		default:
			t.Errorf("chat model %q", request.Model)
		}
		f.mu.Unlock()
		writeJSON(t, w, map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": content}}},
			"usage":   map[string]any{"prompt_tokens": len(prompt.String()) / 4, "completion_tokens": 12, "cost": cost},
		})
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Errorf("writing a fake response: %v", err)
	}
}

func TestRunMeasuresEveryModeAgainstLocalDoubles(t *testing.T) {
	fake := &fakeOpenRouter{}
	embeddingsServer := httptest.NewServer(fake.embeddings(t))
	defer embeddingsServer.Close()
	jevServer := httptest.NewServer(fake.jev(t))
	defer jevServer.Close()
	chatServer := httptest.NewServer(fake.chat(t))
	defer chatServer.Close()

	t.Setenv("OPENROUTER_API_KEY", "key")
	t.Setenv("OPENRECORD_EMBEDDINGS_ENDPOINT", embeddingsServer.URL)
	t.Setenv("OPENRECORD_JEV_ENDPOINT", jevServer.URL)

	out := t.TempDir()
	reportPath := filepath.Join(out, "report.md")
	rawPath := filepath.Join(out, "results.json")
	var stdout bytes.Buffer
	err := run([]string{
		"-store", writeStore(t), "-queries", writeQueries(t), "-cache", filepath.Join(out, "cache"),
		"-out", reportPath, "-raw", rawPath, "-chat-endpoint", chatServer.URL, "-concurrency", "3",
	}, &stdout)
	if err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(rawPath)
	if err != nil {
		t.Fatal(err)
	}
	var results struct {
		Queries []queryResult `json:"queries"`
	}
	if err := json.Unmarshal(raw, &results); err != nil {
		t.Fatal(err)
	}
	if len(results.Queries) != 2 {
		t.Fatalf("raw results hold %d queries, want 2", len(results.Queries))
	}
	wantFound := map[string]bool{"full": true, "line": false, "chunk": false, "llm": true}
	for _, q := range results.Queries {
		if len(q.Served) != 3 || !q.TargetServed {
			t.Errorf("%s served %v, want all three records", q.ID, q.Served)
		}
		if q.Search.JevCalls != 1 || !near(q.Search.Jev.Cost, 0.001) || q.Search.TotalMS <= 0 {
			t.Errorf("%s search = %+v, want one metered Jev call", q.ID, q.Search)
		}
		if q.Excerpts.Calls != 3 || q.Excerpts.Usable != 3 || q.Excerpts.Empty != 2 || !near(q.Excerpts.Usage.Cost, 0.0006) {
			t.Errorf("%s excerpts = %+v, want 3 usable calls, 2 of them empty", q.ID, q.Excerpts)
		}
		if !strings.Contains(q.LLMExcerpts["decisions/pay/data/refunds.md"], "MARKERXYZ") {
			t.Errorf("%s llm excerpt of the target = %q", q.ID, q.LLMExcerpts["decisions/pay/data/refunds.md"])
		}
		for mode, found := range wantFound {
			review := q.Reviews[mode]
			if review.Found != found || review.Error != "" {
				t.Errorf("%s %s review = %+v, want found %v", q.ID, mode, review, found)
			}
			if found && review.Extra != 1 {
				t.Errorf("%s %s extra = %d, want the flow counted as extra", q.ID, mode, review.Extra)
			}
			if !found && review.Extra != 0 {
				t.Errorf("%s %s extra = %d, want the also record not counted", q.ID, mode, review.Extra)
			}
			if !near(review.Usage.Cost, 0.003) || review.Usage.Prompt == 0 {
				t.Errorf("%s %s usage = %+v", q.ID, mode, review.Usage)
			}
		}
	}
	// The first search embeds every chunk and the query; the second only its
	// own query, the rest coming from the cache.
	first, second := results.Queries[0].Search, results.Queries[1].Search
	if first.EmbedTexts == 0 || second.EmbedTexts != 1 {
		t.Errorf("embedded texts per search = %d then %d, want the second to send only its query", first.EmbedTexts, second.EmbedTexts)
	}
	if fake.excerptCalls != 6 || fake.reviewCalls != 8 {
		t.Errorf("chat calls = %d excerpts and %d reviews, want 6 and 8", fake.excerptCalls, fake.reviewCalls)
	}
	for _, temperature := range fake.temperatures {
		if temperature != 0 {
			t.Errorf("a review was asked at temperature %v, want 0", temperature)
		}
	}

	report, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# Review bench", "## By mode", "## By level", "## Cost and time of a search",
		"| full | 100% |", "| line | 0% |", "| chunk | 0% |", "| llm | 100% |",
	} {
		if !strings.Contains(string(report), want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
	if stdout.String() != string(report) {
		t.Error("stdout differs from the report file")
	}
}

func TestDryRunCountsWithoutTheNetwork(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("OPENRECORD_EMBEDDINGS_ENDPOINT", "http://127.0.0.1:1")
	t.Setenv("OPENRECORD_JEV_ENDPOINT", "http://127.0.0.1:1")
	var stdout bytes.Buffer
	err := run([]string{"-store", writeStore(t), "-queries", writeQueries(t), "-dry", "-limit", "1"}, &stdout)
	if err != nil {
		t.Fatal(err)
	}
	text := stdout.String()
	for _, want := range []string{"1 queries", "3 records", "| Jev |", "| DeepSeek excerpts | 3 |", "| Reviewer, full | 1 |"} {
		if !strings.Contains(text, want) {
			t.Errorf("dry output lacks %q:\n%s", want, text)
		}
	}
}

func TestMeterReadsUsageAndRestoresTheBodies(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(raw), `"input"`) {
			t.Errorf("server got %q, want the request body intact", raw)
		}
		writeJSON(t, w, map[string]any{"ok": true, "usage": map[string]any{"prompt_tokens": 7, "completion_tokens": 2, "cost": 0.5}})
	}))
	defer server.Close()

	m := &meter{}
	client := &http.Client{Transport: m}
	for range 2 {
		response, err := client.Post(server.URL, "application/json", strings.NewReader(`{"input": ["a", "b", "c"]}`))
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil || !strings.Contains(string(raw), `"ok":true`) {
			t.Fatalf("caller read %q, %v; want the response body intact", raw, err)
		}
	}
	got := m.snapshot()
	if got.Requests != 2 || got.Texts != 6 || got.Usage.Prompt != 14 || got.Usage.Completion != 4 || !near(got.Usage.Cost, 1) {
		t.Fatalf("meter = %+v", got)
	}
}
