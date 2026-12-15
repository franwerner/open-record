package governance

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
)

// fakeReviewer opens one session that answers each turn with the next entry
// of script, or, when script is nil, from the titles: "far" is discarded,
// "title-no" dropped from its title, "full-no" once read, "near" is related.
type fakeReviewer struct {
	script  []string
	openErr error
	askErr  error
	opened  int
	closed  int
	system  string
	prompts []string
}

func (*fakeReviewer) Model() string { return "fake/reviewer-1" }

func (f *fakeReviewer) Open(system string) (ReviewSession, error) {
	f.opened++
	f.system = system
	return f, f.openErr
}

func (f *fakeReviewer) Close() { f.closed++ }

var ruleLine = regexp.MustCompile(`(?m)^(?:===== )?(\d+)\. (?:\S+ \| ([^|]*) \|.*|(.*))$`)

func (f *fakeReviewer) Ask(prompt string) (string, error) {
	f.prompts = append(f.prompts, prompt)
	if f.askErr != nil {
		return "", f.askErr
	}
	if f.script != nil {
		answer := f.script[0]
		f.script = f.script[1:]
		return answer, nil
	}
	var discard, rules []string
	for _, match := range ruleLine.FindAllStringSubmatch(prompt, -1) {
		title, group := strings.TrimSpace(match[2]+match[3]), "governs"
		switch {
		case title == "far":
			discard = append(discard, match[1])
		case title == "title-no" && strings.HasPrefix(prompt, "STEP 2"), title == "full-no" && strings.HasPrefix(prompt, "STEP 3"):
			group = "no"
		case title == "near":
			group = "related"
		}
		rules = append(rules, fmt.Sprintf(`{"n": %s, "code": "note  for\n%s", "group": %q}`, match[1], title, group))
	}
	if strings.HasPrefix(prompt, "STEP 1") {
		return `Here: {"discard": [` + strings.Join(discard, ",") + `]}`, nil
	}
	return strings.ReplaceAll(`{"rules": [`+strings.Join(rules, ",")+`]}`, "\n", `\n`), nil
}

func scopeOf(titles ...string) []scopeRecord {
	out := make([]scopeRecord, len(titles))
	for i, title := range titles {
		out[i] = scopeRecord{Path: fmt.Sprintf("decisions/api/data/r%d.md", i+1), Title: title, Description: "about " + title, Body: "\n## Decision\n\nbody of " + title + "\n"}
	}
	return out
}

func TestReviewRecords_dropsInEachStepAndHandsOverTheRestWithGroupAndNote(t *testing.T) {
	f := &fakeReviewer{}
	kept, dropped, err := reviewRecords(f, ReviewedChange{Context: "c"}, scopeOf("far", "yes", "title-no", "near", "full-no"))
	if err != nil {
		t.Fatal(err)
	}
	want := []ReviewedRecord{
		{Path: "decisions/api/data/r2.md", Title: "yes", Description: "about yes", Group: "governs", Note: "note for yes"},
		{Path: "decisions/api/data/r4.md", Title: "near", Description: "about near", Group: "related", Note: "note for near"},
	}
	if !reflect.DeepEqual(kept, want) {
		t.Errorf("kept = %+v, want %+v", kept, want)
	}
	if got := strings.Join(dropped, ","); got != "decisions/api/data/r1.md,decisions/api/data/r3.md,decisions/api/data/r5.md" {
		t.Errorf("dropped = %s", got)
	}
	if f.opened != 1 || f.closed != 1 || len(f.prompts) != 3 {
		t.Errorf("opened %d, closed %d, turns %d; want one session of three turns", f.opened, f.closed, len(f.prompts))
	}
}

// The text of a record is sent only in the last step, and only for what the
// first two left; the task is told once.
func TestReviewRecords_promptsCarryTheTaskThenTitlesThenFullTexts(t *testing.T) {
	f := &fakeReviewer{}
	change := ReviewedChange{Context: "record chargebacks", Files: []string{"src/a.go", "src/b.go"}, Questions: []string{"how refunds are limited"}}
	if _, _, err := reviewRecords(f, change, scopeOf("far", "yes", "title-no")); err != nil {
		t.Fatal(err)
	}
	for turn, wants := range [][]string{
		{"Change: record chargebacks\n", "Files: src/a.go, src/b.go\n", "- how refunds are limited\n", "\n1. decisions/api/data/r1.md | far | about far\n", "\n3. "},
		{"\n1. decisions/api/data/r2.md | yes | about yes\n2. decisions/api/data/r3.md | title-no |"},
		{"===== 1. yes\nabout yes\n\n## Decision\n\nbody of yes\n"},
	} {
		for _, want := range wants {
			if !strings.Contains(f.prompts[turn], want) {
				t.Errorf("turn %d lacks %q:\n%s", turn+1, want, f.prompts[turn])
			}
		}
	}
	if strings.Contains(f.prompts[0]+f.prompts[1], "body of") || strings.Contains(f.prompts[2], "body of title-no") {
		t.Error("a record's text was sent before the last step, or for a record already dropped")
	}
	if strings.Contains(f.prompts[1]+f.prompts[2], "record chargebacks") {
		t.Error("the task was told again")
	}
}

