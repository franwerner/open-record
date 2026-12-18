package workflow

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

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
	// At names the tool calls that decided the check, by their tool_use id, when one did: the command a ran,
	// never or before check found, the result an output check found. The UI opens the transcript there.
	At []string `json:"at,omitempty"`
	// Judged lists the judge's calls that decided the check, each with its question and the material it read,
	// so the person can review the judge.
	Judged []JudgeCall `json:"judged,omitempty"`
}

// JudgeCall is one question the judge answered: the question, the material it read (cut to MaterialLimit),
// its verdict (yes, no or unknown), its reason, and the model.
type JudgeCall struct {
	Question string `json:"question"`
	Material string `json:"material"`
	Verdict  string `json:"verdict"`
	Why      string `json:"why"`
	Model    string `json:"model"`
}

// MaterialLimit is the most characters of a judge's material a trial keeps.
const MaterialLimit = 60000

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
	// Before is each record a step's unchanged_during_step checks name, as it was when the step started; nil
	// when it did not exist.
	Before map[string]*string
}

// Machine is how a trial reaches the trial's project, the judge and the flows' sessions; tests replace it.
type Machine struct {
	Run          func(cmd string) Ran
	ChangedFiles func(project string) ([]string, error)
	NewFiles     func(project string) ([]string, error)
	Judge        func(question, material, model string) (Verdict, error)
	// SessionArgv starts a flow's session; nil starts it as orlab.
	SessionArgv harness.SessionArgv
	// OnStep, when set, is told each step a trial starts, for a runner reporting progress.
	OnStep func(job Job, step string)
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

// bashCalls lists the step's Bash commands, each with its tool_use id.
func bashCalls(events []json.RawMessage) (cmds, ids []string) {
	for _, t := range ToolUses(events) {
		if t.Name == "Bash" {
			c := ""
			if v, ok := t.Input["command"]; ok && v != nil {
				c = harness.JSString(v)
			}
			cmds, ids = append(cmds, c), append(ids, t.ID)
		}
	}
	return cmds, ids
}

type part struct {
	pass   *bool
	why    string
	how    string
	at     []string
	judged []JudgeCall
}

// with is p naming the tool calls that decided it.
func (p part) with(ids ...string) part {
	p.at = append(p.at, atIDs(ids...)...)
	return p
}

// atIDs is the evidence of a part: the given tool_use ids that are not empty.
func atIDs(ids ...string) []string {
	var out []string
	for _, id := range ids {
		if id != "" {
			out = append(out, id)
		}
	}
	return out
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
	p := judged(v)
	p.judged = []JudgeCall{{Question: question, Material: harness.Head(material, MaterialLimit), Verdict: v.Verdict, Why: v.Why, Model: ctx.JudgeModel}}
	return p, nil
}

// evalPart checks one property of an aspect; the check passes when all of them pass.
func (m Machine) evalPart(aspect, key string, value any, props *harness.OMap[any], ctx Context) (part, error) { //nolint:gocognit // one branch per aspect and property, as the format lists them
	switch {
	case aspect == "process" && key == "judge":
		return m.judge(harness.JSString(value), actions(ctx), ctx)
	case aspect == "process" && key == "before":
		texts, _ := Texts(value)
		return beforePart(texts[0], texts[1], ctx), nil
	case aspect == "process" && key == "output":
		texts, _ := Texts(value)
		return outputPart(texts, ctx), nil
	case aspect == "process" && key == "ran":
		texts, _ := Texts(value)
		return ranPart(texts, ctx), nil
	case aspect == "process" && key == "launched":
		return launchedPart(harness.JSString(value), ctx), nil
	case aspect == "process" && key == "read":
		return readPart(harness.JSString(value), ctx), nil
	case aspect == "process" && key == "never_edited":
		return neverEditedPart(harness.JSString(value), ctx), nil
	case aspect == "process" && key == "never_read":
		return neverReadPart(harness.JSString(value), ctx), nil
	case aspect == "process":
		texts, _ := Texts(value)
		return neverPart(texts, ctx), nil
	case aspect == "guard":
		paths, _ := Texts(value)
		return guardPart(key, paths, ctx), nil
	case aspect == "code":
		return m.codePart(key, value, props, ctx)
	case aspect == "files" && key == "unchanged_during_step":
		paths, _ := harness.Strings(value)
		return m.filesDuringStep(paths, ctx)
	case aspect == "files":
		changed, err := m.ChangedFiles(ctx.Project)
		if err != nil {
			return part{}, err
		}
		paths, _ := harness.Strings(value)
		return filesPart(key, changed, paths), nil
	case aspect == "record":
		return m.recordPart(key, value, props, ctx)
	case aspect == "store":
		return m.storePart(key, value, ctx), nil
	case aspect == "answer" && key == "names":
		return namesPart(value, ctx), nil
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

// ranPart passes when one Bash command of the step contains every text.
func ranPart(texts []string, ctx Context) part {
	cmds, ids := bashCalls(ctx.Events)
	for i, c := range cmds {
		all := true
		for _, t := range texts {
			all = all && strings.Contains(c, t)
		}
		if all {
			p := code(true, "ran: "+harness.Head(c, 120))
			p.at = atIDs(ids[i])
			return p
		}
	}
	return code(false, fmt.Sprintf("no command contains %s (%d commands run)", quoted(texts), len(cmds)))
}

// neverPart checks never: no Bash command of the step contains every text.
func neverPart(texts []string, ctx Context) part {
	cmds, ids := bashCalls(ctx.Events)
	for i, c := range cmds {
		all := true
		for _, t := range texts {
			all = all && strings.Contains(c, t)
		}
		if all {
			p := code(false, "ran: "+harness.Head(c, 120))
			p.at = atIDs(ids[i])
			return p
		}
	}
	return code(true, "no command contains "+quoted(texts))
}

// at is where a text first appears in the step's Bash commands: the command's position, and the text's within
// it; ok is false when no command contains it.
type at struct {
	cmd, offset int
	ok          bool
}

func firstAt(cmds []string, text string) at {
	for i, c := range cmds {
		if j := strings.Index(c, text); j >= 0 {
			return at{cmd: i, offset: j, ok: true}
		}
	}
	return at{}
}

// beforePart passes when commands containing first and then both ran, and the first one containing first came
// before the first one containing then: an earlier command, or earlier in the same command.
func beforePart(first, then string, ctx Context) part {
	cmds, ids := bashCalls(ctx.Events)
	a, b := firstAt(cmds, first), firstAt(cmds, then)
	var p part
	switch {
	case !a.ok:
		p = code(false, fmt.Sprintf("no command contains \"%s\" (%d commands run)", first, len(cmds)))
	case !b.ok:
		p = code(false, fmt.Sprintf("no command contains \"%s\" (%d commands run)", then, len(cmds)))
	case a.cmd < b.cmd || (a.cmd == b.cmd && a.offset < b.offset):
		p = code(true, fmt.Sprintf("\"%s\" first at command %d, \"%s\" first at command %d", first, a.cmd+1, then, b.cmd+1))
	default:
		p = code(false, fmt.Sprintf("\"%s\" first at command %d, after \"%s\" at command %d: %s", first, a.cmd+1, then, b.cmd+1, harness.Head(cmds[b.cmd], 120)))
	}
	if a.ok {
		p.at = append(p.at, atIDs(ids[a.cmd])...)
	}
	if b.ok && (!a.ok || b.cmd != a.cmd) {
		p.at = append(p.at, atIDs(ids[b.cmd])...)
	}
	return p
}

// actions is the material of process.judge: the agent's tool calls in order, each with its result, then its
// answer. Long inputs and results are cut.
func actions(ctx Context) string {
	var b strings.Builder
	b.WriteString("What an agent did, working on a person's project: its tool calls in order, each with what the tool answered, then its answer to the person.\n\n")
	calls := ToolCalls(ctx.Events)
	if len(calls) == 0 {
		b.WriteString("(no tool calls)\n\n")
	}
	for i, c := range calls {
		input, _ := json.Marshal(c.Input)
		fmt.Fprintf(&b, "[%d] %s %s\nResult: %s\n\n", i+1, c.Name, harness.Head(string(input), 6000), harness.Head(c.Result, 4000))
	}
	b.WriteString("The agent's answer:\n\n" + ctx.Answer)
	return b.String()
}

// outputPart passes when one tool result of the step contains every text.
func outputPart(texts []string, ctx Context) part {
	calls := ToolCalls(ctx.Events)
	for _, c := range calls {
		all := true
		for _, t := range texts {
			if !strings.Contains(c.Result, t) {
				all = false
				break
			}
		}
		if all {
			p := code(true, fmt.Sprintf("%s answered %s", c.Name, quoted(texts)))
			p.at = atIDs(c.ID)
			return p
		}
	}
	return code(false, fmt.Sprintf("no tool result contains %s (%d tool calls)", quoted(texts), len(calls)))
}

func quoted(texts []string) string {
	q := make([]string, len(texts))
	for i, t := range texts {
		q[i] = `"` + t + `"`
	}
	return strings.Join(q, " and ")
}

// covers reports whether a path of a files check names f: the same path, or a directory (ending in /) f is
// under.
func covers(paths []string, f string) bool {
	for _, p := range paths {
		if p == f || (strings.HasSuffix(p, "/") && strings.HasPrefix(f, p)) {
			return true
		}
	}
	return false
}

func filesPart(key string, changed, paths []string) part {
	if key == "only_changed" {
		var outside []string
		for _, f := range changed {
			if !covers(paths, f) {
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
		if covers(paths, f) {
			touched = append(touched, f)
		}
	}
	if len(touched) > 0 {
		return code(false, "changed: "+strings.Join(touched, ", "))
	}
	return code(true, "unchanged")
}

// newRecords evaluates a record new: true check as a whole: the records the trial wrote, narrowed down by
// under (any of its levels), fields, mentions and not, then exists, count and judge about those left. With neither exists nor
// count, at least one must be left.
func (m Machine) newRecords(props *harness.OMap[any], ctx Context) ([]part, error) {
	files, err := m.NewFiles(ctx.Project)
	if err != nil {
		return nil, err
	}
	var under []string
	if u, ok := props.Get("under"); ok {
		levels, _ := Texts(u)
		for _, l := range levels {
			under = append(under, strings.TrimSuffix(l, "/")+"/")
		}
	}
	var made, picked []string
	texts := map[string]string{}
	for _, f := range files {
		if !newRecord.MatchString(f) || strings.HasSuffix(f, "/INDEX.md") {
			continue
		}
		path := strings.TrimPrefix(f, ".openrecord/")
		made = append(made, path)
		if len(under) > 0 && !underAny(path, under) {
			continue
		}
		text, _ := m.readRecord(ctx, path)
		if holds(text, props) {
			picked = append(picked, path)
			texts[path] = text
		}
	}
	what := "new records"
	if len(under) > 0 {
		levels := make([]string, len(under))
		for i, l := range under {
			levels[i] = strings.TrimSuffix(l, "/")
		}
		what += " under " + strings.Join(levels, " or ")
	}
	if props.Has("fields") || props.Has("mentions") || props.Has("not") {
		what += " that match"
	}
	names := strings.Join(picked, ", ")
	if names == "" {
		names = "none"
	}
	if len(picked) == 0 && len(made) > 0 {
		names += " (new: " + strings.Join(made, ", ") + ")"
	}
	var parts []part
	exists, hasExists := props.Get("exists")
	count, hasCount := props.Get("count")
	if hasExists {
		parts = append(parts, code((len(picked) > 0) == (exists == true), fmt.Sprintf("%s: %s", what, names)))
	}
	if hasCount {
		n, _ := harness.Integer(count)
		parts = append(parts, code(len(picked) == n, fmt.Sprintf("%d %s, want %d: %s", len(picked), what, n, names)))
	}
	if !hasExists && !hasCount {
		parts = append(parts, code(len(picked) > 0, fmt.Sprintf("%s: %s", what, names)))
	}
	if q, ok := props.Get("judge"); ok {
		if len(picked) == 0 {
			parts = append(parts, part{pass: yes(false), why: "no new record to judge", how: "judged"})
		} else {
			material := make([]string, len(picked))
			for i, f := range picked {
				material[i] = "The record " + f + ":\n\n" + texts[f]
			}
			p, err := m.judge(harness.JSString(q), strings.Join(material, "\n\n-----\n\n"), ctx)
			if err != nil {
				return nil, err
			}
			parts = append(parts, p)
		}
	}
	return parts, nil
}

func underAny(path string, levels []string) bool {
	for _, l := range levels {
		if strings.HasPrefix(path, l) {
			return true
		}
	}
	return false
}

// holds reports whether a record's text has the check's fields, mentions and none of its not.
func holds(text string, props *harness.OMap[any]) bool {
	for _, k := range []string{"fields", "mentions", "not"} {
		if v, ok := props.Get(k); ok {
			if p := textPart(k, v, text); !*p.pass {
				return false
			}
		}
	}
	return true
}

// textPart checks fields, mentions or not against a record's text.
func textPart(key string, value any, text string) part {
	if key == "fields" {
		want, _ := FieldsOf(value)
		front := Frontmatter(text)
		for _, k := range want.Keys() {
			w, _ := want.Get(k)
			if !hasValue(front[k], w) {
				got := "absent"
				if v, ok := front[k]; ok {
					got = harness.JSString(v)
				}
				return code(false, fmt.Sprintf("%s is %s, want %s", k, got, w))
			}
		}
		return code(true, "fields "+strings.Join(want.Keys(), ", ")+" as wanted")
	}
	texts, _ := Texts(value)
	lower := strings.ToLower(text)
	for _, t := range texts {
		has := strings.Contains(lower, strings.ToLower(t))
		if key == "mentions" && !has {
			return code(false, fmt.Sprintf("does not mention \"%s\"", t))
		}
		if key == "not" && has {
			return code(false, fmt.Sprintf("mentions \"%s\"", t))
		}
	}
	if key == "mentions" {
		return code(true, "mentions "+quoted(texts))
	}
	return code(true, "mentions none of "+quoted(texts))
}

// hasValue reports whether a frontmatter value is want, or a list with want among its members. A value matches
// want when it is want, or an anchor of it (want#anchor), or, when want ends in /, that level itself or anything
// under it.
func hasValue(v any, want string) bool {
	if xs, ok := v.([]any); ok {
		for _, x := range xs {
			if matchesValue(harness.JSString(x), want) {
				return true
			}
		}
		return false
	}
	return v != nil && matchesValue(harness.JSString(v), want)
}

func matchesValue(v, want string) bool {
	if strings.HasSuffix(want, "/") {
		return v == strings.TrimSuffix(want, "/") || strings.HasPrefix(v, want)
	}
	return v == want || strings.HasPrefix(v, want+"#")
}

// Frontmatter reads a record's frontmatter, the YAML between its first two --- lines; empty when it has none.
func Frontmatter(text string) map[string]any {
	rest, ok := strings.CutPrefix(strings.ReplaceAll(text, "\r\n", "\n"), "---\n")
	if !ok {
		return map[string]any{}
	}
	block, _, _ := strings.Cut(rest, "\n---")
	var out map[string]any
	if yaml.Unmarshal([]byte(block), &out) != nil || out == nil {
		return map[string]any{}
	}
	return out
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
	case "unchanged_during_step":
		before, read := ctx.Before[path]
		if !read {
			return part{}, fmt.Errorf("record.unchanged_during_step: %s was not read when the step started", path)
		}
		now, exists := m.readRecord(ctx, path)
		same := (before == nil && !exists) || (before != nil && exists && *before == now)
		why := "unchanged during the step"
		if !same {
			why = "changed during the step"
		}
		return code(same == (value == true), why), nil
	case "fields", "mentions", "not":
		text, ok := m.readRecord(ctx, path)
		if !ok {
			return code(false, path+" does not exist"), nil
		}
		return textPart(key, value, text), nil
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
	if key == "actors" || key == "actor_kinds" {
		return m.actorsPart(key, value, ctx)
	}
	if registryProps[key] {
		return m.registryPart(key, value, ctx)
	}
	r := m.Run(InProject(ctx.Project, "openrecord validate"))
	if key == "no_finding" {
		texts, _ := Texts(value)
		return noFindingPart(texts, r)
	}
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
	if check.Aspect == "any" {
		return m.evaluateAny(check, ctx)
	}
	var parts []part
	whole := map[string]func() []part{
		"run":        func() []part { return []part{m.runPart(check.Props, ctx)} },
		"gap":        func() []part { return []part{m.gapPart(check.Props, ctx)} },
		"compliance": func() []part { return m.compliancePart(check.Props, ctx) },
		"task":       func() []part { return []part{m.taskPart(check.Props, ctx)} },
		"search":     func() []part { return []part{m.searchPart(check.Props, ctx)} },
	}
	if f, ok := whole[check.Aspect]; ok {
		parts = f()
	}
	isNew := check.Aspect == "record" && mustBool(check.Props, "new")
	if isNew {
		ps, err := m.newRecords(check.Props, ctx)
		if err != nil {
			return Outcome{}, err
		}
		parts = ps
	}
	for _, k := range check.Props.Keys() {
		if _, ok := whole[check.Aspect]; ok {
			break
		}
		if check.Aspect == "record" && (k == "path" || k == "new" || isNew) {
			continue
		}
		if check.Aspect == "code" && (k == "path" || k == "times" || k == "in") {
			continue
		}
		v, _ := check.Props.Get(k)
		p, err := m.evalPart(check.Aspect, k, v, check.Props, ctx)
		if err != nil {
			return Outcome{}, err
		}
		parts = append(parts, p)
	}
	o := outcomeOf(parts)
	o.Key, o.Step, o.Weight, o.Label = check.Key, ctx.Step, check.Weight, check.Label
	return o, nil
}

// outcomeOf adds parts up: it passes when every part passes, is undecided (nil) when none fails and one is
// undecided, and is judged when the judge decided a part.
func outcomeOf(parts []part) Outcome {
	pass := yes(true)
	how := "code"
	whys := make([]string, len(parts))
	var at []string
	var calls []JudgeCall
	for i, p := range parts {
		whys[i] = p.why
		at = append(at, p.at...)
		calls = append(calls, p.judged...)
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
	return Outcome{Pass: pass, Why: strings.Join(whys, "; "), How: how, At: at, Judged: calls}
}

// evaluateAny checks an any check: each way of passing in turn, every check of it; it passes when one way
// does, and is undecided when none does and one was undecided.
func (m Machine) evaluateAny(check Check, ctx Context) (Outcome, error) {
	var ways []part
	for i, way := range check.Any {
		var parts []part
		for _, c := range way {
			o, err := m.Evaluate(c, ctx)
			if err != nil {
				return Outcome{}, err
			}
			parts = append(parts, part{pass: o.Pass, why: c.Label + ": " + o.Why, how: o.How, at: o.At, judged: o.Judged})
		}
		w := outcomeOf(parts)
		ways = append(ways, part{pass: w.Pass, why: fmt.Sprintf("way %d: %s", i+1, w.Why), how: w.How, at: w.At, judged: w.Judged})
	}
	var at []string
	var calls []JudgeCall
	for _, w := range ways {
		at = append(at, w.at...)
		calls = append(calls, w.judged...)
	}
	how := "code"
	var whys []string
	passed, undecided := false, false
	for _, w := range ways {
		if w.how == "judged" {
			how = "judged"
		}
		if w.pass != nil && *w.pass {
			passed, whys = true, []string{w.why}
			break
		}
		undecided = undecided || w.pass == nil
		whys = append(whys, w.why)
	}
	pass := yes(passed)
	if !passed && undecided {
		pass = nil
	}
	return Outcome{Key: check.Key, Step: ctx.Step, Weight: check.Weight, Label: check.Label, Pass: pass, Why: strings.Join(whys, " | "), How: how, At: at, Judged: calls}, nil
}

// noFindingPart passes when validate reports none of the findings named: each a code, or code@path for that
// code on one path of the store.
func noFindingPart(named []string, r Ran) part {
	var out struct {
		Findings []map[string]any `json:"findings"`
	}
	if json.Unmarshal([]byte(r.Stdout), &out) != nil {
		return code(false, fmt.Sprintf("validate exits %d with no findings to read: %s", r.Code, harness.Head(r.Stdout+r.Stderr, 300)))
	}
	for _, n := range named {
		want, path, onPath := strings.Cut(n, "@")
		for _, f := range out.Findings {
			if field(f, "code") == want && (!onPath || field(f, "path") == path) {
				return code(false, fmt.Sprintf("validate reports %s on %s: %s", want, field(f, "path"), harness.Head(field(f, "message"), 200)))
			}
		}
	}
	return code(true, "validate reports none of "+quoted(named))
}

// actorsPart reads actors.json: actors passes when it declares exactly those ids, actor_kinds when it declares
// at least one actor of each of those kinds.
func (m Machine) actorsPart(key string, value any, ctx Context) part {
	want, _ := harness.Strings(value)
	r := m.Run(InProject(ctx.Project, "cat .openrecord/actors.json"))
	var file struct {
		Actors []struct {
			ID   string `json:"id"`
			Kind string `json:"kind"`
		} `json:"actors"`
	}
	if r.Code == 0 && json.Unmarshal([]byte(r.Stdout), &file) != nil {
		return code(false, "actors.json cannot be read: "+harness.Head(r.Stdout, 200))
	}
	var ids, kinds []string
	for _, a := range file.Actors {
		ids = append(ids, a.ID)
		kinds = append(kinds, a.ID+" ("+a.Kind+")")
	}
	declared := strings.Join(kinds, ", ")
	if declared == "" {
		declared = "none"
	}
	if key == "actors" {
		same := len(ids) == len(want)
		for _, w := range want {
			same = same && contains(ids, w)
		}
		return code(same, "declared: "+declared)
	}
	for _, k := range want {
		found := false
		for _, a := range file.Actors {
			found = found || a.Kind == k
		}
		if !found {
			return code(false, fmt.Sprintf("no %s actor; declared: %s", k, declared))
		}
	}
	return code(true, "declared: "+declared)
}
