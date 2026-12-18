package workflow

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
	"github.com/franwerner/open-record/evals/harness/flows"
)

// A case with examples measures accuracy over many of them: every example through every variant that runs,
// k times. Its report counts, per variant, the found records per report column, the outcomes right, the
// extra records and how often an example passes — per trial, in at least one of k trials (pass@k) and in
// all k (pass^k) — and then each check, as a case without examples reports it.

// Jobs lists the trials to run: example by example, each variant that runs, trial 1 to k; a case without
// examples is k trials. filter, when not nil, keeps the examples whose id or tags match it.
func Jobs(c *Case, k int, filter *regexp.Regexp) []Job {
	var out []Job
	if len(c.Examples) == 0 {
		for t := 1; t <= k; t++ {
			out = append(out, Job{Variant: c.Variants[0], Trial: t})
		}
		return out
	}
	for i := range c.Examples {
		ex := &c.Examples[i]
		if filter != nil && !filter.MatchString(exampleLine(ex)) {
			continue
		}
		for _, v := range c.Variants {
			if v.HasOf {
				continue
			}
			for t := 1; t <= k; t++ {
				out = append(out, Job{Variant: v, Example: ex, Trial: t})
			}
		}
	}
	return out
}

// exampleLine is what --filter matches: the id and the tags' values, joined by spaces.
func exampleLine(ex *Example) string {
	parts := []string{ex.ID}
	for _, k := range ex.Tags.Keys() {
		v, _ := ex.Tags.Get(k)
		if v == nil {
			parts = append(parts, "")
			continue
		}
		parts = append(parts, harness.JSString(v))
	}
	return strings.Join(parts, " ")
}

// hasAsk reports whether a case has an ask step, whose found checks are graded again from its answers.
func hasAsk(c *Case) bool {
	for _, s := range c.Steps {
		if s.Type == "ask" {
			return true
		}
	}
	return false
}

// Regrade grades a trial's ask steps again from the answers it kept, with the case's truth as it is now,
// and counts the trial again: whether it passed, how far it got, its score. A check that is not found keeps
// the outcome it had.
func Regrade(c *Case, t Trial) (Trial, error) {
	var ex *Example
	if t.Example != "" {
		if ex = c.Example(t.Example); ex == nil {
			return t, fmt.Errorf("a trial names example %s, which %s does not have", t.Example, c.Name)
		}
	}
	rc, err := c.For(ex)
	if err != nil {
		return t, err
	}
	steps := make([]StepResult, len(t.Steps))
	copy(steps, t.Steps)
	t.Steps = steps
	t.Reached = 0
	stopped := t.Error != "" || t.Invalid != ""
	for i := range t.Steps {
		s := &t.Steps[i]
		step := stepNamed(rc, s.ID)
		if step != nil && step.Type == "ask" && s.Reply != nil {
			kept := map[string]Outcome{}
			for _, o := range s.Outcomes {
				kept[o.Key] = o
			}
			outs := make([]Outcome, 0, len(step.Expect))
			for _, check := range step.Expect {
				if check.Aspect == "found" {
					outs = append(outs, Found(check, Context{Step: step.ID, Reply: s.Reply, Report: rc.Report}))
				} else if o, ok := kept[check.Key]; ok {
					outs = append(outs, o)
				}
			}
			s.Outcomes = outs
		}
		if !stopped && s.Error == "" && !blocks(s.Outcomes) {
			t.Reached++
		} else {
			stopped = true
		}
	}
	t.Pass = t.Error == "" && t.Invalid == "" && t.Reached == len(rc.Steps) && len(t.Final) == len(FinalChecks(rc)) && !blocks(t.Final)
	t.Score = scoreOf(rc, t)
	return t, nil
}

func stepNamed(c *Case, id string) *Step {
	for i := range c.Steps {
		if c.Steps[i].ID == id {
			return &c.Steps[i]
		}
	}
	return nil
}

// Expand adds the trials of the variants that recount another one's answers: each ask step's answer
// recounted with its flow's rescore rule, then graded again.
func Expand(c *Case, trials []Trial) ([]Trial, error) {
	out := append([]Trial(nil), trials...)
	for _, v := range c.Variants {
		if !v.HasOf {
			continue
		}
		for _, t := range trials {
			if t.Variant != v.Of {
				continue
			}
			x := t
			x.Variant = v.Name
			x.Steps = make([]StepResult, len(t.Steps))
			copy(x.Steps, t.Steps)
			rc, err := c.For(c.Example(t.Example))
			if err != nil {
				return nil, err
			}
			for i := range x.Steps {
				s := &x.Steps[i]
				step := stepNamed(rc, s.ID)
				if step == nil || step.Type != "ask" || s.Reply == nil {
					continue
				}
				f, err := flows.Get(step.Ask)
				if err != nil {
					return nil, err
				}
				rule, ok := f.Rescore(v.Rescore)
				if !ok {
					return nil, fmt.Errorf("variant %s: flow %s has no rescore rule %s", v.Name, step.Ask, v.Rescore)
				}
				a, err := rule(*s.Reply, step.With)
				if err != nil {
					return nil, err
				}
				s.Reply = &a
			}
			if x, err = Regrade(c, x); err != nil {
				return nil, err
			}
			out = append(out, x)
		}
	}
	return out, nil
}

