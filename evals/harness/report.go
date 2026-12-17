package harness

import (
	"fmt"
	"strconv"
	"strings"
)

// The report every flow case file gets, from its answers: per variant, the expected records found per
// column, the outcomes settled right, the extra records, and how often a case passes — per trial, in at
// least one of k trials (pass@k) and in all k (pass^k).

// Trial is one answer of one variant to one case, or the error that stopped it.
type Trial struct {
	Variant string      `json:"variant"`
	Case    string      `json:"case"`
	Trial   int         `json:"trial"`
	Answer  *Answer     `json:"answer,omitempty"`
	Error   *string     `json:"error,omitempty"`
	Sec     *float64    `json:"sec,omitempty"`
	Tok     *[3]float64 `json:"tok,omitempty"`
}

// Expand adds the trials of the variants that recount another one's answers.
func Expand(b *Benchmark, f Flow, trials []Trial) ([]Trial, error) {
	out := append([]Trial(nil), trials...)
	for _, v := range b.Variants {
		if !v.HasOf {
			continue
		}
		rule, ok := f.Rescore(v.Rescore)
		if !ok {
			return nil, fmt.Errorf("variant %s: flow %s has no rescore rule %s", v.Name, b.Flow, v.Rescore)
		}
		for _, t := range trials {
			if t.Variant != v.Of {
				continue
			}
			c := b.caseByID(t.Case)
			x := t
			x.Variant = v.Name
			if t.Answer != nil {
				if c == nil {
					return nil, fmt.Errorf("an answer names case %s, which the benchmark does not have", t.Case)
				}
				a, err := rule(*t.Answer, c, b)
				if err != nil {
					return nil, err
				}
				x.Answer = &a
			}
			out = append(out, x)
		}
	}
	return out, nil
}

func (b *Benchmark) caseByID(id string) *Case {
	for i := range b.Cases {
		if b.Cases[i].ID == id {
			return &b.Cases[i]
		}
	}
	return nil
}

type erroredTest struct {
	Variant string  `json:"variant"`
	Case    string  `json:"case"`
	Trial   int     `json:"trial"`
	Error   *string `json:"error,omitempty"`
}

type gradedTest struct {
	Variant string        `json:"variant"`
	Case    string        `json:"case"`
	Trial   int           `json:"trial"`
	Pass    bool          `json:"pass"`
	Score   float64       `json:"score"`
	Outcome *OutcomeGrade `json:"outcome,omitempty"`
	Missed  []string      `json:"missed"`
	Extra   []string      `json:"extra"`
	Sec     *float64      `json:"sec,omitempty"`
	Tok     *[3]float64   `json:"tok,omitempty"`
}

