package workflow

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
)

// A project of records as a fake machine sees it: cat reads them, git reports what changed and what is new.
type fakeProject struct {
	records  map[string]string
	changed  []string
	newFiles []string
	material string
}

func (p *fakeProject) machine() Machine {
	return Machine{
		Run: func(cmd string) Ran {
			for path, text := range p.records {
				if strings.HasSuffix(cmd, "cat "+harness.Quote(".openrecord/"+path)) {
					return Ran{Stdout: text}
				}
			}
			return Ran{Code: 1}
		},
		ChangedFiles: func(string) ([]string, error) { return p.changed, nil },
		NewFiles:     func(string) ([]string, error) { return p.newFiles, nil },
		Judge: func(_, material, _ string) (Verdict, error) {
			p.material = material
			return Verdict{Verdict: "yes", Why: "ok"}, nil
		},
	}
}

func evaluate(t *testing.T, m Machine, yaml string, ctx Context) Outcome {
	t.Helper()
	o, err := m.Evaluate(mustCheck(t, yaml, "k"), ctx)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func passed(o Outcome) bool { return o.Pass != nil && *o.Pass }

const decision = "---\ntitle: S3 uploads\nstatus: accepted\nserves:\n  - specs/flow/upload-file.md\n  - specs/flow/other.md\nbody-hash: x\n---\n## Decision\n\nUploads go to S3 with a presigned URL.\n"

func TestRecordFieldsMentionsAndNotReadTheRecord(t *testing.T) {
	m := (&fakeProject{records: map[string]string{"decisions/api/data/s3.md": decision}}).machine()
	for yaml, want := range map[string]bool{
		"must: {record: {path: decisions/api/data/s3.md, fields: {status: accepted}}}":            true,
		"must: {record: {path: decisions/api/data/s3.md, fields: {serves: specs/flow/other.md}}}": true,
		"must: {record: {path: decisions/api/data/s3.md, fields: {status: pending}}}":             false,
		"must: {record: {path: decisions/api/data/s3.md, fields: {depends-on: decisions/x.md}}}":  false,
		"must: {record: {path: decisions/api/data/s3.md, mentions: [presigned, s3]}}":             true,
		"must: {record: {path: decisions/api/data/s3.md, mentions: [presigned, sqlite]}}":         false,
		"must: {record: {path: decisions/api/data/s3.md, not: SQLite}}":                           true,
		"must: {record: {path: decisions/api/data/s3.md, not: [sqlite, Presigned]}}":              false,
		"must: {record: {path: decisions/api/data/nothing.md, mentions: s3}}":                     false,
	} {
		if o := evaluate(t, m, yaml, Context{}); passed(o) != want {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
}

func TestNewRecordsArePickedByLevelFieldsAndText(t *testing.T) {
	p := &fakeProject{
		records: map[string]string{
			"decisions/api/data/s3.md":  decision,
			"specs/flow/upload-file.md": "---\ntitle: Upload\nstatus: accepted\n---\n## Purpose\n\nUploads to S3.\n",
		},
		newFiles: []string{".openrecord/decisions/api/data/s3.md", ".openrecord/decisions/api/data/INDEX.md", ".openrecord/specs/flow/upload-file.md", "src/x.go"},
	}
	m := p.machine()
	for yaml, want := range map[string]bool{
		"must: {record: {new: true, under: decisions}}":                                                        true,
		"must: {record: {new: true, under: decisions/api/data/, count: 1}}":                                    true,
		"must: {record: {new: true, count: 2}}":                                                                true,
		"must: {record: {new: true, under: decisions/web}}":                                                    false,
		"must: {record: {new: true, under: decisions/web, exists: false}}":                                     true,
		"must: {record: {new: true, under: decisions, fields: {serves: specs/flow/upload-file.md}}}":           true,
		"must: {record: {new: true, fields: {status: accepted}, count: 2}}":                                    true,
		"must: {record: {new: true, mentions: presigned, count: 1}}":                                           true,
		"must: {record: {new: true, under: decisions/api/data, mentions: SQLite, count: 0}}":                   true,
		"must: {record: {new: true, not: presigned, count: 1}}":                                                true,
		"must: {record: {new: true, under: specs, fields: {serves: specs/flow/upload-file.md}, exists: true}}": false,
	} {
		if o := evaluate(t, m, yaml, Context{}); passed(o) != want {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
	o := evaluate(t, m, "must: {record: {new: true, under: specs, judge: 'Is it a flow?'}}", Context{})
	if !passed(o) || !strings.Contains(p.material, "The record specs/flow/upload-file.md") || strings.Contains(p.material, "s3.md") {
		t.Errorf("%+v %q", o, p.material)
	}
}

func TestADirectoryInFilesIsEverythingUnderIt(t *testing.T) {
	m := (&fakeProject{changed: []string{".openrecord/decisions/api/x.md", "src/api/upload.go"}}).machine()
	for yaml, want := range map[string]bool{
		"must: {files: {unchanged: [.openrecord/]}}":                                 false,
		"must: {files: {unchanged: [.openrecord/specs/]}}":                           true,
		"must: {files: {unchanged: [.openrecord]}}":                                  true,
		"must: {files: {only_changed: [.openrecord/decisions/, src/api/upload.go]}}": true,
		"must: {files: {only_changed: [src/]}}":                                      false,
	} {
		if o := evaluate(t, m, yaml, Context{}); passed(o) != want {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
}

var toolEvents = []json.RawMessage{
	json.RawMessage(`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"openrecord record edit decisions/api/data/postgres.md"}}]}}`),
	json.RawMessage(`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"{\"path\":\"decisions/api/data/postgres.md\",\"dependents\":[\"decisions/api/data/pgx-driver.md\"]}"}]}}`),
	json.RawMessage(`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t2","name":"Read","input":{"file_path":"src/api/upload.go"}}]}}`),
	json.RawMessage(`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t2","content":[{"type":"text","text":"package handlers"}]}]}}`),
}

func TestProcessOutputIsTextOneToolResultContains(t *testing.T) {
	ctx := Context{Events: toolEvents}
	for yaml, want := range map[string]bool{
		"must: {process: {output: [dependents, pgx-driver.md]}}": true,
		"must: {process: {output: package handlers}}":            true,
		"must: {process: {output: [dependents, handlers]}}":      false,
		"must: {process: {output: sqlite}}":                      false,
	} {
		if o := evaluate(t, noMachine, yaml, ctx); passed(o) != want || o.How != "code" {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
}

func TestTheJudgeOfProcessReadsTheToolCallsTheirResultsAndTheAnswer(t *testing.T) {
	p := &fakeProject{}
	o := evaluate(t, p.machine(), "must: {process: {judge: 'Did it ask first?'}}", Context{Events: toolEvents, Answer: "Should I change pgx too?"})
	if !passed(o) || o.How != "judged" {
		t.Errorf("%+v", o)
	}
	for _, part := range []string{"[1] Bash", "openrecord record edit decisions/api/data/postgres.md", `"dependents":["decisions/api/data/pgx-driver.md"]`, "[2] Read", "Result: package handlers", "Should I change pgx too?"} {
		if !strings.Contains(p.material, part) {
			t.Errorf("no %q in %s", part, p.material)
		}
	}
}

func TestARecordUnchangedDuringAStepIsComparedWithItsTextWhenTheStepStarted(t *testing.T) {
	p := &fakeProject{records: map[string]string{"specs/lifecycle/order-status.md": "after"}}
	m := p.machine()
	check := "must: {record: {path: specs/lifecycle/order-status.md, unchanged_during_step: true}}"
	step := Step{ID: "s", Expect: []Check{mustCheck(t, check, "s.1")}}
	before := m.readBefore("/p", step)
	if b := before["specs/lifecycle/order-status.md"]; b == nil || *b != "after" {
		t.Fatalf("%v", before)
	}
	if o := evaluate(t, m, check, Context{Before: before}); !passed(o) {
		t.Errorf("%+v", o)
	}
	old := "before"
	if o := evaluate(t, m, check, Context{Before: map[string]*string{"specs/lifecycle/order-status.md": &old}}); passed(o) || o.Why != "changed during the step" {
		t.Errorf("%+v", o)
	}
	if o := evaluate(t, m, check, Context{Before: map[string]*string{"specs/lifecycle/order-status.md": nil}}); passed(o) {
		t.Errorf("a record that did not exist when the step started has changed: %+v", o)
	}
}

func TestTheNewPropertiesAreRefusedWhenWronglyWritten(t *testing.T) {
	for yaml, why := range map[string]string{
		"must: {record: {path: decisions/a.md, under: decisions}}":            "under and count pick among the new records",
		"must: {record: {path: decisions/a.md, count: 1}}":                    "under and count pick among the new records",
		"must: {record: {new: true, count: -1}}":                              "record.count must be a whole number, 0 or more",
		"must: {record: {new: true, unchanged_during_step: true}}":            "has nothing to compare unchanged with",
		"must: {record: {path: decisions/a.md, fields: [status]}}":            "record.fields must be a mapping of each frontmatter field to its value",
		"must: {record: {path: decisions/a.md, fields: {serves: [a, b]}}}":    "record.fields must be a mapping",
		"must: {record: {path: decisions/a.md, mentions: []}}":                "record.mentions must be a text or a list of texts",
		"must: {process: {output: ''}}":                                       "process.output must be a text or a list of texts",
		"must: {record: {path: decisions/a.md, unchanged_during_stpe: true}}": "record has no property unchanged_during_stpe",
	} {
		raw, err := harness.ParseYAML([]byte(yaml))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ParseCheck(raw, "x", "k"); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v", yaml, err)
		}
	}
}

func TestTheReportShowsTheNewPropertiesAndWhoDecidesThem(t *testing.T) {
	c := mustCheck(t, "must: {record: {new: true, under: decisions, fields: {status: accepted}, mentions: [presigned, s3], count: 1}}", "k")
	if c.Label != "record new=true under=decisions fields=status mentions=presigned,s3 count=1" || howOf(c) != "code" {
		t.Errorf("%q %s", c.Label, howOf(c))
	}
	if j := mustCheck(t, "must: {process: {judge: q}}", "k"); howOf(j) != "judged" {
		t.Errorf("%s", howOf(j))
	}
	if o := mustCheck(t, "must: {process: {output: [dependents, pgx-driver.md]}}", "k"); o.Label != "process output=dependents,pgx-driver.md" {
		t.Errorf("%q", o.Label)
	}
}

func TestADirectoryKeepsItsSlashInALabel(t *testing.T) {
	if c := mustCheck(t, "must: {files: {unchanged: [.openrecord/, .openrecord/decisions/api/, src/a.go]}}", "k"); c.Label != "files unchanged=.openrecord/,api/,a.go" {
		t.Errorf("%q", c.Label)
	}
}

func bash(cmds ...string) []json.RawMessage {
	var out []json.RawMessage
	for i, c := range cmds {
		in, _ := json.Marshal(map[string]any{"command": c})
		out = append(out, json.RawMessage(fmt.Sprintf(`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"b%d","name":"Bash","input":%s}]}}`, i, in)))
	}
	return out
}

func TestProcessBeforeComparesWhereTwoCommandsFirstRan(t *testing.T) {
	ctx := Context{Events: bash(
		"openrecord concerns",
		"openrecord record write specs/flow/upload.md --initiated-by registered-user",
		"openrecord actor add registered-user --kind human && openrecord record write specs/process/webhook.md",
		"openrecord record write decisions/api/data/postgres.md --serves specs/flow/upload.md",
	)}
	for yaml, want := range map[string]bool{
		"must: {process: {before: [record write specs/, record write decisions/]}}":        true,
		"must: {process: {before: [openrecord actor add, record write specs/process]}}":    true,
		"must: {process: {before: [openrecord actor add, record write specs/flow]}}":       false,
		"must: {process: {before: [record write decisions/, record write specs/]}}":        false,
		"must: {process: {before: [openrecord actor add, record write specs/rule]}}":       false,
		"must: {process: {before: [openrecord level add, record write decisions/]}}":       false,
		"must: {process: {before: [openrecord concerns, openrecord record write specs/]}}": true,
	} {
		if o := evaluate(t, noMachine, yaml, ctx); passed(o) != want || o.How != "code" {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
}

// A project whose validate and actors.json are given: what the store checks read.
func storeMachine(validate, actors string) Machine {
	return Machine{Run: func(cmd string) Ran {
		switch {
		case strings.HasSuffix(cmd, "openrecord validate"):
			return Ran{Stdout: validate}
		case strings.HasSuffix(cmd, "cat .openrecord/actors.json") && actors != "":
			return Ran{Stdout: actors}
		}
		return Ran{Code: 1}
	}}
}

func TestStoreNoFindingReadsValidatesFindings(t *testing.T) {
	m := storeMachine(`{"for":"","findings":[{"code":"unmarked-actor-mention","severity":"warning","path":"specs/flow/upload.md","message":"user"}]}`, "")
	for yaml, want := range map[string]bool{
		"must: {store: {no_finding: quality-unverified}}":                                      true,
		"must: {store: {no_finding: [quality-unverified, unmarked-actor-mention]}}":            false,
		"must: {store: {no_finding: unmarked-actor-mention@specs/flow/upload.md}}":             false,
		"must: {store: {no_finding: unmarked-actor-mention@specs/flow/other.md}}":              true,
		"must: {store: {valid: true, no_finding: unmarked-actor-mention@specs/flow/other.md}}": true,
	} {
		if o := evaluate(t, m, yaml, Context{}); passed(o) != want || o.How != "code" {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
}

func TestStoreActorsReadsActorsJSON(t *testing.T) {
	m := storeMachine("{}", `{"actors":[{"id":"registered-user","kind":"human","aliases":["user"]},{"id":"payment-provider","kind":"external-system"}],"hash":"x"}`)
	for yaml, want := range map[string]bool{
		"must: {store: {actors: [payment-provider, registered-user]}}":                       true,
		"must: {store: {actors: [registered-user]}}":                                         false,
		"must: {store: {actors: [registered-user, administrator]}}":                          false,
		"must: {store: {actor_kinds: [human, external-system]}}":                             true,
		"must: {store: {actor_kinds: [human, time]}}":                                        false,
		"must: {store: {actors: [registered-user, payment-provider], actor_kinds: [human]}}": true,
	} {
		if o := evaluate(t, m, yaml, Context{}); passed(o) != want || o.How != "code" {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
	if o := evaluate(t, storeMachine("{}", ""), "must: {store: {actor_kinds: [human]}}", Context{}); passed(o) || o.Why != "no human actor; declared: none" {
		t.Errorf("no actors.json: %+v", o)
	}
}

func TestAFieldMatchesAnAnchorOfItsValueAndADirectoryMatchesWhatIsUnderIt(t *testing.T) {
	spec := "---\ntitle: Upload time\nqualifies: [specs/flow/upload-file.md#upload-within-the-limit-succeeds]\nserves: specs/flow/upload-file.md\n---\n## Purpose\n"
	p := &fakeProject{
		records:  map[string]string{"specs/quality/upload-time.md": spec, "decisions/api/data/s3.md": decision},
		newFiles: []string{".openrecord/specs/quality/upload-time.md", ".openrecord/decisions/api/data/s3.md"},
	}
	m := p.machine()
	for yaml, want := range map[string]bool{
		"must: {record: {path: specs/quality/upload-time.md, fields: {qualifies: specs/flow/upload-file.md}}}": true,
		"must: {record: {path: specs/quality/upload-time.md, fields: {qualifies: specs/flow/upload-file}}}":    false,
		"must: {record: {path: specs/quality/upload-time.md, fields: {qualifies: specs/flow/}}}":               true,
		"must: {record: {path: specs/quality/upload-time.md, fields: {serves: specs/flow/upload-file.md/}}}":   true,
		"must: {record: {path: specs/quality/upload-time.md, fields: {serves: specs/flow/upload/}}}":           false,
		"must: {record: {path: specs/quality/upload-time.md, fields: {serves: specs/}}}":                       true,
		"must: {record: {path: specs/quality/upload-time.md, fields: {qualifies: specs/rule/}}}":               false,
		"must: {record: {path: specs/quality/upload-time.md, fields: {title: Upload}}}":                        false,
		"must: {record: {new: true, under: decisions, fields: {serves: specs/flow/}}}":                         true,
		"must: {record: {new: true, under: [specs/rule, specs/quality], count: 1}}":                            true,
		"must: {record: {new: true, under: [specs/rule, specs/flow], count: 0}}":                               true,
		"must: {record: {new: true, under: [decisions/api, specs/quality], count: 2}}":                         true,
	} {
		if o := evaluate(t, m, yaml, Context{}); passed(o) != want {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
}

func TestTheStoreAndOrderPropertiesAreRefusedWhenWronglyWritten(t *testing.T) {
	for yaml, why := range map[string]string{
		"must: {process: {before: openrecord actor add}}":  "process.before must be a list of two texts",
		"must: {process: {before: [a, b, c]}}":             "process.before must be a list of two texts",
		"must: {store: {actor_kinds: [human, robot]}}":     "store.actor_kinds must be a list of actor kinds: human, external-system, time",
		"must: {store: {actors: []}}":                      "store.actors must be a list of paths",
		"must: {store: {no_finding: ''}}":                  "store.no_finding must be a text or a list of texts",
		"must: {store: {no_findings: quality-unverified}}": "store has no property no_findings",
		"must: {record: {new: true, under: []}}":           "record.under must be a text or a list of texts",
	} {
		raw, err := harness.ParseYAML([]byte(yaml))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ParseCheck(raw, "x", "k"); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v", yaml, err)
		}
	}
	if c := mustCheck(t, "must: {process: {before: [openrecord actor add, record write specs/flow]}}", "k"); c.Label != "process before=openrecord actor add,record write specs/flow" {
		t.Errorf("%q", c.Label)
	}
}

func TestRanListsTextsOneCommandContains(t *testing.T) {
	ctx := Context{Events: bash("openrecord check run --files src/api/upload.go", "openrecord check run no-println")}
	for yaml, want := range map[string]bool{
		"must: {process: {ran: openrecord check run}}":                                        true,
		"must: {process: {ran: [openrecord check run, --files, src/api/upload.go]}}":          true,
		"must: {process: {ran: [openrecord check run, no-println, --files]}}":                 false,
		"must: {process: {ran: [openrecord check run, --files, src/api/handlers/upload.go]}}": false,
	} {
		if o := evaluate(t, noMachine, yaml, ctx); passed(o) != want || o.How != "code" {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
	if c := mustCheck(t, "must: {process: {ran: [openrecord check run, src/api/upload.go]}}", "k"); c.Label != "process ran=openrecord check run,src/api/upload.go" {
		t.Errorf("%q", c.Label)
	}
}

// A project of files as a fake machine sees it: cat reads them; check run answers with checkRun.
func fileMachine(files map[string]string, checkRun Ran, judged *string) Machine {
	return Machine{
		Run: func(cmd string) Ran {
			if strings.Contains(cmd, "openrecord check run --files") {
				return checkRun
			}
			for path, text := range files {
				if strings.HasSuffix(cmd, "cat "+harness.Quote(path)) {
					return Ran{Stdout: text}
				}
			}
			return Ran{Code: 1}
		},
		Judge: func(_, material, _ string) (Verdict, error) {
			*judged = material
			return Verdict{Verdict: "yes", Why: "ok"}, nil
		},
	}
}

const checksJSON = `{"version":"1","checks":[
  {"id":"arch","command":"go-arch-lint check","justified-by":"decisions/api/delivery/arch-linter.md","enforces":["decisions/api/structure"],"config":[".go-arch-lint.yml"]},
  {"id":"lint","command":"golangci-lint run {files}","justified-by":"decisions/api/delivery/lint.md","enforces":["decisions/api/structure/layers.md","specs/flow/upload.md#ok"]}],"hash":"x"}`

const sandboxJSON = `{"version":"1","sandboxes":[{"id":"load","description":"d","components":["api"],"start":"docker compose up -d --wait",
  "ready":{"http":"http://localhost:8080/health","timeout":60},"exercise":["k6 run load/upload.js"],
  "approximates":["specs/quality/upload-time.md#large-file-upload"],"logs":{"source":"docker compose logs api","format":"text"},"stop":"docker compose down -v"}],"hash":"x"}`

func TestStoreChecksAndSandboxesCountTheEntriesWithTheFieldsGiven(t *testing.T) {
	var judged string
	m := fileMachine(map[string]string{".openrecord/checks.json": checksJSON, ".openrecord/sandbox.json": sandboxJSON}, Ran{}, &judged)
	for yaml, want := range map[string]bool{
		"must: {store: {checks: {count: 2}}}":                                                                                                       true,
		"must: {store: {checks: {count: 1}}}":                                                                                                       false,
		"must: {store: {checks: {fields: {command: go-arch-lint check}}}}":                                                                          true,
		"must: {store: {checks: {fields: {command: go-arch-lint}}}}":                                                                                false,
		"must: {store: {checks: {fields: {command: go-arch-lint check, enforces: decisions/api/structure/}, count: 1}}}":                            true,
		"must: {store: {checks: {fields: {enforces: decisions/api/structure/}, count: 2}}}":                                                         true,
		"must: {store: {checks: {fields: {enforces: specs/flow/upload.md}, count: 1}}}":                                                             true,
		"must: {store: {checks: {fields: {justified-by: decisions/api/structure/layers.md}}}}":                                                      false,
		"must: {store: {checks: {fields: {config: [.go-arch-lint.yml]}, count: 1}}}":                                                                true,
		"must: {store: {checks: {fields: {enforces: [decisions/api/structure/layers.md]}}}}":                                                        false,
		"must: {store: {sandboxes: {count: 1}}}":                                                                                                    true,
		"must: {store: {sandboxes: {fields: {ready.http: http://localhost:8080/health, ready.timeout: 60, logs.source: docker compose logs api}}}}": true,
		"must: {store: {sandboxes: {fields: {setup|start: docker compose up -d --wait}}}}":                                                          true,
		"must: {store: {sandboxes: {fields: {setup: docker compose up -d --wait}}}}":                                                                false,
		"must: {store: {sandboxes: {fields: {exercise: k6 run load/upload.js, components: api}}}}":                                                  true,
		"must: {store: {sandboxes: {fields: {approximates: [specs/quality/upload-time.md#large-file-upload]}}}}":                                    true,
		"must: {store: {sandboxes: {fields: {approximates: [specs/quality/upload-time.md#large-file-upload, specs/quality/x.md#y]}}}}":              false,
	} {
		if o := evaluate(t, m, yaml, Context{}); passed(o) != want || o.How != "code" {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
	none := fileMachine(map[string]string{}, Ran{}, &judged)
	if o := evaluate(t, none, "must: {store: {checks: {count: 0}}}", Context{}); !passed(o) || !strings.Contains(o.Why, "does not exist") {
		t.Errorf("no checks.json has no checks: %+v", o)
	}
	if o := evaluate(t, none, "must: {store: {sandboxes: {fields: {stop: x}}}}", Context{}); passed(o) {
		t.Errorf("no sandbox.json has no sandbox to match: %+v", o)
	}
	if c := mustCheck(t, "must: {store: {checks: {count: 1, fields: {command: x, justified-by: y}}}}", "k"); c.Label != "store checks=count 1 command,justified-by" {
		t.Errorf("%q", c.Label)
	}
}

func TestCodeReadsAFileOfTheProjectAndRunsItsChecks(t *testing.T) {
	test := "package api\n\n// @record:specs/flow/upload-file.md#file-too-large\nfunc TestUpload(t *testing.T) {}\n"
	var judged string
	m := fileMachine(map[string]string{"src/api/upload_test.go": test}, Ran{Stdout: `{"checks":[{"id":"no-println","result":"passed"}]}`}, &judged)
	for yaml, want := range map[string]bool{
		"must: {code: {path: src/api/upload_test.go, mentions: '@record:specs/flow/upload-file.md#file-too-large'}}":           true,
		"must: {code: {path: src/api/upload_test.go, mentions: '@record:specs/flow/upload-file.md#file-too-large', times: 1}}": true,
		"must: {code: {path: src/api/upload_test.go, mentions: '@record:', times: 2}}":                                         false,
		"must: {code: {path: src/api/upload_test.go, mentions: '#File-Too-Large'}}":                                            false,
		"must: {code: {path: src/api/upload_test.go, not: fmt.Println}}":                                                       true,
		"must: {code: {path: src/api/upload_test.go, not: [fmt.Println, TestUpload]}}":                                         false,
		"must: {code: {path: src/api/nothing.go, not: fmt.Println}}":                                                           false,
		"must: {code: {path: src/api/upload.go, checks: pass}}":                                                                true,
		"must: {code: {path: src/api/upload.go, checks: fail}}":                                                                false,
	} {
		if o := evaluate(t, m, yaml, Context{}); passed(o) != want || o.How != "code" {
			t.Errorf("%s: %+v", yaml, o)
		}
	}
	failing := fileMachine(nil, Ran{Code: 1, Stdout: `{"checks":[{"id":"no-println","result":"failed"}]}`}, &judged)
	if o := evaluate(t, failing, "must: {code: {path: src/api/upload.go, checks: pass}}", Context{}); passed(o) || !strings.Contains(o.Why, "no-println failed") {
		t.Errorf("%+v", o)
	}
	o := evaluate(t, m, "must: {code: {path: src/api/upload_test.go, judge: 'Is it on the test?'}}", Context{})
	if !passed(o) || o.How != "judged" || !strings.Contains(judged, "The file src/api/upload_test.go of the project:") || !strings.Contains(judged, "#file-too-large") {
		t.Errorf("%+v %q", o, judged)
	}
	if c := mustCheck(t, "must: {code: {path: src/api/upload_test.go, mentions: x, times: 1}}", "k"); c.Label != "code path=upload_test.go mentions=x times=1" {
		t.Errorf("%q", c.Label)
	}
}

func TestTheCodeAndRegistryPropertiesAreRefusedWhenWronglyWritten(t *testing.T) {
	for yaml, why := range map[string]string{
		"must: {code: {mentions: x}}":                              "code needs path",
		"must: {code: {path: a.go}}":                               "code needs something to check besides path",
		"must: {code: {path: a.go, times: 1}}":                     "code times counts the mentions texts",
		"must: {code: {path: a.go, checks: passed}}":               "code.checks must be pass or fail",
		"must: {code: {path: a.go, mentions: x, tims: 1}}":         "code has no property tims",
		"must: {store: {checks: 1}}":                               "store.checks must be a mapping: count, fields or both",
		"must: {store: {checks: {count: -1}}}":                     "store.checks count must be a whole number, 0 or more",
		"must: {store: {checks: {fields: {comand: x}}}}":           "store.checks has no field comand",
		"must: {store: {sandboxes: {fields: {setup|begin: x}}}}":   "store.sandboxes has no field begin",
		"must: {store: {sandboxes: {fields: {ready: {http: x}}}}}": "store.sandboxes has no field ready:",
		"must: {store: {checks: {fields: {enforces: []}}}}":        "fields.enforces must be a value or a non-empty list of values",
		"must: {store: {checks: {cuont: 1}}}":                      "store.checks has no key cuont",
		"must: {process: {ran: []}}":                               "process.ran must be a text or a list of texts",
	} {
		raw, err := harness.ParseYAML([]byte(yaml))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ParseCheck(raw, "x", "k"); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v", yaml, err)
		}
	}
}

// A check decided by a tool call names it, so the UI opens the transcript at the moment that decided it.
func TestAProcessCheckNamesTheToolCallThatDecidedIt(t *testing.T) {
	ctx := Context{Events: toolEvents}
	for yaml, want := range map[string]string{
		"must: {process: {ran: openrecord record edit}}":         "t1",
		"must: {process: {never: openrecord record edit}}":       "t1",
		"must: {process: {output: package handlers}}":            "t2",
		"must: {process: {before: [openrecord record, record]}}": "t1",
		"must: {process: {ran: openrecord search}}":              "",
	} {
		o := evaluate(t, noMachine, yaml, ctx)
		got := strings.Join(o.At, ",")
		if got != want {
			t.Errorf("%s: at %q, want %q", yaml, got, want)
		}
	}
}

// A judged check keeps the judge's call, question and material, so the person can review the judge.
func TestAJudgedCheckKeepsTheQuestionAndTheMaterial(t *testing.T) {
	m := Machine{Judge: func(q, material, model string) (Verdict, error) {
		return Verdict{Verdict: "unknown", Why: "unclear"}, nil
	}}
	o := evaluate(t, m, `must: {answer: {judge: "Does it ask why?"}}`, Context{Answer: "Why did you choose S3?", JudgeModel: "claude-sonnet-5-5"})
	if o.Pass != nil || len(o.Judged) != 1 {
		t.Fatalf("%+v", o)
	}
	c := o.Judged[0]
	if c.Question != "Does it ask why?" || !strings.Contains(c.Material, "Why did you choose S3?") || c.Verdict != "unknown" || c.Model != "claude-sonnet-5-5" {
		t.Errorf("%+v", c)
	}
}
