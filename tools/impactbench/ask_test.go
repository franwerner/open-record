package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/catalogue"
	"github.com/franwerner/open-record/internal/search"
)

// readRaw reads a -raw file: every measured task's result and the ask info.
func readRaw(t *testing.T, path string) (map[string]taskResult, askInfo) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Tasks []taskResult `json:"tasks"`
		Ask   askInfo      `json:"ask"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	byID := map[string]taskResult{}
	for _, r := range decoded.Tasks {
		byID[r.ID] = r
	}
	return byID, decoded.Ask
}

// The asker's prompt is the guide, as deploy installs it, the concerns
// catalogue and the task's text and files, at temperature 0 — never the
// task's labels, its situation or any record.
func TestAskerPromptHoldsTheGuideAndTheTaskButNoLabels(t *testing.T) {
	fake := serveFakes(t)
	out := t.TempDir()
	rawPath := filepath.Join(out, "raw.json")
	var stdout bytes.Buffer
	if err := run([]string{
		"-store", writeStore(t), "-tasks", writeTasks(t), "-cache", filepath.Join(out, "cache"), "-raw", rawPath,
		"-chat-endpoint", fake.chatURL,
	}, &stdout); err != nil {
		t.Fatal(err)
	}
	chats := fake.requests()
	if len(chats) != 2 {
		t.Fatalf("chat requests = %d, want one per task", len(chats))
	}
	concern := catalogue.All()[0]
	for _, request := range chats {
		if request.Model != defaultAskModel || request.Temperature != 0 {
			t.Errorf("model = %q, temperature = %v", request.Model, request.Temperature)
		}
		var prompt strings.Builder
		for _, m := range request.Messages {
			prompt.WriteString(m.Content + "\n")
		}
		text := prompt.String()
		for _, want := range []string{
			"## The questions: `--question`", "_shared/reading-records.md",
			"- `" + concern.ID + "`: " + concern.Description, "  - `" + concern.Topics[0].ID + "`: " + concern.Topics[0].Summary,
		} {
			if !strings.Contains(text, want) {
				t.Errorf("prompt lacks %q", want)
			}
		}
		for _, never := range []string{"{{OPENRECORD_SHARED}}", situation, refunds, ledger, outbox, checkout, "decisions/pay", "Every movement is written"} {
			if strings.Contains(text, never) {
				t.Errorf("prompt holds %q", never)
			}
		}
	}
	user := chats[0].Messages[1].Content + chats[1].Messages[1].Content
	for _, want := range []string{"Send a refund back through the original card", "- src/pay/refunds/issue.go", "Tidy the notes", "- tools/notes.txt"} {
		if !strings.Contains(user, want) {
			t.Errorf("the tasks' messages lack %q:\n%s", want, user)
		}
	}

	results, info := readRaw(t, rawPath)
	refund := results["refund-to-card"]
	if refund.Params.Context != "Refund a payment to the card it came from" || len(refund.Params.Questions) != 2 ||
		strings.Join(refund.Params.Literal, ",") != "refund" || refund.Ask.Requests != 1 || refund.Ask.Usage.Cost == 0 {
		t.Errorf("refund = %+v, ask = %+v", refund.Params, refund.Ask)
	}
	if info.Mode != askGuide || info.Model != defaultAskModel || info.QuestionsPerTask != 2 || len(info.Failed) != 0 {
		t.Errorf("ask = %+v", info)
	}
	for _, want := range []string{"## Params", "`-ask guide`: " + defaultAskModel, "2.0 questions", "| Asker | 2 | 2000 | 100 | 0.0040 |"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("report lacks %q:\n%s", want, stdout.String())
		}
	}
}

// An invalid answer is sent back once: a second valid one is kept, a second
// invalid one fails the task, which is counted, named and not measured.
func TestInvalidAnswerIsRetriedOnceThenTheTaskFails(t *testing.T) {
	fake := serveFakes(t)
	fake.setAnswer(func(messages []message) string {
		if strings.Contains(messages[1].Content, "Tidy the notes") {
			return `{"context": "Tidy", "questions": []}`
		}
		if len(messages) == 2 {
			return "Here are the inputs: refund"
		}
		return "```json\n" + validAnswer + "\n```"
	})
	out := t.TempDir()
	rawPath := filepath.Join(out, "raw.json")
	var stdout bytes.Buffer
	if err := run([]string{
		"-store", writeStore(t), "-tasks", writeTasks(t), "-cache", filepath.Join(out, "cache"), "-raw", rawPath,
		"-chat-endpoint", fake.chatURL,
	}, &stdout); err != nil {
		t.Fatal(err)
	}
	if fake.chatCount() != 4 {
		t.Errorf("chat requests = %d, want two per task", fake.chatCount())
	}
	retry := fake.requests()[1].Messages
	if len(retry) != 4 || retry[2].Content != "Here are the inputs: refund" || !strings.Contains(retry[3].Content, "not valid") {
		t.Errorf("retry messages = %+v", retry)
	}
	results, info := readRaw(t, rawPath)
	if _, measured := results["stray-file"]; measured || len(results) != 1 {
		t.Errorf("measured %d tasks, want the refund alone", len(results))
	}
	if results["refund-to-card"].Ask.Requests != 2 || results["refund-to-card"].Params.Literal[0] != "refund" {
		t.Errorf("refund = %+v", results["refund-to-card"])
	}
	if len(info.Failed) != 1 || info.Failed[0].ID != "stray-file" || !strings.Contains(info.Failed[0].Reason, "0 questions") {
		t.Errorf("failed = %+v", info.Failed)
	}
	if !strings.Contains(stdout.String(), "**1 tasks got no valid params and were not measured:**") ||
		!strings.Contains(stdout.String(), "- stray-file: invalid answer twice") {
		t.Errorf("report does not name the failed task:\n%s", stdout.String())
	}

	fake.setAnswer(func([]message) string { return "no" })
	err := run([]string{"-store", writeStore(t), "-tasks", writeTasks(t), "-cache", filepath.Join(out, "cache"), "-chat-endpoint", fake.chatURL}, &stdout)
	if err == nil || !strings.Contains(err.Error(), "no task got params") {
		t.Errorf("err = %v, want the run to fail when every task does", err)
	}
}

// -params keeps what the model wrote; -params-in reuses it without a single
// chat request, and the run says the params were reused, with the file's hash.
func TestParamsRoundTripWithoutAskingAgain(t *testing.T) {
	fake := serveFakes(t)
	out := t.TempDir()
	paramsPath := filepath.Join(out, "params.json")
	store, tasks := writeStore(t), writeTasks(t)
	var stdout bytes.Buffer
	if err := run([]string{
		"-store", store, "-tasks", tasks, "-cache", filepath.Join(out, "cache"), "-params", paramsPath, "-chat-endpoint", fake.chatURL,
	}, &stdout); err != nil {
		t.Fatal(err)
	}
	asked := fake.chatCount()
	firstRaw := filepath.Join(out, "first.json")
	secondRaw := filepath.Join(out, "second.json")
	fake.setAnswer(func([]message) string { t.Error("the model was asked again"); return validAnswer })
	if err := run([]string{
		"-store", store, "-tasks", tasks, "-cache", filepath.Join(out, "cache"), "-params-in", paramsPath, "-params", firstRaw + ".params",
		"-raw", secondRaw, "-chat-endpoint", fake.chatURL,
	}, &stdout); err != nil {
		t.Fatal(err)
	}
	if fake.chatCount() != asked {
		t.Errorf("chat requests went from %d to %d with -params-in", asked, fake.chatCount())
	}
	written, err := os.ReadFile(paramsPath)
	if err != nil {
		t.Fatal(err)
	}
	var file paramsFile
	if err := json.Unmarshal(written, &file); err != nil {
		t.Fatal(err)
	}
	results, info := readRaw(t, secondRaw)
	if file.Ask != askGuide || file.Model != defaultAskModel || len(file.Tasks) != 2 ||
		!reflect.DeepEqual(file.Tasks["refund-to-card"], results["refund-to-card"].Params) {
		t.Errorf("params file = %+v, reused = %+v", file, results["refund-to-card"].Params)
	}
	if !info.Reused || len(info.ParamsSHA256) != 64 || info.Model != defaultAskModel {
		t.Errorf("ask = %+v, want reused with the file's hash", info)
	}
	if results["refund-to-card"].Ask.Requests != 0 {
		t.Errorf("a reused task counts %d asker requests", results["refund-to-card"].Ask.Requests)
	}
	again, err := os.ReadFile(firstRaw + ".params")
	if err != nil || !bytes.Equal(again, written) {
		t.Errorf("rewriting reused params changed them (%v)", err)
	}

	err = run([]string{"-store", store, "-tasks", tasks, "-params-in", paramsPath, "-ask", "task"}, &stdout)
	if err == nil || !strings.Contains(err.Error(), "-params-in") {
		t.Errorf("err = %v, want -params-in refused with -ask task", err)
	}
}

// The ranked impact and the global search of a task run with the same
// params: both stored searches hold its context, questions and literal terms.
func TestBothCallsRunWithTheSameParams(t *testing.T) {
	p, err := newProject(writeStore(t))
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	b := &bench{project: p, deps: search.Deps{Embedder: flatEmbedder{}, Scorer: zeroScorer{}, Clock: systemClock{}}}
	in := params{Context: "Refund to the card", Questions: []string{"how money is returned", "how an event leaves"}, Literal: []string{"refund", "card"}}
	tasks, err := loadTasks(writeTasks(t))
	if err != nil {
		t.Fatal(err)
	}
	results, err := b.measure([]job{{task: tasks[0], params: in}})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{results[0].ImpactID, results[0].SearchID} {
		stored, err := search.Load(p.dir, id)
		if err != nil {
			t.Fatal(err)
		}
		got := params{Context: stored.Inputs.Context, Questions: stored.Inputs.Questions, Literal: stored.Inputs.Literal}
		if !reflect.DeepEqual(got, in) {
			t.Errorf("search %s ran with %+v, want %+v", id, got, in)
		}
	}
}

func TestParseParamsChecksTheAnswer(t *testing.T) {
	ten := `"q","q","q","q","q","q","q","q","q","q"`
	for answer, want := range map[string]string{
		validAnswer:                                             "",
		"```json\n" + validAnswer + "\n```":                     "",
		`{"context": "a\nb", "questions": ["q"]}`:               "more than one line",
		`{"context": " ", "questions": ["q"]}`:                  "blank",
		`{"context": "c", "questions": [` + ten + `, "q"]}`:     "11 questions",
		`{"context": "c", "questions": ["q"], "literal": [""]}`: "literal term is blank",
		`{"context": "c", "questions": ["q"], "extra": 1}`:      "unknown field",
		validAnswer + " and more":                               "text after",
	} {
		_, err := parseParams(answer)
		if (want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), want)) {
			t.Errorf("parseParams(%q) = %v, want %q", answer, err, want)
		}
	}
}
