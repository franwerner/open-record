package workflow

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/franwerner/open-record/evals/harness"
	"github.com/franwerner/open-record/evals/harness/flows"
)

// One trial of a case — of one example in one variant, when the case has examples: place the world when it
// has one, run the steps in order with their checks, then the final checks. A must that does not pass ends
// the workflow at that step: later steps would measure nothing.

// StepResult is one step of a trial.
type StepResult struct {
	ID     string `json:"id"`
	Answer string `json:"answer"`
	// ask steps: the flow's answer, and its sessions' transcripts.
	Reply      *harness.Answer  `json:"reply,omitempty"`
	Transcript [][]harness.Turn `json:"transcript,omitempty"`
	Error      string           `json:"error,omitempty"`
	Sec        float64          `json:"sec"`
	Outcomes   []Outcome        `json:"outcomes"`
	// talk steps: the conversation, and how it ended — the person was done, or max_turns ran out.
	Ended        string `json:"ended,omitempty"`
	Conversation []Line `json:"conversation,omitempty"`
	// Turns are the step's turns of the agent: indexes into the trial's events, one per message it answered.
	Turns []int `json:"turns,omitempty"`
}

// Trial is one trial as the run's raw results keep it.
type Trial struct {
	Case string `json:"case"`
	// Example and Variant: the example run and the variant it ran in, when the case has examples.
	Example string `json:"example,omitempty"`
	Variant string `json:"variant,omitempty"`
	Trial   int    `json:"trial"`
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

// Job is one trial to run: trial number Trial of Example (nil when the case has none) in Variant.
type Job struct {
	Variant harness.Variant
	Example *Example
	Trial   int
}

// RunTrial runs job in a copy of world, under the run's name, as orlab. A session that fails is the trial's
// error; a judge or person that cannot answer, or a project that cannot be read, fails the run.
func RunTrial(c *Case, world World, run string, job Job) (Trial, error) {
	return Orlab.RunTrial(c, world, run, job)
}

// RunTrial runs job with the machine m.
func (m Machine) RunTrial(c *Case, world World, run string, job Job) (Trial, error) { //nolint:gocognit // the steps in order, each with its checks, as a trial runs them
	t0 := time.Now()
	out := Trial{Case: c.Name, Trial: job.Trial, Steps: []StepResult{}, Final: []Outcome{}, Events: [][]json.RawMessage{}}
	label := c.Name + "-" + harness.JSString(job.Trial)
	if job.Example != nil {
		out.Example, out.Variant = job.Example.ID, job.Variant.Name
		label = fmt.Sprintf("%s-%s-%s-%d", c.Name, job.Example.ID, slug(job.Variant.Name), job.Trial)
	}
	rc, err := c.For(job.Example)
	if err != nil {
		return out, err
	}
	finish := func() Trial {
		out.Score = scoreOf(rc, out)
		out.Sec = harness.Round(time.Since(t0).Seconds())
		return out
	}
	if rc.Fixture != "" {
		project, err := PlaceTrial(world, run, label, rc.Protect)
		if err != nil {
			out.Error = err.Error()
			return finish(), nil //nolint:nilerr // a world that cannot be placed is the trial's error, never the run's
		}
		out.Project = project
		if why := m.SetUp(project, rc); why != "" {
			out.Error = why
			return finish(), nil
		}
	}
	session := ""
	turn := func(text string) Said {
		said := Say(out.Project, text, session, rc.AgentModel, rc.AgentEffort, rc.Creds)
		if said.SessionID != "" {
			session = said.SessionID
		}
		out.Events = append(out.Events, said.Events)
		for i := range out.Tok {
			out.Tok[i] += said.Tok[i]
		}
		return said
	}
	for _, step := range rc.Steps {
		if m.OnStep != nil {
			m.OnStep(job, step.ID)
		}
		st := time.Now()
		from := len(out.Events)
		before := m.readBefore(out.Project, step)
		switch step.Type {
		case "change":
			out.Steps = append(out.Steps, StepResult{ID: step.ID, Error: m.applyChange(out.Project, *step.Change), Outcomes: []Outcome{}})
		case "ask":
			f, err := flows.Get(step.Ask)
			if err != nil {
				return out, err
			}
			asked := harness.AskFlow(f, step.With, job.Variant.Options, m.SessionArgv)
			for i := range out.Tok {
				out.Tok[i] += asked.Tok[i]
			}
			out.Steps = append(out.Steps, StepResult{ID: step.ID, Reply: asked.Answer, Transcript: asked.Transcript, Error: asked.Error, Outcomes: []Outcome{}})
		default:
			said := turn(step.Say)
			out.Steps = append(out.Steps, StepResult{ID: step.ID, Answer: said.Answer, Error: said.Error, Outcomes: []Outcome{}})
			result := &out.Steps[len(out.Steps)-1]
			if step.Type == "talk" && said.Error == "" {
				invalid, err := converse(rc, step, result, &said, turn, &out)
				if err != nil {
					return out, err
				}
				if invalid {
					result.Sec = harness.Round(time.Since(st).Seconds())
					for i := from; i < len(out.Events); i++ {
						result.Turns = append(result.Turns, i)
					}
					return finish(), nil
				}
			}
		}
		result := &out.Steps[len(out.Steps)-1]
		result.Sec = harness.Round(time.Since(st).Seconds())
		for i := from; i < len(out.Events); i++ {
			result.Turns = append(result.Turns, i)
		}
		if result.Error != "" {
			out.Error = "step " + step.ID + ": " + result.Error
			return finish(), nil
		}
		ctx := Context{
			Project: out.Project, Step: step.ID, Events: flat(out.Events[from:]), Answer: result.Answer, Conversation: result.Conversation,
			JudgeModel: rc.JudgeModel, Reply: result.Reply, Report: rc.Report, Before: before,
		}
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
	ctx := Context{Project: out.Project, Step: "end", Events: flat(out.Events), Answer: last, Conversation: conversation, JudgeModel: rc.JudgeModel}
	for _, check := range FinalChecks(rc) {
		o, err := m.Evaluate(check, ctx)
		if err != nil {
			return out, err
		}
		out.Final = append(out.Final, o)
	}
	out.Pass = !blocks(out.Final) && out.Reached == len(rc.Steps)
	return finish(), nil
}

// readBefore reads, before a step runs, each record and file its unchanged_during_step checks name, those
// inside an any included: nil when it does not exist. A file is keyed by fileBefore.
func (m Machine) readBefore(project string, step Step) map[string]*string {
	out := map[string]*string{}
	ctx := Context{Project: project}
	keep := func(key, text string, ok bool) {
		if ok {
			out[key] = &text
		} else {
			out[key] = nil
		}
	}
	var visit func(c Check)
	visit = func(c Check) {
		for _, way := range c.Any {
			for _, x := range way {
				visit(x)
			}
		}
		v, has := c.Props.Get("unchanged_during_step")
		switch {
		case !has:
		case c.Aspect == "record":
			path := harness.FieldString(c.Props, "path")
			text, ok := m.readRecord(ctx, path)
			keep(path, text, ok)
		case c.Aspect == "files":
			paths, _ := harness.Strings(v)
			for _, p := range paths {
				text, ok := m.readFile(ctx, p)
				keep(fileBefore(p), text, ok)
			}
		}
	}
	for _, c := range step.Expect {
		visit(c)
	}
	return out
}

// applyChange runs a change step: in the project, as orlab and outside openrecord, the one place ch.Replace
// appears in ch.File becomes ch.With. With ch.Commit it is committed, after the world's tag, so git's history
// holds it and the working tree shows nothing; either way git reports it against the world. It returns the
// step's error, empty when the change was made.
func (m Machine) applyChange(project string, ch Change) string {
	ctx := Context{Project: project}
	text, ok := m.readFile(ctx, ch.File)
	if !ok {
		return "change: " + ch.File + " does not exist in the project"
	}
	if n := strings.Count(text, ch.Replace); n != 1 {
		return fmt.Sprintf("change: %s holds the text to replace %d times, and a change replaces it where it appears once", ch.File, n)
	}
	encoded := base64.StdEncoding.EncodeToString([]byte(strings.Replace(text, ch.Replace, ch.With, 1)))
	r := m.Run(InProject(project, "echo "+encoded+" | base64 -d > "+harness.Quote(ch.File)))
	if r.Code != 0 {
		return "change: " + ch.File + " could not be written: " + harness.Head(r.Stderr+r.Stdout, 300)
	}
	if ch.Commit {
		file := harness.Quote(ch.File)
		r := m.Run(InProject(project, "git add -- "+file+" && "+git+"commit -qm "+harness.Quote("Update "+ch.File)+" -- "+file))
		if r.Code != 0 {
			return "change: " + ch.File + " could not be committed: " + harness.Head(r.Stderr+r.Stdout, 300)
		}
	}
	return ""
}

// scoreOf is the checks that passed, over every check of the case (those never reached count as not passed).
func scoreOf(c *Case, t Trial) float64 {
	passed := 0
	for _, s := range t.Steps {
		for _, o := range s.Outcomes {
			if o.Pass != nil && *o.Pass {
				passed++
			}
		}
	}
	for _, o := range t.Final {
		if o.Pass != nil && *o.Pass {
			passed++
		}
	}
	return float64(passed) / float64(max(1, TotalChecks(c)))
}

var notSlug = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// slug is a variant's name as a folder's: "all, same type" → "all-same-type".
func slug(s string) string { return strings.Trim(notSlug.ReplaceAllString(s, "-"), "-") }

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
