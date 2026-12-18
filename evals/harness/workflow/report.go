package workflow

import (
	"fmt"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
)

// The report of a case without examples: how often it passes (per trial, pass@k, pass^k), how far it gets,
// and each check — which step, must or score, decided by code or by the judge — with how many trials it
// passed in. A case with examples is reported per variant (examples.go).

type perTest struct {
	Example  string    `json:"example,omitempty"`
	Variant  string    `json:"variant,omitempty"`
	Invalid  string    `json:"invalid,omitempty"`
	Trial    int       `json:"trial"`
	Pass     bool      `json:"pass"`
	Reached  int       `json:"reached"`
	Score    float64   `json:"score"`
	Error    string    `json:"error,omitempty"`
	Project  string    `json:"project,omitempty"`
	Outcomes []Outcome `json:"outcomes"`
}

func outcomesOf(t Trial) []Outcome {
	out := []Outcome{}
	for _, s := range t.Steps {
		out = append(out, s.Outcomes...)
	}
	return append(out, t.Final...)
}

func perTestOf(t Trial) perTest {
	return perTest{
		Example: t.Example, Variant: t.Variant, Invalid: t.Invalid, Trial: t.Trial, Pass: t.Pass, Reached: t.Reached,
		Score: harness.Round(t.Score*100) / 100, Error: t.Error, Project: t.Project, Outcomes: compact(outcomesOf(t)),
	}
}

// compact drops the judge's calls from outcomes: a recorded run keeps one line per answer, and the calls,
// with the material each read, stay in the raw results.
func compact(outcomes []Outcome) []Outcome {
	out := make([]Outcome, len(outcomes))
	for i, o := range outcomes {
		o.Judged = nil
		out[i] = o
	}
	return out
}

// allChecks are the case's checks in the order they run: each step's, then the final ones.
func allChecks(c *Case) []Check {
	var out []Check
	for _, s := range c.Steps {
		out = append(out, s.Expect...)
	}
	return append(out, FinalChecks(c)...)
}

// howOf is who decides a check before any trial ran it: the judge when it has a question, else code.
func howOf(check Check) string {
	if j, ok := check.Props.Get("judge"); ok && truthy(j) {
		return "judged"
	}
	return "code"
}

// countCheck counts a check over trials: how many passed it, how many the judge could not decide, and its
// outcomes, one per trial that reached it.
func countCheck(check Check, trials []Trial) (pass, unknown int, outs []Outcome) {
	for _, t := range trials {
		for _, o := range outcomesOf(t) {
			if o.Key == check.Key {
				outs = append(outs, o)
			}
		}
	}
	for _, o := range outs {
		switch {
		case o.Pass == nil:
			unknown++
		case *o.Pass:
			pass++
		}
	}
	return pass, unknown, outs
}

// Summarize counts a case's trials; the trials of ask steps are graded again from their answers first.
func Summarize(c *Case, all []Trial) (harness.Summary, error) {
	if len(c.Examples) > 0 {
		return summarizeExamples(c, all)
	}
	if hasAsk(c) {
		graded := make([]Trial, len(all))
		for i, t := range all {
			g, err := Regrade(c, t)
			if err != nil {
				return harness.Summary{}, err
			}
			graded[i] = g
		}
		all = graded
	}
	return summarizeTrials(c, all), nil
}

