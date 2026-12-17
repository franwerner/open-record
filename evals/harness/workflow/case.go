// Package workflow runs workflow cases: a real agent with openrecord's skills, as the lab user orlab, through
// steps, with checks at each one (evals/README.md#workflow-cases).
//
// A workflow case is a world to start from, steps that each do one thing and say what they expect, and
// what is expected at the end. The format is closed — every step type, aspect and property is known here —
// so a case needs no code of its own.
package workflow

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
)

// StepTypes are the step types a case may use. change, parallel and use are designed (task 69) and not
// built yet.
//
//	say   one message to the agent, and its answer
//	talk  a simulated person (the case's person) converses with the agent from a first message until the
//	      conversation's end (until) or max_turns of the person's
var StepTypes = []string{"say", "talk"}

// propType is the type a property takes: "string", "strings" or "boolean".
type propType string

type aspect struct {
	name  string
	props []string
	types map[string]propType
}

func newAspect(name string, props ...string) aspect {
	a := aspect{name: name, types: map[string]propType{}}
	for _, p := range props {
		k, t, _ := strings.Cut(p, ":")
		a.props = append(a.props, k)
		a.types[k] = propType(t)
	}
	return a
}

// Aspects are each aspect and the properties it takes: what is checked, and how.
var Aspects = []aspect{
	// What the agent did: the commands it ran through Bash.
	newAspect("process", "ran:string", "never:string"),
	// Files of the project that changed, by path relative to it.
	newAspect("files", "only_changed:strings", "unchanged:strings"),
	// One record of the store, by its coordinate (decisions/… or specs/…), or the records the trial wrote (new).
	newAspect("record", "path:string", "new:boolean", "exists:boolean", "unchanged:boolean", "judge:string"),
	// The store as a whole.
	newAspect("store", "valid:boolean", "no_hand_edits:boolean"),
	// What the agent answered the person at this step.
	newAspect("answer", "mentions:string", "not:string", "judge:string"),
	// The whole conversation of a talk step, the person's messages and the agent's.
	newAspect("conversation", "judge:string"),
}

func aspectNamed(name string) (aspect, bool) {
	for _, a := range Aspects {
		if a.name == name {
			return a, true
		}
	}
	return aspect{}, false
}

func aspectNames() string {
	names := make([]string, len(Aspects))
	for i, a := range Aspects {
		names[i] = a.name
	}
	return strings.Join(names, ", ")
}

// Check is one check of a case.
type Check struct {
	// Weight is must or score.
	Weight string
	Aspect string
	Props  *harness.OMap[any]
	// Label is how the check is shown in reports: aspect and properties, short.
	Label string
	// Key tells it apart from every other check of the case: the step's id and its position, or end.N.
	Key string
}

// Step is one step of a case.
type Step struct {
	ID   string
	Type string
	// Say is the message (say) or the person's first message (talk).
	Say string
	// talk only: when the conversation is over, as the person understands it, and the most messages the
	// person sends.
	Until    string
	MaxTurns int
	Expect   []Check
}

// Case is a workflow case file.
type Case struct {
	Name        string
	File        string
	Group       string
	History     string
	Description string
	Kind        string
	Trials      int
	Fixture     string
	// Person is the simulated person's file, evals/fixtures/<fixture>/people/<name>.md; talk steps need it.
	Person string
	Steps  []Step
	Expect []Check
	// Defaults: the checks every case gets unless it turns them off: the store validates, and nothing in it
	// was hand-edited.
	Defaults   bool
	JudgeModel string
}

// IsWorkflow reports whether a case file is a workflow case: a mapping with a list of steps. A file that
// cannot be read is not one; the flow loader says why it cannot be read.
func IsWorkflow(file string) bool {
	text, err := harness.ReadFile(file)
	if err != nil {
		return false
	}
	raw, err := harness.ParseYAML(text)
	if err != nil {
		return false
	}
	if _, ok := harness.Object(raw); !ok {
		return false
	}
	steps, _ := harness.Field(raw, "steps")
	_, ok := steps.([]any)
	return ok
}

// LabelOf renders a check the way reports show it: `record path=… judge="…"`.
func LabelOf(aspect string, props *harness.OMap[any]) string {
	short := func(x string) string {
		if i := strings.LastIndex(x, "/"); i >= 0 {
			return x[i+1:]
		}
		return x
	}
	parts := []string{aspect}
	for _, k := range props.Keys() {
		v, _ := props.Get(k)
		var text string
		switch {
		case isList(v):
			xs := v.([]any)
			s := make([]string, len(xs))
			for i, x := range xs {
				s[i] = short(harness.JSString(x))
			}
			text = strings.Join(s, ",")
		case k == "path":
			text = short(harness.JSString(v))
		default:
			text = harness.JSString(v)
		}
		if len([]rune(text)) > 60 {
			text = harness.Head(text, 57) + "…"
		}
		parts = append(parts, k+"="+text)
	}
	return strings.Join(parts, " ")
}

