package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/store"
)

const (
	refunds  = "decisions/pay/data/refunds.md"
	ledger   = "decisions/pay/data/ledger.md"
	outbox   = "decisions/ship/runtime/outbox.md"
	checkout = "specs/flow/checkout.md"
)

// A task's governs split by impact's scope: the inside ones are what impact
// ranked, the outside ones only the search can reach.
func TestGradeSplitsGovernsByImpactsScope(t *testing.T) {
	g := gradeTask(task{Governs: []string{refunds, outbox, checkout}},
		[]string{refunds, ledger, checkout}, []string{refunds}, []string{outbox, checkout})
	if g.Scope != 3 || g.InsideGoverns != 2 || g.OutsideGoverns != 1 {
		t.Fatalf("grade = %+v, want a scope of 3 holding 2 of the 3 governs", g)
	}
	if g.ImpactInsideFound != 1 || g.SearchOutsideFound != 1 || g.SearchGovernsFound != 2 {
		t.Fatalf("grade = %+v, want impact finding 1 inside, search 1 outside and 2 in all", g)
	}
}

// Together is every record either call served, once, and the governs among
// them.
func TestGradeJoinsWhatBothCallsServed(t *testing.T) {
	g := gradeTask(task{Governs: []string{refunds, outbox, checkout}},
		[]string{refunds, ledger, checkout}, []string{refunds, ledger}, []string{refunds, outbox})
	if g.UnionGovernsFound != 2 || g.Handed != 3 {
		t.Fatalf("grade = %+v, want 2 governs found and 3 records handed", g)
	}
}

// Noise is what impact served that neither governs the task nor is in its
// also.
func TestGradeCountsImpactsNoise(t *testing.T) {
	g := gradeTask(task{Governs: []string{refunds}, Also: []string{ledger}},
		[]string{refunds, ledger, checkout}, []string{refunds, ledger, checkout}, nil)
	if g.ImpactNoise != 1 || g.ImpactServed != 3 {
		t.Fatalf("grade = %+v, want the flow alone counted as noise", g)
	}
}

// Shares pool every task's labels: found over labelled (3 of 4), not a mean of
// per-task shares (1 and 0); per-task numbers are means; a component keeps its own.
func TestSummarizePoolsOverLabelsAndSplitsByComponent(t *testing.T) {
	results := []taskResult{
		{Component: "pay", Grade: grade{Scope: 4, InsideGoverns: 3, ImpactInsideFound: 3, ImpactServed: 4, Handed: 5}},
		{Component: "ship", Grade: grade{Scope: 2, InsideGoverns: 1, OutsideGoverns: 2, SearchOutsideFound: 1, ImpactServed: 2, Handed: 3}},
	}
	all := summarize(results, "")
	if all.Tasks != 2 || all.ImpactInsideServed != 0.75 || all.SearchOutsideServed != 0.5 || all.ImpactScope != 3 || all.Handed != 4 {
		t.Fatalf("summary = %+v", all)
	}
	ship := summarize(results, "ship")
	if ship.Tasks != 1 || ship.ImpactInsideServed != 0 || ship.InsideGoverns != 1 || ship.SearchOutsideServed != 0.5 {
		t.Fatalf("ship = %+v", ship)
	}
	if got := summarizeRun(results, askInfo{}).ByComponent; len(got) != 2 || got["pay"].Tasks != 1 {
		t.Fatalf("by component = %+v", got)
	}
}

