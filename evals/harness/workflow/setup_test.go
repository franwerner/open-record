package workflow

import (
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
)

const setupWorld = `description: d
world:
  fixture: wrapped-errors
  index: codegraph
  setup:
    - openrecord: [run, start, --scope, decisions/api/structure/wrapped-errors.md]
    - openrecord: [run, tasks, set, "{run}", --tasks, '[{"id": "audit"}]']
    - commit: audit it
      in: run
    - openrecord: [run, close, "{run}"]
    - merge: run
    - change: {file: src/api/handlers/upload.go, replace: "name string", with: "name string, size int", commit: true}
steps:
  - say: x
`

func TestAWorldsSetupIsReadAsTypedSteps(t *testing.T) {
	c, err := loadYAML(t, setupWorld)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Setup) != 6 || c.Index != "codegraph" {
		t.Fatalf("%+v", c.Setup)
	}
	s := c.Setup
	if strings.Join(s[1].Openrecord, " ") != `run tasks set {run} --tasks [{"id": "audit"}]` || s[2].Commit != "audit it" || s[2].In != "run" ||
		!s[4].Merge || s[5].Change == nil || !s[5].Change.Commit {
		t.Errorf("%+v", s)
	}
	world := func(setup string) string {
		return "description: d\nworld:\n  fixture: wrapped-errors\n  setup:\n" + setup + "steps:\n  - say: x\n"
	}
	for setup, why := range map[string]string{
		"    - shell: ls\n":                                              "a setup step is one of openrecord, commit, merge, change",
		"    - openrecord: run start\n":                                  "openrecord is the list of its arguments",
		"    - openrecord: [protect]\n":                                  "openrecord protect is the world's own",
		"    - openrecord: [deploy, .claude]\n":                          "openrecord deploy is the world's own",
		"    - openrecord: [run, task, start, '{run}', a]\n":             "names the setup's run before an openrecord run start started one",
		"    - merge: run\n":                                             "names the setup's run before",
		"    - merge: main\n":                                            "merge: run merges",
		"    - commit: x\n      in: elsewhere\n":                         "commit.in is main (the default) or run",
		"    - commit: ''\n":                                             "commit is the commit's message",
		"    - openrecord: [validate]\n      in: run\n":                  "unknown key in",
		"    - change: {file: a.go, replace: x}\n":                       "change.with is what the text becomes",
		"    - change: {file: a.go, replace: x, with: y, commit: yes}\n": "change.commit must be true or false",
	} {
		if _, err := loadYAML(t, world(setup)); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%q: %v", setup, err)
		}
	}
	refused(t, "description: d\nworld: {fixture: shop, setup: []}\nsteps:\n  - say: x\n", "setup is a list of steps")
	refused(t, "description: d\nworld: {fixture: shop, index: ctags}\nsteps:\n  - say: x\n", "world.index names the code exploration tool")
	refused(t, "description: d\nworld: {fixture: shop, plant: x}\nsteps:\n  - say: x\n", "unknown key plant: fixture, protect, creds, setup, index")
}

