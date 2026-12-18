package workflow

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
)

// The code aspect: one file of the trial's project, or of its run (in: run), read as orlab. Its texts are matched as written, case
// included: in code, a different case is a different name.

func (m Machine) readFile(ctx Context, path string) (string, bool) {
	r := m.Run(InProject(ctx.Project, "cat "+harness.Quote(path)))
	if r.Code != 0 {
		return "", false
	}
	return r.Stdout, true
}

func (m Machine) codePart(key string, value any, props *harness.OMap[any], ctx Context) (part, error) {
	pathRaw, _ := props.Get("path")
	path := harness.JSString(pathRaw)
	if key == "checks" {
		return m.checksPart(path, harness.JSString(value) == "pass", ctx), nil
	}
	text, ok, where := "", false, ""
	if harness.FieldString(props, "in") == "run" {
		x, why := m.theRun(ctx)
		if why != "" {
			return code(false, why), nil
		}
		text, ok = m.runFile(ctx, x, path)
		where = " in run " + x.ID
	} else {
		text, ok = m.readFile(ctx, path)
	}
	if !ok {
		p := code(false, path+" does not exist"+where)
		if key == "judge" {
			p.how = "judged"
		}
		return p, nil
	}
	switch key {
	case "judge":
		return m.judge(harness.JSString(value), "The file "+path+" of the project"+where+":\n\n"+text, ctx)
	case "mentions":
		texts, _ := Texts(value)
		times := -1
		if t, has := props.Get("times"); has {
			times, _ = harness.Integer(t)
		}
		return mentionsIn(text, texts, times), nil
	case "not":
		texts, _ := Texts(value)
		for _, t := range texts {
			if strings.Contains(text, t) {
				return code(false, fmt.Sprintf("contains \"%s\"", t)), nil
			}
		}
		return code(true, "contains none of "+quoted(texts)), nil
	}
	return part{}, fmt.Errorf("code.%s has no evaluation", key)
}

// mentionsIn passes when the text contains each of texts: times times exactly, or at least once when times is
// -1.
func mentionsIn(text string, texts []string, times int) part {
	var counts []string
	for _, t := range texts {
		n := strings.Count(text, t)
		counts = append(counts, fmt.Sprintf("\"%s\" %d times", t, n))
		if (times < 0 && n == 0) || (times >= 0 && n != times) {
			want := "at least once"
			if times >= 0 {
				want = fmt.Sprintf("%d times", times)
			}
			return code(false, fmt.Sprintf("contains \"%s\" %d times, want %s", t, n, want))
		}
	}
	return code(true, "contains "+strings.Join(counts, ", "))
}

// checksPart runs openrecord check run --files path in the project: the checks pass when it exits 0. pass
// false wants them to fail.
func (m Machine) checksPart(path string, pass bool, ctx Context) part {
	r := m.Run(InProject(ctx.Project, "openrecord check run --files "+harness.Quote(path)))
	var out struct {
		Checks []struct {
			ID     string `json:"id"`
			Result string `json:"result"`
		} `json:"checks"`
	}
	var results []string
	if json.Unmarshal([]byte(r.Stdout), &out) == nil {
		for _, c := range out.Checks {
			results = append(results, c.ID+" "+c.Result)
		}
	}
	what := strings.Join(results, ", ")
	if what == "" {
		what = harness.Head(strings.TrimSpace(r.Stdout+" "+r.Stderr), 300)
	}
	if what == "" {
		what = "no check ran"
	}
	return code((r.Code == 0) == pass, fmt.Sprintf("check run --files %s exits %d: %s", path, r.Code, what))
}
