// Package workflow reads, runs and reports eval cases (evals/README.md#case-files): steps, each doing one
// thing — a real agent with openrecord's skills, as the lab user orlab, or one of the product's flows with
// no agent — with checks at each one, run once per trial or over a list of examples.
//
// A case is optionally a world to start from, steps that each do one thing and say what they expect, what
// is expected at the end, and optionally examples and the variants to run them in. The format is closed —
// every step type, aspect and property is known here — so a case needs no code of its own.
package workflow

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
	"github.com/franwerner/open-record/evals/harness/flows"
)

// StepTypes are the step types a case may use. parallel and use are designed (task 69) and not built yet.
//
//	say     one message to the agent, and its answer
//	talk    a simulated person (the case's person) converses with the agent from a first message until the
//	        conversation's end (until) or max_turns of the person's
//	ask     one of the product's flows (harness/flows/) is given with, and the step's answer is the flow's
//	change  a file of the project is changed by hand, outside openrecord and with no agent: replace, in file,
//	        the one place a text appears with another; commit: true commits it
var StepTypes = []string{"say", "talk", "ask", "change"}

// propType is the type a property takes: "string", "strings" (a non-empty list of paths), "paths" (a list
// of paths, maybe empty), "relations" (record → relation or list of them), "boolean", "texts" (a text or a
// non-empty list of them), "pair" (a list of exactly two texts), "kinds" (a non-empty list of actor kinds),
// "fields" (frontmatter field → value), "count" (a whole number, 0 or more), "registry" (count and fields of
// the entries of checks.json or sandbox.json), "verdict" (pass or fail), "event" (a compliance event's
// event and verified-with) or "names" (the records an answer must name, expect, and may name, also).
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
	// What the agent did: the commands it ran through Bash (ran: one command containing every text), which of
	// two it ran first, what its tools answered, the judge reading its tool calls, their results and its
	// answer, a subagent it launched by name, and a file it read.
	// never_edited: no Edit, Write, NotebookEdit or MultiEdit call aimed at a file under a path; never_read: no
	// Read, Grep or Glob aimed at it, and no Bash command naming it.
	newAspect("process", "ran:texts", "never:texts", "before:pair", "output:texts", "judge:string", "launched:string", "read:string",
		"never_edited:string", "never_read:string"),
	// Files of the project that changed, by path relative to it; a path ending in / is everything under it.
	// unchanged_during_step: byte-identical from the start of the step to its end.
	newAspect("files", "only_changed:strings", "unchanged:strings", "unchanged_during_step:strings"),
	// One record of the store, by its coordinate (decisions/… or specs/…), or the records the trial wrote
	// (new), picked by under (one level or a list of them), fields, mentions and not.
	newAspect("record", "path:string", "new:boolean", "under:texts", "exists:boolean", "count:count", "unchanged:boolean",
		"unchanged_during_step:boolean", "fields:fields", "mentions:texts", "not:texts", "judge:string"),
	// The store as a whole: it validates, nothing was hand-edited, validate reports none of some findings, the
	// actors actors.json declares, and the entries of checks.json and sandbox.json.
	newAspect("store", "valid:boolean", "no_hand_edits:boolean", "no_finding:texts", "actors:strings", "actor_kinds:kinds",
		"checks:registry", "sandboxes:registry"),
	// One file of the project, by its path relative to it — code, a test, a script, a store file —: what it
	// contains (times: how often each mentions text), the judge reading it, and whether the project's checks
	// over it pass (openrecord check run --files path); in: run reads it from the trial's run.
	newAspect("code", "path:string", "in:string", "mentions:texts", "not:texts", "times:count", "judge:string", "checks:verdict"),
	// The runs of the project (openrecord run list), those opened with --reason left out unless with_reason:
	// the ones in a state, with a merge, holding exactly a plan, then how many are left (count), or at least one.
	// valid: openrecord run status, which checks the hash of every file of the run, exits 0 (true) or not.
	newAspect("run", "state:string", "merge:string", "plan:strings", "valid:boolean", "with_reason:boolean", "count:count"),
	// The tasks of those runs (runs/<id>/tasks.json and tasks/<task>.json): the ones in a state, whose done
	// checks gave each result (check id → passed, failed or skipped), whose done files include every path, then
	// how many are left (count), or at least one.
	newAspect("task", "state:string", "checks:fields", "files:strings", "with_reason:boolean", "count:count"),
	// The gaps of those runs (runs/<id>/gaps/): the ones in a state, resolved by a record (new: one the trial
	// wrote in its run), then how many are left (count), or at least one.
	newAspect("gap", "state:string", "resolved_by:string", "count:count"),
	// The compliance of the store (compliance/<record>.json), in the main checkout or in the trial's run: none at
	// all, or for a record none, its last event, or any event of its history.
	newAspect("compliance", "record:string", "in:string", "none:boolean", "last:event", "ever:event"),
	// What the guard did to the agent's tool calls: denied, a refusal of the guard (a tool call the session lists
	// as denied) contained every text; edits_refused, every Edit, Write, NotebookEdit or MultiEdit aimed under a
	// path was refused; bash_writes_refused, every Bash command writing to a path failed.
	newAspect("guard", "denied:texts", "edits_refused:strings", "bash_writes_refused:strings"),
	// The stored searches of the project (.openrecord/.searches/): those of a kind (impact: impact --files
	// --for-review; search: a search), by a model, whose context has at least context_words words, stored after
	// the first of a kind, serving each record with a verdict and a reason (verdicts), every served record with a
	// verdict (all_verdicts), marked or not by review mark; then how many are left (count), or at least one.
	newAspect("search", "kind:string", "model:string", "context_words:count", "after:string", "verdicts:relations", "all_verdicts:boolean",
		"marked:boolean", "count:count"),
	// What the agent answered the person at this step; names: the record paths it named, graded against the
	// records expected and the ones also accepted (names.go).
	newAspect("answer", "mentions:string", "not:string", "judge:string", "names:names"),
	// The whole conversation of a talk step, the person's messages and the agent's.
	newAspect("conversation", "judge:string"),
	// The records an ask step's flow returned, against the ones expected, graded as harness/grade.go does.
	newAspect("found", "expect:relations", "ignore:paths", "outcome:string"),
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
	// Any: an any check's ways of passing, each a list of checks that must all pass; it passes when one way
	// does.
	Any [][]Check
}