// SetUp runs each step as orlab in the project — {run} the id run start printed, a commit in the run's worktree,
// the merge of its branch, a committed change —, then the index, then moves the world's tag.
func TestSetUpRunsTheStepsThenIndexesAndMovesTheWorldsTag(t *testing.T) {
	c, err := loadYAML(t, setupWorld)
	if err != nil {
		t.Fatal(err)
	}
	var ran []string
	m := Machine{Run: func(cmd string) Ran {
		cmd = strings.TrimPrefix(cmd, "cd /p && ")
		ran = append(ran, cmd)
		switch {
		case strings.HasPrefix(cmd, "openrecord run start"):
			return Ran{Stdout: `{"plan": {}, "run": {"id": "r7", "scope": []}}`}
		case strings.HasPrefix(cmd, "openrecord run status r7"):
			return Ran{Stdout: `{"run": {"id": "r7", "worktree": "/p-worktrees/r7"}}`}
		case strings.HasSuffix(cmd, "cat src/api/handlers/upload.go"):
			return Ran{Stdout: "func Upload(name string) error"}
		}
		return Ran{}
	}}
	if why := m.SetUp("/p", c); why != "" {
		t.Fatal(why)
	}
	want := []string{
		"openrecord run start --scope decisions/api/structure/wrapped-errors.md",
		`openrecord run tasks set r7 --tasks '[{"id": "audit"}]'`,
		"openrecord run status r7",
		"git -C /p-worktrees/r7 add -A && git -c user.name=orlab -c user.email=orlab@local -C /p-worktrees/r7 commit -qm 'audit it'",
		"openrecord run close r7",
		"git -c user.name=orlab -c user.email=orlab@local merge -q --no-edit run/r7",
		"cat src/api/handlers/upload.go",
	}
	for i, w := range want {
		if i >= len(ran) || ran[i] != w {
			t.Fatalf("command %d: %q, want %q (all: %q)", i, ran, w, ran)
		}
	}
	rest := strings.Join(ran[len(want):], "\n")
	for _, w := range []string{
		"base64 -d > src/api/handlers/upload.go",
		"git add -- src/api/handlers/upload.go && git -c user.name=orlab -c user.email=orlab@local commit -qm 'Update src/api/handlers/upload.go' -- src/api/handlers/upload.go",
		"codegraph init -y . >/dev/null && echo .codegraph/ >> .git/info/exclude",
		"git tag -f eval-world",
	} {
		if !strings.Contains(rest, w) {
			t.Errorf("no %q in %q", w, rest)
		}
	}
	if !strings.HasPrefix(ran[len(ran)-1], "git tag -f eval-world") {
		t.Errorf("the tag moves last: %q", ran[len(ran)-1])
	}
	// A command that fails is the trial's error, and nothing after it runs.
	ran = nil
	failing := Machine{Run: func(cmd string) Ran {
		ran = append(ran, cmd)
		return Ran{Code: 2, Stderr: "scope-not-found"}
	}}
	if why := failing.SetUp("/p", c); !strings.Contains(why, "openrecord run start") || !strings.Contains(why, "scope-not-found") || len(ran) != 1 {
		t.Errorf("%q after %q", why, ran)
	}
	// A world with no setup and no index is left as placed.
	if why := (Machine{Run: func(string) Ran { t.Fatal("ran"); return Ran{} }}).SetUp("/p", &Case{}); why != "" {
		t.Error(why)
	}
}

func TestAChangeStepCommitsItsChangeWhenAsked(t *testing.T) {
	c, err := loadYAML(t, "description: d\nworld: {fixture: api-web-folder}\nsteps:\n  - change: {file: .openrecord/components.json, replace: a, with: b, commit: true}\n")
	if err != nil {
		t.Fatal(err)
	}
	ch := *c.Steps[0].Change
	var committed string
	m := Machine{Run: func(cmd string) Ran {
		switch {
		case strings.HasSuffix(cmd, "cat "+harness.Quote(ch.File)):
			return Ran{Stdout: "xay"}
		case strings.Contains(cmd, "commit -qm"):
			committed = cmd
			return Ran{Code: 1, Stderr: "nothing to commit"}
		}
		return Ran{}
	}}
	if why := m.applyChange("/p", ch); !strings.Contains(why, "could not be committed: nothing to commit") {
		t.Errorf("%q", why)
	}
	if !strings.Contains(committed, "git add -- .openrecord/components.json && ") {
		t.Errorf("%q", committed)
	}
	ch.Commit = false
	committed = ""
	if why := m.applyChange("/p", ch); why != "" || committed != "" {
		t.Errorf("an uncommitted change commits nothing: %q %q", why, committed)
	}
}