func isList(v any) bool {
	_, ok := v.([]any)
	return ok
}

func failAt(where, why string) error { return fmt.Errorf("%s: %s", where, why) }

// ParseCheck reads one check, {must: {aspect: {properties}}} or {score: …}.
func ParseCheck(raw any, where, key string) (Check, error) {
	obj, ok := harness.Mapping(raw)
	if !ok {
		return Check{}, failAt(where, "a check is {must: …} or {score: …}")
	}
	keys := obj.Keys()
	if len(keys) != 1 || (keys[0] != "must" && keys[0] != "score") {
		named := strings.Join(keys, ", ")
		if named == "" {
			named = "none"
		}
		return Check{}, failAt(where, "a check has one key, must or score, not "+named)
	}
	weight := keys[0]
	bodyRaw, _ := obj.Get(weight)
	body, ok := harness.Object(bodyRaw)
	if !ok || body.Len() != 1 {
		return Check{}, failAt(where, weight+" names one aspect: "+aspectNames())
	}
	name := body.Keys()[0]
	a, ok := aspectNamed(name)
	if !ok {
		return Check{}, failAt(where, name+" is not an aspect: "+aspectNames())
	}
	propsRaw, _ := body.Get(name)
	props, ok := harness.Mapping(propsRaw)
	if !ok || props.Len() == 0 {
		return Check{}, failAt(where, name+" needs its properties: "+strings.Join(a.props, ", "))
	}
	for _, k := range props.Keys() {
		t, known := a.types[k]
		if !known {
			return Check{}, failAt(where, fmt.Sprintf("%s has no property %s: %s", name, k, strings.Join(a.props, ", ")))
		}
		v, _ := props.Get(k)
		var good bool
		switch t {
		case "string":
			good = harness.NonEmptyString(v)
		case "boolean":
			_, good = v.(bool)
		default:
			xs, isStrings := harness.Strings(v)
			good = isStrings && len(xs) > 0
		}
		if !good {
			want := "a " + string(t)
			if t == "strings" {
				want = "a list of paths"
			}
			return Check{}, failAt(where, fmt.Sprintf("%s.%s must be %s", name, k, want))
		}
	}
	if name == "record" {
		path, _ := props.Get("path")
		_, hasPath := path.(string)
		isNew := props.Has("new") && mustBool(props, "new")
		if hasPath == isNew {
			return Check{}, failAt(where, "record names either path or new: true")
		}
		if isNew && props.Has("unchanged") {
			return Check{}, failAt(where, "record new: true has nothing to compare unchanged with")
		}
		if props.Len() < 2 {
			return Check{}, failAt(where, "record needs something to check besides path or new: exists, unchanged or judge")
		}
	}
	return Check{Weight: weight, Aspect: name, Props: props, Label: LabelOf(name, props), Key: key}, nil
}

func mustBool(o *harness.OMap[any], k string) bool {
	v, _ := o.Get(k)
	b, _ := v.(bool)
	return b
}