// -ask task runs as the first runs did: the task text is the context and the
// one question, with derived literal terms, and no model is asked.
func TestRunGradesRankedImpactAndSearchAgainstLocalDoubles(t *testing.T) {
	fake := serveFakes(t)
	out := t.TempDir()
	rawPath := filepath.Join(out, "results.json")
	var stdout bytes.Buffer
	err := run([]string{
		"-store", writeStore(t), "-tasks", writeTasks(t), "-cache", filepath.Join(out, "cache"), "-raw", rawPath,
		"-ask", "task", "-chat-endpoint", fake.chatURL,
	}, &stdout)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(rawPath)
	if err != nil {
		t.Fatal(err)
	}
	var results struct {
		Tasks []taskResult `json:"tasks"`
	}
	if err := json.Unmarshal(raw, &results); err != nil {
		t.Fatal(err)
	}
	if len(results.Tasks) != 2 {
		t.Fatalf("raw holds %d tasks, want 2", len(results.Tasks))
	}
	byID := map[string]taskResult{}
	for _, r := range results.Tasks {
		byID[r.ID] = r
	}

	refund := byID["refund-to-card"]
	// The scope is what `impact --files` names for a pay file: pay's
	// decisions and the flow naming pay; ship's outbox is outside it.
	if strings.Join(refund.Scope, ",") != strings.Join([]string{ledger, refunds, checkout}, ",") || refund.Component != "pay" {
		t.Fatalf("scope = %v, component = %q", refund.Scope, refund.Component)
	}
	g := refund.Grade
	if g.InsideGoverns != 1 || g.OutsideGoverns != 1 || g.ImpactInsideFound != 1 || g.SearchOutsideFound != 1 ||
		g.ImpactNoise != 1 || g.SearchServed != 4 || g.Handed != 4 || g.UnionGovernsFound != 2 {
		t.Fatalf("grade = %+v", g)
	}
	if refund.ImpactID == "" || refund.SearchID == "" {
		t.Errorf("ids = %q, %q, want both calls stored", refund.ImpactID, refund.SearchID)
	}
	if refund.Impact.JevRequests != 1 || refund.Search.JevRequests != 1 || refund.Impact.Jev.Cost == 0 || refund.Impact.TotalMS <= 0 {
		t.Errorf("impact = %+v, search = %+v, want one metered Jev request each", refund.Impact, refund.Search)
	}
	const text = "Send a refund back through the original card"
	if refund.Params.Context != text || strings.Join(refund.Params.Questions, "|") != text ||
		strings.Join(refund.Params.Literal, ",") != "refund,through,original" {
		t.Errorf("params = %+v, want the task text as context and one question, with derived literal terms", refund.Params)
	}
	if fake.chatCount() != 0 || refund.Ask.Requests != 0 {
		t.Errorf("chat requests = %d, want none with -ask task", fake.chatCount())
	}

	// Files no component owns name no record: impact sends nothing.
	stray := byID["stray-file"]
	if len(stray.Scope) != 0 || stray.Component != "none" || stray.Impact.JevRequests != 0 || stray.Impact.EmbedRequests != 0 ||
		stray.Search.JevRequests != 1 || stray.Grade.OutsideGoverns != 1 {
		t.Errorf("stray = %+v", stray)
	}
	if fake.jevRequests() != 5 {
		t.Errorf("jev requests = %d, want two searches, two outside searches and one ranked impact", fake.jevRequests())
	}

	report := stdout.String()
	for _, want := range []string{
		"# Impact bench", "## Ranked impact", "## Search over the whole store", "## Both together", "## By component",
		"| pay | 1 | 1 / 1 | 100% |", "| none | 1 | 0 / 1 | - |", "| Impact Jev | 1 |", "| Search Jev | 2 |",
		"`-ask task`", "1.0 questions", "| Asker | 0 |",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}

// A dry run of -ask guide asks nothing: the chat double sees no request, and
// the asker's requests are only counted and estimated.
func TestDryRunCountsWithoutTheNetwork(t *testing.T) {
	fake := serveFakes(t)
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("OPENRECORD_EMBEDDINGS_ENDPOINT", "http://127.0.0.1:1")
	t.Setenv("OPENRECORD_JEV_ENDPOINT", "http://127.0.0.1:1")
	var stdout bytes.Buffer
	if err := run([]string{"-store", writeStore(t), "-tasks", writeTasks(t), "-dry", "-chat-endpoint", fake.chatURL}, &stdout); err != nil {
		t.Fatal(err)
	}
	if fake.chatCount() != 0 {
		t.Errorf("a dry run sent %d chat requests", fake.chatCount())
	}
	text := stdout.String()
	for _, want := range []string{
		"2 tasks, 4 records", "1 of the 3 governing records (inside)", "| Impact Jev | 1 |", "| Search Jev | 2 |", "| Search embeddings | 2 |",
		"| Asker (" + defaultAskModel + ") | 2 |",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("dry output lacks %q:\n%s", want, text)
		}
	}
}

// writeStore writes a small store that validates: a pay component with two
// decisions and a flow naming it, and a ship component with one decision.
func writeStore(t *testing.T) string {
	t.Helper()
	repo := filepath.Join(t.TempDir(), "project")
	components := store.Components{Components: []store.Component{
		{ID: "pay", Paths: []string{"src/pay"}},
		{ID: "ship", Paths: []string{"src/ship"}},
	}}
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := components.Save(repo); err != nil {
		t.Fatal(err)
	}
	actors := store.Actors{Actors: []store.Actor{{ID: "visitor", Kind: store.ActorHuman, Description: "d"}}}
	if err := actors.Save(repo); err != nil {
		t.Fatal(err)
	}
	for _, level := range []string{"decisions/pay", "decisions/pay/data", "decisions/ship", "decisions/ship/runtime", "specs/flow"} {
		writeFile(t, repo, level+"/"+store.IndexFile, store.RenderIndex(store.Index{Title: level, Description: "d"}))
	}
	const decision = "## Context\n\nx\n\n## Decision\n\nx\n\n## Alternatives\n\nx\n\n## Consequences\n\nx\n"
	writeRecord(t, repo, refunds, store.Record{Title: "Refunds", Description: "A refund returns money to the card.", Status: "accepted", Body: decision})
	writeRecord(t, repo, ledger, store.Record{Title: "Ledger", Description: "Every movement is written.", Status: "accepted", Body: decision})
	writeRecord(t, repo, outbox, store.Record{Title: "Outbox", Description: "Events leave through an outbox.", Status: "accepted", Body: decision})
	writeRecord(t, repo, checkout, store.Record{
		Title: "Checkout", Description: "Paying for a cart.", Status: "accepted", Components: []string{"pay"}, InitiatedBy: []string{"visitor"},
		Body: "## Purpose\n\n@actor:visitor pays.\n\n## Main flow\n\n1. @actor:visitor pays.\n2. The system charges.\n\n" +
			"## Branches\n\n- **[2] The card is refused** → nothing is charged.\n\n" +
			"## Scenarios\n\n### Scenario: Paid\n\n- **GIVEN** a\n- **WHEN** b\n- **THEN** c\n",
	})
	findings, err := check.Store(repo, store.Coordinate{}, git.Runner{})
	if err != nil {
		t.Fatal(err)
	}
	if finding.HasError(findings) {
		t.Fatalf("the test store does not validate: %v", findings)
	}
	return filepath.Join(repo, store.Root)
}

