package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/franwerner/open-record/evals/harness"
	"github.com/franwerner/open-record/evals/harness/results"
	"github.com/franwerner/open-record/evals/harness/workflow"
)

// CaseDetail is a case as the Case screen shows it: what it tests, its workflow and its checks, and its runs.
type CaseDetail struct {
	Role        string        `json:"role"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Kind        string        `json:"kind"`
	Error       string        `json:"error,omitempty"`
	AgentModel  string        `json:"agent_model"`
	AgentEffort string        `json:"agent_effort"`
	JudgeModel  string        `json:"judge_model"`
	Fixture     string        `json:"fixture"`
	Person      string        `json:"person"`
	Steps       []StepDef     `json:"steps"`
	Final       []CheckDef    `json:"final"`
	Runs        []results.Run `json:"runs"`
}

// StepDef is one step of a case file, as it is now.
type StepDef struct {
	ID     string     `json:"id"`
	Type   string     `json:"type"`
	Say    string     `json:"say,omitempty"`
	Ask    string     `json:"ask,omitempty"`
	Checks []CheckDef `json:"checks"`
}

// CheckDef is one check of a case file: its key, must or score, what it checks, and whether the judge decides it.
type CheckDef struct {
	Key    string `json:"key"`
	Weight string `json:"weight"`
	Label  string `json:"label"`
	Judged bool   `json:"judged"`
}

func checkDefs(checks []workflow.Check) []CheckDef {
	out := []CheckDef{}
	for _, c := range checks {
		out = append(out, CheckDef{Key: c.Key, Weight: c.Weight, Label: c.Label, Judged: judgedCheck(c)})
	}
	return out
}

// judgedCheck is whether the judge decides any part of the check.
func judgedCheck(c workflow.Check) bool {
	if c.Props != nil {
		if _, ok := c.Props.Get("judge"); ok {
			return true
		}
	}
	for _, way := range c.Any {
		for _, w := range way {
			if judgedCheck(w) {
				return true
			}
		}
	}
	return false
}

// loadCase reads role/name's case file.
func (s Server) loadCase(role, name string) (*workflow.Case, error) {
	w := harness.LocateFile(filepath.Join(s.Cases, filepath.FromSlash(role), name+".yaml"), s.Cases)
	return workflow.Load(w)
}

func (s Server) caseDetail(w http.ResponseWriter, r *http.Request) {
	role, name := r.PathValue("role"), r.PathValue("name")
	d := CaseDetail{Role: role, Name: name, Steps: []StepDef{}, Final: []CheckDef{}}
	c, err := s.loadCase(role, name)
	if err != nil {
		d.Error = err.Error()
	} else {
		d.Description, d.Kind, d.JudgeModel = c.Description, c.Kind, c.JudgeModel
		if c.Fixture != "" { // only say and talk steps, which need a world, open the agent's sessions
			d.AgentModel, d.AgentEffort = c.AgentModel, c.AgentEffort
		}
		d.Fixture, d.Person = c.Fixture, c.Person
		for _, st := range c.Steps {
			d.Steps = append(d.Steps, StepDef{ID: st.ID, Type: st.Type, Say: st.Say, Ask: st.Ask, Checks: checkDefs(st.Expect)})
		}
		d.Final = checkDefs(workflow.FinalChecks(c))
	}
	runs, err := s.DB.Runs(role + "/" + name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if runs == nil {
		runs = []results.Run{}
	}
	d.Runs = runs
	writeJSON(w, d)
}

// Grid is a run's trials against its checks: one row per check, in the order the trials met them, one cell
// per trial. A check absent from a trial was not reached: an earlier must failed.
type Grid struct {
	Checks []GridCheck `json:"checks"`
	Trials []GridTrial `json:"trials"`
}

// GridCheck is one row of a grid.
type GridCheck struct {
	Key    string `json:"key"`
	Step   string `json:"step"`
	Weight string `json:"weight"`
	Label  string `json:"label"`
	// Passed is how many trials passed it, of Of that reached it.
	Passed int `json:"passed"`
	Of     int `json:"of"`
}

// GridTrial is one column of a grid: a trial, its result, and its outcome per check key.
type GridTrial struct {
	Index   int                         `json:"index"`
	Trial   int                         `json:"trial"`
	Example string                      `json:"example,omitempty"`
	Variant string                      `json:"variant,omitempty"`
	Pass    bool                        `json:"pass"`
	Reached int                         `json:"reached"`
	Steps   int                         `json:"steps"`
	Score   float64                     `json:"score"`
	Sec     float64                     `json:"sec"`
	Tok     [3]float64                  `json:"tok"`
	Invalid string                      `json:"invalid,omitempty"`
	Error   string                      `json:"error,omitempty"`
	Cells   map[string]workflow.Outcome `json:"cells"`
}

// rawTrials reads a run's raw results.
func rawTrials(raw []byte) ([]workflow.Trial, error) {
	var head struct {
		Trials []workflow.Trial `json:"trials"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return nil, err
	}
	return head.Trials, nil
}