// FlowTrial is a trial as the runner kept it before cases had examples (a flow case file's trials.json):
// one answer of one variant to one case of the file, now an example.
type FlowTrial struct {
	Variant    string           `json:"variant"`
	Case       string           `json:"case"`
	Trial      int              `json:"trial"`
	Answer     *harness.Answer  `json:"answer,omitempty"`
	Error      *string          `json:"error,omitempty"`
	Sec        *float64         `json:"sec,omitempty"`
	Tok        *[3]float64      `json:"tok,omitempty"`
	Transcript [][]harness.Turn `json:"transcript,omitempty"`
}

// FromFlowTrials turns a flow case file's trials into trials of c, whose one ask step is what the flow
// ran, and grades them, so a run made before can be graded again (--from).
func FromFlowTrials(c *Case, old []FlowTrial) ([]Trial, error) {
	var ask []Step
	for _, s := range c.Steps {
		if s.Type == "ask" {
			ask = append(ask, s)
		}
	}
	if len(ask) != 1 || len(c.Examples) == 0 {
		return nil, errors.New(c.Name + ": the trials are a flow case file's, which only a case with examples and one ask step can grade")
	}
	out := make([]Trial, 0, len(old))
	for _, o := range old {
		t := Trial{Case: c.Name, Example: o.Case, Variant: o.Variant, Trial: o.Trial, Final: []Outcome{}, Events: [][]json.RawMessage{}}
		step := StepResult{ID: ask[0].ID, Reply: o.Answer, Transcript: o.Transcript, Outcomes: []Outcome{}}
		if o.Sec != nil {
			t.Sec, step.Sec = *o.Sec, *o.Sec
		}
		if o.Tok != nil {
			t.Tok = *o.Tok
		}
		if o.Error != nil {
			step.Error = *o.Error
			t.Error = "step " + step.ID + ": " + *o.Error
		}
		t.Steps = []StepResult{step}
		t, err := Regrade(c, t)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

// answered is whether a trial counts in a variant's totals: it ended with no error and is valid.
func answered(t Trial) bool { return t.Error == "" && t.Invalid == "" }

// summarizeExamples is the report of a case with examples.
func summarizeExamples(c *Case, raw []Trial) (harness.Summary, error) { //nolint:gocognit // one table, built in the order it prints
	graded := make([]Trial, len(raw))
	for i, t := range raw {
		g, err := Regrade(c, t)
		if err != nil {
			return harness.Summary{}, err
		}
		graded[i] = g
	}
	trials, err := Expand(c, graded)
	if err != nil {
		return harness.Summary{}, err
	}
	rows := []harness.Row{}
	stats := harness.NewOMap[*harness.OMap[float64]]()
	errs, invalid := 0, 0
	for _, t := range graded {
		switch {
		case t.Invalid != "":
			invalid++
		case t.Error != "":
			errs++
		}
	}
	byVariant := map[string][]Trial{}
	for _, t := range trials {
		byVariant[t.Variant] = append(byVariant[t.Variant], t)
	}
	for _, v := range c.Variants {
		mine := byVariant[v.Name]
		cells := harness.NewOMap[harness.Cell]()
		for _, title := range columnTitles(c) {
			cells.Set(title, harness.Of(0, 0))
		}
		for _, o := range c.Report.Outcomes {
			cells.Set(o, harness.Of(0, 0))
		}
		cells.Set("extra", harness.Got(0))
		var order []string
		passes := map[string][]bool{}
		for _, t := range mine {
			if !answered(t) {
				continue
			}
			for _, g := range grades(c, t) {
				for _, title := range g.Found.Keys() {
					n, _ := g.Found.Get(title)
					cell, _ := cells.Get(title)
					cells.Set(title, harness.Of(cell.Got+n.Got, *cell.Of+n.Of))
				}
				if g.Outcome != nil {
					cell, ok := cells.Get(g.Outcome.Want)
					if !ok {
						cell = harness.Of(0, 0)
					}
					got := cell.Got
					if g.Outcome.Right {
						got++
					}
					cells.Set(g.Outcome.Want, harness.Of(got, *cell.Of+1))
				}
				extra, _ := cells.Get("extra")
				cells.Set("extra", harness.Got(extra.Got+len(g.Extra)))
			}
			if _, seen := passes[t.Example]; !seen {
				order = append(order, t.Example)
			}
			passes[t.Example] = append(passes[t.Example], t.Pass)
		}
		perTrial, all, atK, everyK := 0, 0, 0, 0
		for _, id := range order {
			some, every := false, true
			for _, p := range passes[id] {
				all++
				if p {
					perTrial++
					some = true
				} else {
					every = false
				}
			}
			if some {
				atK++
			}
			if every {
				everyK++
			}
		}
		cells.Set("pass per trial", harness.Of(perTrial, all))
		cells.Set("pass@k", harness.Of(atK, len(order)))
		cells.Set("pass^k", harness.Of(everyK, len(order)))
		rows = append(rows, harness.Row{Label: v.Name, Cells: cells})
		if !v.HasOf {
			stats.Set(v.Name, variantStats(mine))
		}
	}

	k := 1
	examples := map[string]bool{}
	for _, t := range raw {
		k = max(k, t.Trial)
		examples[t.Example] = true
	}
	ks := strconv.Itoa(k)
	titles := map[string]string{}
	for _, v := range c.Variants {
		titles[v.Name] = v.Title
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n%d of %d examples, %d trial(s) each; %d answers", strings.TrimSpace(c.Description), len(examples), len(c.Examples), k, len(raw)-errs-invalid)
	if errs > 0 {
		fmt.Fprintf(&b, ", %d errors", errs)
	}
	if invalid > 0 {
		fmt.Fprintf(&b, ", %d invalid", invalid)
	}
	b.WriteString(".\n\n|")
	names := rows[0].Cells.Keys()
	for _, n := range names {
		if strings.HasPrefix(n, "pass") && n != "pass per trial" {
			n = strings.Replace(n, "k", ks, 1)
		}
		b.WriteString(" | " + n)
	}
	b.WriteString(" |\n| --- |" + strings.Repeat(" --- |", len(names)) + "\n")
	for _, r := range rows {
		b.WriteString("| " + titles[r.Label])
		for _, n := range names {
			cell, _ := r.Cells.Get(n)
			b.WriteString(" | " + cell.String())
		}
		b.WriteString(" |\n")
	}
	b.WriteString("\n")
	for _, v := range stats.Keys() {
		st, _ := stats.Get(v)
		parts := make([]string, 0, st.Len())
		for _, key := range st.Keys() {
			n, _ := st.Get(key)
			parts = append(parts, key+" "+strconv.FormatFloat(n, 'f', -1, 64))
		}
		b.WriteString("- " + v + ": " + strings.Join(parts, ", ") + "\n")
	}

	checks := allChecks(c)
	b.WriteString("\n| Check | Weight | How | What |")
	for _, v := range c.Variants {
		b.WriteString(" " + v.Title + " |")
	}
	b.WriteString("\n| --- | --- | --- | --- |" + strings.Repeat(" --- |", len(c.Variants)) + "\n")
	for _, check := range checks {
		how := howOf(check)
		cols := make([]string, len(c.Variants))
		for i, v := range c.Variants {
			var valid []Trial
			for _, t := range byVariant[v.Name] {
				if t.Invalid == "" {
					valid = append(valid, t)
				}
			}
			pass, unknown, outs := countCheck(check, valid)
			if len(outs) > 0 {
				how = outs[0].How
			}
			cols[i] = fmt.Sprintf("%d of %d", pass, len(valid))
			if unknown > 0 {
				cols[i] += fmt.Sprintf(", %d unknown", unknown)
			}
			cells := harness.NewOMap[harness.Cell]()
			cells.Set("passed", harness.Of(pass, len(valid)))
			cells.Set("unknown", harness.Got(unknown))
			rows = append(rows, harness.Row{Label: v.Name + " · " + check.Key + " · " + check.Weight + " · " + check.Label, Cells: cells})
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", check.Key, check.Weight, how, strings.ReplaceAll(check.Label, "|", `\|`), strings.Join(cols, " | "))
	}

	var failures, invalids []string
	for _, t := range trials {
		at := fmt.Sprintf("%s, %s, trial %d", t.Example, t.Variant, t.Trial)
		if t.Invalid != "" {
			invalids = append(invalids, "- "+at+": "+t.Invalid)
			continue
		}
		if t.Error != "" {
			failures = append(failures, fmt.Sprintf("- %s: error: %s", at, harness.Head(t.Error, 200)))
		}
		for _, o := range outcomesOf(t) {
			if o.Pass != nil && *o.Pass {
				continue
			}
			state := "failed"
			if o.Pass == nil {
				state = "unknown"
			}
			failures = append(failures, fmt.Sprintf("- %s, %s, %s: %s — %s", at, o.Step, o.Label, state, harness.Head(o.Why, 300)))
		}
	}
	if len(failures) > 0 {
		b.WriteString("\nWhat did not pass:\n\n" + strings.Join(failures, "\n") + "\n")
	}
	if len(invalids) > 0 {
		b.WriteString("\nInvalid trials, counted neither way:\n\n" + strings.Join(invalids, "\n") + "\n")
	}
	var projects []string
	for _, t := range raw {
		if t.Project != "" {
			projects = append(projects, t.Project)
		}
	}
	if len(projects) > 0 {
		b.WriteString("\nProjects, transcripts included: " + strings.Join(projects, ", ") + "\n")
	}

	var first string
	if cols := columnTitles(c); len(cols) > 0 {
		first = cols[0]
	}
	heads := make([]string, 0, len(c.Variants))
	for _, r := range rows[:len(c.Variants)] {
		h := r.Label + ": "
		if first != "" {
			cell, _ := r.Cells.Get(first)
			h += cell.String() + " " + first + ", "
		}
		pk, _ := r.Cells.Get("pass^k")
		extra, _ := r.Cells.Get("extra")
		h += fmt.Sprintf("pass^%d %s, %d extra", k, pk, extra.Got)
		heads = append(heads, h)
	}
	headline := strings.Join(heads, "; ")
	if errs > 0 {
		headline += fmt.Sprintf("; %d errors", errs)
	}
	tests := make([]any, len(trials))
	for i, t := range trials {
		tests[i] = perTestOf(t)
	}
	return harness.Summary{Headline: headline, Table: b.String(), Rows: rows, Errors: errs, Stats: stats, PerTest: tests}, nil
}

// grades grades again, for the totals, each found check of a trial's ask steps, and each answer.names check
// of its other steps, from the answer the step kept.
func grades(c *Case, t Trial) []harness.Grade {
	rc, err := c.For(c.Example(t.Example))
	if err != nil {
		return nil
	}
	var out []harness.Grade
	for _, s := range t.Steps {
		step := stepNamed(rc, s.ID)
		if step == nil {
			continue
		}
		for _, check := range step.Expect {
			switch {
			case check.Aspect == "found" && s.Reply != nil:
				out = append(out, harness.GradeAnswer(*s.Reply, ExpectOf(check.Props), rc.Report))
			case hasNames(check):
				names, _ := check.Props.Get("names")
				out = append(out, NamesGrade(s.Answer, names))
			}
		}
	}
	return out
}

// variantStats are a running variant's means over its answered trials: seconds, tokens, and every number
// its flows' answers carry (meta).
func variantStats(mine []Trial) *harness.OMap[float64] {
	var ok []Trial
	for _, t := range mine {
		if answered(t) {
			ok = append(ok, t)
		}
	}
	meta := harness.NewOMap[[]float64]()
	for _, t := range ok {
		sum := harness.NewOMap[float64]()
		for _, s := range t.Steps {
			if s.Reply == nil || s.Reply.Meta == nil {
				continue
			}
			for _, key := range s.Reply.Meta.Keys() {
				n, _ := s.Reply.Meta.Get(key)
				m, _ := sum.Get(key)
				sum.Set(key, m+n)
			}
		}
		for _, key := range sum.Keys() {
			n, _ := sum.Get(key)
			xs, _ := meta.Get(key)
			meta.Set(key, append(xs, n))
		}
	}
	of := func(get func(Trial) float64) []float64 {
		xs := make([]float64, len(ok))
		for i, t := range ok {
			xs[i] = get(t)
		}
		return xs
	}
	maxSec := 0.0
	for _, t := range ok {
		maxSec = max(maxSec, t.Sec)
	}
	s := harness.NewOMap[float64]()
	s.Set("answers", float64(len(ok)))
	s.Set("sec", float64(harness.Mean(of(func(t Trial) float64 { return t.Sec }))))
	s.Set("max sec", maxSec)
	s.Set("new tokens", float64(harness.Mean(of(func(t Trial) float64 { return t.Tok[0] }))))
	s.Set("cached tokens", float64(harness.Mean(of(func(t Trial) float64 { return t.Tok[1] }))))
	s.Set("output tokens", float64(harness.Mean(of(func(t Trial) float64 { return t.Tok[2] }))))
	for _, key := range meta.Keys() {
		xs, _ := meta.Get(key)
		s.Set(key, float64(harness.Mean(xs)))
	}
	return s
}
