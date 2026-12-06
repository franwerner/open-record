package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const target = "decisions/ehr/data/append-only-notes.md"

func writeQueries(t *testing.T, dir string, targets ...string) {
	t.Helper()
	for _, tgt := range targets {
		entry := map[string]any{
			"target": tgt,
			"also":   []string{"specs/rule/ehr/amend-note.md"},
			"queries": []map[string]string{
				{"level": "concrete", "prompt": "concrete " + tgt},
				{"level": "ambiguous", "prompt": "ambiguous " + tgt},
				{"level": "medium", "prompt": "medium " + tgt},
			},
		}
		raw, err := json.Marshal(entry)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, strings.TrimSuffix(tgt, ".md")+".json")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// fakeRunner writes a runner that records the prompt it got and prints a
// stream in which the agent runs one search and names the given paths.
func fakeRunner(t *testing.T, answer string) (runner, prompts string) {
	t.Helper()
	dir := t.TempDir()
	prompts = filepath.Join(dir, "prompts")
	stream := strings.Join([]string{
		`{"type":"system","subtype":"init","model":"claude-test"}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"openrecord search --semantic \"notes\""}}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read","input":{}}]}}`,
		`{"type":"result","subtype":"success","is_error":false,"num_turns":4,"duration_ms":12000,"total_cost_usd":0.05,` +
			`"usage":{"input_tokens":10,"cache_read_input_tokens":90,"cache_creation_input_tokens":0,"output_tokens":20},` +
			`"result":` + mustJSON(t, answer) + `}`,
	}, "\n")
	script := "#!/bin/sh\ncat >> " + prompts + "\necho >> " + prompts + "\ncat <<'EOF'\n" + stream + "\nEOF\n"
	runner = filepath.Join(dir, "runner.sh")
	if err := os.WriteFile(runner, []byte(script), 0o755); err != nil { //nolint:gosec // G306: the test's runner must be executable
		t.Fatal(err)
	}
	return runner, prompts
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestRunGradesEachSessionAndReportsBySearchesAndLevel(t *testing.T) {
	queries := t.TempDir()
	writeQueries(t, queries, target)
	answer := "These govern it:\n.openrecord/specs/flow/ehr/write-note.md\n.openrecord/" + target + "\n" + target
	runner, prompts := fakeRunner(t, answer)
	raw := filepath.Join(t.TempDir(), "raw.json")

	var out bytes.Buffer
	err := run([]string{"-project", "/home/orlab/p", "-queries", queries, "-runner", runner, "-raw", raw}, &out)
	if err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(prompts)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(got), framings["task"]) != 3 || !strings.Contains(string(got), "ambiguous "+target+framings["task"]) {
		t.Errorf("every prompt is followed by the request for records; runner got:\n%s", got)
	}
	var results []result
	data, err := os.ReadFile(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &results); err != nil {
		t.Fatal(err)
	}
	if len(results) != 3 {
		t.Fatalf("want one session per prompt, got %d", len(results))
	}
	r := results[0]
	if r.Query.Level != "ambiguous" || !r.Found || r.Rank != 2 || r.Extra != 1 || len(r.Paths) != 2 {
		t.Errorf("want ambiguous first, target found at rank 2 with one extra path of two, got %+v", r)
	}
	if len(r.Searches) != 1 || r.Turns != 4 || r.CostUSD != 0.05 || r.InputTok != 100 || r.Model != "claude-test" {
		t.Errorf("stream measures not read: %+v", r)
	}
	report := out.String()
	for _, want := range []string{"| all | 3 | 0 | 100% |", "| ambiguous | 1 | 0 | 100% |", "`openrecord search --semantic \"notes\"`"} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}

func TestSessionWithoutResultIsFailedAndNotFound(t *testing.T) {
	dir := t.TempDir()
	runner := filepath.Join(dir, "runner.sh")
	if err := os.WriteFile(runner, []byte("#!/bin/sh\ncat >/dev/null\necho 'sudo: a password is required' >&2\nexit 1\n"), 0o755); err != nil { //nolint:gosec // G306: executable test runner
		t.Fatal(err)
	}
	r := runSession(runner, "/p", framings["task"], query{ID: "x#ambiguous", Level: "ambiguous", Target: target})
	if r.Found || !strings.Contains(r.Error, "a password is required") {
		t.Errorf("want a failed, not-found session carrying stderr's last line, got %+v", r)
	}
}

func TestSampleSpreadsTargetsAndKeepsTheirPrompts(t *testing.T) {
	dir := t.TempDir()
	var targets []string
	for _, n := range []string{"a", "b", "c", "d", "e", "f"} {
		targets = append(targets, "decisions/x/y/"+n+".md")
	}
	writeQueries(t, dir, targets...)
	queries, err := loadQueries(dir)
	if err != nil {
		t.Fatal(err)
	}
	kept := sample(queries, 3)
	var got []string
	for _, q := range kept {
		got = append(got, q.ID)
	}
	want := "decisions/x/y/a#ambiguous decisions/x/y/a#medium decisions/x/y/a#concrete " +
		"decisions/x/y/c#ambiguous decisions/x/y/c#medium decisions/x/y/c#concrete " +
		"decisions/x/y/e#ambiguous decisions/x/y/e#medium decisions/x/y/e#concrete"
	if strings.Join(got, " ") != want {
		t.Errorf("sample(3) of 6 targets:\n got %s\nwant %s", strings.Join(got, " "), want)
	}
	if len(sample(queries, 0)) != 18 || len(sample(queries, 10)) != 18 {
		t.Error("0, or more targets than there are, keeps every prompt")
	}
}

func TestRecordWritesTheRunAndItsRow(t *testing.T) {
	queries := t.TempDir()
	writeQueries(t, queries, target)
	runner, _ := fakeRunner(t, target)
	dir := t.TempDir()
	var out bytes.Buffer
	if err := run([]string{"-project", "/p", "-queries", queries, "-runner", runner, "-record", dir}, &out); err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(readme), "| sessionbench |") || !strings.Contains(string(readme), "target found 100% of 3 sessions") {
		t.Errorf("README row missing:\n%s", readme)
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "*-sessionbench.json"))
	if len(matches) != 1 {
		t.Fatalf("want one run record, got %v", matches)
	}
}

func TestProjectIsRequired(t *testing.T) {
	err := run([]string{"-queries", t.TempDir()}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "-project is required") {
		t.Errorf("want -project required, got %v", err)
	}
}

func TestQuestionFramingFollowsEveryPromptAndIsRecorded(t *testing.T) {
	queries := t.TempDir()
	writeQueries(t, queries, target)
	runner, prompts := fakeRunner(t, target)
	dir := t.TempDir()
	if err := run([]string{"-project", "/p", "-queries", queries, "-runner", runner, "-framing", "question", "-record", dir}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(prompts)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(got), framings["question"]) != 3 || strings.Contains(string(got), framings["task"]) {
		t.Errorf("want the question framing after every prompt and never the task one:\n%s", got)
	}
	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(readme), "| sessionbench -framing question |") {
		t.Errorf("the framing is not in the run's row:\n%s", readme)
	}
}

func TestUnknownFramingIsRejected(t *testing.T) {
	err := run([]string{"-project", "/p", "-queries", t.TempDir(), "-framing", "chat"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "want task or question") {
		t.Errorf("want an unknown framing rejected, got %v", err)
	}
}
