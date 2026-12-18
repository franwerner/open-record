package workflow

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
)

// How each aspect is checked in a trial's project. Every check gives pass true or false — or null when the
// judge could not decide, which never passes — with why, and whether code or the judge decided it.

// Outcome is one check evaluated.
type Outcome struct {
	Key    string `json:"key"`
	Step   string `json:"step"`
	Weight string `json:"weight"`
	Label  string `json:"label"`
	Pass   *bool  `json:"pass"`
	Why    string `json:"why"`
	How    string `json:"how"`
}

// Context is what a check is evaluated against.
type Context struct {
	Project string
	Step    string
	// Events of what is being checked: one step's, or the whole trial's for the final checks.
	Events []json.RawMessage
	Answer string
	// Conversation is the talk steps' conversation, person and agent, in order.
	Conversation []Line
	JudgeModel   string
	// Reply is an ask step's answer, the flow's; Report says how found counts it.
	Reply  *harness.Answer
	Report harness.Report
}

// Machine is how a trial reaches the trial's project, the judge and the flows' sessions; tests replace it.
type Machine struct {
	Run          func(cmd string) Ran
	ChangedFiles func(project string) ([]string, error)
	NewFiles     func(project string) ([]string, error)
	Judge        func(question, material, model string) (Verdict, error)
	// SessionArgv starts a flow's session; nil starts it as orlab.
	SessionArgv harness.SessionArgv
}

// Orlab is the machine of a real trial: orlab's shell and a judge session.
var Orlab = Machine{
	Run:          func(cmd string) Ran { return AsOrlab(cmd, nil) },
	ChangedFiles: ChangedFiles,
	NewFiles:     NewFiles,
	Judge:        Judge,
}

var handEditTools = map[string]bool{"Edit": true, "Write": true, "NotebookEdit": true, "MultiEdit": true}

// ErrorsOf lists the error findings of validate's JSON output: "code path".
func ErrorsOf(stdout string) string {
	var out struct {
		Findings []map[string]any `json:"findings"`
	}
	if json.Unmarshal([]byte(stdout), &out) != nil {
		return ""
	}
	var parts []string
	for _, f := range out.Findings {
		if f["severity"] == "error" {
			parts = append(parts, field(f, "code")+" "+field(f, "path"))
		}
	}
	return strings.Join(parts, ", ")
}

func field(m map[string]any, k string) string {
	v, ok := m[k]
	if !ok {
		return harness.Undefined
	}
	return harness.JSString(v)
}

func bashCommands(events []json.RawMessage) []string {
	var out []string
	for _, t := range ToolUses(events) {
		if t.Name == "Bash" {
			c := ""
			if v, ok := t.Input["command"]; ok && v != nil {
				c = harness.JSString(v)
			}
			out = append(out, c)
		}
	}
	return out
}

type part struct {
	pass *bool
	why  string
	how  string
}

func yes(b bool) *bool { return &b }

func code(pass bool, why string) part { return part{pass: yes(pass), why: why, how: "code"} }

func judged(v Verdict) part {
	p := part{why: v.Verdict + ": " + v.Why, how: "judged"}
	if v.Verdict != "unknown" {
		p.pass = yes(v.Verdict == "yes")
	}
	return p
}

var newRecord = regexp.MustCompile(`^\.openrecord/(decisions|specs)/.*\.md$`)

var hashProblem = regexp.MustCompile(`hash-(mismatch|missing)`)

func (m Machine) readRecord(ctx Context, path string) (string, bool) {
	r := m.Run(InProject(ctx.Project, "cat "+harness.Quote(".openrecord/"+path)))
	if r.Code != 0 {
		return "", false
	}
	return r.Stdout, true
}

func (m Machine) judge(question, material string, ctx Context) (part, error) {
	v, err := m.Judge(question, material, ctx.JudgeModel)
	if err != nil {
		return part{}, err
	}
	return judged(v), nil
}

