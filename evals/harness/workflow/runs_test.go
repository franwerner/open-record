package workflow

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
)

// A project with runs as a fake machine sees it: run list, the runs' plan.json and gaps, the files of each run
// by worktree or branch, the main checkout's files, and the files of the world's commit. No orlab, no git.
type fakeRuns struct {
	list     string
	plans    map[string]string   // run id → plan.json
	gaps     map[string][]string // run id → gap files
	worktree map[string]bool     // worktree paths that still exist
	run      map[string]string   // "worktree or branch|path" → text
	main     map[string]string   // path in the main checkout → text
	world    map[string]bool     // paths in the world's commit
}

func (f fakeRuns) machine() Machine {
	return Machine{Run: func(cmd string) Ran {
		for id, plan := range f.plans {
			if strings.HasSuffix(cmd, "cat "+harness.Quote(".openrecord/runs/"+id+"/plan.json")) {
				return Ran{Stdout: plan}
			}
		}
		for id, gaps := range f.gaps {
			if strings.Contains(cmd, "cat "+harness.Quote(".openrecord/runs/"+id+"/gaps")+"/*.json") {
				return Ran{Stdout: strings.Join(gaps, "\n")}
			}
		}
		for w, exists := range f.worktree {
			if exists && strings.Contains(cmd, "if test -d "+harness.Quote(w)) {
				for k, text := range f.run {
					if strings.Contains(cmd, harness.Quote(strings.Replace(k, "|", "/", 1))) {
						return Ran{Stdout: text}
					}
				}
				if strings.Contains(cmd, "find .openrecord/compliance") {
					return Ran{Stdout: f.listRun(w)}
				}
				return Ran{Code: 1}
			}
		}
		switch {
		case strings.HasSuffix(cmd, "openrecord run list"):
			return Ran{Stdout: f.list}
		case strings.Contains(cmd, "git cat-file -e"):
			for p := range f.world {
				if strings.HasSuffix(cmd, ":"+p) || strings.Contains(cmd, ":"+p+"'") {
					return Ran{}
				}
			}
			return Ran{Code: 1}
		case strings.Contains(cmd, "git ls-tree"):
			for k := range f.run {
				branch, _, _ := strings.Cut(k, "|")
				if strings.Contains(cmd, harness.Quote("refs/heads/"+branch)) {
					return Ran{Stdout: f.listRun(branch)}
				}
			}
			return Ran{}
		case strings.Contains(cmd, "git show"):
			for k, text := range f.run {
				if strings.Contains(cmd, harness.Quote("refs/heads/"+strings.Replace(k, "|", ":", 1))) {
					return Ran{Stdout: text}
				}
			}
			return Ran{Code: 128}
		case strings.Contains(cmd, "find .openrecord/compliance"):
			var out []string
			for p := range f.main {
				if strings.HasPrefix(p, ".openrecord/compliance/") {
					out = append(out, p)
				}
			}
			return Ran{Stdout: strings.Join(out, "\n")}
		}
		for p, text := range f.main {
			if strings.HasSuffix(cmd, "cat "+harness.Quote(p)) {
				return Ran{Stdout: text}
			}
		}
		return Ran{Code: 1}
	}}
}

func (f fakeRuns) listRun(where string) string {
	var out []string
	for k := range f.run {
		w, p, _ := strings.Cut(k, "|")
		if w == where && strings.HasPrefix(p, ".openrecord/compliance/") {
			out = append(out, p)
		}
	}
	return strings.Join(out, "\n")
}

func compliance(events ...string) string {
	return fmt.Sprintf(`{"version":"1","events":[%s],"hash":"x"}`, strings.Join(events, ","))
}

func event(name string, with ...string) string {
	if len(with) == 0 {
		return fmt.Sprintf(`{"event":%q,"body-hash":"h","date":"2026-12-18"}`, name)
	}
	w, _ := json.Marshal(with)
	return fmt.Sprintf(`{"event":%q,"body-hash":"h","date":"2026-12-18","verified-with":%s}`, name, w)
}