func summarizeTrials(c *Case, all []Trial) harness.Summary { //nolint:gocognit // one table, built in the order it prints
	// A trial whose simulated person left its file measures nothing about the agent: it counts neither way.
	var invalid, trials []Trial
	for _, t := range all {
		if t.Invalid != "" {
			invalid = append(invalid, t)
		} else {
			trials = append(trials, t)
		}
	}
	errors, passed, reached := 0, 0, 0
	every := len(trials) > 0
	for _, t := range trials {
		if t.Error != "" {
			errors++
		}
		if t.Pass {
			passed++
		} else {
			every = false
		}
		reached += t.Reached
	}
	k := len(trials)
	ks := harness.JSString(k)
	b2i := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	caseCells := harness.NewOMap[harness.Cell]()
	caseCells.Set("pass per trial", harness.Of(passed, k))
	caseCells.Set("pass@"+ks, harness.Of(b2i(passed > 0), 1))
	caseCells.Set("pass^"+ks, harness.Of(b2i(every), 1))
	caseCells.Set("steps reached", harness.Of(reached, k*len(c.Steps)))
	rows := []harness.Row{{Label: "case", Cells: caseCells}}

	var lines []string
	for _, check := range allChecks(c) {
		pass, unknown, outs := countCheck(check, trials)
		how := howOf(check)
		if len(outs) > 0 {
			how = outs[0].How
		}
		cells := harness.NewOMap[harness.Cell]()
		cells.Set("passed", harness.Of(pass, k))
		cells.Set("unknown", harness.Got(unknown))
		rows = append(rows, harness.Row{Label: check.Key + " · " + check.Weight + " · " + check.Label, Cells: cells})
		notReached := ""
		if len(outs) < k {
			notReached = fmt.Sprintf("not reached in %d", k-len(outs))
		}
		lines = append(lines, fmt.Sprintf("| %s | %s | %s | %s | %d of %d | %d | %s |", check.Key, check.Weight, how, strings.ReplaceAll(check.Label, "|", `\|`), pass, k, unknown, notReached))
	}
	var talks, failures []string
	for _, t := range trials {
		for _, s := range t.Steps {
			if s.Conversation == nil {
				continue
			}
			ended := "at max_turns"
			if s.Ended == "done" {
				ended = "by the person"
			}
			talks = append(talks, fmt.Sprintf("- trial %d, %s: %d messages, ended %s", t.Trial, s.ID, len(s.Conversation), ended))
		}
	}
	for _, t := range trials {
		if t.Error != "" {
			failures = append(failures, fmt.Sprintf("- trial %d: error: %s", t.Trial, harness.Head(t.Error, 200)))
		}
		for _, o := range outcomesOf(t) {
			if o.Pass != nil && *o.Pass {
				continue
			}
			state := "failed"
			if o.Pass == nil {
				state = "unknown"
			}
			failures = append(failures, fmt.Sprintf("- trial %d, %s, %s: %s — %s", t.Trial, o.Step, o.Label, state, harness.Head(o.Why, 200)))
		}
	}
	mean := func(get func(Trial) float64) int {
		xs := make([]float64, len(trials))
		for i, t := range trials {
			xs[i] = get(t)
		}
		return harness.Mean(xs)
	}
	sec := mean(func(t Trial) float64 { return t.Sec })
	newTok := mean(func(t Trial) float64 { return t.Tok[0] })
	perTrial, _ := caseCells.Get("pass per trial")
	steps, _ := caseCells.Get("steps reached")
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n%d trial(s); %s passed; %s steps reached", strings.TrimSpace(c.Description), k, perTrial, steps)
	if errors > 0 {
		fmt.Fprintf(&b, "; %d errors", errors)
	}
	if len(invalid) > 0 {
		fmt.Fprintf(&b, "; %d invalid", len(invalid))
	}
	fmt.Fprintf(&b, "; %d s and %d new tokens per trial.\n\n", sec, newTok)
	b.WriteString("| Check | Weight | How | What | Passed | Unknown | |\n| --- | --- | --- | --- | --- | --- | --- |\n")
	b.WriteString(strings.Join(lines, "\n"))
	if len(talks) > 0 {
		b.WriteString("\n\nConversations:\n\n" + strings.Join(talks, "\n"))
	}
	if len(failures) > 0 {
		b.WriteString("\n\nWhat did not pass:\n\n" + strings.Join(failures, "\n"))
	}
	if len(invalid) > 0 {
		var xs []string
		for _, t := range invalid {
			xs = append(xs, fmt.Sprintf("- trial %d: %s", t.Trial, t.Invalid))
		}
		b.WriteString("\n\nInvalid trials, counted neither way:\n\n" + strings.Join(xs, "\n"))
	}
	projects := make([]string, len(all))
	for i, t := range all {
		projects[i] = t.Project
		if projects[i] == "" {
			projects[i] = "-"
		}
	}
	b.WriteString("\n\nProjects, transcripts included: " + strings.Join(projects, ", ") + "\n")

	pk, _ := caseCells.Get("pass^" + ks)
	headline := fmt.Sprintf("pass %s, pass^%d %s, steps %s", perTrial, k, pk, steps)
	if errors > 0 {
		headline += fmt.Sprintf(", %d errors", errors)
	}
	stat := harness.NewOMap[float64]()
	stat.Set("sec", float64(sec))
	stat.Set("new tokens", float64(newTok))
	stat.Set("cached tokens", float64(mean(func(t Trial) float64 { return t.Tok[1] })))
	stat.Set("output tokens", float64(mean(func(t Trial) float64 { return t.Tok[2] })))
	stats := harness.NewOMap[*harness.OMap[float64]]()
	stats.Set("trials", stat)
	tests := make([]any, len(all))
	for i, t := range all {
		tests[i] = perTestOf(t)
	}
	return harness.Summary{Headline: headline, Table: b.String(), Rows: rows, Errors: errors, Stats: stats, PerTest: tests}
}