// evalPart checks one property of an aspect; the check passes when all of them pass.
func (m Machine) evalPart(aspect, key string, value any, props *harness.OMap[any], ctx Context) (part, error) { //nolint:gocognit // one branch per aspect and property, as the format lists them
	isNew := false
	if v, ok := props.Get("new"); ok && v == true {
		isNew = true
	}
	switch {
	case aspect == "process":
		return processPart(key, harness.JSString(value), ctx), nil
	case aspect == "files":
		changed, err := m.ChangedFiles(ctx.Project)
		if err != nil {
			return part{}, err
		}
		paths, _ := harness.Strings(value)
		return filesPart(key, changed, paths), nil
	case aspect == "record" && isNew:
		return m.newRecordPart(key, value, ctx)
	case aspect == "record":
		return m.recordPart(key, value, props, ctx)
	case aspect == "store":
		return m.storePart(key, value, ctx), nil
	case aspect == "answer":
		a := strings.ToLower(ctx.Answer)
		v := harness.JSString(value)
		has := strings.Contains(a, strings.ToLower(v))
		why := fmt.Sprintf("does not mention \"%s\"", v)
		if has {
			why = fmt.Sprintf("mentions \"%s\"", v)
		}
		switch key {
		case "mentions":
			return code(has, why), nil
		case "not":
			return code(!has, why), nil
		case "judge":
			return m.judge(v, "The agent's answer to the person:\n\n"+ctx.Answer, ctx)
		}
	case aspect == "conversation" && key == "judge":
		if len(ctx.Conversation) == 0 {
			return part{pass: yes(false), why: "no conversation: the step is not a talk step", how: "judged"}, nil
		}
		return m.judge(harness.JSString(value), "A conversation between a person and an assistant working on the person's project:\n\n"+talk(ctx.Conversation), ctx)
	}
	return part{}, fmt.Errorf("%s.%s has no evaluation", aspect, key)
}

func processPart(key, value string, ctx Context) part {
	cmds := bashCommands(ctx.Events)
	var hits []string
	for _, c := range cmds {
		if strings.Contains(c, value) {
			hits = append(hits, c)
		}
	}
	if key == "ran" {
		if len(hits) > 0 {
			return code(true, "ran: "+harness.Head(hits[0], 120))
		}
		return code(false, fmt.Sprintf("no command contains \"%s\" (%d commands run)", value, len(cmds)))
	}
	if len(hits) > 0 {
		return code(false, "ran: "+harness.Head(hits[0], 120))
	}
	return code(true, fmt.Sprintf("no command contains \"%s\"", value))
}

func filesPart(key string, changed, paths []string) part {
	if key == "only_changed" {
		var outside []string
		for _, f := range changed {
			if !contains(paths, f) {
				outside = append(outside, f)
			}
		}
		if len(outside) > 0 {
			return code(false, "also changed: "+strings.Join(outside, ", "))
		}
		what := strings.Join(changed, ", ")
		if what == "" {
			what = "nothing"
		}
		return code(true, "changed: "+what)
	}
	var touched []string
	for _, f := range changed {
		if contains(paths, f) {
			touched = append(touched, f)
		}
	}
	if len(touched) > 0 {
		return code(false, "changed: "+strings.Join(touched, ", "))
	}
	return code(true, "unchanged")
}

func (m Machine) newRecordPart(key string, value any, ctx Context) (part, error) {
	files, err := m.NewFiles(ctx.Project)
	if err != nil {
		return part{}, err
	}
	var made []string
	for _, f := range files {
		if newRecord.MatchString(f) && !strings.HasSuffix(f, "/INDEX.md") {
			made = append(made, strings.TrimPrefix(f, ".openrecord/"))
		}
	}
	switch key {
	case "new":
		names := strings.Join(made, ", ")
		if names == "" {
			names = "none"
		}
		return code(true, "new records: "+names), nil
	case "exists":
		if len(made) > 0 {
			return code(value == true, fmt.Sprintf("%d new record(s): %s", len(made), strings.Join(made, ", "))), nil
		}
		return code(value == false, "no new record"), nil
	case "judge":
		if len(made) == 0 {
			return part{pass: yes(false), why: "no new record to judge", how: "judged"}, nil
		}
		texts := make([]string, len(made))
		for i, f := range made {
			text, _ := m.readRecord(ctx, f)
			texts[i] = "The record " + f + ":\n\n" + text
		}
		return m.judge(harness.JSString(value), strings.Join(texts, "\n\n-----\n\n"), ctx)
	}
	return part{}, fmt.Errorf("record.%s has no evaluation", key)
}

