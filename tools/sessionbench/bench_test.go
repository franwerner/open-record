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
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"openrecord search --question \"notes\""}}]}}`,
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
	for _, want := range []string{"| all | 3 | 0 | 100% |", "| ambiguous | 1 | 0 | 100% |", "`openrecord search --question \"notes\"`"} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}

// toolStream is a session in which the main agent loads a skill, runs two
// openrecord commands, reads a record directly and spawns a subagent that
// lists the store and runs a search of its own; one command was denied.
const toolStream = `{"type":"system","subtype":"init","model":"claude-test"}
{"type":"assistant","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"t1","name":"Skill","input":{"skill":"openrecord-ask"}}]}}
{"type":"assistant","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"t2","name":"Bash","input":{"command":"openrecord search --question \"notes\" && openrecord map --for decisions && openrecord search --literal x"}}]}}
{"type":"assistant","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"t3","name":"Read","input":{"file_path":"/home/orlab/p/.openrecord/decisions/ehr/data/append-only-notes.md"}}]}}
{"type":"assistant","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"t4","name":"Read","input":{"file_path":"/home/orlab/p/src/notes.go"}}]}}
{"type":"assistant","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"t5","name":"Agent","input":{"subagent_type":"openrecord-explorer","prompt":"map the code"}}]}}
{"type":"assistant","parent_tool_use_id":"t5","message":{"content":[{"type":"tool_use","id":"s1","name":"Bash","input":{"command":"ls .openrecord/decisions/ehr; openrecord run task done r1 t1 && openrecord review mark s1 x.md --verdict governs"}}]}}
{"type":"assistant","parent_tool_use_id":"t5","message":{"content":[{"type":"tool_use","id":"s2","name":"Bash","input":{"command":"~/.local/bin/openrecord search --literal notes"}}]}}
{"type":"result","subtype":"success","is_error":false,"num_turns":6,"duration_ms":9000,"total_cost_usd":0.1,"result":"decisions/ehr/data/append-only-notes.md","permission_denials":[{"tool_name":"Bash","tool_use_id":"t9","tool_input":{"command":"cat .openrecord/specs/x.md"}}]}
`

func TestStreamRecordsEveryToolCallByAgent(t *testing.T) {
	r := parseStream([]byte(toolStream))
	if r.Error != "" {
		t.Fatalf("stream not parsed: %s", r.Error)
	}
	if strings.Join(r.Skills, ",") != "openrecord-ask" {
		t.Errorf("skills: got %v", r.Skills)
	}
	wantCommands := map[string]int{"search": 3, "map": 1, "run task": 1, "review mark": 1}
	if len(r.Commands) != len(wantCommands) || r.Commands["search"] != 3 || r.Commands["map"] != 1 ||
		r.Commands["run task"] != 1 || r.Commands["review mark"] != 1 {
		t.Errorf("openrecord commands: got %v, want %v", r.Commands, wantCommands)
	}
	wantAccess := []string{
		"Read /home/orlab/p/.openrecord/decisions/ehr/data/append-only-notes.md",
		"openrecord-explorer: Bash ls .openrecord/decisions/ehr; openrecord run task done r1 t1 && openrecord review mark s1 x.md --verdict governs",
	}
	if strings.Join(r.StoreAccess, "|") != strings.Join(wantAccess, "|") {
		t.Errorf("store accesses:\n got %q\nwant %q", r.StoreAccess, wantAccess)
	}
	wantTools := map[string]int{"Skill": 1, "Bash": 1, "Read": 2, "Agent": 1, "openrecord-explorer: Bash": 2}
	if len(r.Tools) != len(wantTools) {
		t.Errorf("tools: got %v, want %v", r.Tools, wantTools)
	}
	for k, v := range wantTools {
		if r.Tools[k] != v {
			t.Errorf("tools[%q]: got %d, want %d (all: %v)", k, r.Tools[k], v, r.Tools)
		}
	}
	if r.Denied != 1 {
		t.Errorf("denied: got %d, want 1", r.Denied)
	}
	if len(r.Searches) != 2 {
		t.Errorf("one search entry per call, main agent and subagent: got %v", r.Searches)
	}
}