// Step is one step of a case.
type Step struct {
	ID   string
	Type string
	// Say is the message (say) or the person's first message (talk).
	Say string
	// ask only: the flow and what it is given.
	Ask  string
	With *harness.OMap[any]
	// talk only: when the conversation is over, as the person understands it, and the most messages the
	// person sends.
	Until    string
	MaxTurns int
	// change only: the file changed, and the text replaced in it.
	Change *Change
	Expect []Check
}

// Change is a change step: in File, a path relative to the project, the one place Replace appears becomes With.
// Commit: the change is committed, so git shows it as part of the project's history rather than as an edit
// in the working tree.
type Change struct {
	File    string
	Replace string
	With    string
	Commit  bool
}

// Example is one example of a case: its id, its tags (--filter matches them) and its data, which steps and
// checks use as {{name}}, truth included.
type Example struct {
	ID   string
	Tags *harness.OMap[any]
	Data *harness.OMap[any]
}

// Case is a case file.
type Case struct {
	Name        string
	File        string
	Group       string
	History     string
	Description string
	Kind        string
	Trials      int
	// Fixture is the world every trial starts from; empty when no step needs a project (only ask steps).
	Fixture string
	// Protect: the world runs openrecord protect before its commit, so the agent works under the guard.
	Protect bool
	// Setup is what is done in each trial's project once the world is placed, before any step, with no
	// agent: openrecord commands, commits and a merge (world.setup).
	Setup []SetupStep
	// Index: the project is indexed with this code exploration tool once set up (world.index: codegraph).
	Index string
	// Creds: the agent's sessions load orlab's ~/creds.env (world.creds: true), for the keys openrecord search
	// needs; the harness never reads the file.
	Creds bool
	// Person is the simulated person's file, evals/fixtures/<fixture>/people/<name>.md; talk steps need it.
	Person string
	Steps  []Step
	Expect []Check
	// Defaults: the checks every case with a world gets unless it turns them off: the store validates, and
	// nothing in it was hand-edited.
	Defaults   bool
	JudgeModel string
	// AgentModel and AgentEffort are what the agent's sessions run with (agent_model, agent_effort; `eval
	// --model`, `--effort` override them): passed to claude as --model and --effort, so a run says what it
	// measured. A case that does not say runs at DefaultAgentEffort; an empty agent_effort passes none, and the
	// session runs at Claude Code's own default.
	AgentModel  string
	AgentEffort string
	// Examples, when the case has them: each trial runs one example in one variant. Steps and Expect are then
	// those of the first example, labelled with their templates; For gives an example's own.
	Examples []Example
	// Variants run the examples with their options, or recount another variant's answers.
	Variants []harness.Variant
	// Report says how found checks are counted.
	Report harness.Report

	stepsRaw  []any
	expectRaw any
	hasExpect bool
}

// textLists are the list properties whose members are texts, not paths: a label shows them whole.
var textLists = map[string]bool{"ran": true, "never": true, "before": true, "no_finding": true, "denied": true}