func writeRecord(t *testing.T, repo, relative string, record store.Record) {
	t.Helper()
	coordinate, err := store.ParseCoordinate(path.Dir(relative))
	if err != nil {
		t.Fatal(err)
	}
	record.BodyHash = store.BodyHash(record.Body)
	writeFile(t, repo, relative, store.RenderRecord(record, coordinate.Kind))
}

func writeFile(t *testing.T, repo, relative string, content []byte) {
	t.Helper()
	full := filepath.Join(repo, store.Root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, content, 0o644); err != nil {
		t.Fatal(err)
	}
}

// situation is what both tasks were written from; it is never sent.
const situation = "A buyer phoned the help desk about a lost parcel"

// writeTasks writes two tasks: a refund change in pay, governed by pay's
// refunds and by ship's outbox; and a change to a file no component owns.
func writeTasks(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "tasks")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"refund-to-card.json": `{"files": ["src/pay/refunds/issue.go"], "governs": ["` + refunds + `", "` + outbox + `"],
		  "also": ["` + ledger + `"], "situation": "` + situation + `", "task": "Send a refund back through the original card"}`,
		"stray-file.json": `{"files": ["tools/notes.txt"], "governs": ["` + outbox + `"], "also": [], "situation": "` + situation + `", "task": "Tidy the notes"}`,
		"README.txt":      "not a task",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// fakeOpenRouter stands in for the embeddings, Jev and chat endpoints. The
// chat double answers what answer returns for a request's messages, by
// default valid params; it keeps every request it got.
type fakeOpenRouter struct {
	mu      sync.Mutex
	jev     int
	chatURL string
	chats   []chatRequest
	answer  func(messages []message) string
}

// chatRequest is what the asker sent the chat double.
type chatRequest struct {
	Model       string    `json:"model"`
	Temperature float64   `json:"temperature"`
	Messages    []message `json:"messages"`
}

func (f *fakeOpenRouter) chatCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.chats)
}

func (f *fakeOpenRouter) requests() []chatRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]chatRequest(nil), f.chats...)
}

func (f *fakeOpenRouter) setAnswer(answer func(messages []message) string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.answer = answer
}

// validAnswer is the chat double's default: params naming no record.
const validAnswer = `{"context": "Refund a payment to the card it came from", ` +
	`"questions": ["how money is returned to a customer", "how an event leaves a service"], "literal": ["refund"]}`

func (f *fakeOpenRouter) jevRequests() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.jev
}

// serveFakes starts the fake endpoints and points the product's clients at
// them, with a key that is never a real one.
func serveFakes(t *testing.T) *fakeOpenRouter {
	t.Helper()
	fake := &fakeOpenRouter{}
	embeddingsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Input []string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("embeddings request: %v", err)
		}
		type item struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		}
		data := make([]item, len(request.Input))
		for index := range request.Input {
			data[index] = item{Index: index, Embedding: []float32{1, 0}}
		}
		writeJSON(t, w, map[string]any{"data": data, "usage": map[string]any{"prompt_tokens": 10 * len(request.Input), "cost": 0.0001}})
	}))
	t.Cleanup(embeddingsServer.Close)
	jevServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Questions map[string]any `json:"questions"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("jev request: %v", err)
		}
		fake.mu.Lock()
		fake.jev++
		fake.mu.Unlock()
		answers := map[string]any{}
		for name := range request.Questions {
			answers[name] = map[string]float64{"noul": 0.1}
		}
		writeJSON(t, w, map[string]any{"answers": answers, "usage": map[string]any{"prompt_tokens": 100, "completion_tokens": 3, "cost": 0.001}})
	}))
	t.Cleanup(jevServer.Close)
	chatServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request chatRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("chat request: %v", err)
		}
		fake.mu.Lock()
		fake.chats = append(fake.chats, request)
		answer := validAnswer
		if fake.answer != nil {
			answer = fake.answer(request.Messages)
		}
		fake.mu.Unlock()
		writeJSON(t, w, map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": answer}}},
			"usage":   map[string]any{"prompt_tokens": 1000, "completion_tokens": 50, "cost": 0.002},
		})
	}))
	t.Cleanup(chatServer.Close)
	fake.chatURL = chatServer.URL
	t.Setenv("OPENROUTER_API_KEY", "key")
	t.Setenv("OPENRECORD_EMBEDDINGS_ENDPOINT", embeddingsServer.URL)
	t.Setenv("OPENRECORD_JEV_ENDPOINT", jevServer.URL)
	return fake
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Errorf("writing a fake response: %v", err)
	}
}
