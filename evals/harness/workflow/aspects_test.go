package workflow

import (
	"encoding/json"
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
	before := m.recordsBefore("/p", step)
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