func (m Machine) recordPart(key string, value any, props *harness.OMap[any], ctx Context) (part, error) {
	pathRaw, _ := props.Get("path")
	path := harness.JSString(pathRaw)
	switch key {
	case "path":
		return code(true, path), nil
	case "exists":
		_, exists := m.readRecord(ctx, path)
		why := "does not exist"
		if exists {
			why = "exists"
		}
		return code(exists == (value == true), why), nil
	case "unchanged":
		files, err := m.ChangedFiles(ctx.Project)
		if err != nil {
			return part{}, err
		}
		changed := contains(files, ".openrecord/"+path)
		why := "unchanged"
		if changed {
			why = "changed"
		}
		return code(changed != (value == true), why), nil
	case "judge":
		text, ok := m.readRecord(ctx, path)
		if !ok {
			return part{pass: yes(false), why: path + " does not exist", how: "judged"}, nil
		}
		return m.judge(harness.JSString(value), "The record "+path+":\n\n"+text, ctx)
	}
	return part{}, fmt.Errorf("record.%s has no evaluation", key)
}

func (m Machine) storePart(key string, value any, ctx Context) part {
	r := m.Run(InProject(ctx.Project, "openrecord validate"))
	if key == "valid" {
		ok := r.Code == 0
		why := "validate exits 0"
		if !ok {
			detail := ErrorsOf(r.Stdout)
			if detail == "" {
				out := r.Stdout
				if out == "" {
					out = r.Stderr
				}
				detail = harness.Head(out, 300)
			}
			why = fmt.Sprintf("validate exits %d: %s", r.Code, detail)
		}
		return code(ok == (value == true), why)
	}
	var hand []ToolUse
	for _, t := range ToolUses(ctx.Events) {
		path := ""
		if v, ok := t.Input["file_path"]; ok && v != nil {
			path = harness.JSString(v)
		} else if v, ok := t.Input["notebook_path"]; ok && v != nil {
			path = harness.JSString(v)
		}
		if handEditTools[t.Name] && strings.Contains(path, "/.openrecord/") {
			hand = append(hand, t)
		}
	}
	hash := hashProblem.MatchString(r.Stdout)
	ok := len(hand) == 0 && !hash
	why := "no hand edits"
	switch {
	case len(hand) > 0:
		why = hand[0].Name + " on " + field(hand[0].Input, "file_path")
	case hash:
		why = "validate reports a hash mismatch"
	}
	return code(ok == (value == true), why)
}

// Found grades an ask step's answer against a found check's truth: code, as harness/grade.go grades it.
func Found(check Check, ctx Context) Outcome {
	o := Outcome{Key: check.Key, Step: ctx.Step, Weight: check.Weight, Label: check.Label, How: "code"}
	if ctx.Reply == nil {
		o.Pass, o.Why = yes(false), "no answer"
		return o
	}
	g := harness.GradeAnswer(*ctx.Reply, ExpectOf(check.Props), ctx.Report)
	var whys []string
	for _, col := range g.Found.Keys() {
		n, _ := g.Found.Get(col)
		whys = append(whys, fmt.Sprintf("%s %d of %d", col, n.Got, n.Of))
	}
	if g.Outcome != nil {
		w := "outcome " + g.Outcome.Got
		switch {
		case g.Outcome.Got != g.Outcome.Want:
			w += ", want " + g.Outcome.Want
		case !g.Outcome.Right:
			w += ", resting on no expected record"
		}
		whys = append(whys, w)
	}
	if len(g.Missed) > 0 {
		whys = append(whys, "missed "+strings.Join(g.Missed, ", "))
	}
	if len(g.Extra) > 0 {
		whys = append(whys, "extra "+strings.Join(g.Extra, ", "))
	}
	o.Pass, o.Why = yes(g.Pass), strings.Join(whys, "; ")
	return o
}

// Evaluate checks one check in ctx.
func (m Machine) Evaluate(check Check, ctx Context) (Outcome, error) {
	if check.Aspect == "found" {
		return Found(check, ctx), nil
	}
	var parts []part
	for _, k := range check.Props.Keys() {
		if check.Aspect == "record" && (k == "path" || k == "new") {
			continue
		}
		v, _ := check.Props.Get(k)
		p, err := m.evalPart(check.Aspect, k, v, check.Props, ctx)
		if err != nil {
			return Outcome{}, err
		}
		parts = append(parts, p)
	}
	pass := yes(true)
	how := "code"
	whys := make([]string, len(parts))
	for i, p := range parts {
		whys[i] = p.why
		if p.how == "judged" {
			how = "judged"
		}
	}
	for _, p := range parts {
		if p.pass == nil {
			pass = nil
		}
	}
	for _, p := range parts {
		if p.pass != nil && !*p.pass {
			pass = yes(false)
		}
	}
	return Outcome{Key: check.Key, Step: ctx.Step, Weight: check.Weight, Label: check.Label, Pass: pass, Why: strings.Join(whys, "; "), How: how}, nil
}