// LabelOf renders a check the way reports show it: `record path=… judge="…"`.
func LabelOf(aspect string, props *harness.OMap[any]) string {
	short := func(x string) string {
		dir := strings.HasSuffix(x, "/")
		x = strings.TrimSuffix(x, "/")
		if i := strings.LastIndex(x, "/"); i >= 0 {
			x = x[i+1:]
		}
		if dir {
			x += "/"
		}
		return x
	}
	parts := []string{aspect}
	for _, k := range props.Keys() {
		v, _ := props.Get(k)
		var text string
		switch {
		case aspect == "store" && registryProps[k] && isOMap(v):
			text = registryLabel(v.(*harness.OMap[any]))
		case aspect == "task" && k == "checks" && isOMap(v):
			m := v.(*harness.OMap[any])
			var results []string
			for _, id := range m.Keys() {
				r, _ := m.Get(id)
				results = append(results, id+" "+harness.JSString(r))
			}
			text = strings.Join(results, ",")
		case (k == "last" || k == "ever") && isOMap(v):
			e, _ := eventOf(v)
			text = e.String()
		case isOMap(v):
			keys := v.(*harness.OMap[any]).Keys()
			for i, x := range keys {
				keys[i] = short(x)
			}
			text = strings.Join(keys, ",")
		case isList(v):
			xs := v.([]any)
			s := make([]string, len(xs))
			for i, x := range xs {
				s[i] = harness.JSString(x)
				if !textLists[k] {
					s[i] = short(s[i])
				}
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

func isOMap(v any) bool {
	_, ok := v.(*harness.OMap[any])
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
	if name == "any" {
		v, _ := body.Get(name)
		return parseAny(v, weight, where, key)
	}
	a, ok := aspectNamed(name)
	if !ok {
		return Check{}, failAt(where, name+" is not an aspect: "+aspectNames()+", or any")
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
		case "paths":
			_, good = harness.Strings(v)
		case "relations":
			_, good = relationsOf(v)
		case "texts":
			_, good = Texts(v)
		case "pair":
			xs, isTexts := Texts(v)
			good = isTexts && len(xs) == 2
		case "kinds":
			xs, isStrings := harness.Strings(v)
			good = isStrings && len(xs) > 0
			for _, x := range xs {
				good = good && contains(ActorKinds, x)
			}
		case "fields":
			_, good = FieldsOf(v)
		case "count":
			n, isInt := harness.Integer(v)
			good = isInt && n >= 0
		case "registry":
			if why := registryProblem(k, v); why != "" {
				return Check{}, failAt(where, fmt.Sprintf("%s.%s %s", name, k, why))
			}
			good = true
		case "verdict":
			good = v == "pass" || v == "fail"
		case "names":
			if why := namesProblem(v); why != "" {
				return Check{}, failAt(where, fmt.Sprintf("%s.%s %s", name, k, why))
			}
			good = true
		case "event":
			if why := eventProblem(v); why != "" {
				return Check{}, failAt(where, fmt.Sprintf("%s.%s %s", name, k, why))
			}
			good = true
		default:
			xs, isStrings := harness.Strings(v)
			good = isStrings && len(xs) > 0
		}
		if !good {
			want := "a " + string(t)
			switch t {
			case "strings", "paths":
				want = "a list of paths"
			case "relations":
				want = "a mapping of each record to a relation or a list of them"
			case "texts":
				want = "a text or a list of texts"
			case "pair":
				want = "a list of two texts: the command that ran first, and the one after it"
			case "kinds":
				want = "a list of actor kinds: " + strings.Join(ActorKinds, ", ")
			case "fields":
				want = "a mapping of each frontmatter field to its value"
			case "count":
				want = "a whole number, 0 or more"
			case "verdict":
				want = "pass or fail"
			}
			return Check{}, failAt(where, fmt.Sprintf("%s.%s must be %s", name, k, want))
		}
		if values, closed := OneOf[name+"."+k]; closed && !contains(values, harness.JSString(v)) {
			return Check{}, failAt(where, fmt.Sprintf("%s.%s must be one of %s", name, k, strings.Join(values, ", ")))
		}
	}
	if why := wholeProblem(name, props); why != "" {
		return Check{}, failAt(where, why)
	}
	return Check{Weight: weight, Aspect: name, Props: props, Label: LabelOf(name, props), Key: key}, nil
}

// wholeProblem says what is wrong with a check's properties taken together, as its aspect reads them.
func wholeProblem(name string, props *harness.OMap[any]) string {
	if why := runsProblem(name, props); why != "" {
		return why
	}
	switch name {
	case "found":
		if !props.Has("expect") {
			return "found needs expect: the records that should come out, each with its relation"
		}
	case "record":
		path, _ := props.Get("path")
		_, hasPath := path.(string)
		isNew := props.Has("new") && mustBool(props, "new")
		switch {
		case hasPath == isNew:
			return "record names either path or new: true"
		case isNew && (props.Has("unchanged") || props.Has("unchanged_during_step")):
			return "record new: true has nothing to compare unchanged with"
		case !isNew && (props.Has("under") || props.Has("count")):
			return "record under and count pick among the new records: use them with new: true"
		case props.Len() < 2:
			return "record needs something to check besides path or new: exists, unchanged, fields, mentions, not or judge"
		}
	case "search":
		if why := searchProblem(props); why != "" {
			return why
		}
	case "task":
		if props.Len() == 1 && props.Has("with_reason") {
			return "task needs something to check besides with_reason: state, checks, files or count"
		}
		if v, ok := props.Get("checks"); ok {
			results, _ := FieldsOf(v)
			for _, id := range results.Keys() {
				r, _ := results.Get(id)
				if !contains(CheckResults, r) {
					return fmt.Sprintf("task.checks: %s is %s, and a check's result is one of %s", id, r, strings.Join(CheckResults, ", "))
				}
			}
		}
	case "code":
		switch {
		case !props.Has("path"):
			return "code needs path: the file of the project it checks"
		case props.Has("times") && !props.Has("mentions"):
			return "code times counts the mentions texts: give mentions with it"
		case props.Len()-boolInt(props.Has("in")) < 2:
			return "code needs something to check besides path: mentions, not, judge or checks"
		case props.Has("checks") && harness.FieldString(props, "in") == "run":
			return "code checks runs the project's checks in the main checkout: in: run reads the file only"
		}
	}
	return ""
}

// DuringStep reports whether a check, or a way of an any check, compares with the start of its step.
func DuringStep(c Check) bool {
	if c.Props.Has("unchanged_during_step") {
		return true
	}
	for _, way := range c.Any {
		for _, x := range way {
			if DuringStep(x) {
				return true
			}
		}
	}
	return false
}

// TaskStates are the states a run's task is in; CheckResults what a done task's check gave.
var (
	TaskStates   = []string{"pending", "in_progress", "done", "blocked"}
	CheckResults = []string{"passed", "failed", "skipped"}
)

// OneOf are the properties that take one of a closed set of values, as aspect.property.
var OneOf = map[string][]string{
	"task.state":    TaskStates,
	"run.state":     {"open", "closed", "abandoned"},
	"run.merge":     {"awaiting", "merged"},
	"gap.state":     {"open", "resolved"},
	"compliance.in": {"main", "run"},
	"code.in":       {"main", "run"},
	"search.kind":   SearchKinds,
	"search.after":  SearchKinds,
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// parseAny reads an any check: a non-empty list of ways of passing, each a mapping of aspects to their
// properties, all of which must pass. found and any do not go in one.
func parseAny(v any, weight, where, key string) (Check, error) {
	ways, ok := v.([]any)
	if !ok || len(ways) == 0 {
		return Check{}, failAt(where, "any is a list of ways of passing, each a mapping of aspects to their properties")
	}
	c := Check{Weight: weight, Aspect: "any", Props: harness.NewOMap[any](), Key: key}
	c.Props.Set("any", v)
	var labels []string
	for i, w := range ways {
		at := fmt.Sprintf("%s.any[%d]", where, i)
		m, ok := harness.Mapping(w)
		if !ok || m.Len() == 0 {
			return Check{}, failAt(at, "a way of passing is a mapping of aspects to their properties")
		}
		var way []Check
		var parts []string
		for _, name := range m.Keys() {
			if name == "found" || name == "any" {
				return Check{}, failAt(at, name+" does not go in any")
			}
			props, _ := m.Get(name)
			body := harness.NewOMap[any]()
			body.Set(name, props)
			outer := harness.NewOMap[any]()
			outer.Set(weight, body)
			x, err := ParseCheck(outer, at, fmt.Sprintf("%s.any%d.%s", key, i+1, name))
			if err != nil {
				return Check{}, err
			}
			way = append(way, x)
			parts = append(parts, x.Label)
		}
		c.Any = append(c.Any, way)
		labels = append(labels, strings.Join(parts, ", "))
	}
	c.Label = "any " + strings.Join(labels, " | ")
	return c, nil
}

// ActorKinds are the kinds an actor of actors.json has.
var ActorKinds = []string{"human", "external-system", "time"}

// Texts reads a texts property: one text, or a non-empty list of them.
func Texts(v any) ([]string, bool) {
	if s, ok := v.(string); ok {
		return []string{s}, s != ""
	}
	xs, ok := harness.Strings(v)
	if !ok || len(xs) == 0 {
		return nil, false
	}
	for _, x := range xs {
		if x == "" {
			return nil, false
		}
	}
	return xs, true
}

// FieldsOf reads record.fields: each frontmatter field with the value it must have.
func FieldsOf(v any) (*harness.OMap[string], bool) {
	m, ok := harness.Mapping(v)
	if !ok || m.Len() == 0 {
		return nil, false
	}
	out := harness.NewOMap[string]()
	for _, k := range m.Keys() {
		x, _ := m.Get(k)
		switch x.(type) {
		case string, bool, int, int64, uint64, float64:
			out.Set(k, harness.JSString(x))
		default:
			return nil, false
		}
		if s, _ := out.Get(k); s == "" {
			return nil, false
		}
	}
	return out, true
}

func mustBool(o *harness.OMap[any], k string) bool {
	v, _ := o.Get(k)
	b, _ := v.(bool)
	return b
}

// relationsOf reads found.expect: each record with its relation, or a list of them.
func relationsOf(v any) (*harness.OMap[[]string], bool) {
	m, ok := harness.Mapping(v)
	if !ok {
		return nil, false
	}
	out := harness.NewOMap[[]string]()
	for _, p := range m.Keys() {
		r, _ := m.Get(p)
		if s, isString := r.(string); isString && s != "" {
			out.Set(p, []string{s})
			continue
		}
		rels, ok := harness.Strings(r)
		if !ok || len(rels) == 0 {
			return nil, false
		}
		out.Set(p, rels)
	}
	return out, true
}

// ExpectOf is the truth a found check names.
func ExpectOf(props *harness.OMap[any]) harness.Expect {
	v, _ := props.Get("expect")
	records, _ := relationsOf(v)
	ig, _ := props.Get("ignore")
	ignore, _ := harness.Strings(ig)
	if ignore == nil {
		ignore = []string{}
	}
	e := harness.Expect{Records: records, Ignore: ignore}
	if o, ok := props.Get("outcome"); ok {
		s := harness.JSString(o)
		e.Outcome = &s
	}
	return e
}

// checks reads a list of checks at where ("steps[0].expect", "expect"); ask says whether they check an ask
// step's answer, which only found does.
func checks(raw any, present bool, file, where, prefix string, ask bool, rep harness.Report) ([]Check, error) {
	if !present {
		return []Check{}, nil
	}
	xs, ok := raw.([]any)
	if !ok {
		return nil, failAt(file+": "+where, "expect must be a list of checks")
	}
	out := make([]Check, 0, len(xs))
	for i, c := range xs {
		at := fmt.Sprintf("%s: %s[%d]", file, where, i)
		x, err := ParseCheck(c, at, fmt.Sprintf("%s.%d", prefix, i+1))
		if err != nil {
			return nil, err
		}
		switch {
		case ask && x.Aspect != "found":
			return nil, failAt(at, x.Aspect+" checks what an agent did; an ask step's answer is checked with found")
		case !ask && x.Aspect == "found":
			return nil, failAt(at, "found checks an ask step's answer: put it in that step's expect")
		case prefix == "end" && DuringStep(x):
			return nil, failAt(at, "unchanged_during_step compares with the start of a step: put it in that step's expect")
		}
		if x.Aspect == "found" && len(rep.Outcomes) > 0 {
			o, has := x.Props.Get("outcome")
			if !has {
				return nil, failAt(at, "found.outcome is missing: the report counts outcomes ("+strings.Join(rep.Outcomes, ", ")+")")
			}
			if !contains(rep.Outcomes, harness.JSString(o)) {
				return nil, failAt(at, fmt.Sprintf("found.outcome %s is not in report.outcomes", harness.JSString(o)))
			}
		}
		out = append(out, x)
	}
	return out, nil
}

var known = []string{"description", "kind", "trials", "world", "person", "steps", "expect", "defaults", "judge_model", "agent_model", "agent_effort", "examples", "variants", "report"}

var personRef = regexp.MustCompile(`^[A-Za-z0-9_-]+/[A-Za-z0-9_-]+$`)

// Load reads and checks a case file; its name, group and history come from harness.Locate. Every example
// is resolved and checked, so a case that loads runs.
func Load(w harness.Where) (*Case, error) { //nolint:gocognit // one check per key of the format, in the order the file reads
	file := w.File
	text, err := harness.ReadFile(file)
	if err != nil {
		return nil, failAt(file, "cannot be read: "+err.Error())
	}
	raw, err := harness.ParseYAML(text)
	if err != nil {
		return nil, failAt(file, "cannot be read: "+err.Error())
	}
	obj, ok := harness.Mapping(raw)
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
	fixture, protect, creds, index := "", false, false, ""
	var setup []SetupStep
	if world, has := obj.Get("world"); has {
		f, _ := harness.Field(world, "fixture")
		if !harness.NonEmptyString(f) {
			return nil, failAt(file, "world.fixture names a fixture of evals/fixtures/")
		}
		fixture = f.(string)
		w, _ := harness.Mapping(world)
		for _, k := range w.Keys() {
			if !contains(worldKeys, k) {
				return nil, failAt(file+": world", "unknown key "+k+": "+strings.Join(worldKeys, ", "))
			}
		}
		if p, has := w.Get("protect"); has {
			b, isBool := p.(bool)
			if !isBool {
				return nil, failAt(file+": world", "world.protect must be true or false")
			}
			protect = b
		}
		if x, has := w.Get("creds"); has {
			b, isBool := x.(bool)
			if !isBool {
				return nil, failAt(file+": world", "world.creds must be true or false")
			}
			creds = b
		}
		if x, has := w.Get("index"); has {
			if x != "codegraph" {
				return nil, failAt(file+": world", "world.index names the code exploration tool that indexes the project: codegraph")
			}
			index = "codegraph"
		}
		if x, has := w.Get("setup"); has {
			var err error
			if setup, err = setupOf(file, x); err != nil {
				return nil, err
			}
		}
	}
	examples, err := loadExamples(file, obj)
	if err != nil {
		return nil, err
	}
	fail := func(why string) error { return failAt(file, why) }
	if obj.Has("variants") && len(examples) == 0 {
		return nil, failAt(file+": variants", "variants compare ways of running examples, and the case has no examples")
	}
	variants, err := harness.LoadVariants(obj, fail)
	if err != nil {
		return nil, err
	}
	rep, err := harness.LoadReport(obj, fail)
	if err != nil {
		return nil, err
	}
	stepsRaw, _ := obj.Get("steps")
	list, _ := stepsRaw.([]any)
	if len(list) == 0 {
		return nil, failAt(file, "steps must list at least one step")
	}
	person, hasPerson := obj.Get("person")
	if hasPerson {
		s, isString := person.(string)
		if !isString || !personRef.MatchString(s) {
			return nil, failAt(file, "person is <fixture>/<name>, for evals/fixtures/<fixture>/people/<name>.md")
		}
	}
	personName, _ := person.(string)
	desc, _ := obj.Get("description")
	defaults, _ := obj.Get("defaults")
	expectRaw, hasExpect := obj.Get("expect")
	c := &Case{
		Name: w.Name, File: file, Group: w.Group, History: w.History, Description: desc.(string), Kind: kind.(string),
		Trials: trials, Fixture: fixture, Protect: protect, Creds: creds, Setup: setup, Index: index, Person: personName, Defaults: defaults != false && fixture != "",
		JudgeModel:  harness.JSString(harness.FieldOr(obj, "judge_model", "claude-sonnet-5-5")),
		AgentModel:  harness.JSString(harness.FieldOr(obj, "agent_model", DefaultAgentModel)),
		AgentEffort: harness.JSString(harness.FieldOr(obj, "agent_effort", DefaultAgentEffort)),
		Examples:    examples, Variants: variants, Report: rep, stepsRaw: list, expectRaw: expectRaw, hasExpect: hasExpect,
	}
	if _, ok := harness.FieldOr(obj, "agent_model", "").(string); !ok || c.AgentModel == "" {
		return nil, failAt(file, "agent_model must be a model name")
	}
	if e, ok := harness.FieldOr(obj, "agent_effort", "").(string); !ok || !ValidEffort(e) {
		return nil, failAt(file, "agent_effort must be one of "+strings.Join(Efforts, ", "))
	}
	resolved := []*Example{nil}
	if len(examples) > 0 {
		resolved = resolved[:0]
		for i := range examples {
			resolved = append(resolved, &examples[i])
		}
	}
	for i, ex := range resolved {
		x, err := c.For(ex)
		if err != nil {
			return nil, err
		}
		if i == 0 {
			c.Steps, c.Expect = x.Steps, x.Expect
		}
	}
	for _, s := range c.Steps {
		switch {
		case s.Type == "talk" && personName == "":
			return nil, failAt(file, "a talk step needs the case's person")
		case s.Type != "ask" && fixture == "":
			return nil, failAt(file+": world", "a "+s.Type+" step needs world.fixture: the project the agent works in")
		}
	}
	if len(c.Expect) > 0 && fixture == "" {
		return nil, failAt(file+": expect", "final checks look at the trial's project, and the case has no world")
	}
	for _, v := range variants {
		if !v.HasOf {
			continue
		}
		for _, s := range c.Steps {
			if s.Type != "ask" {
				continue
			}
			f, _ := flows.Get(s.Ask)
			if _, ok := f.Rescore(v.Rescore); !ok {
				return nil, failAt(file+": variants", fmt.Sprintf("variant %s: flow %s has no rescore rule %s", v.Name, s.Ask, v.Rescore))
			}
		}
	}
	return c, nil
}

// For is the case as example ex runs it: its steps and final checks with every template resolved; ex nil
// is a case without examples. Checks keep the labels of their templates, so every example's report rows
// match.
// DefaultAgentModel is the model the agent's sessions run with when a case does not say.
const DefaultAgentModel = "claude-opus-5-5"

// DefaultAgentEffort is the effort the agent's sessions run at when a case does not say (the person's
// decision, 2026-12-18): fixed, so a change of Claude Code's own default never changes what a run measures.
const DefaultAgentEffort = "medium"

// Efforts are the effort levels claude accepts.
var Efforts = []string{"low", "medium", "high", "xhigh", "max"}

// ValidEffort is whether e is one of Efforts, or empty (Claude Code's default).
func ValidEffort(e string) bool {
	if e == "" {
		return true
	}
	for _, x := range Efforts {
		if x == e {
			return true
		}
	}
	return false
}

func (c *Case) For(ex *Example) (*Case, error) {
	resolved, err := Resolve(c.stepsRaw, ex, "steps")
	if err != nil {
		return nil, failAt(c.File, err.Error())
	}
	steps, err := loadSteps(c.File, resolved.([]any), c.Report)
	if err != nil {
		return nil, withExample(err, ex)
	}
	expectRaw, err := Resolve(c.expectRaw, ex, "expect")
	if err != nil {
		return nil, failAt(c.File, err.Error())
	}
	expect, err := checks(expectRaw, c.hasExpect, c.File, "expect", "end", false, c.Report)
	if err != nil {
		return nil, withExample(err, ex)
	}
	for i := range steps {
		raw, _ := harness.Field(c.stepsRaw[i], "expect")
		relabel(steps[i].Expect, raw)
	}
	relabel(expect, c.expectRaw)
	x := *c
	x.Steps, x.Expect = steps, expect
	return &x, nil
}

func withExample(err error, ex *Example) error {
	if ex == nil {
		return err
	}
	return fmt.Errorf("%w (example %s)", err, ex.ID)
}

// relabel gives each check the label of its template in raw, the checks as the file writes them.
func relabel(cs []Check, raw any) {
	xs, _ := raw.([]any)
	for i := range cs {
		if i >= len(xs) {
			return
		}
		body, _ := harness.Field(xs[i], cs[i].Weight)
		props, ok := harness.Mapping(harness.FieldOr(body, cs[i].Aspect, nil))
		if ok {
			cs[i].Label = LabelOf(cs[i].Aspect, props)
		}
	}
}

// Example finds an example by its id; nil when the case has none of that id.
func (c *Case) Example(id string) *Example {
	for i := range c.Examples {
		if c.Examples[i].ID == id {
			return &c.Examples[i]
		}
	}
	return nil
}

// Stores lists the fixture stores the ask steps are given (with.store), example by example, once each.
func (c *Case) Stores() []string {
	var out []string
	examples := []*Example{nil}
	if len(c.Examples) > 0 {
		examples = examples[:0]
		for i := range c.Examples {
			examples = append(examples, &c.Examples[i])
		}
	}
	for _, ex := range examples {
		x, err := c.For(ex)
		if err != nil {
			continue
		}
		for _, s := range x.Steps {
			if store, ok := s.With.Get("store"); ok {
				if name, isString := store.(string); isString && !contains(out, name) {
					out = append(out, name)
				}
			}
		}
	}
	return out
}

func loadExamples(file string, obj *harness.OMap[any]) ([]Example, error) {
	raw, has := obj.Get("examples")
	if !has {
		return nil, nil
	}
	xs, ok := raw.([]any)
	if !ok || len(xs) == 0 {
		return nil, failAt(file+": examples", "examples must be a non-empty list")
	}
	ids := map[string]bool{}
	out := make([]Example, 0, len(xs))
	for i, x := range xs {
		where := fmt.Sprintf("%s: examples[%d]", file, i)
		m, ok := harness.Mapping(x)
		if !ok {
			return nil, failAt(where, "an example is a mapping: id, tags and its data")
		}
		idRaw, _ := m.Get("id")
		id, isString := idRaw.(string)
		if !isString || id == "" {
			return nil, failAt(where, "an example needs an id")
		}
		if ids[id] {
			return nil, failAt(where, fmt.Sprintf("example %s is declared twice", id))
		}
		ids[id] = true
		tags := harness.NewOMap[any]()
		if t, has := m.Get("tags"); has {
			if tags, ok = harness.Mapping(t); !ok {
				return nil, failAt(where, "tags must be a mapping")
			}
		}
		data := harness.NewOMap[any]()
		for _, k := range m.Keys() {
			if k != "id" && k != "tags" {
				v, _ := m.Get(k)
				data.Set(k, v)
			}
		}
		out = append(out, Example{ID: id, Tags: tags, Data: data})
	}
	return out, nil
}

func loadSteps(file string, list []any, rep harness.Report) ([]Step, error) { //nolint:gocognit // one check per key of a step, as the format lists them
	ids := map[string]bool{}
	steps := make([]Step, 0, len(list))
	for i, s := range list {
		at := fmt.Sprintf("steps[%d]", i)
		where := file + ": " + at
		obj, ok := harness.Mapping(s)
		if !ok {
			return nil, failAt(where, "a step is a mapping")
		}
		idRaw := harness.FieldOr(obj, "id", fmt.Sprintf("step-%d", i+1))
		id, isString := idRaw.(string)
		if !isString || ids[id] {
			return nil, failAt(where, fmt.Sprintf("id %s is missing or repeated", harness.JSString(idRaw)))
		}
		ids[id] = true
		var types []string
		for _, k := range obj.Keys() {
			if contains(StepTypes, k) {
				types = append(types, k)
			}
		}
		if len(types) != 1 {
			return nil, failAt(where, "the step type must be one of: "+strings.Join(StepTypes, ", ")+", and only one")
		}
		typ := types[0]
		allowed := []string{"id", "expect", typ}
		switch typ {
		case "talk":
			allowed = append(allowed, "until", "max_turns")
		case "ask":
			allowed = append(allowed, "with")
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
		var change *Change
		if typ == "change" {
			ch, why := changeOf(textRaw)
			if why != "" {
				return nil, failAt(file+": "+at+".change", why)
			}
			change, text = ch, ch.File
		}
		if text == "" {
			what := map[string]string{"say": "message sent to the agent", "talk": "person's first message", "ask": "flow asked: one of " + strings.Join(flows.Names(), ", ")}[typ]
			return nil, failAt(where, fmt.Sprintf("%s is the %s", typ, what))
		}
		expectRaw, hasExpect := obj.Get("expect")
		expect, err := checks(expectRaw, hasExpect, file, at+".expect", id, typ == "ask", rep)
		if err != nil {
			return nil, err
		}
		step := Step{ID: id, Type: typ, Expect: expect, Change: change}
		switch typ {
		case "ask":
			if _, err := flows.Get(text); err != nil {
				return nil, failAt(file+": "+at+".ask", err.Error())
			}
			with := harness.NewOMap[any]()
			if w, has := obj.Get("with"); has {
				if with, ok = harness.Mapping(w); !ok {
					return nil, failAt(file+": "+at+".with", "with must be a mapping: what the flow is given")
				}
			}
			step.Ask, step.With = text, with
		case "talk":
			step.Say = text
			until, _ := obj.Get("until")
			if !harness.NonEmptyString(until) {
				return nil, failAt(where, "talk needs until: when the conversation is over")
			}
			maxTurns, ok := harness.Integer(harness.FieldOr(obj, "max_turns", 20))
			if !ok || maxTurns < 1 {
				return nil, failAt(where, "max_turns must be a whole number of at least 1")
			}
			step.Until, step.MaxTurns = until.(string), maxTurns
		default:
			step.Say = text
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

// changeOf reads a change step's mapping: file, a path relative to the project; replace, the text to find in
// it; with, what it becomes (empty deletes it); commit, whether it is committed.
func changeOf(v any) (*Change, string) {
	m, ok := harness.Mapping(v)
	if !ok {
		return nil, "change is a mapping: file, replace and with"
	}
	for _, k := range m.Keys() {
		if k != "file" && k != "replace" && k != "with" && k != "commit" {
			return nil, "change has no key " + k + ": file, replace, with, commit"
		}
	}
	file, _ := m.Get("file")
	replace, _ := m.Get("replace")
	with, hasWith := m.Get("with")
	f, _ := file.(string)
	switch {
	case !harness.NonEmptyString(file) || strings.HasPrefix(f, "/") || strings.Contains("/"+f+"/", "/../"):
		return nil, "change.file is a path relative to the project, inside it"
	case !harness.NonEmptyString(replace):
		return nil, "change.replace is the text to find in the file: it appears there exactly once"
	case !hasWith:
		return nil, "change.with is what the text becomes; an empty text deletes it"
	}
	w, isString := with.(string)
	if !isString {
		return nil, "change.with must be a text"
	}
	commit := false
	if x, has := m.Get("commit"); has {
		b, isBool := x.(bool)
		if !isBool {
			return nil, "change.commit must be true or false"
		}
		commit = b
	}
	return &Change{File: f, Replace: replace.(string), With: w, Commit: commit}, ""
}