// GridOf builds the grid of a run's trials.
func GridOf(trials []workflow.Trial) Grid {
	g := Grid{Checks: []GridCheck{}, Trials: []GridTrial{}}
	at := map[string]int{}
	for i, t := range trials {
		gt := GridTrial{
			Index: i, Trial: t.Trial, Example: t.Example, Variant: t.Variant, Pass: t.Pass, Reached: t.Reached,
			Steps: len(t.Steps), Score: t.Score, Sec: t.Sec, Tok: t.Tok, Invalid: t.Invalid, Error: t.Error, Cells: map[string]workflow.Outcome{},
		}
		var outcomes []workflow.Outcome
		for _, st := range t.Steps {
			outcomes = append(outcomes, st.Outcomes...)
		}
		outcomes = append(outcomes, t.Final...)
		for _, o := range outcomes {
			k, seen := at[o.Key]
			if !seen {
				k = len(g.Checks)
				at[o.Key] = k
				g.Checks = append(g.Checks, GridCheck{Key: o.Key, Step: o.Step, Weight: o.Weight, Label: o.Label})
			}
			gt.Cells[o.Key] = o
			if t.Invalid == "" {
				g.Checks[k].Of++
				if o.Pass != nil && *o.Pass {
					g.Checks[k].Passed++
				}
			}
		}
		g.Trials = append(g.Trials, gt)
	}
	return g
}

// RunDetail is one run: its row, its report's rows, and its grid when its raw results were kept.
type RunDetail struct {
	Run     results.Run   `json:"run"`
	Rows    []harness.Row `json:"rows"`
	Table   string        `json:"table"`
	Grid    *Grid         `json:"grid"`
	Problem string        `json:"problem,omitempty"`
}

func (s Server) run(r *http.Request) (results.Run, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return results.Run{}, fmt.Errorf("no run %s", r.PathValue("id"))
	}
	return s.DB.Get(id)
}

func (s Server) runDetail(w http.ResponseWriter, r *http.Request) {
	run, err := s.run(r)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	d, err := s.detailOf(run)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, d)
}

func (s Server) detailOf(run results.Run) (RunDetail, error) {
	d := RunDetail{Run: run, Rows: []harness.Row{}}
	if run.Record != nil {
		d.Rows, d.Table = run.Record.Summary.Rows, run.Record.Summary.Table
	}
	raw, err := s.DB.Raw(run.ID)
	if err != nil {
		return d, err
	}
	if raw == nil {
		d.Problem = "this run kept no raw results: its trials cannot be shown"
		return d, nil
	}
	trials, err := rawTrials(raw)
	if err != nil {
		d.Problem = "its raw results cannot be read: " + err.Error()
		return d, nil //nolint:nilerr // unreadable raw results are the run's problem, shown with it, not the request's error
	}
	g := GridOf(trials)
	d.Grid = &g
	return d, nil
}

// Comparison is two runs of a case, check by check.
type Comparison struct {
	Before   results.Run   `json:"before"`
	After    results.Run   `json:"after"`
	Warnings []string      `json:"warnings"`
	Checks   []ComparedRow `json:"checks"`
	Text     string        `json:"text,omitempty"`
}

// ComparedRow is one check in two runs: how many trials passed it in each; nil where the run has no such check.
type ComparedRow struct {
	Key     string     `json:"key"`
	Step    string     `json:"step"`
	Weight  string     `json:"weight"`
	Label   string     `json:"label"`
	Before  *GridCheck `json:"before"`
	After   *GridCheck `json:"after"`
	Changed bool       `json:"changed"`
}

func (s Server) compare(w http.ResponseWriter, r *http.Request) {
	var pair [2]results.Run
	for i, name := range []string{"a", "b"} {
		id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
		if err == nil {
			pair[i], err = s.DB.Get(id)
		}
		if err != nil {
			writeError(w, http.StatusNotFound, "no run "+r.PathValue(name))
			return
		}
	}
	if pair[0].Benchmark != pair[1].Benchmark {
		writeError(w, http.StatusBadRequest, "runs of different cases: "+pair[0].Benchmark+", "+pair[1].Benchmark)
		return
	}
	c := Comparison{Before: pair[0], After: pair[1], Warnings: []string{}, Checks: []ComparedRow{}}
	if pair[0].Print != pair[1].Print {
		c.Warnings = append(c.Warnings, fmt.Sprintf("the fingerprints differ (%s → %s): the case file, its truth, its flow, the grader or the fixture changed", pair[0].Print, pair[1].Print))
	}
	if pair[0].AgentModel != pair[1].AgentModel || effort(pair[0]) != effort(pair[1]) {
		c.Warnings = append(c.Warnings, fmt.Sprintf("the agent ran with another model or effort (%s · %s → %s · %s)", pair[0].AgentModel, effort(pair[0]), pair[1].AgentModel, effort(pair[1])))
	}
	if pair[0].Record != nil && pair[1].Record != nil {
		c.Text = harness.Compare(*pair[0].Record, *pair[1].Record)
	}
	var grids [2]*Grid
	for i, run := range pair {
		d, err := s.detailOf(run)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		grids[i] = d.Grid
	}
	c.Checks = compareGrids(grids[0], grids[1])
	writeJSON(w, c)
}

func effort(r results.Run) string {
	switch {
	case r.AgentEffort == nil:
		return "unknown effort"
	case *r.AgentEffort == "":
		return "default effort"
	}
	return *r.AgentEffort
}

// compareGrids lines up two grids by check key, in the after run's order, then the checks only before had.
func compareGrids(before, after *Grid) []ComparedRow {
	out := []ComparedRow{}
	index := map[string]int{}
	add := func(g *Grid, side int) {
		if g == nil {
			return
		}
		for i := range g.Checks {
			ch := &g.Checks[i]
			k, ok := index[ch.Key]
			if !ok {
				k = len(out)
				index[ch.Key] = k
				out = append(out, ComparedRow{Key: ch.Key, Step: ch.Step, Weight: ch.Weight, Label: ch.Label})
			}
			if side == 0 {
				out[k].Before = ch
			} else {
				out[k].After = ch
			}
		}
	}
	add(after, 1)
	add(before, 0)
	for i := range out {
		b, a := out[i].Before, out[i].After
		out[i].Changed = b == nil || a == nil || b.Passed != a.Passed || b.Of != a.Of
	}
	return out
}