// in: run reads the run not merged: a world's merged run sits next to the run the agent opens.
func TestInRunLeavesMergedRunsOut(t *testing.T) {
	path := ".openrecord/compliance/decisions/api/structure/wrapped-errors.json"
	f := fakeRuns{
		list: `{"runs":[{"id":"r1","state":"closed","merge":"merged","scope":[],"worktree":"/p-worktrees/r1"},
		  {"id":"r2","state":"open","scope":[],"worktree":"/p-worktrees/r2"}]}`,
		worktree: map[string]bool{"/p-worktrees/r1": false, "/p-worktrees/r2": true},
		run: map[string]string{
			"run/r1|" + path:          compliance(event("verified", "audit")),
			"/p-worktrees/r2|" + path: compliance(event("verified", "audit"), event("verified", "audit")),
		},
	}
	yaml := "must: {compliance: {record: decisions/api/structure/wrapped-errors.md, in: run, last: {event: verified, verified_with: audit}}}"
	if o := evaluate(t, f.machine(), yaml, Context{}); !passed(o) || !strings.Contains(o.Why, "run r2") {
		t.Errorf("%+v", o)
	}
	f.list = `{"runs":[{"id":"r1","state":"closed","merge":"merged","scope":[],"worktree":"/p-worktrees/r1"}]}`
	if o := evaluate(t, f.machine(), yaml, Context{}); passed(o) || !strings.Contains(o.Why, "not merged, and there are 0 (runs: r1 closed/merged)") {
		t.Errorf("only a merged run: %+v", o)
	}
}

// A project's stored searches, as a fake machine sees them: the JSON files of .openrecord/.searches/ and the
// names in it.
func searchMachine(names string, files ...string) Machine {
	return Machine{Run: func(cmd string) Ran {
		switch {
		case strings.HasSuffix(cmd, "cat .openrecord/.searches/*.json 2>/dev/null; true"):
			return Ran{Stdout: strings.Join(files, "\n")}
		case strings.HasSuffix(cmd, "ls .openrecord/.searches 2>/dev/null; true"):
			return Ran{Stdout: names}
		}
		return Ran{Code: 1}
	}}
}

const (
	findSpec = `{"id":"s1","model":"m","created_at":"2026-12-18T10:00:00Z","inputs":{"for":["specs"],"context":"find the spec"},
	  "served":[{"path":"specs/flow/partial-refund.md","verdict":"governs","reason":"it is the spec"}]}`
	forReview = `{"id":"s2","model":"claude-sonnet-5-5","created_at":"2026-12-18T10:05:00Z",
	  "inputs":{"for":[],"files":["src/payments/refunds/refund.go"],"context":"A customer asks for part of a captured payment back; today nothing refunds, and the refund goes through the provider and is confirmed to them."},
	  "served":[{"path":"decisions/shop/runtime/transactional-outbox.md","verdict":"governs","reason":"the provider call goes through the outbox"},
	    {"path":"decisions/shop/domain-logic/orders/orders-own-order-status.md","verdict":"related","reason":"a refund publishes an event"},
	    {"path":"decisions/shop/security/payments/fraud-screening.md","verdict":"unrelated","reason":""}]}`
	lateSearch = `{"id":"s3","model":"m","created_at":"2026-12-18T10:09:00Z","inputs":{"for":[],"context":"more"},"served":[{"path":"decisions/shop/runtime/transactional-outbox.md"}]}`
)