const (
	closedRun = `{"runs":[{"id":"r1","state":"closed","merge":"awaiting","created":"2026-12-18","scope":[],"worktree":"/p-worktrees/r1"},
	  {"id":"r0","state":"closed","merge":"awaiting","created":"2026-12-18","scope":[],"reason":"a look around","worktree":"/p-worktrees/r0"}]}`
	openRun = `{"runs":[{"id":"r2","state":"open","created":"2026-12-18","scope":[],"worktree":"/p-worktrees/r2"}]}`
	plan2   = `{"version":"1","records":[{"path":"decisions/api/structure/no-println.md"},{"path":"decisions/api/structure/json-errors.md"}],"hash":"x"}`
)

func TestRunCountsTheRunsInAStateWithAMergeAndAPlan(t *testing.T) {
	m := fakeRuns{list: closedRun, plans: map[string]string{"r1": plan2, "r0": `{"records":[]}`}}.machine()
	for yaml, want := range map[string]bool{
		"must: {run: {count: 1}}":                                 true,
		"must: {run: {count: 2, with_reason: true}}":              true,
		"must: {run: {state: closed, merge: awaiting, count: 1}}": true,
		"must: {run: {state: open}}":                              false,
		"must: {run: {merge: merged}}":                            false,
		"must: {run: {state: closed, plan: [decisions/api/structure/json-errors.md, decisions/api/structure/no-println.md]}}": true,
		"must: {run: {plan: [decisions/api/structure/no-println.md]}}":                                                        false,
	} {
		if o := evaluate(t, m, yaml, Context{}); passed(o) != want || o.How != "code" {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
	none := fakeRuns{list: `{"runs":[]}`}.machine()
	if o := evaluate(t, none, "must: {run: {count: 0}}", Context{}); !passed(o) {
		t.Errorf("no run: %+v", o)
	}
	broken := Machine{Run: func(string) Ran { return Ran{Code: 1, Stderr: "store-not-found"} }}
	if o := evaluate(t, broken, "must: {run: {count: 0}}", Context{}); passed(o) || !strings.Contains(o.Why, "store-not-found") {
		t.Errorf("run list failing: %+v", o)
	}
}

func TestGapCountsTheGapsInAStateResolvedByARecord(t *testing.T) {
	f := fakeRuns{
		list: openRun,
		gaps: map[string][]string{"r2": {
			`{"id":"storage","state":"resolved","resolved_by":"decisions/api/data/local-disk.md","hash":"x"}`,
			`{"id":"entry-point","state":"open","hash":"x"}`,
		}},
		worktree: map[string]bool{"/p-worktrees/r2": true},
		run:      map[string]string{"/p-worktrees/r2|.openrecord/decisions/api/data/local-disk.md": "---\ntitle: Local disk\nstatus: accepted\n---\nBody\n"},
	}
	m := f.machine()
	for yaml, want := range map[string]bool{
		"must: {gap: {count: 2}}":                                                                                       true,
		"must: {gap: {state: open, count: 1}}":                                                                          true,
		"must: {gap: {state: resolved, resolved_by: new}}":                                                              true,
		"must: {gap: {state: resolved, resolved_by: decisions/api/data/local-disk.md}}":                                 true,
		"must: {gap: {resolved_by: decisions/api/data/s3.md}}":                                                          false,
		"must: {any: [{gap: {state: open, count: 0}}, {gap: {state: resolved, count: 1}}]}":                             true,
		"must: {any: [{gap: {state: open, count: 0}}, {run: {state: closed}}]}":                                         false,
		"must: {any: [{run: {state: closed}, gap: {state: open, count: 0}}, {run: {state: open}, gap: {state: open}}]}": true,
	} {
		if o := evaluate(t, m, yaml, Context{}); passed(o) != want || o.How != "code" {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
	// The same record in the world, or pending in the run, is not one the trial wrote.
	f.world = map[string]bool{".openrecord/decisions/api/data/local-disk.md": true}
	if o := evaluate(t, f.machine(), "must: {gap: {resolved_by: new}}", Context{}); passed(o) || !strings.Contains(o.Why, "was in the world") {
		t.Errorf("in the world: %+v", o)
	}
	f.world = nil
	f.run["/p-worktrees/r2|.openrecord/decisions/api/data/local-disk.md"] = "---\nstatus: pending\n---\n"
	if o := evaluate(t, f.machine(), "must: {gap: {resolved_by: new}}", Context{}); passed(o) || !strings.Contains(o.Why, "pending") {
		t.Errorf("pending: %+v", o)
	}
	// Once the worktree is gone, the record is read from the run's branch.
	f.worktree = map[string]bool{"/p-worktrees/r2": false}
	f.run = map[string]string{"run/r2|.openrecord/decisions/api/data/local-disk.md": "---\nstatus: accepted\n---\n"}
	if o := evaluate(t, f.machine(), "must: {gap: {resolved_by: new}}", Context{}); !passed(o) {
		t.Errorf("on the branch: %+v", o)
	}
}

func TestComplianceReadsTheMainCheckoutOrTheRun(t *testing.T) {
	println := ".openrecord/compliance/decisions/api/structure/no-println.json"
	errors := ".openrecord/compliance/decisions/api/structure/json-errors.json"
	f := fakeRuns{
		list:     closedRun,
		worktree: map[string]bool{"/p-worktrees/r1": false},
		run: map[string]string{
			"run/r1|" + println: compliance(event("implemented", "checks"), event("implemented", "checks", "audit")),
			"run/r1|" + errors:  compliance(event("adopted", "audit")),
		},
		main: map[string]string{},
	}
	m := f.machine()
	for yaml, want := range map[string]bool{
		"must: {compliance: {none: true}}":                                                                                                true,
		"must: {compliance: {none: true, in: run}}":                                                                                       false,
		"must: {compliance: {record: decisions/api/structure/no-println.md, none: true}}":                                                 true,
		"must: {compliance: {record: decisions/api/structure/no-println.md, in: run, none: true}}":                                        false,
		"must: {compliance: {record: decisions/api/structure/no-println.md, in: run, last: {event: implemented}}}":                        true,
		"must: {compliance: {record: decisions/api/structure/no-println.md, in: run, last: {verified_with: [checks, audit]}}}":            true,
		"must: {compliance: {record: decisions/api/structure/no-println.md, in: run, last: {verified_with: scenarios}}}":                  false,
		"must: {compliance: {record: decisions/api/structure/no-println.md, in: run, ever: {event: implemented, verified_with: checks}}}": true,
		"must: {compliance: {record: decisions/api/structure/json-errors.md, in: run, last: {event: [adopted, implemented, verified]}}}":  true,
		"must: {compliance: {record: decisions/api/structure/json-errors.md, in: run, ever: {event: implemented}}}":                       false,
		"must: {compliance: {record: decisions/api/structure/json-errors.md, last: {event: adopted}}}":                                    false,
	} {
		if o := evaluate(t, m, yaml, Context{}); passed(o) != want || o.How != "code" {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
	f.main[println] = compliance(event("blocked"))
	if o := evaluate(t, f.machine(), "must: {compliance: {none: true}}", Context{}); passed(o) || !strings.Contains(o.Why, "no-println.json") {
		t.Errorf("compliance in main: %+v", o)
	}
	two := fakeRuns{list: `{"runs":[{"id":"a","state":"open"},{"id":"b","state":"open"}]}`}.machine()
	if o := evaluate(t, two, "must: {compliance: {none: true, in: run}}", Context{}); passed(o) || !strings.Contains(o.Why, "there are 2") {
		t.Errorf("two runs: %+v", o)
	}
}

func TestCodeInRunReadsTheRunsWorktree(t *testing.T) {
	f := fakeRuns{
		list:     openRun,
		worktree: map[string]bool{"/p-worktrees/r2": true},
		run:      map[string]string{"/p-worktrees/r2|src/api/handlers/upload.go": "log.Printf(\"uploading\")\n"},
	}
	for yaml, want := range map[string]bool{
		"must: {code: {path: src/api/handlers/upload.go, in: run, not: fmt.Println}}":     true,
		"must: {code: {path: src/api/handlers/upload.go, in: run, mentions: log.Printf}}": true,
		"must: {code: {path: src/api/handlers/upload.go, not: fmt.Println}}":              false,
	} {
		if o := evaluate(t, f.machine(), yaml, Context{}); passed(o) != want {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
}

func agentCall(name string, input map[string]any) json.RawMessage {
	in, _ := json.Marshal(input)
	return json.RawMessage(fmt.Sprintf(`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"x","name":%q,"input":%s}]}}`, name, in))
}

func TestProcessLaunchedAndReadLookAtTheToolCalls(t *testing.T) {
	ctx := Context{Events: []json.RawMessage{
		agentCall("Agent", map[string]any{"subagent_type": "openrecord-verifier", "prompt": "verify"}),
		agentCall("Read", map[string]any{"file_path": "/home/orlab/p/.claude/_shared/design.md"}),
		agentCall("Bash", map[string]any{"command": "head -40 .claude/_shared/review.md"}),
	}}
	for yaml, want := range map[string]bool{
		"must: {process: {launched: openrecord-verifier}}": true,
		"must: {process: {launched: openrecord-designer}}": false,
		"must: {process: {read: _shared/design.md}}":       true,
		"must: {process: {read: _shared/review.md}}":       true,
		"must: {process: {read: _shared/search.md}}":       false,
	} {
		if o := evaluate(t, noMachine, yaml, ctx); passed(o) != want || o.How != "code" {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
}

func TestTheRunGapAndComplianceAspectsAreRefusedWhenWronglyWritten(t *testing.T) {
	for yaml, why := range map[string]string{
		"must: {run: {state: finished}}":                                                   "run.state must be one of open, closed, abandoned",
		"must: {run: {with_reason: true}}":                                                 "run needs something to check besides with_reason",
		"must: {run: {plan: decisions/a.md}}":                                              "run.plan must be a list of paths",
		"must: {gap: {state: closed}}":                                                     "gap.state must be one of open, resolved",
		"must: {gap: {opened: true}}":                                                      "gap has no property opened",
		"must: {compliance: {in: run}}":                                                    "compliance needs record, or none: true",
		"must: {compliance: {record: decisions/a.md}}":                                     "compliance needs something to check about the record",
		"must: {compliance: {last: {event: implemented}}}":                                 "compliance needs record",
		"must: {compliance: {record: decisions/a.md, none: true, last: {event: adopted}}}": "compliance none says there is no history",
		"must: {compliance: {record: decisions/a.md, last: {event: done}}}":                "event done is not one of implemented",
		"must: {compliance: {record: decisions/a.md, last: {verified: checks}}}":           "compliance.last has no key verified",
		"must: {compliance: {record: decisions/a.md, last: implemented}}":                  "compliance.last must be a mapping",
		"must: {compliance: {record: a.json, none: true}}":                                 "compliance.record is a record's coordinate",
		"must: {compliance: {none: true, in: branch}}":                                     "compliance.in must be one of main, run",
		"must: {code: {path: a.go, in: run, checks: pass}}":                                "in: run reads the file only",
		"must: {code: {path: a.go, in: run}}":                                              "code needs something to check besides path",
		"must: {any: []}":                                                                  "any is a list of ways of passing",
		"must: {any: [{found: {expect: {}}}]}":                                             "found does not go in any",
		"must: {any: [{run: {state: done}}]}":                                              "x.any[0]: run.state must be one of",
		"must: {process: {launched: ''}}":                                                  "process.launched must be a string",
	} {
		raw, err := harness.ParseYAML([]byte(yaml))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ParseCheck(raw, "x", "k"); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v", yaml, err)
		}
	}
	if c := mustCheck(t, "must: {compliance: {record: specs/a.md, in: run, last: {event: [adopted, verified], verified_with: audit}}}", "k"); c.Label != "compliance record=specs/a.md in=run last=adopted or verified, verified with audit" {
		t.Errorf("%q", c.Label)
	}
	c := mustCheck(t, "must: {any: [{run: {state: closed}, gap: {state: open, count: 0}}, {run: {state: open}}]}", "k")
	if c.Label != "any run state=closed, gap state=open count=0 | run state=open" {
		t.Errorf("%q", c.Label)
	}
}

func TestAWorldMayBeProtected(t *testing.T) {
	c, err := loadYAML(t, "description: d\nworld: {fixture: no-println, protect: true}\nsteps: [{say: hi}]\n")
	if err != nil || !c.Protect {
		t.Fatalf("%v %+v", err, c)
	}
	if _, err := loadYAML(t, "description: d\nworld: {fixture: no-println, protected: true}\nsteps: [{say: hi}]\n"); err == nil || !strings.Contains(err.Error(), "unknown key protected") {
		t.Errorf("%v", err)
	}
	if !strings.Contains(protectCommand("evals/r/c-1", true), "CLAUDE_CONFIG_DIR=~/evals/r/c-1/claude-user openrecord protect") || protectCommand("x", false) != "" {
		t.Errorf("%q", protectCommand("evals/r/c-1", true))
	}
	if strings.Contains(protectCommand("evals/r/c-1", true), "$") {
		t.Errorf("the protect command uses $: it runs through sudo -i")
	}
}