func checks(raw any, present bool, where, prefix string) ([]Check, error) {
	if !present {
		return []Check{}, nil
	}
	xs, ok := raw.([]any)
	if !ok {
		return nil, failAt(where, "expect must be a list of checks")
	}
	out := make([]Check, 0, len(xs))
	for i, c := range xs {
		x, err := ParseCheck(c, fmt.Sprintf("%s[%d]", where, i), fmt.Sprintf("%s.%d", prefix, i+1))
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, nil
}

var known = []string{"description", "kind", "trials", "world", "person", "steps", "expect", "defaults", "judge_model"}

var personRef = regexp.MustCompile(`^[A-Za-z0-9_-]+/[A-Za-z0-9_-]+$`)

// Load reads and checks a workflow case file; its name, group and history come from harness.Locate.
func Load(w harness.Where) (*Case, error) {
	file := w.File
	text, err := harness.ReadFile(file)
	if err != nil {
		return nil, failAt(file, "cannot be read: "+err.Error())
	}
	raw, err := harness.ParseYAML(text)
	if err != nil {
		return nil, failAt(file, "cannot be read: "+err.Error())
	}
	obj, ok := harness.Object(raw)
	if !ok {
		return nil, failAt(file, "is not a mapping")
	}
	for _, k := range obj.Keys() {
		if !contains(known, k) {
			return nil, failAt(file, fmt.Sprintf("unknown key %s: %s", k, strings.Join(known, ", ")))
		}
	}
	if d, _ := obj.Get("description"); !harness.NonEmptyString(d) {
		return nil, failAt(file, "description must be a non-empty string")
	}
	kind := harness.FieldOr(obj, "kind", "capability")
	if kind != "capability" && kind != "regression" {
		return nil, failAt(file, "kind must be capability or regression")
	}
	trials, ok := harness.Integer(harness.FieldOr(obj, "trials", 1))
	if !ok || trials < 1 {
		return nil, failAt(file, "trials must be a whole number of at least 1")
	}
	world, _ := obj.Get("world")
	fixture, _ := harness.Field(world, "fixture")
	if !harness.NonEmptyString(fixture) {
		return nil, failAt(file, "world.fixture names a fixture of evals/fixtures/")
	}
	stepsRaw, _ := obj.Get("steps")
	list, _ := stepsRaw.([]any)
	if len(list) == 0 {
		return nil, failAt(file, "steps must list at least one step")
	}
	steps, err := loadSteps(file, list)
	if err != nil {
		return nil, err
	}
	person, hasPerson := obj.Get("person")
	if hasPerson {
		s, isString := person.(string)
		if !isString || !personRef.MatchString(s) {
			return nil, failAt(file, "person is <fixture>/<name>, for evals/fixtures/<fixture>/people/<name>.md")
		}
	}
	personName, _ := person.(string)
	for _, s := range steps {
		if s.Type == "talk" && personName == "" {
			return nil, failAt(file, "a talk step needs the case's person")
		}
	}
	expectRaw, hasExpect := obj.Get("expect")
	expect, err := checks(expectRaw, hasExpect, file+": expect", "end")
	if err != nil {
		return nil, err
	}
	desc, _ := obj.Get("description")
	defaults, _ := obj.Get("defaults")
	return &Case{
		Name: w.Name, File: file, Group: w.Group, History: w.History, Description: desc.(string), Kind: kind.(string),
		Trials: trials, Fixture: fixture.(string), Person: personName, Steps: steps, Expect: expect,
		Defaults: defaults != false, JudgeModel: harness.JSString(harness.FieldOr(obj, "judge_model", "claude-sonnet-5-5")),
	}, nil
}

func loadSteps(file string, list []any) ([]Step, error) {
	ids := map[string]bool{}
	steps := make([]Step, 0, len(list))
	for i, s := range list {
		where := fmt.Sprintf("%s: steps[%d]", file, i)
		obj, ok := harness.Object(s)
		if !ok {
			return nil, failAt(where, "a step is a mapping")
		}
		idRaw := harness.FieldOr(obj, "id", fmt.Sprintf("step-%d", i+1))
		id, isString := idRaw.(string)
		if !isString || ids[id] {
			return nil, failAt(where, fmt.Sprintf("id %s is missing or repeated", harness.JSString(idRaw)))
		}
		ids[id] = true
		typ := ""
		for _, k := range obj.Keys() {
			if k != "id" && k != "expect" {
				typ = k
				break
			}
		}
		if !contains(StepTypes, typ) {
			return nil, failAt(where, "the step type must be one of: "+strings.Join(StepTypes, ", "))
		}
		allowed := []string{"id", "expect", typ}
		if typ == "talk" {
			allowed = []string{"id", "expect", "talk", "until", "max_turns"}
		}
		var extra []string
		for _, k := range obj.Keys() {
			if !contains(allowed, k) {
				extra = append(extra, k)
			}
		}
		if len(extra) > 0 {
			return nil, failAt(where, "unknown key "+strings.Join(extra, ", "))
		}
		textRaw, _ := obj.Get(typ)
		text, _ := textRaw.(string)
		if text == "" {
			what := "person's first message"
			if typ == "say" {
				what = "message sent to the agent"
			}
			return nil, failAt(where, fmt.Sprintf("%s is the %s", typ, what))
		}
		expectRaw, hasExpect := obj.Get("expect")
		expect, err := checks(expectRaw, hasExpect, where+".expect", id)
		if err != nil {
			return nil, err
		}
		step := Step{ID: id, Type: typ, Say: text, Expect: expect}
		if typ == "talk" {
			until, _ := obj.Get("until")
			if !harness.NonEmptyString(until) {
				return nil, failAt(where, "talk needs until: when the conversation is over")
			}
			maxTurns, ok := harness.Integer(harness.FieldOr(obj, "max_turns", 20))
			if !ok || maxTurns < 1 {
				return nil, failAt(where, "max_turns must be a whole number of at least 1")
			}
			step.Until, step.MaxTurns = until.(string), maxTurns
		}
		steps = append(steps, step)
	}
	return steps, nil
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