func TestReviewRecords_stopsOnceNothingIsLeft(t *testing.T) {
	f := &fakeReviewer{}
	kept, dropped, err := reviewRecords(f, ReviewedChange{Context: "c"}, scopeOf("title-no", "far"))
	if err != nil || len(kept) != 0 || len(dropped) != 2 || len(f.prompts) != 2 {
		t.Errorf("kept %v, dropped %v, turns %d, err %v; want nothing kept after two turns", kept, dropped, len(f.prompts), err)
	}
}

func TestReviewRecords_asksAnInvalidAnswerOnceMoreSayingWhy(t *testing.T) {
	good := `{"rules": [{"n": 1, "code": "x", "group": "governs"}]}`
	f := &fakeReviewer{script: []string{`{"discard": []}`, `{"rules": []}`, good, good}}
	kept, _, err := reviewRecords(f, ReviewedChange{Context: "c"}, scopeOf("a"))
	if err != nil || len(kept) != 1 || len(f.prompts) != 4 || !strings.Contains(f.prompts[2], "it skips rule 1 of 1") {
		t.Errorf("kept %v, err %v, prompts %q", kept, err, f.prompts)
	}
}

func TestReviewRecords_handsNothingOverWithoutAValidAnswer(t *testing.T) {
	ok := `{"discard": []}`
	one := func(n int, code, group string) string {
		return fmt.Sprintf(`{"rules": [{"n": %d, "code": %q, "group": %q}]}`, n, code, group)
	}
	for name, script := range map[string][]string{
		"no JSON":            {"keep them all", "keep them all"},
		"discard past range": {`{"discard": [2]}`, `{"discard": [2]}`},
		"no discard list":    {`{"keep": [1]}`, `{"keep": [1]}`},
		"skipped rule":       {ok, `{"rules": []}`, `{"rules": []}`},
		"unknown group":      {ok, one(1, "x", "maybe"), one(1, "x", "maybe")},
		"blank note":         {ok, one(1, " ", "governs"), one(1, " ", "governs")},
		"rule past range":    {ok, one(2, "x", "no"), one(2, "x", "no")},
		"rule twice": {
			ok, `{"rules": [{"n": 1, "code": "x", "group": "no"}, {"n": 1, "code": "x", "group": "governs"}]}`,
			`{"rules": [{"n": 1, "code": "x", "group": "no"}, {"n": 1, "code": "x", "group": "governs"}]}`,
		},
	} {
		f := &fakeReviewer{script: script}
		kept, dropped, err := reviewRecords(f, ReviewedChange{Context: "c"}, scopeOf("a"))
		var found finding.Finding
		if !errors.As(err, &found) || found.Code != finding.CodeReviewerUnavailable || kept != nil || dropped != nil {
			t.Errorf("%s: kept %v, dropped %v, err %v; want %s and nothing", name, kept, dropped, err, finding.CodeReviewerUnavailable)
		}
		if f.closed != 1 {
			t.Errorf("%s: closed %d times, want 1", name, f.closed)
		}
	}
}

func TestReviewRecords_reportsASessionThatCannotRun(t *testing.T) {
	for name, f := range map[string]*fakeReviewer{
		"open": {openErr: errors.New("not logged in")},
		"ask":  {askErr: errors.New("not logged in")},
	} {
		_, _, err := reviewRecords(f, ReviewedChange{Context: "c"}, scopeOf("a"))
		var found finding.Finding
		if !errors.As(err, &found) || found.Code != finding.CodeReviewerUnavailable || !strings.Contains(found.Message, "not logged in") {
			t.Errorf("%s: err = %v, want %s with the cause", name, err, finding.CodeReviewerUnavailable)
		}
	}
}