func TestReportShowsToolUse(t *testing.T) {
	r := parseStream([]byte(toolStream))
	r.Query = query{ID: "decisions/ehr/data/append-only-notes#ambiguous", Level: "ambiguous", Target: target}
	grade(&r)
	report := renderReport(nil, []result{r})
	for _, want := range []string{
		"| Level | Sessions | openrecord commands per session | Store accesses per session | Sessions with a store access | Subagent calls per session | Denied calls | Skills |",
		"| all | 1 | map 1.0, review mark 1.0, run task 1.0, search 3.0 | 2.0 | 1 | 2.0 | 1 | openrecord-ask 1 |",
		"`Read /home/orlab/p/.openrecord/decisions/ehr/data/append-only-notes.md`",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}

// costStream is a session on two models: the main agent (claude-big) makes
// two model calls, one of them streamed as two events with the same message
// id, and a subagent (claude-small) makes one. Two `run task done` succeed,
// in one call and each after the global --repo flag, and a third fails.
const costStream = `{"type":"system","subtype":"init","model":"claude-big"}
{"type":"assistant","parent_tool_use_id":null,"message":{"id":"m1","model":"claude-big","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"openrecord --repo /w run task done r1 t1 && openrecord --repo=/w run task done r1 t2"}}]}}
{"type":"user","parent_tool_use_id":null,"message":{"content":[{"type":"tool_result","tool_use_id":"t1","is_error":false,"content":"done"}]}}
{"type":"assistant","parent_tool_use_id":null,"message":{"id":"m2","model":"claude-big","content":[{"type":"text","text":"next"}]}}
{"type":"assistant","parent_tool_use_id":null,"message":{"id":"m2","model":"claude-big","content":[{"type":"tool_use","id":"t2","name":"Agent","input":{"subagent_type":"openrecord-coder"}}]}}
{"type":"assistant","parent_tool_use_id":"t2","message":{"id":"m3","model":"claude-small","content":[{"type":"tool_use","id":"s1","name":"Bash","input":{"command":"openrecord run task done r1 t3"}}]}}
{"type":"user","parent_tool_use_id":"t2","message":{"content":[{"type":"tool_result","tool_use_id":"s1","is_error":true,"content":"check failed"}]}}
{"type":"result","subtype":"success","is_error":false,"num_turns":3,"duration_ms":5000,"total_cost_usd":1.5,"result":"",` +
	`"modelUsage":{"claude-big":{"inputTokens":10,"outputTokens":300,"cacheReadInputTokens":4000,"cacheCreationInputTokens":1000,"costUSD":1.2},` +
	`"claude-small":{"inputTokens":5,"outputTokens":100,"cacheReadInputTokens":900,"cacheCreationInputTokens":100,"costUSD":0.3}}}
`

func TestStreamCountsTasksDoneAndUsageByModel(t *testing.T) {
	r := parseStream([]byte(costStream))
	if r.Error != "" {
		t.Fatalf("stream not parsed: %s", r.Error)
	}
	if r.TasksDone != 2 {
		t.Errorf("tasks done: got %d, want 2 (a failed run task done does not count)", r.TasksDone)
	}
	if r.Commands["run task"] != 3 {
		t.Errorf("run task commands, --repo before the command included: got %v", r.Commands)
	}
	want := map[string]modelUse{
		"claude-big":   {Calls: 2, InputTok: 5010, CacheReadTok: 4000, OutputTok: 300, CostUSD: 1.2},
		"claude-small": {Calls: 1, InputTok: 1005, CacheReadTok: 900, OutputTok: 100, CostUSD: 0.3},
	}
	if len(r.Models) != len(want) {
		t.Fatalf("models: got %+v, want %+v", r.Models, want)
	}
	for m, w := range want {
		if r.Models[m] != w {
			t.Errorf("models[%q]: got %+v, want %+v", m, r.Models[m], w)
		}
	}
}

func TestReportShowsCostPerTaskDoneByModel(t *testing.T) {
	r := parseStream([]byte(costStream))
	r.Query = query{ID: "x#concrete", Level: "concrete", Target: target}
	grade(&r)
	report := renderReport(nil, []result{r, r})
	for _, want := range []string{
		"| Model | Calls | Input tokens | Context re-read per call | Output tokens | Cost (US$) | Tasks done | Cost per task done (US$) |",
		"| all | 6 | 12030 | 1633 | 800 | 3.00 | 4 | 0.75 |",
		"| claude-big | 4 | 10020 | 2000 | 600 | 2.40 | 4 | 0.60 |",
		"| claude-small | 2 | 2010 | 900 | 200 | 0.60 | 4 | 0.15 |",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}

func TestReportCostPerTaskIsADashWithoutTasksDone(t *testing.T) {
	r := parseStream([]byte(toolStream))
	r.Query = query{ID: "x#concrete", Level: "concrete", Target: target}
	report := renderReport(nil, []result{r})
	if !strings.Contains(report, "| all | 0 | 0 | - | 0 | 0.10 | 0 | - |") {
		t.Errorf("want a dash for cost per task when no task was done:\n%s", report)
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