// Summarize grades and counts a run's trials.
func Summarize(b *Benchmark, f Flow, raw []Trial) (Summary, error) {
	trials, err := Expand(b, f, raw)
	if err != nil {
		return Summary{}, err
	}
	rows := []Row{}
	stats := NewOMap[*OMap[float64]]()
	perTest := []any{}
	errors := 0
	for _, v := range b.Variants {
		cells := NewOMap[Cell]()
		for _, title := range b.Columns.Keys() {
			cells.Set(title, Of(0, 0))
		}
		for _, o := range b.Outcomes {
			cells.Set(o, Of(0, 0))
		}
		cells.Set("extra", Got(0))
		var order []string
		passes := map[string][]bool{}
		var mine []Trial
		for _, t := range trials {
			if t.Variant == v.Name {
				mine = append(mine, t)
			}
		}
		for _, t := range mine {
			if t.Answer == nil {
				if !v.HasOf {
					errors++
				}
				perTest = append(perTest, erroredTest{Variant: v.Name, Case: t.Case, Trial: t.Trial, Error: t.Error})
				continue
			}
			c := b.caseByID(t.Case)
			if c == nil {
				return Summary{}, fmt.Errorf("an answer names case %s, which the benchmark does not have", t.Case)
			}
			g := GradeAnswer(*t.Answer, c, b)
			for _, title := range g.Found.Keys() {
				n, _ := g.Found.Get(title)
				cell, _ := cells.Get(title)
				cells.Set(title, Of(cell.Got+n.Got, *cell.Of+n.Of))
			}
			if g.Outcome != nil {
				cell, _ := cells.Get(g.Outcome.Want)
				got := cell.Got
				if g.Outcome.Right {
					got++
				}
				cells.Set(g.Outcome.Want, Of(got, *cell.Of+1))
			}
			extra, _ := cells.Get("extra")
			cells.Set("extra", Got(extra.Got+len(g.Extra)))
			if _, seen := passes[t.Case]; !seen {
				order = append(order, t.Case)
			}
			passes[t.Case] = append(passes[t.Case], g.Pass)
			perTest = append(perTest, gradedTest{
				Variant: v.Name, Case: t.Case, Trial: t.Trial, Pass: g.Pass, Score: Round(g.Score*100) / 100,
				Outcome: g.Outcome, Missed: g.Missed, Extra: g.Extra, Sec: t.Sec, Tok: t.Tok,
			})
		}
		perTrial, all := 0, 0
		atK, everyK := 0, 0
		for _, id := range order {
			ps := passes[id]
			some, every := false, true
			for _, p := range ps {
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
		cells.Set("pass per trial", Of(perTrial, all))
		cells.Set("pass@k", Of(atK, len(order)))
		cells.Set("pass^k", Of(everyK, len(order)))
		rows = append(rows, Row{Label: v.Name, Cells: cells})
		if !v.HasOf {
			stats.Set(v.Name, variantStats(mine))
		}
	}
	return Summary{
		Headline: "", Rows: rows, Errors: errors, Stats: stats, PerTest: perTest,
	}.withTable(b, raw), nil
}

func variantStats(mine []Trial) *OMap[float64] {
	var ok []Trial
	var metaKeys []string
	seen := map[string]bool{}
	for _, t := range mine {
		if t.Answer == nil {
			continue
		}
		ok = append(ok, t)
		for _, k := range t.Answer.Meta.Keys() {
			if !seen[k] {
				seen[k] = true
				metaKeys = append(metaKeys, k)
			}
		}
	}
	of := func(get func(Trial) float64) []float64 {
		xs := make([]float64, len(ok))
		for i, t := range ok {
			xs[i] = get(t)
		}
		return xs
	}
	sec := func(t Trial) float64 {
		if t.Sec == nil {
			return 0
		}
		return *t.Sec
	}
	tok := func(i int) func(Trial) float64 {
		return func(t Trial) float64 {
			if t.Tok == nil {
				return 0
			}
			return t.Tok[i]
		}
	}
	maxSec := 0.0
	for _, t := range ok {
		maxSec = max(maxSec, sec(t))
	}
	s := NewOMap[float64]()
	s.Set("answers", float64(len(ok)))
	s.Set("sec", float64(Mean(of(sec))))
	s.Set("max sec", maxSec)
	s.Set("new tokens", float64(Mean(of(tok(0)))))
	s.Set("cached tokens", float64(Mean(of(tok(1)))))
	s.Set("output tokens", float64(Mean(of(tok(2)))))
	for _, k := range metaKeys {
		s.Set(k, float64(Mean(of(func(t Trial) float64 { v, _ := t.Answer.Meta.Get(k); return v }))))
	}
	return s
}

func (s Summary) withTable(b *Benchmark, raw []Trial) Summary {
	var names []string
	if len(s.Rows) > 0 {
		names = s.Rows[0].Cells.Keys()
	}
	titles := map[string]string{}
	for _, v := range b.Variants {
		titles[v.Name] = v.Title
	}
	k := 1
	cases := map[string]bool{}
	for _, t := range raw {
		k = max(k, t.Trial)
		cases[t.Case] = true
	}
	ks := strconv.Itoa(k)
	var t strings.Builder
	fmt.Fprintf(&t, "%s\n\n%d of %d cases, %d trial(s) each; %d answers", strings.TrimSpace(b.Description), len(cases), len(b.Cases), k, len(raw)-s.Errors)
	if s.Errors > 0 {
		fmt.Fprintf(&t, ", %d errors", s.Errors)
	}
	t.WriteString(".\n\n|")
	for _, n := range names {
		if strings.HasPrefix(n, "pass") && n != "pass per trial" {
			n = strings.Replace(n, "k", ks, 1)
		}
		t.WriteString(" | " + n)
	}
	t.WriteString(" |\n| --- |" + strings.Repeat(" --- |", len(names)) + "\n")
	for i, r := range s.Rows {
		if i > 0 {
			t.WriteString("\n")
		}
		t.WriteString("| " + titleOf(titles, r.Label))
		for _, n := range names {
			c, _ := r.Cells.Get(n)
			t.WriteString(" | " + c.String())
		}
		t.WriteString(" |")
	}
	t.WriteString("\n\n")
	for i, v := range s.Stats.Keys() {
		if i > 0 {
			t.WriteString("\n")
		}
		st, _ := s.Stats.Get(v)
		parts := make([]string, 0, st.Len())
		for _, key := range st.Keys() {
			n, _ := st.Get(key)
			parts = append(parts, key+" "+strconv.FormatFloat(n, 'f', -1, 64))
		}
		t.WriteString("- " + v + ": " + strings.Join(parts, ", "))
	}
	t.WriteString("\n")
	s.Table = t.String()

	var first string
	if cols := b.Columns.Keys(); len(cols) > 0 {
		first = cols[0]
	}
	heads := make([]string, 0, len(s.Rows))
	for _, r := range s.Rows {
		h := r.Label + ": "
		if first != "" {
			c, _ := r.Cells.Get(first)
			h += c.String() + " " + first + ", "
		}
		pk, _ := r.Cells.Get("pass^k")
		extra, _ := r.Cells.Get("extra")
		h += fmt.Sprintf("pass^%d %s, %d extra", k, pk, extra.Got)
		heads = append(heads, h)
	}
	s.Headline = strings.Join(heads, "; ")
	if s.Errors > 0 {
		s.Headline += fmt.Sprintf("; %d errors", s.Errors)
	}
	return s
}

// titleOf is a variant's title; a label with none prints as JavaScript prints a missing value.
func titleOf(titles map[string]string, label string) string {
	if t, ok := titles[label]; ok {
		return t
	}
	return Undefined
}
