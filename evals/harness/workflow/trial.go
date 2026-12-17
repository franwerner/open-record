package workflow

import (
	"encoding/json"
	"time"

	"github.com/franwerner/open-record/evals/harness"
)

// One trial of a workflow case: place the world, run the steps in order with their checks, then the final
// checks. A must that does not pass ends the workflow at that step: later steps would measure nothing.

// StepResult is one step of a trial.
type StepResult struct {
	ID       string    `json:"id"`
	Answer   string    `json:"answer"`
	Error    string    `json:"error,omitempty"`
	Sec      float64   `json:"sec"`
	Outcomes []Outcome `json:"outcomes"`
	// talk steps: the conversation, and how it ended — the person was done, or max_turns ran out.
	Ended        string `json:"ended,omitempty"`
	Conversation []Line `json:"conversation,omitempty"`
}

// Trial is one trial as the run's raw results keep it.
type Trial struct {
	Case  string `json:"case"`
	Trial int    `json:"trial"`
	// Reached: how many steps ran to the end with every must passed.
	Reached int          `json:"reached"`
	Steps   []StepResult `json:"steps"`
	Final   []Outcome    `json:"final"`
	Pass    bool         `json:"pass"`
	// Score: the checks that passed, over every check of the case (those never reached count as not passed).
	Score  float64             `json:"score"`
	Sec    float64             `json:"sec"`
	Tok    [3]float64          `json:"tok"`
	Events [][]json.RawMessage `json:"events"`
	// Project is where the trial ran, in orlab's home.
	Project string `json:"project,omitempty"`
	// Invalid: the simulated person said something its file does not support; the trial measures nothing
	// about the agent and counts neither way.
	Invalid string `json:"invalid,omitempty"`
	Error   string `json:"error,omitempty"`
}

func defaultCheck(prop, key string) Check {
	props := harness.NewOMap[any]()
	props.Set(prop, true)
	return Check{Weight: "must", Aspect: "store", Props: props, Label: LabelOf("store", props), Key: key}
}

// Defaults are the checks every case gets unless it sets defaults: false.
var Defaults = []Check{defaultCheck("valid", "default.valid"), defaultCheck("no_hand_edits", "default.no_hand_edits")}

// FinalChecks are the case's checks after the last step.
func FinalChecks(c *Case) []Check {
	out := append([]Check(nil), c.Expect...)
	if c.Defaults {
		out = append(out, Defaults...)
	}
	return out
}

// TotalChecks counts every check of the case.
func TotalChecks(c *Case) int {
	n := len(FinalChecks(c))
	for _, s := range c.Steps {
		n += len(s.Expect)
	}
	return n
}

func blocks(outcomes []Outcome) bool {
	for _, o := range outcomes {
		if o.Weight == "must" && (o.Pass == nil || !*o.Pass) {
			return true
		}
	}
	return false
}