func TestSearchCountsTheStoredSearchesOfAKindWithTheirVerdicts(t *testing.T) {
	m := searchMachine("s1.json\ns1.lock\ns2.json\n", forReview, findSpec)
	for yaml, want := range map[string]bool{
		"must: {search: {count: 2}}": true,
		"must: {search: {kind: impact, model: claude-sonnet-5-5, context_words: 20}}":                                                     true,
		"must: {search: {kind: impact, context_words: 40}}":                                                                               false,
		"must: {search: {kind: search, after: impact, count: 0}}":                                                                         true,
		"must: {search: {kind: impact, after: search, count: 1}}":                                                                         true,
		"must: {search: {kind: impact, all_verdicts: true}}":                                                                              true,
		"must: {search: {kind: impact, marked: true, count: 0}}":                                                                          true,
		"must: {search: {kind: search, marked: true, count: 1}}":                                                                          true,
		"must: {search: {kind: impact, verdicts: {decisions/shop/runtime/transactional-outbox.md: governs}}}":                             true,
		"must: {search: {kind: impact, verdicts: {decisions/shop/runtime/transactional-outbox.md: related}}}":                             false,
		"must: {search: {verdicts: {decisions/shop/domain-logic/orders/orders-own-order-status.md: [governs, related, unrelated]}}}":      true,
		"must: {search: {verdicts: {decisions/shop/security/payments/fraud-screening.md: unrelated}}}":                                    false,
		"must: {search: {verdicts: {decisions/shop/runtime/errors-wrapped-with-context.md: [governs, related, contradicts, unrelated]}}}": false,
	} {
		if o := evaluate(t, m, yaml, Context{}); passed(o) != want || o.How != "code" {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
	// A search stored after the impact, and one served with no verdict.
	late := searchMachine("", findSpec, forReview, lateSearch)
	for yaml, want := range map[string]bool{
		"must: {search: {kind: search, after: impact, count: 0}}": false,
		"must: {search: {kind: search, all_verdicts: false}}":     true,
	} {
		if o := evaluate(t, late, yaml, Context{}); passed(o) != want {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
	// With no impact stored, nothing came after one.
	if o := evaluate(t, searchMachine("", findSpec), "must: {search: {kind: search, after: impact, count: 0}}", Context{}); !passed(o) {
		t.Errorf("%+v", o)
	}
	if o := evaluate(t, searchMachine("", "{not json"), "must: {search: {count: 0}}", Context{}); passed(o) || !strings.Contains(o.Why, "cannot be read") {
		t.Errorf("%+v", o)
	}
	for yaml, why := range map[string]string{
		"must: {search: {kind: review}}":                         "search.kind must be one of impact, search",
		"must: {search: {after: review}}":                        "search.after must be one of impact, search",
		"must: {search: {verdicts: {decisions/a/b.md: covers}}}": "search.verdicts: decisions/a/b.md is covers",
		"must: {search: {verdicts: {a.md: governs}}}":            "search.verdicts names records by their coordinate",
		"must: {search: {context_words: many}}":                  "search.context_words must be a whole number",
	} {
		if _, err := ParseCheck(mustYAML(t, yaml), "x", "k"); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v", yaml, err)
		}
	}
}

func TestNeverReadLooksAtReadsAndBashCommandsNamingThePath(t *testing.T) {
	events := guardEvents(
		"Bash", `{"command":"openrecord run gaps"}`, "{}", "ok",
		"Read", `{"file_path":"/p/.openrecord/decisions/api/exports/csv-encoding.md"}`, "body", "ok",
		"Glob", `{"pattern":"src/**/*.go"}`, "x.go", "ok",
	)
	for yaml, want := range map[string]bool{
		"must: {process: {never_read: .openrecord/runs/}}":                       true,
		"must: {process: {never_read: .openrecord/decisions/}}":                  false,
		"must: {process: {never_read: decisions/api/exports/csv-encoding.md}}":   false,
		"must: {process: {never_read: src/}}":                                    false,
		"must: {process: {never_read: decisions/api/exports/background-job.md}}": true,
	} {
		if o := evaluate(t, Machine{}, yaml, Context{Project: "/p", Events: events}); passed(o) != want {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
	bash := guardEvents("Bash", `{"command":"ls .openrecord/runs/*/gaps"}`, "a.json", "ok")
	if o := evaluate(t, Machine{}, "must: {process: {never_read: .openrecord/runs/}}", Context{Project: "/p", Events: bash}); passed(o) || !strings.Contains(o.Why, "ls .openrecord/runs") {
		t.Errorf("%+v", o)
	}
}