// RunTrial runs trial number n of c in a copy of world, under the run's name. A session that fails is the
// trial's error; a judge or person that cannot answer, or a project that cannot be read, fails the run.
func RunTrial(c *Case, world World, run string, n int) (Trial, error) {
	t0 := time.Now()
	out := Trial{Case: c.Name, Trial: n, Steps: []StepResult{}, Final: []Outcome{}, Events: [][]json.RawMessage{}}
	finish := func() Trial {
		passed := 0
		for _, s := range out.Steps {
			for _, o := range s.Outcomes {
				if o.Pass != nil && *o.Pass {
					passed++
				}
			}
		}
		for _, o := range out.Final {
			if o.Pass != nil && *o.Pass {
				passed++
			}
		}
		out.Score = float64(passed) / float64(max(1, TotalChecks(c)))
		out.Sec = harness.Round(time.Since(t0).Seconds())
		return out
	}
	project, err := PlaceTrial(world, run, c.Name+"-"+harness.JSString(n))
	if err != nil {
		out.Error = err.Error()
		return finish(), nil //nolint:nilerr // a world that cannot be placed is the trial's error, never the run's
	}
	out.Project = project
	session := ""
	turn := func(text string) Said {
		said := Say(out.Project, text, session)
		if said.SessionID != "" {
			session = said.SessionID
		}
		out.Events = append(out.Events, said.Events)
		for i := range out.Tok {
			out.Tok[i] += said.Tok[i]
		}
		return said
	}
	m := Orlab
	for _, step := range c.Steps {
		st := time.Now()
		from := len(out.Events)
		said := turn(step.Say)
		out.Steps = append(out.Steps, StepResult{ID: step.ID, Answer: said.Answer, Error: said.Error, Outcomes: []Outcome{}})
		result := &out.Steps[len(out.Steps)-1]
		if step.Type == "talk" && said.Error == "" {
			invalid, err := converse(c, step, result, &said, turn, &out)
			if err != nil {
				return out, err
			}
			if invalid {
				result.Sec = harness.Round(time.Since(st).Seconds())
				return finish(), nil
			}
		}
		result.Sec = harness.Round(time.Since(st).Seconds())
		if result.Error != "" {
			out.Error = "step " + step.ID + ": " + result.Error
			return finish(), nil
		}
		ctx := Context{Project: out.Project, Step: step.ID, Events: flat(out.Events[from:]), Answer: result.Answer, Conversation: result.Conversation, JudgeModel: c.JudgeModel}
		for _, check := range step.Expect {
			o, err := m.Evaluate(check, ctx)
			if err != nil {
				return out, err
			}
			result.Outcomes = append(result.Outcomes, o)
		}
		if blocks(result.Outcomes) {
			return finish(), nil
		}
		out.Reached++
	}
	var conversation []Line
	last := ""
	for _, s := range out.Steps {
		conversation = append(conversation, s.Conversation...)
		last = s.Answer
	}
	ctx := Context{Project: out.Project, Step: "end", Events: flat(out.Events), Answer: last, Conversation: conversation, JudgeModel: c.JudgeModel}
	for _, check := range FinalChecks(c) {
		o, err := m.Evaluate(check, ctx)
		if err != nil {
			return out, err
		}
		out.Final = append(out.Final, o)
	}
	out.Pass = !blocks(out.Final) && out.Reached == len(c.Steps)
	return finish(), nil
}

// converse runs a talk step's conversation after the agent's first answer, then has the judge check the
// person stayed within its file. It reports whether the trial is invalid.
func converse(c *Case, step Step, result *StepResult, said *Said, turn func(string) Said, out *Trial) (bool, error) {
	personText, err := LoadPerson(c.Person)
	if err != nil {
		return false, err
	}
	person := NewPerson(personText, step.Say, step.Until, c.JudgeModel)
	lines := []Line{{Who: "person", Text: step.Say}}
	result.Ended = "max_turns"
	err = func() error {
		defer func() {
			tok := person.Tokens()
			for i := range out.Tok {
				out.Tok[i] += tok[i]
			}
			person.Close()
		}()
		for n := 0; n < step.MaxTurns && said.Error == ""; n++ {
			lines = append(lines, Line{Who: "agent", Text: said.Answer})
			say, done, err := person.Reply(said.Answer)
			if err != nil {
				return err
			}
			if done {
				result.Ended = "done"
				break
			}
			lines = append(lines, Line{Who: "person", Text: say})
			*said = turn(say)
		}
		return nil
	}()
	if err != nil {
		return false, err
	}
	result.Conversation = lines
	result.Answer = said.Answer
	result.Error = said.Error
	if said.Error != "" {
		return false, nil
	}
	v, err := Judge(StayedQuestion, StayedMaterial(personText, lines), c.JudgeModel)
	if err != nil {
		return false, err
	}
	if v.Verdict != "yes" {
		out.Invalid = "step " + step.ID + ": the simulated person did not stay within its file (" + v.Verdict + ": " + v.Why + ")"
		return true, nil
	}
	return false, nil
}

func flat(events [][]json.RawMessage) []json.RawMessage {
	out := []json.RawMessage{}
	for _, e := range events {
		out = append(out, e...)
	}
	return out
}
